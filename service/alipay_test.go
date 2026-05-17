package service

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"net/url"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBuildPagePayParamsReturnsGatewayForm(t *testing.T) {
	privateKeyPEM, publicKeyPEM := generateAlipayRSAKeyPair(t)

	client, err := NewAlipayClient(map[string]string{
		"appId":      "2026000000000001",
		"privateKey": privateKeyPEM,
		"publicKey":  publicKeyPEM,
	})
	require.NoError(t, err)

	notifyURL, err := url.Parse("https://merchant.example.com/api/user/alipay/notify")
	require.NoError(t, err)
	returnURL, err := url.Parse("https://merchant.example.com/console/log")
	require.NoError(t, err)

	gatewayURL, params, err := client.BuildPagePayParams(&AlipayPagePayArgs{
		OutTradeNo: "USR1NO123456",
		Subject:    "TUC50",
		Amount:     "365.00",
		NotifyURL:  notifyURL,
		ReturnURL:  returnURL,
	})
	require.NoError(t, err)
	require.Equal(t, DefaultAlipayGatewayURL, gatewayURL)
	require.Equal(t, "2026000000000001", params["app_id"])
	require.Equal(t, "alipay.trade.page.pay", params["method"])
	require.Equal(t, "RSA2", params["sign_type"])
	require.Contains(t, params["biz_content"], `"out_trade_no":"USR1NO123456"`)
	require.Contains(t, params["biz_content"], `"product_code":"FAST_INSTANT_TRADE_PAY"`)
	require.NotEmpty(t, params["sign"])
	require.NoError(t, verifyAlipayRSASignature(publicKeyPEM, params))
}

func TestVerifyNotificationAcceptsValidRSA2Signature(t *testing.T) {
	privateKeyPEM, publicKeyPEM := generateAlipayRSAKeyPair(t)

	client, err := NewAlipayClient(map[string]string{
		"appId":      "2026000000000001",
		"privateKey": privateKeyPEM,
		"publicKey":  publicKeyPEM,
	})
	require.NoError(t, err)

	params := map[string]string{
		"app_id":         "2026000000000001",
		"buyer_id":       "2088000000000000",
		"charset":        "utf-8",
		"gmt_payment":    "2026-05-14 10:00:00",
		"invoice_amount": "365.00",
		"notify_time":    "2026-05-14 10:00:01",
		"out_trade_no":   "USR1NO123456",
		"seller_id":      "2088000000000001",
		"subject":        "TUC50",
		"total_amount":   "365.00",
		"trade_no":       "2026051400000000000000001",
		"trade_status":   "TRADE_SUCCESS",
	}
	signature, err := signAlipayParams(privateKeyPEM, params)
	require.NoError(t, err)
	params["sign"] = signature
	params["sign_type"] = "RSA2"

	require.NoError(t, client.VerifyNotification(params))
}

func TestBuildPagePayParamsUsesCustomGatewayURL(t *testing.T) {
	privateKeyPEM, publicKeyPEM := generateAlipayRSAKeyPair(t)
	sandboxURL := "https://openapi.alipaydev.com/gateway.do"

	client, err := NewAlipayClient(map[string]string{
		"appId":      "2026000000000001",
		"privateKey": privateKeyPEM,
		"publicKey":  publicKeyPEM,
		"gatewayUrl": sandboxURL,
		"sellerId":   "2088000000000001",
	})
	require.NoError(t, err)
	require.Equal(t, sandboxURL, client.GatewayURL())
	require.Equal(t, "2088000000000001", client.SellerID())

	notifyURL, err := url.Parse("https://merchant.example.com/api/user/alipay/notify")
	require.NoError(t, err)
	returnURL, err := url.Parse("https://merchant.example.com/console/topup")
	require.NoError(t, err)

	gateway, _, err := client.BuildPagePayParams(&AlipayPagePayArgs{
		OutTradeNo: "USR1NO123456",
		Subject:    "TUC50",
		Amount:     "365.00",
		NotifyURL:  notifyURL,
		ReturnURL:  returnURL,
	})
	require.NoError(t, err)
	require.Equal(t, sandboxURL, gateway)
}

func TestNewAlipayClientDefaultsToProductionGateway(t *testing.T) {
	privateKeyPEM, publicKeyPEM := generateAlipayRSAKeyPair(t)

	client, err := NewAlipayClient(map[string]string{
		"appId":      "2026000000000001",
		"privateKey": privateKeyPEM,
		"publicKey":  publicKeyPEM,
	})
	require.NoError(t, err)
	require.Equal(t, DefaultAlipayGatewayURL, client.GatewayURL())
	require.Empty(t, client.SellerID())
}

func TestNewAlipayClientAcceptsAliasKeys(t *testing.T) {
	privateKeyPEM, publicKeyPEM := generateAlipayRSAKeyPair(t)

	client, err := NewAlipayClient(map[string]string{
		"appId":           "2026000000000001",
		"appPrivateKey":   privateKeyPEM,
		"alipayPublicKey": publicKeyPEM,
		"gatewayURL":      "https://openapi.alipaydev.com/gateway.do",
		"sellerID":        "2088000000000077",
	})
	require.NoError(t, err)
	require.Equal(t, "2026000000000001", client.AppID())
	require.Equal(t, "2088000000000077", client.SellerID())
	require.Equal(t, "https://openapi.alipaydev.com/gateway.do", client.GatewayURL())
}

func TestNewAlipayClientRejectsMissingAppID(t *testing.T) {
	privateKeyPEM, publicKeyPEM := generateAlipayRSAKeyPair(t)

	_, err := NewAlipayClient(map[string]string{
		"appId":      "",
		"privateKey": privateKeyPEM,
		"publicKey":  publicKeyPEM,
	})
	require.Error(t, err)
}

func TestNewAlipayClientRejectsMissingPrivateKey(t *testing.T) {
	_, publicKeyPEM := generateAlipayRSAKeyPair(t)

	_, err := NewAlipayClient(map[string]string{
		"appId":     "2026000000000001",
		"publicKey": publicKeyPEM,
	})
	require.Error(t, err)
}

func TestNewAlipayClientRejectsInvalidPrivateKeyPEM(t *testing.T) {
	_, publicKeyPEM := generateAlipayRSAKeyPair(t)

	_, err := NewAlipayClient(map[string]string{
		"appId":      "2026000000000001",
		"privateKey": "not-a-valid-pem",
		"publicKey":  publicKeyPEM,
	})
	require.Error(t, err)
}

func TestNewAlipayClientRejectsInvalidPublicKeyPEM(t *testing.T) {
	privateKeyPEM, _ := generateAlipayRSAKeyPair(t)

	_, err := NewAlipayClient(map[string]string{
		"appId":      "2026000000000001",
		"privateKey": privateKeyPEM,
		"publicKey":  "not-a-valid-pem",
	})
	require.Error(t, err)
}

func TestVerifyNotificationRejectsTamperedSignature(t *testing.T) {
	privateKeyPEM, publicKeyPEM := generateAlipayRSAKeyPair(t)

	client, err := NewAlipayClient(map[string]string{
		"appId":      "2026000000000001",
		"privateKey": privateKeyPEM,
		"publicKey":  publicKeyPEM,
	})
	require.NoError(t, err)

	params := map[string]string{
		"app_id":       "2026000000000001",
		"out_trade_no": "USR1NO123456",
		"seller_id":    "2088000000000001",
		"total_amount": "365.00",
		"trade_no":     "2026051400000000000000001",
		"trade_status": "TRADE_SUCCESS",
	}
	signature, err := signAlipayParams(privateKeyPEM, params)
	require.NoError(t, err)
	params["sign"] = signature
	params["sign_type"] = "RSA2"

	// Tamper with a field after signing.
	params["total_amount"] = "1.00"

	require.Error(t, client.VerifyNotification(params))
}

func TestVerifyNotificationRejectsMalformedSignature(t *testing.T) {
	privateKeyPEM, publicKeyPEM := generateAlipayRSAKeyPair(t)

	client, err := NewAlipayClient(map[string]string{
		"appId":      "2026000000000001",
		"privateKey": privateKeyPEM,
		"publicKey":  publicKeyPEM,
	})
	require.NoError(t, err)

	params := map[string]string{
		"app_id":       "2026000000000001",
		"out_trade_no": "USR1NO123456",
		"total_amount": "365.00",
		"trade_status": "TRADE_SUCCESS",
		"sign":         "not-base64!!!",
		"sign_type":    "RSA2",
	}

	require.Error(t, client.VerifyNotification(params))
}

func TestAlipayClientNilSafetyOnAccessors(t *testing.T) {
	var nilClient *AlipayClient
	require.Empty(t, nilClient.AppID())
	require.Empty(t, nilClient.SellerID())
	require.Equal(t, DefaultAlipayGatewayURL, nilClient.GatewayURL())
}

func TestNewAlipayClientTrimsWhitespaceInConfig(t *testing.T) {
	privateKeyPEM, publicKeyPEM := generateAlipayRSAKeyPair(t)

	client, err := NewAlipayClient(map[string]string{
		"appId":      "  2026000000000001  ",
		"privateKey": privateKeyPEM,
		"publicKey":  publicKeyPEM,
		"sellerId":   "  2088000000000077  ",
		"gatewayUrl": "  https://openapi.alipaydev.com/gateway.do  ",
	})
	require.NoError(t, err)
	require.Equal(t, "2026000000000001", client.AppID())
	require.Equal(t, "2088000000000077", client.SellerID())
	require.Equal(t, "https://openapi.alipaydev.com/gateway.do", client.GatewayURL())
}

func TestBuildPagePayParamsRejectsNilURLs(t *testing.T) {
	privateKeyPEM, publicKeyPEM := generateAlipayRSAKeyPair(t)

	client, err := NewAlipayClient(map[string]string{
		"appId":      "2026000000000001",
		"privateKey": privateKeyPEM,
		"publicKey":  publicKeyPEM,
	})
	require.NoError(t, err)

	_, _, err = client.BuildPagePayParams(&AlipayPagePayArgs{
		OutTradeNo: "T1",
		Subject:    "TUC1",
		Amount:     "1.00",
		NotifyURL:  nil,
		ReturnURL:  nil,
	})
	require.Error(t, err)
}

func generateAlipayRSAKeyPair(t *testing.T) (string, string) {
	t.Helper()

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	privateDER, err := x509.MarshalPKCS8PrivateKey(privateKey)
	require.NoError(t, err)
	privatePEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privateDER})

	publicDER, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	require.NoError(t, err)
	publicPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: publicDER})

	return string(privatePEM), string(publicPEM)
}

func signAlipayParams(privateKeyPEM string, params map[string]string) (string, error) {
	block, _ := pem.Decode([]byte(privateKeyPEM))
	privateKeyAny, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return "", err
	}
	privateKey := privateKeyAny.(*rsa.PrivateKey)

	hash := sha256.Sum256([]byte(alipaySignContent(params)))
	signature, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, hash[:])
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(signature), nil
}

func verifyAlipayRSASignature(publicKeyPEM string, params map[string]string) error {
	block, _ := pem.Decode([]byte(publicKeyPEM))
	publicKeyAny, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return err
	}
	publicKey := publicKeyAny.(*rsa.PublicKey)

	signature, err := base64.StdEncoding.DecodeString(params["sign"])
	if err != nil {
		return err
	}
	filtered := map[string]string{}
	for key, value := range params {
		if key == "sign" || key == "sign_type" || strings.TrimSpace(value) == "" {
			continue
		}
		filtered[key] = value
	}
	filtered["sign_type"] = params["sign_type"]
	hash := sha256.Sum256([]byte(alipaySignContent(filtered)))
	return rsa.VerifyPKCS1v15(publicKey, crypto.SHA256, hash[:], signature)
}

func alipaySignContent(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for key := range params {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+"="+params[key])
	}
	return strings.Join(parts, "&")
}
