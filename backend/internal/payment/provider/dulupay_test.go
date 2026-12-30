package provider

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/payment"
)

const (
	testDulupayUserNo = "100000000123"
	testDulupayKeyID  = "0123456789abcdef0123456789abcdef"
)

func TestNewDulupayValidationAndNormalize(t *testing.T) {
	t.Parallel()
	merchantKey := mustDulupayTestKey(t)
	platformKey := mustDulupayTestKey(t)

	if _, err := NewDulupay("inst-1", map[string]string{
		"userNo":             "000000000123", // leading zero invalid
		"keyId":              testDulupayKeyID,
		"merchantPrivateKey": dulupayPrivateKeyPEM(t, merchantKey),
		"platformPublicKey":  dulupayPublicKeyPEM(t, &platformKey.PublicKey),
	}); err == nil {
		t.Fatal("expected error for invalid userNo")
	}

	if _, err := NewDulupay("inst-1", map[string]string{
		"userNo":             testDulupayUserNo,
		"keyId":              "short-key-id",
		"merchantPrivateKey": dulupayPrivateKeyPEM(t, merchantKey),
		"platformPublicKey":  dulupayPublicKeyPEM(t, &platformKey.PublicKey),
	}); err == nil {
		t.Fatal("expected error for invalid keyId")
	}

	prov, err := NewDulupay("inst-1", map[string]string{
		"userNo":             testDulupayUserNo,
		"keyId":              strings.ToUpper(testDulupayKeyID),
		"merchantPrivateKey": dulupayPrivateKeyPEM(t, merchantKey),
		"platformPublicKey":  dulupayPublicKeyPEM(t, &platformKey.PublicKey),
		"apiBase":            "https://api.dulupay.com",
	})
	if err != nil {
		t.Fatalf("NewDulupay: %v", err)
	}
	if prov.apiBase != "https://api.dulupay.com/openapi/v1" {
		t.Fatalf("unexpected apiBase: %q", prov.apiBase)
	}
	if prov.keyID != testDulupayKeyID {
		t.Fatalf("expected lowercased keyID, got %q", prov.keyID)
	}
	if meta := prov.MerchantIdentityMetadata(); meta["user_no"] != testDulupayUserNo {
		t.Fatalf("unexpected MerchantIdentityMetadata: %#v", meta)
	}
}

func TestDulupayCreatePaymentQRCodeDesktop(t *testing.T) {
	t.Parallel()
	merchantKey := mustDulupayTestKey(t)
	platformKey := mustDulupayTestKey(t)
	platformKeyID, _ := computeDulupayPlatformKeyID(&platformKey.PublicKey)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/openapi/v1/pay/qrcode" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		rawReq := mustVerifyDulupayTestRequest(t, r, &merchantKey.PublicKey)
		var body map[string]string
		if err := json.Unmarshal(rawReq, &body); err != nil {
			t.Fatalf("unmarshal req: %v", err)
		}
		if body["pay_method"] != "alipay" || body["amount"] != "10.00" || body["out_trade_no"] != "SUB20261203001" {
			t.Fatalf("unexpected req payload: %#v", body)
		}
		if body["channel_id"] != "42" {
			t.Fatalf("expected channel_id=42, got %q", body["channel_id"])
		}
		if strings.Contains(body["notify_url"], "|") {
			t.Fatalf("notify_url must escape |: %q", body["notify_url"])
		}

		writeSignedDulupayTestResponse(t, w, r, http.StatusOK, platformKey, platformKeyID, map[string]any{
			"code": 0,
			"msg":  "success",
			"data": map[string]any{
				"trade_no":     "1234567890123456789",
				"out_trade_no": "SUB20261203001",
				"status":       0,
				"amount":       "10.00",
				"pay_amount":   "10.00",
				"pay_method":   "alipay",
				"qr_code":      "https://qr.alipay.com/bax00001",
			},
		})
	}))
	defer srv.Close()

	prov := mustNewTestDulupay(t, merchantKey, platformKey, map[string]string{
		"apiBase":   srv.URL + "/openapi/v1",
		"channelId": "42",
	})

	resp, err := prov.CreatePayment(context.Background(), payment.CreatePaymentRequest{
		OrderID:     "SUB20261203001",
		Amount:      "10",
		PaymentType: payment.TypeAlipay,
		Subject:     "Balance Recharge 🚀",
		NotifyURL:   "https://example.com/api/v1/payment/webhook/dulupay?x=a|b",
		ReturnURL:   "https://example.com/payment/result",
		ClientIP:    "1.2.3.4",
		IsMobile:    false,
	})
	if err != nil {
		t.Fatalf("CreatePayment: %v", err)
	}
	if resp.TradeNo != "1234567890123456789" {
		t.Fatalf("unexpected TradeNo: %q", resp.TradeNo)
	}
	if resp.QRCode != "https://qr.alipay.com/bax00001" {
		t.Fatalf("unexpected QRCode: %q", resp.QRCode)
	}
	if resp.PayURL != "" {
		t.Fatalf("expected empty PayURL for qrcode, got %q", resp.PayURL)
	}
}

func TestDulupayCreatePaymentH5MobileAndCashier(t *testing.T) {
	t.Parallel()
	merchantKey := mustDulupayTestKey(t)
	platformKey := mustDulupayTestKey(t)
	platformKeyID, _ := computeDulupayPlatformKeyID(&platformKey.PublicKey)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rawReq := mustVerifyDulupayTestRequest(t, r, &merchantKey.PublicKey)
		var body map[string]string
		if err := json.Unmarshal(rawReq, &body); err != nil {
			t.Fatalf("unmarshal req: %v", err)
		}
		switch r.URL.Path {
		case "/openapi/v1/pay/h5":
			writeSignedDulupayTestResponse(t, w, r, http.StatusOK, platformKey, platformKeyID, map[string]any{
				"code": 0,
				"msg":  "success",
				"data": map[string]any{
					"trade_no":     "1234567890123456790",
					"out_trade_no": body["out_trade_no"],
					"status":       0,
					"amount":       "25.50",
					"payment_type": "redirect",
					"h5_url":       "https://wx.tenpay.com/cgi-bin/mmpayweb-bin/checkmweb?prepay_id=wx1",
				},
			})
		case "/openapi/v1/pay/cashier":
			if _, has := body["pay_method"]; has {
				t.Fatalf("cashier must NOT send pay_method")
			}
			if _, has := body["channel_id"]; has {
				t.Fatalf("cashier must NOT send channel_id")
			}
			writeSignedDulupayTestResponse(t, w, r, http.StatusOK, platformKey, platformKeyID, map[string]any{
				"code": 0,
				"msg":  "success",
				"data": map[string]any{
					"trade_no":     "1234567890123456791",
					"out_trade_no": body["out_trade_no"],
					"status":       0,
					"amount":       "25.50",
					"cashier_url":  "https://pay.dulupay.com/cashier/1234567890123456791",
				},
			})
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	// auto + IsMobile -> H5
	provAuto := mustNewTestDulupay(t, merchantKey, platformKey, map[string]string{
		"apiBase": srv.URL + "/openapi/v1",
	})
	h5Resp, err := provAuto.CreatePayment(context.Background(), payment.CreatePaymentRequest{
		OrderID:     "ORD_H5_1",
		Amount:      "25.50",
		PaymentType: payment.TypeWxpay,
		Subject:     "Mobile Recharge",
		NotifyURL:   "https://example.com/api/v1/payment/webhook/dulupay",
		IsMobile:    true,
	})
	if err != nil {
		t.Fatalf("CreatePayment H5: %v", err)
	}
	if !strings.HasPrefix(h5Resp.PayURL, "https://wx.tenpay.com/") {
		t.Fatalf("unexpected H5 PayURL: %q", h5Resp.PayURL)
	}

	// cashier mode
	provCashier := mustNewTestDulupay(t, merchantKey, platformKey, map[string]string{
		"apiBase":   srv.URL + "/openapi/v1",
		"payScene":  "cashier",
		"channelId": "99", // must be ignored for cashier
	})
	cashierResp, err := provCashier.CreatePayment(context.Background(), payment.CreatePaymentRequest{
		OrderID:     "ORD_CASHIER_1",
		Amount:      "25.50",
		PaymentType: payment.TypeAlipay,
		Subject:     "Cashier Order",
		NotifyURL:   "https://example.com/api/v1/payment/webhook/dulupay",
	})
	if err != nil {
		t.Fatalf("CreatePayment Cashier: %v", err)
	}
	if cashierResp.PayURL != "https://pay.dulupay.com/cashier/1234567890123456791" {
		t.Fatalf("unexpected cashier PayURL: %q", cashierResp.PayURL)
	}
}

func TestDulupayQueryCloseRefundAndRefundQuery(t *testing.T) {
	t.Parallel()
	merchantKey := mustDulupayTestKey(t)
	platformKey := mustDulupayTestKey(t)
	platformKeyID, _ := computeDulupayPlatformKeyID(&platformKey.PublicKey)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rawReq := mustVerifyDulupayTestRequest(t, r, &merchantKey.PublicKey)
		var body map[string]string
		if err := json.Unmarshal(rawReq, &body); err != nil {
			t.Fatalf("unmarshal req: %v", err)
		}
		switch r.URL.Path {
		case "/openapi/v1/pay/query":
			if body["out_trade_no"] != "ORD_Q_1" || body["trade_no"] != "" {
				t.Fatalf("expected only out_trade_no, got %#v", body)
			}
			writeSignedDulupayTestResponse(t, w, r, http.StatusOK, platformKey, platformKeyID, map[string]any{
				"code": 0,
				"msg":  "success",
				"data": map[string]any{
					"trade_no":      "1234567890123456799",
					"out_trade_no":  "ORD_Q_1",
					"status":        1,
					"amount":        "99.00",
					"pay_amount":    "99.50",
					"pay_method":    "alipay",
					"refund_amount": "0.00",
					"paid_at":       "2026-12-03T12:00:00+08:00",
					"attach":        "",
				},
			})
		case "/openapi/v1/pay/close":
			writeSignedDulupayTestResponse(t, w, r, http.StatusOK, platformKey, platformKeyID, map[string]any{
				"code": 0,
				"msg":  "success",
				"data": map[string]any{
					"trade_no":     "1234567890123456799",
					"out_trade_no": "ORD_Q_1",
				},
			})
		case "/openapi/v1/pay/refund":
			if body["out_refund_no"] == "" || body["amount"] != "99.00" || body["trade_no"] != "1234567890123456799" {
				t.Fatalf("unexpected refund body: %#v", body)
			}
			if _, hasOut := body["out_trade_no"]; hasOut {
				t.Fatalf("must send only one of trade_no or out_trade_no")
			}
			writeSignedDulupayTestResponse(t, w, r, http.StatusOK, platformKey, platformKeyID, map[string]any{
				"code": 0,
				"msg":  "success",
				"data": map[string]any{
					"refund_no":     "9876543210987654321",
					"out_refund_no": body["out_refund_no"],
					"trade_no":      "1234567890123456799",
					"out_trade_no":  "ORD_Q_1",
					"amount":        "99.00",
					"status":        0,
				},
			})
		case "/openapi/v1/pay/refundquery":
			if body["refund_no"] != "9876543210987654321" {
				t.Fatalf("unexpected refundquery body: %#v", body)
			}
			writeSignedDulupayTestResponse(t, w, r, http.StatusOK, platformKey, platformKeyID, map[string]any{
				"code": 0,
				"msg":  "success",
				"data": map[string]any{
					"refund_no": "9876543210987654321",
					"status":    1,
				},
			})
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	prov := mustNewTestDulupay(t, merchantKey, platformKey, map[string]string{
		"apiBase": srv.URL + "/openapi/v1",
	})

	qRes, err := prov.QueryOrder(context.Background(), "ORD_Q_1")
	if err != nil {
		t.Fatalf("QueryOrder: %v", err)
	}
	if qRes.Status != payment.ProviderStatusPaid || qRes.Amount != 99.00 || qRes.TradeNo != "1234567890123456799" {
		t.Fatalf("unexpected QueryOrder result: %+v", qRes)
	}

	if err := prov.CancelPayment(context.Background(), "ORD_Q_1"); err != nil {
		t.Fatalf("CancelPayment: %v", err)
	}

	rfRes, err := prov.Refund(context.Background(), payment.RefundRequest{
		TradeNo: "1234567890123456799",
		OrderID: "ORD_Q_1",
		Amount:  "99.00",
	})
	if err != nil {
		t.Fatalf("Refund: %v", err)
	}
	if rfRes.RefundID != "9876543210987654321" || rfRes.Status != payment.ProviderStatusPending {
		t.Fatalf("unexpected Refund result: %+v", rfRes)
	}

	rqRes, err := prov.QueryRefund(context.Background(), payment.RefundQueryRequest{
		RefundID: "9876543210987654321",
	})
	if err != nil {
		t.Fatalf("QueryRefund: %v", err)
	}
	if rqRes.Status != payment.ProviderStatusSuccess {
		t.Fatalf("unexpected QueryRefund result: %+v", rqRes)
	}
}

func TestDulupayResponseSignatureTamperRejected(t *testing.T) {
	t.Parallel()
	merchantKey := mustDulupayTestKey(t)
	platformKey := mustDulupayTestKey(t)
	wrongKey := mustDulupayTestKey(t)
	platformKeyID, _ := computeDulupayPlatformKeyID(&platformKey.PublicKey)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = mustVerifyDulupayTestRequest(t, r, &merchantKey.PublicKey)
		// Sign response with wrong key
		writeSignedDulupayTestResponse(t, w, r, http.StatusOK, wrongKey, platformKeyID, map[string]any{
			"code": 0,
			"msg":  "success",
			"data": map[string]any{"trade_no": "1234567890123456789", "status": 1},
		})
	}))
	defer srv.Close()

	prov := mustNewTestDulupay(t, merchantKey, platformKey, map[string]string{
		"apiBase": srv.URL + "/openapi/v1",
	})
	if _, err := prov.QueryOrder(context.Background(), "ORD_TAMPER"); err == nil {
		t.Fatal("expected tampered response signature to be rejected")
	}
}

func TestDulupayVerifyNotificationOpenAPIv1(t *testing.T) {
	t.Parallel()
	merchantKey := mustDulupayTestKey(t)
	platformKey := mustDulupayTestKey(t)
	prov := mustNewTestDulupay(t, merchantKey, platformKey, nil)
	now := time.Unix(1764750000, 0)
	prov.nowFunc = func() time.Time { return now }

	rawBody := `{"event":"payment.success","user_no":"100000000123","trade_no":"1234567890123456789","out_trade_no":"SUB_ORD_88","amount":"10.00","pay_amount":"10.05","pay_method":"alipay","paid_at":"2026-12-03T12:00:00+08:00","attach":""}`
	ts := strconv.FormatInt(now.Unix(), 10)
	nonce := "abcdef0123456789abcdef0123456789"
	canonical := buildDulupayNotifyCanonical(testDulupayUserNo, "1234567890123456789", prov.platformKeyID, ts, nonce, sha256Hex([]byte(rawBody)))
	sig, err := dulupaySignRSA(canonical, platformKey)
	if err != nil {
		t.Fatalf("sign notify: %v", err)
	}

	headers := map[string]string{
		"dulupay-user-no":   testDulupayUserNo,
		"dulupay-trade-no":  "1234567890123456789",
		"dulupay-key-id":    prov.platformKeyID,
		"dulupay-timestamp": ts,
		"dulupay-nonce":     nonce,
		"dulupay-signature": sig,
	}

	n, err := prov.VerifyNotification(context.Background(), rawBody, headers)
	if err != nil {
		t.Fatalf("VerifyNotification: %v", err)
	}
	if n.OrderID != "SUB_ORD_88" || n.TradeNo != "1234567890123456789" || n.Amount != 10.00 || n.Status != payment.ProviderStatusSuccess {
		t.Fatalf("unexpected notification: %+v", n)
	}
	if n.Metadata["user_no"] != testDulupayUserNo || n.Metadata["pay_amount"] != "10.05" {
		t.Fatalf("unexpected metadata: %#v", n.Metadata)
	}

	// Tampered body must fail
	if _, err := prov.VerifyNotification(context.Background(), strings.Replace(rawBody, "10.00", "99.00", 1), headers); err == nil {
		t.Fatal("expected tampered body to fail verification")
	}

	// Expired timestamp (>300s) must fail
	expiredHeaders := cloneStringMap(headers)
	expiredTs := strconv.FormatInt(now.Unix()-301, 10)
	expiredHeaders["dulupay-timestamp"] = expiredTs
	expiredCanonical := buildDulupayNotifyCanonical(testDulupayUserNo, "1234567890123456789", prov.platformKeyID, expiredTs, nonce, sha256Hex([]byte(rawBody)))
	expiredHeaders["dulupay-signature"], _ = dulupaySignRSA(expiredCanonical, platformKey)
	if _, err := prov.VerifyNotification(context.Background(), rawBody, expiredHeaders); err == nil {
		t.Fatal("expected expired timestamp to fail verification")
	}
}

func TestDulupayReturnURLSanitizationAndDegradation(t *testing.T) {
	t.Parallel()
	merchantKey := mustDulupayTestKey(t)
	platformKey := mustDulupayTestKey(t)
	platformKeyID, _ := computeDulupayPlatformKeyID(&platformKey.PublicKey)

	longResumeToken := strings.Repeat("a", 230) + "." + strings.Repeat("b", 43)
	longReturnURL := "https://api.aiigo.cloud/payment/result?order_id=123&out_trade_no=sub2_20261229aB3kX9mQ&resume_token=" + longResumeToken + "&status=success"

	var gotReturnURLs []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rawReq := mustVerifyDulupayTestRequest(t, r, &merchantKey.PublicKey)
		var body map[string]string
		if err := json.Unmarshal(rawReq, &body); err != nil {
			t.Fatalf("unmarshal req: %v", err)
		}
		gotReturnURLs = append(gotReturnURLs, body["return_url"])
		writeSignedDulupayTestResponse(t, w, r, http.StatusOK, platformKey, platformKeyID, map[string]any{
			"code": 0,
			"msg":  "success",
			"data": map[string]any{
				"trade_no":     "1234567890123456789",
				"out_trade_no": body["out_trade_no"],
				"status":       0,
				"qr_code":      "https://qr.alipay.com/bax00001",
			},
		})
	}))
	defer srv.Close()

	prov := mustNewTestDulupay(t, merchantKey, platformKey, map[string]string{
		"apiBase":   srv.URL + "/openapi/v1",
		"returnUrl": "https://api.aiigo.cloud/payment/result",
	})

	// 1) Over-255-byte return_url with resume_token drops resume_token and preserves order_id/out_trade_no/status.
	if _, err := prov.CreatePayment(context.Background(), payment.CreatePaymentRequest{
		OrderID:     "sub2_20261229aB3kX9mQ",
		Amount:      "10.00",
		PaymentType: payment.TypeAlipay,
		NotifyURL:   "https://api.aiigo.cloud/api/v1/payment/webhook/dulupay",
		ReturnURL:   longReturnURL,
	}); err != nil {
		t.Fatalf("CreatePayment (long return_url): %v", err)
	}

	// 2) Non-HTTPS req.ReturnURL falls back to configured HTTPS returnUrl.
	if _, err := prov.CreatePayment(context.Background(), payment.CreatePaymentRequest{
		OrderID:     "sub2_20261229aB3kX9mR",
		Amount:      "10.00",
		PaymentType: payment.TypeAlipay,
		NotifyURL:   "https://api.aiigo.cloud/api/v1/payment/webhook/dulupay",
		ReturnURL:   "http://api.aiigo.cloud/payment/result?order_id=124&status=success",
	}); err != nil {
		t.Fatalf("CreatePayment (http return_url): %v", err)
	}

	// 3) Very long query without resume_token falls back to canonical HTTPS path.
	veryLongQuery := "https://api.aiigo.cloud/payment/result?x=" + strings.Repeat("z", 240)
	if _, err := prov.CreatePayment(context.Background(), payment.CreatePaymentRequest{
		OrderID:     "sub2_20261229aB3kX9mS",
		Amount:      "10.00",
		PaymentType: payment.TypeAlipay,
		NotifyURL:   "https://api.aiigo.cloud/api/v1/payment/webhook/dulupay",
		ReturnURL:   veryLongQuery,
	}); err != nil {
		t.Fatalf("CreatePayment (very long query): %v", err)
	}

	if len(gotReturnURLs) != 3 {
		t.Fatalf("got %d return_urls, want 3", len(gotReturnURLs))
	}
	if strings.Contains(gotReturnURLs[0], "resume_token") {
		t.Fatalf("expected resume_token stripped, got %q", gotReturnURLs[0])
	}
	if !strings.Contains(gotReturnURLs[0], "order_id=123") || !strings.Contains(gotReturnURLs[0], "out_trade_no=sub2_20261229aB3kX9mQ") {
		t.Fatalf("expected order_id and out_trade_no preserved, got %q", gotReturnURLs[0])
	}
	if dulupayHTMLEscapedLen(gotReturnURLs[0]) > dulupayMaxURLBytes {
		t.Fatalf("html-escaped return_url exceeds 255 bytes: %d", dulupayHTMLEscapedLen(gotReturnURLs[0]))
	}
	if gotReturnURLs[1] != "https://api.aiigo.cloud/payment/result" {
		t.Fatalf("expected config HTTPS fallback, got %q", gotReturnURLs[1])
	}
	if gotReturnURLs[2] != "https://api.aiigo.cloud/payment/result" {
		t.Fatalf("expected query-stripped canonical fallback, got %q", gotReturnURLs[2])
	}

	// HTML-entity boundary: 253 raw bytes with '&' becomes 257 bytes after &amp; -> must degrade.
	borderURL := "https://api.aiigo.cloud/payment/result?a=" + strings.Repeat("x", 208) + "&b=1"
	if len(borderURL) > dulupayMaxURLBytes || dulupayHTMLEscapedLen(borderURL) <= dulupayMaxURLBytes {
		t.Fatalf("test setup error: raw=%d escaped=%d", len(borderURL), dulupayHTMLEscapedLen(borderURL))
	}
	if got := fitDulupayReturnURL(borderURL); got != "https://api.aiigo.cloud/payment/result" {
		t.Fatalf("expected HTML-escaped >255 URL to degrade, got %q", got)
	}

	// Non-HTTPS config fallback must omit return_url cleanly.
	provNoHTTPSReturn := mustNewTestDulupay(t, merchantKey, platformKey, map[string]string{
		"apiBase":   srv.URL + "/openapi/v1",
		"returnUrl": "http://insecure.example/payment/result",
	})
	_, ret := provNoHTTPSReturn.resolveURLs(payment.CreatePaymentRequest{
		NotifyURL: "https://api.aiigo.cloud/api/v1/payment/webhook/dulupay",
		ReturnURL: "http://insecure.example/payment/result",
	})
	if ret != "" {
		t.Fatalf("expected empty returnURL when neither request nor config is HTTPS, got %q", ret)
	}
}

func TestDulupayRefundOutRefundNoStableAcrossRetries(t *testing.T) {
	t.Parallel()
	merchantKey := mustDulupayTestKey(t)
	platformKey := mustDulupayTestKey(t)
	platformKeyID, _ := computeDulupayPlatformKeyID(&platformKey.PublicKey)

	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rawReq := mustVerifyDulupayTestRequest(t, r, &merchantKey.PublicKey)
		var body map[string]string
		if err := json.Unmarshal(rawReq, &body); err != nil {
			t.Fatalf("unmarshal req: %v", err)
		}
		seen = append(seen, body["out_refund_no"])
		writeSignedDulupayTestResponse(t, w, r, http.StatusOK, platformKey, platformKeyID, map[string]any{
			"code": 0,
			"msg":  "success",
			"data": map[string]any{
				"refund_no":     "9876543210987654321",
				"out_refund_no": body["out_refund_no"],
				"status":        1,
			},
		})
	}))
	defer srv.Close()

	prov := mustNewTestDulupay(t, merchantKey, platformKey, map[string]string{
		"apiBase": srv.URL + "/openapi/v1",
	})
	// Advance clock between retries (within ±300s of server time); out_refund_no MUST remain identical.
	t1 := time.Now()
	prov.nowFunc = func() time.Time { return t1 }
	if _, err := prov.Refund(context.Background(), payment.RefundRequest{
		TradeNo: "1234567890123456799",
		OrderID: "sub2_20261229aB3kX9mQ",
		Amount:  "99.00",
	}); err != nil {
		t.Fatalf("Refund 1: %v", err)
	}
	t1 = t1.Add(30 * time.Second)
	if _, err := prov.Refund(context.Background(), payment.RefundRequest{
		TradeNo: "1234567890123456799",
		OrderID: "sub2_20261229aB3kX9mQ",
		Amount:  "99.00",
	}); err != nil {
		t.Fatalf("Refund 2: %v", err)
	}
	if len(seen) != 2 || seen[0] != seen[1] || seen[0] != "rf_sub2_20261229aB3kX9mQ_9900" {
		t.Fatalf("expected deterministic out_refund_no across retries, got %v", seen)
	}
}

func TestDulupayQueryOrderRejectsEchoedOrderMismatch(t *testing.T) {
	t.Parallel()
	merchantKey := mustDulupayTestKey(t)
	platformKey := mustDulupayTestKey(t)
	platformKeyID, _ := computeDulupayPlatformKeyID(&platformKey.PublicKey)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = mustVerifyDulupayTestRequest(t, r, &merchantKey.PublicKey)
		writeSignedDulupayTestResponse(t, w, r, http.StatusOK, platformKey, platformKeyID, map[string]any{
			"code": 0,
			"msg":  "success",
			"data": map[string]any{
				"trade_no":     "1234567890123456799",
				"out_trade_no": "OTHER_ORDER",
				"status":       1,
				"amount":       "99.00",
			},
		})
	}))
	defer srv.Close()

	prov := mustNewTestDulupay(t, merchantKey, platformKey, map[string]string{
		"apiBase": srv.URL + "/openapi/v1",
	})
	if _, err := prov.QueryOrder(context.Background(), "ORD_Q_1"); err == nil {
		t.Fatal("expected out_trade_no mismatch to be rejected")
	}
}

func mustNewTestDulupay(t *testing.T, merchantKey, platformKey *rsa.PrivateKey, extra map[string]string) *Dulupay {
	t.Helper()
	cfg := map[string]string{
		"userNo":             testDulupayUserNo,
		"keyId":              testDulupayKeyID,
		"merchantPrivateKey": dulupayPrivateKeyPEM(t, merchantKey),
		"platformPublicKey":  dulupayPublicKeyPEM(t, &platformKey.PublicKey),
	}
	for k, v := range extra {
		cfg[k] = v
	}
	prov, err := NewDulupay("inst-1", cfg)
	if err != nil {
		t.Fatalf("NewDulupay: %v", err)
	}
	return prov
}

func mustVerifyDulupayTestRequest(t *testing.T, r *http.Request, merchantPub *rsa.PublicKey) []byte {
	t.Helper()
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		t.Fatalf("read req body: %v", err)
	}
	canonical := buildDulupayRequestCanonical(
		r.URL.Path,
		r.Header.Get(dulupayHeaderUserNo),
		r.Header.Get(dulupayHeaderKeyID),
		r.Header.Get(dulupayHeaderTimestamp),
		r.Header.Get(dulupayHeaderNonce),
		sha256Hex(raw),
	)
	if !dulupayVerifyRSASignature(canonical, merchantPub, r.Header.Get(dulupayHeaderSignature)) {
		t.Fatalf("request signature verification failed for %s", r.URL.Path)
	}
	return raw
}

func writeSignedDulupayTestResponse(t *testing.T, w http.ResponseWriter, r *http.Request, status int, platformKey *rsa.PrivateKey, platformKeyID string, bodyObj any) {
	t.Helper()
	raw, err := json.Marshal(bodyObj)
	if err != nil {
		t.Fatalf("marshal resp: %v", err)
	}
	respTs := strconv.FormatInt(time.Now().Unix(), 10)
	respNonce := "fedcba9876543210fedcba9876543210"
	reqNonce := r.Header.Get(dulupayHeaderNonce)
	userNo := r.Header.Get(dulupayHeaderUserNo)
	canonical := buildDulupayResponseCanonical(status, r.URL.Path, userNo, reqNonce, platformKeyID, respTs, respNonce, sha256Hex(raw))
	sig, err := dulupaySignRSA(canonical, platformKey)
	if err != nil {
		t.Fatalf("sign resp: %v", err)
	}
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.Header().Set(dulupayHeaderUserNo, userNo)
	w.Header().Set(dulupayHeaderRequestNonce, reqNonce)
	w.Header().Set(dulupayHeaderKeyID, platformKeyID)
	w.Header().Set(dulupayHeaderTimestamp, respTs)
	w.Header().Set(dulupayHeaderNonce, respNonce)
	w.Header().Set(dulupayHeaderSignature, sig)
	w.WriteHeader(status)
	_, _ = w.Write(raw)
}

func mustDulupayTestKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate rsa key: %v", err)
	}
	return key
}

func dulupayPrivateKeyPEM(t *testing.T, key *rsa.PrivateKey) string {
	t.Helper()
	return string(pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(key),
	}))
}

func dulupayPublicKeyPEM(t *testing.T, key *rsa.PublicKey) string {
	t.Helper()
	der, err := x509.MarshalPKIXPublicKey(key)
	if err != nil {
		t.Fatalf("marshal public key: %v", err)
	}
	return string(pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: der,
	}))
}
