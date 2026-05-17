package service

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
)

const DefaultAlipayGatewayURL = "https://openapi.alipay.com/gateway.do"

const (
	alipayMethodPagePay  = "alipay.trade.page.pay"
	alipayProductCodeWeb = "FAST_INSTANT_TRADE_PAY"
	alipayCharsetUTF8    = "utf-8"
	alipaySignTypeRSA2   = "RSA2"
	alipayVersion        = "1.0"
)

type AlipayClient struct {
	appID      string
	sellerID   string
	gatewayURL string
	privateKey *rsa.PrivateKey
	publicKey  *rsa.PublicKey
}

type AlipayPagePayArgs struct {
	OutTradeNo string
	Subject    string
	Amount     string
	NotifyURL  *url.URL
	ReturnURL  *url.URL
}

func NewAlipayClient(config map[string]string) (*AlipayClient, error) {
	appID := strings.TrimSpace(config["appId"])
	privateKey, err := parseRSAPrivateKey(firstConfigValue(config, "privateKey", "appPrivateKey"))
	if err != nil {
		return nil, err
	}
	publicKey, err := parseRSAPublicKey(firstConfigValue(config, "publicKey", "alipayPublicKey"))
	if err != nil {
		return nil, err
	}
	if appID == "" || privateKey == nil || publicKey == nil {
		return nil, errors.New("invalid alipay config")
	}
	gatewayURL := strings.TrimSpace(firstConfigValue(config, "gatewayUrl", "gatewayURL"))
	if gatewayURL == "" {
		gatewayURL = DefaultAlipayGatewayURL
	}
	return &AlipayClient{
		appID:      appID,
		sellerID:   strings.TrimSpace(firstConfigValue(config, "sellerId", "sellerID")),
		gatewayURL: gatewayURL,
		privateKey: privateKey,
		publicKey:  publicKey,
	}, nil
}

// AppID returns the configured Alipay application ID.
func (c *AlipayClient) AppID() string {
	if c == nil {
		return ""
	}
	return c.appID
}

// SellerID returns the configured Alipay seller ID. Empty means callbacks
// from any seller are accepted (no whitelist enforcement).
func (c *AlipayClient) SellerID() string {
	if c == nil {
		return ""
	}
	return c.sellerID
}

// GatewayURL returns the effective Alipay gateway URL (production or sandbox).
func (c *AlipayClient) GatewayURL() string {
	if c == nil || c.gatewayURL == "" {
		return DefaultAlipayGatewayURL
	}
	return c.gatewayURL
}

func (c *AlipayClient) BuildPagePayParams(args *AlipayPagePayArgs) (string, map[string]string, error) {
	if c == nil || args == nil || args.NotifyURL == nil || args.ReturnURL == nil {
		return "", nil, errors.New("invalid alipay request")
	}
	bizContent, err := common.Marshal(map[string]string{
		"out_trade_no": args.OutTradeNo,
		"product_code": alipayProductCodeWeb,
		"total_amount": args.Amount,
		"subject":      args.Subject,
	})
	if err != nil {
		return "", nil, err
	}

	params := map[string]string{
		"app_id":      c.appID,
		"biz_content": string(bizContent),
		"charset":     alipayCharsetUTF8,
		"format":      "JSON",
		"method":      alipayMethodPagePay,
		"notify_url":  args.NotifyURL.String(),
		"return_url":  args.ReturnURL.String(),
		"sign_type":   alipaySignTypeRSA2,
		"timestamp":   time.Now().Format("2006-01-02 15:04:05"),
		"version":     alipayVersion,
	}
	signature, err := c.signParams(params)
	if err != nil {
		return "", nil, err
	}
	params["sign"] = signature
	return c.GatewayURL(), params, nil
}

func (c *AlipayClient) VerifyNotification(params map[string]string) error {
	if c == nil || c.publicKey == nil {
		return errors.New("invalid alipay client")
	}
	signature, err := base64.StdEncoding.DecodeString(strings.TrimSpace(params["sign"]))
	if err != nil {
		return err
	}
	hash := sha256.Sum256([]byte(signContent(filterNotifyParams(params))))
	return rsa.VerifyPKCS1v15(c.publicKey, crypto.SHA256, hash[:], signature)
}

func (c *AlipayClient) signParams(params map[string]string) (string, error) {
	hash := sha256.Sum256([]byte(signContent(filterRequestParams(params))))
	signature, err := rsa.SignPKCS1v15(rand.Reader, c.privateKey, crypto.SHA256, hash[:])
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(signature), nil
}

func firstConfigValue(config map[string]string, keys ...string) string {
	for _, key := range keys {
		if value := strings.TrimSpace(config[key]); value != "" {
			return value
		}
	}
	return ""
}

func parseRSAPrivateKey(raw string) (*rsa.PrivateKey, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, errors.New("missing private key")
	}
	block, _ := pem.Decode([]byte(normalizePEM(raw, "PRIVATE KEY")))
	if block == nil {
		return nil, errors.New("invalid private key pem")
	}
	if privateKeyAny, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		if privateKey, ok := privateKeyAny.(*rsa.PrivateKey); ok {
			return privateKey, nil
		}
	}
	return x509.ParsePKCS1PrivateKey(block.Bytes)
}

func parseRSAPublicKey(raw string) (*rsa.PublicKey, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, errors.New("missing public key")
	}
	block, _ := pem.Decode([]byte(normalizePEM(raw, "PUBLIC KEY")))
	if block == nil {
		return nil, errors.New("invalid public key pem")
	}
	publicKeyAny, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	publicKey, ok := publicKeyAny.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("invalid rsa public key")
	}
	return publicKey, nil
}

func normalizePEM(raw string, blockType string) string {
	raw = strings.TrimSpace(strings.ReplaceAll(raw, `\n`, "\n"))
	if strings.Contains(raw, "BEGIN") {
		return raw
	}
	return fmt.Sprintf("-----BEGIN %s-----\n%s\n-----END %s-----\n", blockType, raw, blockType)
}

func filterNotifyParams(params map[string]string) map[string]string {
	filtered := make(map[string]string, len(params))
	for key, value := range params {
		if key == "sign" || key == "sign_type" || strings.TrimSpace(value) == "" {
			continue
		}
		filtered[key] = value
	}
	return filtered
}

func filterRequestParams(params map[string]string) map[string]string {
	filtered := make(map[string]string, len(params))
	for key, value := range params {
		if key == "sign" || strings.TrimSpace(value) == "" {
			continue
		}
		filtered[key] = value
	}
	return filtered
}

func signContent(params map[string]string) string {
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
