package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strings"
)

// TGShopService 处理来自 telegram-shop 的充值回调。
//
// 充值通过复用既有「余额兑换码」机制实现：以 telegram-shop 订单号派生出
// 唯一兑换码（tgshop-{order_no}），创建后立即兑换到目标用户账户。兑换码
// 的唯一约束 + 已使用状态共同保证幂等——同一订单重复回调只会充值一次。
type TGShopService struct {
	userRepo         UserRepository
	redeemService    *RedeemService
	affiliateService *AffiliateService
	paymentService   *PaymentService
}

// NewTGShopService 创建 TGShopService。
func NewTGShopService(userRepo UserRepository, redeemService *RedeemService, affiliateService *AffiliateService, paymentService *PaymentService) *TGShopService {
	return &TGShopService{userRepo: userRepo, redeemService: redeemService, affiliateService: affiliateService, paymentService: paymentService}
}

// TGShopRechargeInput 是一次 telegram-shop 充值的入参。
type TGShopRechargeInput struct {
	OrderNo string
	TradeNo string
	Email   string
	// Amount 为落账总额（充值额度 + 活动赠额）。
	Amount float64
	// BaseAmount 为实付充值额度（不含赠额），作为邀请返利的计提基数。
	BaseAmount float64
}

// Recharge 为指定 email 用户充值 Amount 元余额，幂等。
func (s *TGShopService) Recharge(ctx context.Context, in TGShopRechargeInput) error {
	email := strings.TrimSpace(strings.ToLower(in.Email))
	if email == "" {
		return errors.New("email is required")
	}
	if in.Amount <= 0 {
		return errors.New("amount must be positive")
	}
	if strings.TrimSpace(in.OrderNo) == "" {
		return errors.New("order_no is required")
	}

	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return fmt.Errorf("user not found for email %s: %w", email, err)
	}

	// 幂等键：以订单号派生兑换码内容
	code := "tgshop-" + strings.TrimSpace(in.OrderNo)

	// 已存在时校验类型、金额及使用归属，防止异常/串号被静默吞掉
	existing, lookupErr := s.redeemService.GetByCode(ctx, code)
	if lookupErr == nil && existing != nil {
		if err := validateTGShopRedeemCode(code, user.ID, in.Amount, existing); err != nil {
			return err
		}
		if existing.IsUsed() {
			slog.Info("[TGShop] order already fulfilled, skip", "orderNo", in.OrderNo, "email", email)
			return nil
		}
	}

	// 兑换码不存在 → 创建（并发下若被他人抢先创建，下方兑换仍可继续）
	if existing == nil || lookupErr != nil {
		rc := &RedeemCode{
			Code:   code,
			Type:   RedeemTypeBalance,
			Value:  in.Amount,
			Status: StatusUnused,
			Notes:  fmt.Sprintf("telegram-shop recharge, trade_no=%s", in.TradeNo),
		}
		if err := s.redeemService.CreateCode(ctx, rc); err != nil {
			// 并发创建会触发唯一约束冲突；此时另一路已创建，继续尝试兑换即可。
			slog.Warn("[TGShop] create redeem code returned error, will still attempt redeem",
				"orderNo", in.OrderNo, "error", err)
		}
	}

	// 走受信任的支付履约兑换路径（不受公共用户兑换失败次数限流影响，也不受内部前缀拦截）。
	if _, err := s.redeemService.redeemForPaymentFulfillment(ctx, user.ID, code); err != nil {
		// 兑换码已被使用：核对归属和金额一致才按幂等收敛，否则返回错误。
		if errors.Is(err, ErrRedeemCodeUsed) {
			reloaded, getErr := s.redeemService.GetByCode(ctx, code)
			if getErr == nil && reloaded != nil {
				if valErr := validateTGShopRedeemCode(code, user.ID, in.Amount, reloaded); valErr != nil {
					return valErr
				}
				if reloaded.IsUsed() {
					slog.Info("[TGShop] redeem code already used, treat as fulfilled", "orderNo", in.OrderNo)
					return nil
				}
			}
			return fmt.Errorf("redeem code %s already used by unexpected state", code)
		}
		return fmt.Errorf("redeem balance: %w", err)
	}

	// 写入一笔展示用的已完成订单，使本次充值可在后台「订单管理」中查看。
	// 余额已由上方兑换路径入账，此订单不再变更余额、不进履约/退款流程。
	// best-effort，失败不影响入账。
	s.tryRecordDisplayOrder(ctx, user, in)

	slog.Info("[TGShop] recharge success", "orderNo", in.OrderNo, "email", email, "amount", in.Amount)
	return nil
}

// QueryBalance 返回指定 email 用户的可用余额与冻结余额，只读，不改任何状态。
// email 规范化口径与 Recharge 一致（TrimSpace + ToLower）。用户不存在时返回错误。
func (s *TGShopService) QueryBalance(ctx context.Context, email string) (balance, frozen float64, err error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" {
		return 0, 0, errors.New("email is required")
	}
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return 0, 0, fmt.Errorf("user not found for email %s: %w", email, err)
	}
	return user.Balance, user.FrozenBalance, nil
}

// tryRecordDisplayOrder 为本次 telegram-shop 充值写入一笔展示用的已完成订单。
// 金额口径：amount = pay_amount = 实付额度 BaseAmount（不含赠送）。
// 幂等：out_trade_no = "tgshop-{order_no}" 命中唯一索引时视为已存在。
func (s *TGShopService) tryRecordDisplayOrder(ctx context.Context, user *User, in TGShopRechargeInput) {
	if s.paymentService == nil {
		return
	}
	key := "tgshop-" + strings.TrimSpace(in.OrderNo)
	_, err := s.paymentService.CreateExternalCompletedOrder(ctx, ExternalCompletedOrderInput{
		UserID:       user.ID,
		UserEmail:    user.Email,
		UserName:     user.Username,
		Amount:       in.BaseAmount,
		PayAmount:    in.BaseAmount,
		PaymentType:  "tgshop",
		OutTradeNo:   key,
		TradeNo:      in.TradeNo,
		RechargeCode: key,
		SrcHost:      "telegram-shop",
	})
	if err != nil && !errors.Is(err, ErrExternalOrderExists) {
		slog.Warn("[TGShop] record display order failed (balance already credited, ignoring)",
			"orderNo", in.OrderNo, "error", err)
	}
}

func validateTGShopRedeemCode(expectedCode string, expectedUserID int64, expectedAmount float64, code *RedeemCode) error {
	if code == nil {
		return errors.New("tgshop redeem code is nil")
	}
	if code.Code != expectedCode {
		return fmt.Errorf("tgshop redeem code mismatch: expected %s, got %s", expectedCode, code.Code)
	}
	if code.Type != RedeemTypeBalance {
		return fmt.Errorf("tgshop redeem code type mismatch for %s: got %s", expectedCode, code.Type)
	}
	if math.IsNaN(code.Value) || math.IsInf(code.Value, 0) || math.Abs(code.Value-expectedAmount) > 1e-8 {
		return fmt.Errorf("tgshop redeem code amount mismatch for %s: expected %.8f, got %.8f", expectedCode, expectedAmount, code.Value)
	}
	switch code.Status {
	case StatusUnused:
		if code.UsedBy != nil {
			return fmt.Errorf("unused tgshop redeem code %s unexpectedly has a user", expectedCode)
		}
	case StatusUsed:
		if code.UsedBy == nil || *code.UsedBy != expectedUserID {
			return fmt.Errorf("tgshop redeem code %s was already used by a different user", expectedCode)
		}
	default:
		return fmt.Errorf("tgshop redeem code %s has invalid status %s", expectedCode, code.Status)
	}
	return nil
}
