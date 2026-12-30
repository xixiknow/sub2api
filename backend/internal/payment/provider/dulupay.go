package provider

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Wei-Shaw/sub2api/internal/payment"
)

const (
	dulupayDefaultAPIBase  = "https://api.dulupay.com/openapi/v1"
	dulupayHTTPTimeout     = 10 * time.Second
	dulupayClockSkewSec    = int64(300)
	maxDulupayResponseSize = 1 << 20
	dulupayMaxURLBytes     = 255
	dulupayMaxHostBytes    = 64

	dulupaySceneAuto    = "auto"
	dulupaySceneQRCode  = "qrcode"
	dulupaySceneH5      = "h5"
	dulupaySceneCashier = "cashier"

	dulupayEventPaymentSuccess = "payment.success"

	dulupayHeaderUserNo       = "DuluPay-User-No"
	dulupayHeaderKeyID        = "DuluPay-Key-Id"
	dulupayHeaderTimestamp    = "DuluPay-Timestamp"
	dulupayHeaderNonce        = "DuluPay-Nonce"
	dulupayHeaderSignature    = "DuluPay-Signature"
	dulupayHeaderRequestNonce = "DuluPay-Request-Nonce"
	dulupayHeaderTradeNo      = "DuluPay-Trade-No"

	dulupayOrderStatusPending  = 0
	dulupayOrderStatusPaid     = 1
	dulupayOrderStatusRefunded = 2
	dulupayOrderStatusFrozen   = 3
	dulupayOrderStatusPreAuth  = 4

	dulupayRefundStatusPending = 0
	dulupayRefundStatusSuccess = 1
	dulupayRefundStatusFailed  = 2
)

var (
	dulupayUserNoRegex   = regexp.MustCompile(`^[1-9][0-9]{11}$`)
	dulupayHex32Regex    = regexp.MustCompile(`^[a-f0-9]{32}$`)
	dulupayUnix10Regex   = regexp.MustCompile(`^[1-9][0-9]{9}$`)
	dulupayTrade19Regex  = regexp.MustCompile(`^[0-9]{19}$`)
	dulupayAmountRegex   = regexp.MustCompile(`^(?:0|[1-9][0-9]{0,7})\.[0-9]{2}$`)
	dulupayOrderKeyRegex = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
)

// Dulupay implements payment.Provider, payment.RefundQueryProvider,
// payment.CancelableProvider, and payment.MerchantIdentityProvider for the
// DuluPay OpenAPI v1 protocol (JSON + RSA-2048 SHA-256 PKCS#1 v1.5 headers).
type Dulupay struct {
	instanceID    string
	config        map[string]string
	userNo        string
	keyID         string
	platformKeyID string
	apiBase       string
	httpClient    *http.Client
	privateKey    *rsa.PrivateKey
	publicKey     *rsa.PublicKey
	nowFunc       func() time.Time
}

// NewDulupay creates a DuluPay OpenAPI v1 provider.
// Required config keys: userNo, keyId, merchantPrivateKey, platformPublicKey
// Optional config keys: apiBase, payScene (auto|qrcode|h5|cashier), channelId, sitename, notifyUrl, returnUrl
func NewDulupay(instanceID string, config map[string]string) (*Dulupay, error) {
	for _, k := range []string{"userNo", "keyId", "merchantPrivateKey", "platformPublicKey"} {
		if strings.TrimSpace(config[k]) == "" {
			return nil, fmt.Errorf("dulupay config missing required key: %s", k)
		}
	}

	userNo := strings.TrimSpace(config["userNo"])
	if !dulupayUserNoRegex.MatchString(userNo) {
		return nil, fmt.Errorf("dulupay invalid userNo: must be a 12-digit number starting with 1-9")
	}
	keyID := strings.ToLower(strings.TrimSpace(config["keyId"]))
	if !dulupayHex32Regex.MatchString(keyID) {
		return nil, fmt.Errorf("dulupay invalid keyId: must be 32 lowercase hex characters")
	}

	privateKey, err := parseRSAPrivateKey(config["merchantPrivateKey"])
	if err != nil {
		return nil, fmt.Errorf("dulupay parse merchantPrivateKey: %w", err)
	}
	if privateKey.N.BitLen() < 2048 {
		return nil, fmt.Errorf("dulupay merchantPrivateKey must be at least 2048 bits")
	}

	publicKey, err := parseRSAPublicKey(config["platformPublicKey"])
	if err != nil {
		return nil, fmt.Errorf("dulupay parse platformPublicKey: %w", err)
	}
	if publicKey.N.BitLen() < 2048 {
		return nil, fmt.Errorf("dulupay platformPublicKey must be at least 2048 bits")
	}
	platformKeyID, err := computeDulupayPlatformKeyID(publicKey)
	if err != nil {
		return nil, fmt.Errorf("dulupay derive platform key id: %w", err)
	}

	cfg := cloneStringMap(config)
	apiBase := normalizeDulupayAPIBase(cfg["apiBase"])
	if apiBase == "" {
		apiBase = dulupayDefaultAPIBase
	}
	cfg["apiBase"] = apiBase

	return &Dulupay{
		instanceID:    instanceID,
		config:        cfg,
		userNo:        userNo,
		keyID:         keyID,
		platformKeyID: platformKeyID,
		apiBase:       apiBase,
		httpClient: &http.Client{
			Timeout: dulupayHTTPTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		privateKey: privateKey,
		publicKey:  publicKey,
		nowFunc:    time.Now,
	}, nil
}

func (d *Dulupay) Name() string        { return "Dulupay" }
func (d *Dulupay) ProviderKey() string { return payment.TypeDulupay }
func (d *Dulupay) SupportedTypes() []payment.PaymentType {
	return []payment.PaymentType{payment.TypeAlipay, payment.TypeWxpay}
}

func (d *Dulupay) MerchantIdentityMetadata() map[string]string {
	if d == nil || d.userNo == "" {
		return nil
	}
	return map[string]string{"user_no": d.userNo}
}

func (d *Dulupay) CreatePayment(ctx context.Context, req payment.CreatePaymentRequest) (*payment.CreatePaymentResponse, error) {
	amount, err := formatDulupayAmount(req.Amount)
	if err != nil {
		return nil, fmt.Errorf("dulupay create: %w", err)
	}
	outTradeNo := strings.TrimSpace(req.OrderID)
	if !dulupayOrderKeyRegex.MatchString(outTradeNo) {
		return nil, fmt.Errorf("dulupay create: invalid out_trade_no")
	}

	notifyURL, returnURL := d.resolveURLs(req)
	notifyURL = sanitizeDulupayNotifyURL(notifyURL)
	if notifyURL == "" {
		return nil, fmt.Errorf("dulupay create: missing notify_url")
	}
	if !isValidDulupayHTTPSURL(notifyURL) {
		return nil, fmt.Errorf("dulupay create: notify_url must be a valid HTTPS URL within %d bytes", dulupayMaxURLBytes)
	}

	clientIP := strings.TrimSpace(req.ClientIP)
	if clientIP == "" {
		clientIP = "127.0.0.1"
	}

	subject := sanitizeDulupayText(req.Subject, 64)
	if subject == "" {
		subject = "Order " + outTradeNo
		subject = sanitizeDulupayText(subject, 64)
	}

	scene := d.resolvePayScene(req.IsMobile)
	payload := map[string]string{
		"out_trade_no": outTradeNo,
		"amount":       amount,
		"subject":      subject,
		"notify_url":   notifyURL,
		"client_ip":    clientIP,
	}
	if returnURL != "" {
		payload["return_url"] = returnURL
	}

	var path string
	switch scene {
	case dulupaySceneCashier:
		path = "/pay/cashier"
		if sitename := sanitizeDulupayText(d.config["sitename"], 64); sitename != "" {
			payload["sitename"] = sitename
		}
	case dulupaySceneH5:
		path = "/pay/h5"
		payload["pay_method"] = normalizeDulupayPayMethod(req.PaymentType)
		if chID := strings.TrimSpace(d.config["channelId"]); chID != "" {
			payload["channel_id"] = chID
		}
	default: // dulupaySceneQRCode
		path = "/pay/qrcode"
		payload["pay_method"] = normalizeDulupayPayMethod(req.PaymentType)
		if chID := strings.TrimSpace(d.config["channelId"]); chID != "" {
			payload["channel_id"] = chID
		}
	}

	rawData, err := d.postSignedJSON(ctx, path, payload)
	if err != nil {
		return nil, fmt.Errorf("dulupay create (%s): %w", scene, err)
	}

	var data struct {
		TradeNo     string `json:"trade_no"`
		OutTradeNo  string `json:"out_trade_no"`
		Status      int    `json:"status"`
		CashierURL  string `json:"cashier_url"`
		QRCode      string `json:"qr_code"`
		PaymentType string `json:"payment_type"`
		H5URL       string `json:"h5_url"`
		HTML        string `json:"html"`
		SchemeURL   string `json:"scheme_url"`
	}
	if err := json.Unmarshal(rawData, &data); err != nil {
		return nil, fmt.Errorf("dulupay parse create data: %w", err)
	}

	res := &payment.CreatePaymentResponse{
		TradeNo: strings.TrimSpace(data.TradeNo),
	}
	switch scene {
	case dulupaySceneCashier:
		res.PayURL = strings.TrimSpace(data.CashierURL)
	case dulupaySceneQRCode:
		res.QRCode = strings.TrimSpace(data.QRCode)
	case dulupaySceneH5:
		switch strings.ToLower(strings.TrimSpace(data.PaymentType)) {
		case "redirect":
			res.PayURL = strings.TrimSpace(data.H5URL)
		case "form":
			res.PayURL = dulupayHTMLPayURL(data.HTML)
		default:
			if v := strings.TrimSpace(data.H5URL); v != "" {
				res.PayURL = v
			} else if v := strings.TrimSpace(data.SchemeURL); v != "" {
				res.PayURL = v
			} else if v := strings.TrimSpace(data.HTML); v != "" {
				res.PayURL = dulupayHTMLPayURL(v)
			}
		}
	}

	return res, nil
}

func (d *Dulupay) QueryOrder(ctx context.Context, tradeNo string) (*payment.QueryOrderResponse, error) {
	ref := strings.TrimSpace(tradeNo)
	if ref == "" {
		return nil, fmt.Errorf("dulupay query missing order identifier")
	}

	payload := map[string]string{}
	if dulupayTrade19Regex.MatchString(ref) {
		payload["trade_no"] = ref
	} else {
		payload["out_trade_no"] = ref
	}

	rawData, err := d.postSignedJSON(ctx, "/pay/query", payload)
	if err != nil {
		return nil, fmt.Errorf("dulupay query: %w", err)
	}

	var data struct {
		TradeNo      string  `json:"trade_no"`
		OutTradeNo   string  `json:"out_trade_no"`
		Status       int     `json:"status"`
		Amount       string  `json:"amount"`
		PayAmount    *string `json:"pay_amount"`
		PayMethod    *string `json:"pay_method"`
		RefundAmount string  `json:"refund_amount"`
		PaidAt       *string `json:"paid_at"`
		Attach       string  `json:"attach"`
	}
	if err := json.Unmarshal(rawData, &data); err != nil {
		return nil, fmt.Errorf("dulupay parse query data: %w", err)
	}

	if dulupayTrade19Regex.MatchString(ref) {
		if echoed := strings.TrimSpace(data.TradeNo); echoed != "" && echoed != ref {
			return nil, fmt.Errorf("dulupay query trade_no mismatch: expected %s, got %s", ref, echoed)
		}
	} else if echoed := strings.TrimSpace(data.OutTradeNo); echoed != "" && !strings.EqualFold(echoed, ref) {
		return nil, fmt.Errorf("dulupay query out_trade_no mismatch: expected %s, got %s", ref, echoed)
	}

	var status string
	switch data.Status {
	case dulupayOrderStatusPaid:
		status = payment.ProviderStatusPaid
	case dulupayOrderStatusRefunded:
		status = payment.ProviderStatusRefunded
	case dulupayOrderStatusPending, dulupayOrderStatusPreAuth:
		status = payment.ProviderStatusPending
	case dulupayOrderStatusFrozen:
		status = payment.ProviderStatusFailed
	default:
		status = payment.ProviderStatusFailed
	}

	amount, amountErr := strconv.ParseFloat(strings.TrimSpace(data.Amount), 64)
	if amountErr != nil && status == payment.ProviderStatusPaid {
		return nil, fmt.Errorf("dulupay query invalid paid amount: %q", data.Amount)
	}
	paidAt := ""
	if data.PaidAt != nil {
		paidAt = strings.TrimSpace(*data.PaidAt)
	}

	meta := d.MerchantIdentityMetadata()
	if meta == nil {
		meta = map[string]string{}
	}
	if data.PayMethod != nil && strings.TrimSpace(*data.PayMethod) != "" {
		meta["pay_method"] = strings.TrimSpace(*data.PayMethod)
	}
	if data.PayAmount != nil && strings.TrimSpace(*data.PayAmount) != "" {
		meta["pay_amount"] = strings.TrimSpace(*data.PayAmount)
	}

	return &payment.QueryOrderResponse{
		TradeNo:  dulupayValueOrDefault(data.TradeNo, ref),
		Status:   status,
		Amount:   amount,
		PaidAt:   paidAt,
		Metadata: meta,
	}, nil
}

func (d *Dulupay) CancelPayment(ctx context.Context, tradeNo string) error {
	ref := strings.TrimSpace(tradeNo)
	if ref == "" {
		return fmt.Errorf("dulupay close missing order identifier")
	}

	payload := map[string]string{}
	if dulupayTrade19Regex.MatchString(ref) {
		payload["trade_no"] = ref
	} else {
		payload["out_trade_no"] = ref
	}

	if _, err := d.postSignedJSON(ctx, "/pay/close", payload); err != nil {
		return fmt.Errorf("dulupay close: %w", err)
	}
	return nil
}

func (d *Dulupay) VerifyNotification(_ context.Context, rawBody string, headers map[string]string) (*payment.PaymentNotification, error) {
	hdrUserNo := headerLookup(headers, dulupayHeaderUserNo)
	hdrTradeNo := headerLookup(headers, dulupayHeaderTradeNo)
	hdrKeyID := strings.ToLower(headerLookup(headers, dulupayHeaderKeyID))
	hdrTimestamp := headerLookup(headers, dulupayHeaderTimestamp)
	hdrNonce := strings.ToLower(headerLookup(headers, dulupayHeaderNonce))
	hdrSignature := headerLookup(headers, dulupayHeaderSignature)

	if hdrUserNo == "" || hdrTradeNo == "" || hdrKeyID == "" || hdrTimestamp == "" || hdrNonce == "" || hdrSignature == "" {
		return nil, fmt.Errorf("dulupay notify missing required signature headers")
	}
	if hdrUserNo != d.userNo {
		return nil, fmt.Errorf("dulupay notify user_no mismatch")
	}
	if !dulupayTrade19Regex.MatchString(hdrTradeNo) {
		return nil, fmt.Errorf("dulupay notify invalid trade_no header")
	}
	if hdrKeyID != d.platformKeyID {
		return nil, fmt.Errorf("dulupay notify key_id mismatch")
	}
	if !dulupayHex32Regex.MatchString(hdrNonce) {
		return nil, fmt.Errorf("dulupay notify invalid nonce")
	}
	if err := d.verifyTimestampWindow(hdrTimestamp); err != nil {
		return nil, fmt.Errorf("dulupay notify: %w", err)
	}

	bodyDigest := sha256Hex([]byte(rawBody))
	canonical := buildDulupayNotifyCanonical(hdrUserNo, hdrTradeNo, hdrKeyID, hdrTimestamp, hdrNonce, bodyDigest)
	if !dulupayVerifyRSASignature(canonical, d.publicKey, hdrSignature) {
		return nil, fmt.Errorf("dulupay notify invalid signature")
	}

	var payload struct {
		Event      string `json:"event"`
		UserNo     string `json:"user_no"`
		TradeNo    string `json:"trade_no"`
		OutTradeNo string `json:"out_trade_no"`
		Amount     string `json:"amount"`
		PayAmount  string `json:"pay_amount"`
		PayMethod  string `json:"pay_method"`
		PaidAt     string `json:"paid_at"`
		Attach     string `json:"attach"`
	}
	if err := json.Unmarshal([]byte(rawBody), &payload); err != nil {
		return nil, fmt.Errorf("dulupay parse notify json: %w", err)
	}

	if strings.TrimSpace(payload.Event) != dulupayEventPaymentSuccess {
		// Unrecognized or non-payment event: acknowledge 200 without fulfilling.
		return nil, nil
	}
	if strings.TrimSpace(payload.UserNo) != hdrUserNo {
		return nil, fmt.Errorf("dulupay notify body user_no mismatch")
	}
	if strings.TrimSpace(payload.TradeNo) != hdrTradeNo {
		return nil, fmt.Errorf("dulupay notify body trade_no mismatch")
	}
	outTradeNo := strings.TrimSpace(payload.OutTradeNo)
	if !dulupayOrderKeyRegex.MatchString(outTradeNo) {
		return nil, fmt.Errorf("dulupay notify invalid out_trade_no")
	}

	// Per DuluPay OpenAPI v1 spec, compare original order `amount` against local
	// order; `pay_amount` may differ due to channel fees/adjustments.
	amountStr := strings.TrimSpace(payload.Amount)
	if !dulupayAmountRegex.MatchString(amountStr) || amountStr == "0.00" {
		return nil, fmt.Errorf("dulupay notify invalid amount: %q", payload.Amount)
	}
	amount, err := strconv.ParseFloat(amountStr, 64)
	if err != nil {
		return nil, fmt.Errorf("dulupay notify invalid amount: %w", err)
	}

	metadata := map[string]string{
		"user_no": hdrUserNo,
	}
	if v := strings.TrimSpace(payload.PayMethod); v != "" {
		metadata["pay_method"] = v
	}
	if v := strings.TrimSpace(payload.PayAmount); v != "" {
		metadata["pay_amount"] = v
	}
	if v := strings.TrimSpace(payload.PaidAt); v != "" {
		metadata["paid_at"] = v
	}

	return &payment.PaymentNotification{
		TradeNo:  hdrTradeNo,
		OrderID:  strings.TrimSpace(payload.OutTradeNo),
		Amount:   amount,
		Status:   payment.ProviderStatusSuccess,
		RawData:  rawBody,
		Metadata: metadata,
	}, nil
}

func (d *Dulupay) Refund(ctx context.Context, req payment.RefundRequest) (*payment.RefundResponse, error) {
	amount, err := formatDulupayAmount(req.Amount)
	if err != nil {
		return nil, fmt.Errorf("dulupay refund: %w", err)
	}

	// Deterministic out_refund_no per (order, amount): DuluPay deduplicates
	// refunds by (user_no, out_refund_no), so retries after timeout or response
	// verify failure must reuse the same merchant refund number instead of
	// creating a second refund.
	outRefundNo := buildDulupayOutRefundNo(req.OrderID, req.TradeNo, amount)
	payload := map[string]string{
		"out_refund_no": outRefundNo,
		"amount":        amount,
	}
	if tradeNo := strings.TrimSpace(req.TradeNo); dulupayTrade19Regex.MatchString(tradeNo) {
		payload["trade_no"] = tradeNo
	} else if orderID := strings.TrimSpace(req.OrderID); orderID != "" {
		payload["out_trade_no"] = orderID
	} else if tradeNo != "" {
		payload["out_trade_no"] = tradeNo
	} else {
		return nil, fmt.Errorf("dulupay refund missing order identifier")
	}

	rawData, err := d.postSignedJSON(ctx, "/pay/refund", payload)
	if err != nil {
		return nil, fmt.Errorf("dulupay refund: %w", err)
	}

	var data struct {
		RefundNo    string `json:"refund_no"`
		OutRefundNo string `json:"out_refund_no"`
		Status      int    `json:"status"`
	}
	if err := json.Unmarshal(rawData, &data); err != nil {
		return nil, fmt.Errorf("dulupay parse refund data: %w", err)
	}

	return &payment.RefundResponse{
		RefundID: dulupayValueOrDefault(data.RefundNo, dulupayValueOrDefault(data.OutRefundNo, outRefundNo)),
		Status:   mapDulupayRefundStatus(data.Status),
	}, nil
}

func (d *Dulupay) QueryRefund(ctx context.Context, req payment.RefundQueryRequest) (*payment.RefundResponse, error) {
	ref := strings.TrimSpace(req.RefundID)
	if ref == "" {
		return nil, fmt.Errorf("dulupay refundquery missing refund identifier")
	}

	payload := map[string]string{}
	if dulupayTrade19Regex.MatchString(ref) {
		payload["refund_no"] = ref
	} else {
		payload["out_refund_no"] = ref
	}

	rawData, err := d.postSignedJSON(ctx, "/pay/refundquery", payload)
	if err != nil {
		return nil, fmt.Errorf("dulupay refundquery: %w", err)
	}

	var data struct {
		RefundNo    string `json:"refund_no"`
		OutRefundNo string `json:"out_refund_no"`
		Status      int    `json:"status"`
	}
	if err := json.Unmarshal(rawData, &data); err != nil {
		return nil, fmt.Errorf("dulupay parse refundquery data: %w", err)
	}

	return &payment.RefundResponse{
		RefundID: dulupayValueOrDefault(data.RefundNo, ref),
		Status:   mapDulupayRefundStatus(data.Status),
	}, nil
}

func (d *Dulupay) resolvePayScene(isMobile bool) string {
	scene := strings.ToLower(strings.TrimSpace(d.config["payScene"]))
	switch scene {
	case dulupaySceneQRCode, dulupaySceneH5, dulupaySceneCashier:
		return scene
	default: // auto
		if isMobile {
			return dulupaySceneH5
		}
		return dulupaySceneQRCode
	}
}

func (d *Dulupay) resolveURLs(req payment.CreatePaymentRequest) (string, string) {
	notifyURL := strings.TrimSpace(req.NotifyURL)
	if notifyURL == "" {
		notifyURL = strings.TrimSpace(d.config["notifyUrl"])
	}
	returnURL := fitDulupayReturnURL(req.ReturnURL)
	if returnURL == "" {
		returnURL = fitDulupayReturnURL(d.config["returnUrl"])
	}
	return notifyURL, returnURL
}

func (d *Dulupay) now() time.Time {
	if d.nowFunc != nil {
		return d.nowFunc()
	}
	return time.Now()
}

func (d *Dulupay) postSignedJSON(ctx context.Context, path string, payload map[string]string) (json.RawMessage, error) {
	rawReqBody, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	fullURL := strings.TrimRight(d.apiBase, "/") + "/" + strings.TrimLeft(path, "/")
	parsedURL, err := url.Parse(fullURL)
	if err != nil {
		return nil, fmt.Errorf("invalid endpoint url: %w", err)
	}
	exactPath := parsedURL.Path

	nonce, err := generateDulupayNonce()
	if err != nil {
		return nil, fmt.Errorf("generate nonce: %w", err)
	}
	ts := strconv.FormatInt(d.now().Unix(), 10)
	reqDigest := sha256Hex(rawReqBody)
	canonical := buildDulupayRequestCanonical(exactPath, d.userNo, d.keyID, ts, nonce, reqDigest)

	sig, err := dulupaySignRSA(canonical, d.privateKey)
	if err != nil {
		return nil, fmt.Errorf("sign request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, fullURL, bytes.NewReader(rawReqBody))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json; charset=UTF-8")
	httpReq.Header.Set(dulupayHeaderUserNo, d.userNo)
	httpReq.Header.Set(dulupayHeaderKeyID, d.keyID)
	httpReq.Header.Set(dulupayHeaderTimestamp, ts)
	httpReq.Header.Set(dulupayHeaderNonce, nonce)
	httpReq.Header.Set(dulupayHeaderSignature, sig)

	client := d.httpClient
	if client == nil {
		client = &http.Client{
			Timeout: dulupayHTTPTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}
	}

	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	rawRespBody, err := io.ReadAll(io.LimitReader(resp.Body, maxDulupayResponseSize))
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	// Mandatory response signature verification (including error responses).
	if err := d.verifyResponseSignature(resp, exactPath, nonce, rawRespBody); err != nil {
		return nil, fmt.Errorf("response verify failed (HTTP %d): %w", resp.StatusCode, err)
	}

	var envelope struct {
		Code int             `json:"code"`
		Msg  string          `json:"msg"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(rawRespBody, &envelope); err != nil {
		return nil, fmt.Errorf("parse response json (HTTP %d): %w", resp.StatusCode, err)
	}
	if resp.StatusCode != http.StatusOK || envelope.Code != 0 {
		msg := strings.TrimSpace(envelope.Msg)
		if msg == "" {
			msg = fmt.Sprintf("HTTP %d", resp.StatusCode)
		}
		return nil, fmt.Errorf("dulupay api error (code=%d): %s", envelope.Code, msg)
	}
	return envelope.Data, nil
}

func (d *Dulupay) verifyResponseSignature(resp *http.Response, exactPath, reqNonce string, rawBody []byte) error {
	hdrUserNo, err := singleHeaderValue(resp.Header, dulupayHeaderUserNo)
	if err != nil {
		return err
	}
	hdrReqNonce, err := singleHeaderValue(resp.Header, dulupayHeaderRequestNonce)
	if err != nil {
		return err
	}
	hdrKeyID, err := singleHeaderValue(resp.Header, dulupayHeaderKeyID)
	if err != nil {
		return err
	}
	hdrTimestamp, err := singleHeaderValue(resp.Header, dulupayHeaderTimestamp)
	if err != nil {
		return err
	}
	hdrNonce, err := singleHeaderValue(resp.Header, dulupayHeaderNonce)
	if err != nil {
		return err
	}
	hdrSignature, err := singleHeaderValue(resp.Header, dulupayHeaderSignature)
	if err != nil {
		return err
	}

	if hdrUserNo != d.userNo {
		return fmt.Errorf("user_no mismatch")
	}
	if hdrReqNonce != reqNonce {
		return fmt.Errorf("request_nonce mismatch")
	}
	if strings.ToLower(hdrKeyID) != d.platformKeyID {
		return fmt.Errorf("platform key_id mismatch")
	}
	if !dulupayHex32Regex.MatchString(strings.ToLower(hdrNonce)) {
		return fmt.Errorf("invalid response nonce")
	}
	if err := d.verifyTimestampWindow(hdrTimestamp); err != nil {
		return err
	}

	bodyDigest := sha256Hex(rawBody)
	canonical := buildDulupayResponseCanonical(
		resp.StatusCode,
		exactPath,
		hdrUserNo,
		hdrReqNonce,
		strings.ToLower(hdrKeyID),
		hdrTimestamp,
		strings.ToLower(hdrNonce),
		bodyDigest,
	)
	if !dulupayVerifyRSASignature(canonical, d.publicKey, hdrSignature) {
		return fmt.Errorf("invalid platform signature")
	}
	return nil
}

func (d *Dulupay) verifyTimestampWindow(tsStr string) error {
	if !dulupayUnix10Regex.MatchString(tsStr) {
		return fmt.Errorf("invalid timestamp format")
	}
	ts, err := strconv.ParseInt(tsStr, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid timestamp")
	}
	diff := d.now().Unix() - ts
	if diff < 0 {
		diff = -diff
	}
	if diff > dulupayClockSkewSec {
		return fmt.Errorf("timestamp outside ±%ds window", dulupayClockSkewSec)
	}
	return nil
}

func buildDulupayRequestCanonical(exactPath, userNo, keyID, timestamp, nonce, bodySHA256 string) string {
	return "DULUPAY-REQUEST-V1\nPOST\n" +
		exactPath + "\n" +
		userNo + "\n" +
		keyID + "\n" +
		timestamp + "\n" +
		nonce + "\n" +
		bodySHA256 + "\n"
}

func buildDulupayResponseCanonical(statusCode int, exactPath, userNo, reqNonce, platformKeyID, respTs, respNonce, bodySHA256 string) string {
	return "DULUPAY-RESPONSE-V1\n" +
		strconv.Itoa(statusCode) + "\n" +
		exactPath + "\n" +
		userNo + "\n" +
		reqNonce + "\n" +
		platformKeyID + "\n" +
		respTs + "\n" +
		respNonce + "\n" +
		bodySHA256 + "\n"
}

func buildDulupayNotifyCanonical(userNo, tradeNo, platformKeyID, notifyTs, notifyNonce, bodySHA256 string) string {
	return "DULUPAY-NOTIFY-V1\n" +
		userNo + "\n" +
		tradeNo + "\n" +
		platformKeyID + "\n" +
		notifyTs + "\n" +
		notifyNonce + "\n" +
		bodySHA256 + "\n"
}

func computeDulupayPlatformKeyID(pub *rsa.PublicKey) (string, error) {
	der, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(der)
	return hex.EncodeToString(sum[:])[:32], nil
}

func generateDulupayNonce() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func dulupaySignRSA(canonical string, key *rsa.PrivateKey) (string, error) {
	if key == nil {
		return "", fmt.Errorf("missing RSA private key")
	}
	digest := sha256.Sum256([]byte(canonical))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(sig), nil
}

func dulupayVerifyRSASignature(canonical string, key *rsa.PublicKey, sigBase64 string) bool {
	if key == nil {
		return false
	}
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(sigBase64))
	if err != nil {
		return false
	}
	digest := sha256.Sum256([]byte(canonical))
	return rsa.VerifyPKCS1v15(key, crypto.SHA256, digest[:], sig) == nil
}

func singleHeaderValue(h http.Header, name string) (string, error) {
	vals := h.Values(name)
	if len(vals) == 0 {
		return "", fmt.Errorf("missing header %s", name)
	}
	if len(vals) > 1 {
		return "", fmt.Errorf("duplicate header %s", name)
	}
	val := strings.TrimSpace(vals[0])
	if val == "" {
		return "", fmt.Errorf("empty header %s", name)
	}
	return val, nil
}

func headerLookup(headers map[string]string, name string) string {
	if headers == nil {
		return ""
	}
	if v, ok := headers[name]; ok {
		return strings.TrimSpace(v)
	}
	lower := strings.ToLower(name)
	if v, ok := headers[lower]; ok {
		return strings.TrimSpace(v)
	}
	for k, v := range headers {
		if strings.EqualFold(k, name) {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func normalizeDulupayAPIBase(apiBase string) string {
	base := strings.TrimSpace(apiBase)
	if base == "" {
		return ""
	}
	if parsed, err := url.Parse(base); err == nil && parsed.Scheme != "" && parsed.Host != "" {
		parsed.RawQuery = ""
		parsed.Fragment = ""
		parsed.RawPath = ""
		p := strings.TrimRight(strings.TrimSpace(parsed.Path), "/")
		lower := strings.ToLower(p)
		for _, ep := range []string{
			"/pay/cashier", "/pay/qrcode", "/pay/miniapp", "/pay/app",
			"/pay/jsapi", "/pay/h5", "/pay/barcode", "/pay/query",
			"/pay/close", "/pay/refund", "/pay/refundquery",
		} {
			if strings.HasSuffix(lower, ep) {
				p = strings.TrimRight(p[:len(p)-len(ep)], "/")
				break
			}
		}
		if p == "" {
			p = "/openapi/v1"
		}
		parsed.Path = p
		return strings.TrimRight(parsed.String(), "/")
	}
	return strings.TrimRight(base, "/")
}

func normalizeDulupayPayMethod(paymentType string) string {
	switch strings.ToLower(strings.TrimSpace(paymentType)) {
	case payment.TypeAlipay, payment.TypeAlipayDirect:
		return "alipay"
	case payment.TypeWxpay, payment.TypeWxpayDirect:
		return "wxpay"
	default:
		return strings.ToLower(strings.TrimSpace(paymentType))
	}
}

func formatDulupayAmount(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if dulupayAmountRegex.MatchString(trimmed) {
		val, err := strconv.ParseFloat(trimmed, 64)
		if err == nil && val > 0 {
			return trimmed, nil
		}
	}
	val, err := strconv.ParseFloat(trimmed, 64)
	if err != nil || math.IsNaN(val) || math.IsInf(val, 0) || val <= 0 || val > 99999999.99 {
		return "", fmt.Errorf("invalid amount: %q", raw)
	}
	formatted := fmt.Sprintf("%.2f", val)
	if !dulupayAmountRegex.MatchString(formatted) {
		return "", fmt.Errorf("invalid amount: %q", raw)
	}
	return formatted, nil
}

// sanitizeDulupayText removes ASCII control chars and 4-byte UTF-8 runes
// (rejected by DuluPay OpenAPI v1) and truncates safely to maxRunes.
func sanitizeDulupayText(s string, maxRunes int) string {
	var b strings.Builder
	count := 0
	for _, r := range strings.TrimSpace(s) {
		if r < 0x20 || r == 0x7f {
			continue
		}
		if utf8.RuneLen(r) > 3 {
			continue
		}
		if maxRunes > 0 && count >= maxRunes {
			break
		}
		b.WriteRune(r)
		count++
	}
	return strings.TrimSpace(b.String())
}

func sanitizeDulupayNotifyURL(u string) string {
	u = strings.TrimSpace(u)
	if u == "" {
		return ""
	}
	return strings.ReplaceAll(u, "|", "%7C")
}

// fitDulupayReturnURL normalizes a browser return_url to satisfy DuluPay OpenAPI v1:
// HTTPS only, no userinfo/fragment/forbidden chars, and <= 255 bytes both raw and
// after HTML entity escaping. Because signed resume_token query params routinely push
// return_url past 255 bytes (~340+ bytes), it degrades gracefully:
//  1. Keep full HTTPS URL if within limit
//  2. Strip resume_token while retaining order_id/out_trade_no/status if within limit
//  3. Strip all query params (canonical path) if within limit
//  4. Otherwise return empty so the optional field is omitted (or config fallback is tried)
func fitDulupayReturnURL(raw string) string {
	u := strings.ReplaceAll(strings.TrimSpace(raw), "|", "%7C")
	if u == "" {
		return ""
	}
	parsed, err := url.Parse(u)
	if err != nil || !strings.EqualFold(parsed.Scheme, "https") || parsed.Host == "" || parsed.User != nil {
		return ""
	}
	parsed.Scheme = "https"
	parsed.Fragment = ""

	if candidate := parsed.String(); isValidDulupayHTTPSURL(candidate) {
		return candidate
	}
	if q := parsed.Query(); q.Has("resume_token") {
		q.Del("resume_token")
		parsed.RawQuery = q.Encode()
		if candidate := parsed.String(); isValidDulupayHTTPSURL(candidate) {
			return candidate
		}
	}
	parsed.RawQuery = ""
	if candidate := parsed.String(); isValidDulupayHTTPSURL(candidate) {
		return candidate
	}
	return ""
}

func isValidDulupayHTTPSURL(u string) bool {
	if u == "" || len(u) > dulupayMaxURLBytes || dulupayHTMLEscapedLen(u) > dulupayMaxURLBytes {
		return false
	}
	if hasForbiddenDulupayChars(u) {
		return false
	}
	parsed, err := url.Parse(u)
	if err != nil || !strings.EqualFold(parsed.Scheme, "https") || parsed.Host == "" || parsed.User != nil || parsed.Fragment != "" {
		return false
	}
	return dulupayHostPortLen(parsed) <= dulupayMaxHostBytes
}

func dulupayHostPortLen(parsed *url.URL) int {
	host := parsed.Hostname()
	port := parsed.Port()
	if port == "" || port == "80" || port == "443" {
		return len(host)
	}
	return len(host) + 1 + len(port)
}

// dulupayHTMLEscapedLen computes byte length after PHP htmlspecialchars(..., ENT_QUOTES, 'UTF-8')
// encoding, which DuluPay enforces on subject, attach, notify_url, and return_url.
func dulupayHTMLEscapedLen(s string) int {
	n := len(s)
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '&':
			n += 4 // &amp;
		case '"', '\'':
			n += 5 // &quot; / &#039;
		case '<', '>':
			n += 3 // &lt; / &gt;
		}
	}
	return n
}

func hasForbiddenDulupayChars(s string) bool {
	for _, r := range s {
		if r < 0x20 || r == 0x7f || utf8.RuneLen(r) > 3 {
			return true
		}
	}
	return false
}

func buildDulupayOutRefundNo(orderID, tradeNo, amount string) string {
	base := strings.TrimSpace(orderID)
	if base == "" {
		base = strings.TrimSpace(tradeNo)
	}
	var cleaned strings.Builder
	for _, r := range base {
		if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			cleaned.WriteRune(r)
		}
	}
	amtPart := strings.NewReplacer(".", "", "-", "").Replace(strings.TrimSpace(amount))
	if amtPart == "" {
		amtPart = "0"
	}
	suffix := "_" + amtPart
	prefix := "rf_"
	maxBase := 64 - len(prefix) - len(suffix)
	if maxBase < 0 {
		maxBase = 0
	}
	baseStr := cleaned.String()
	if len(baseStr) > maxBase {
		baseStr = baseStr[:maxBase]
	}
	if baseStr == "" && maxBase >= 3 {
		baseStr = "ord"
	}
	return prefix + baseStr + suffix
}

func mapDulupayRefundStatus(status int) string {
	switch status {
	case dulupayRefundStatusSuccess:
		return payment.ProviderStatusSuccess
	case dulupayRefundStatusPending:
		return payment.ProviderStatusPending
	case dulupayRefundStatusFailed:
		return payment.ProviderStatusFailed
	default:
		return payment.ProviderStatusFailed
	}
}

func parseRSAPrivateKey(raw string) (*rsa.PrivateKey, error) {
	block, err := parsePEMBlock(raw, "PRIVATE KEY")
	if err != nil {
		return nil, err
	}
	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	key, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("not an RSA private key")
	}
	return key, nil
}

func parseRSAPublicKey(raw string) (*rsa.PublicKey, error) {
	block, err := parsePEMBlock(raw, "PUBLIC KEY")
	if err != nil {
		return nil, err
	}
	if parsed, err := x509.ParsePKIXPublicKey(block.Bytes); err == nil {
		if key, ok := parsed.(*rsa.PublicKey); ok {
			return key, nil
		}
		return nil, fmt.Errorf("not an RSA public key")
	}
	key, err := x509.ParsePKCS1PublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	return key, nil
}

func parsePEMBlock(raw string, defaultLabel string) (*pem.Block, error) {
	text := strings.TrimSpace(raw)
	if text == "" {
		return nil, fmt.Errorf("empty key")
	}
	if !strings.Contains(text, "-----BEGIN ") {
		text = "-----BEGIN " + defaultLabel + "-----\n" + chunkBase64(text, 64) + "\n-----END " + defaultLabel + "-----"
	}
	block, _ := pem.Decode([]byte(text))
	if block == nil {
		return nil, fmt.Errorf("invalid PEM")
	}
	return block, nil
}

func chunkBase64(s string, n int) string {
	if n <= 0 {
		return s
	}
	s = strings.Join(strings.Fields(s), "")
	if len(s) <= n {
		return s
	}
	var b strings.Builder
	for len(s) > n {
		_, _ = b.WriteString(s[:n])
		_ = b.WriteByte('\n')
		s = s[n:]
	}
	_, _ = b.WriteString(s)
	return b.String()
}

func dulupayValueOrDefault(value, fallback string) string {
	value = strings.TrimSpace(value)
	if value != "" {
		return value
	}
	return strings.TrimSpace(fallback)
}

func dulupayHTMLPayURL(html string) string {
	html = strings.TrimSpace(html)
	if html == "" {
		return ""
	}
	return "data:text/html;charset=utf-8," + url.QueryEscape(html)
}

var _ payment.Provider = (*Dulupay)(nil)
var _ payment.RefundQueryProvider = (*Dulupay)(nil)
var _ payment.CancelableProvider = (*Dulupay)(nil)
var _ payment.MerchantIdentityProvider = (*Dulupay)(nil)
