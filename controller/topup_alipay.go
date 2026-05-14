package controller

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/gin-gonic/gin"
	"github.com/samber/lo"
	"github.com/shopspring/decimal"
)

const (
	alipayTradeStatusSuccess  = "TRADE_SUCCESS"
	alipayTradeStatusFinished = "TRADE_FINISHED"
)

func requestOfficialAlipayTopup(c *gin.Context, req *EpayRequest, userID int, payMoney float64, provider *model.PaymentProviderInstance) {
	client, err := getOfficialAlipayClient(provider)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"message": "error", "data": "当前管理员未配置支付信息"})
		return
	}
	returnURL, notifyURL := alipayCallbackURLs()
	tradeNo := fmt.Sprintf("USR%dNO%s%d", userID, common.GetRandomString(6), time.Now().Unix())
	uri, params, err := client.BuildPagePayParams(&service.AlipayPagePayArgs{
		OutTradeNo: tradeNo,
		Subject:    fmt.Sprintf("TUC%s", formatTopupAmount(req.Amount)),
		Amount:     strconv.FormatFloat(payMoney, 'f', 2, 64),
		NotifyURL:  notifyURL,
		ReturnURL:  returnURL,
	})
	if err != nil {
		logger.LogError(c.Request.Context(), fmt.Sprintf("支付宝官方 拉起支付失败 user_id=%d trade_no=%s amount=%s error=%q", userID, tradeNo, formatTopupAmount(req.Amount), err.Error()))
		c.JSON(http.StatusOK, gin.H{"message": "error", "data": "拉起支付失败"})
		return
	}
	topUp := buildTopUpRecord(userID, req.Amount, payMoney, tradeNo, model.PaymentProviderAlipay, req.PaymentMethod)
	if err := topUp.Insert(); err != nil {
		logger.LogError(c.Request.Context(), fmt.Sprintf("支付宝官方 创建充值订单失败 user_id=%d trade_no=%s amount=%s error=%q", userID, tradeNo, formatTopupAmount(req.Amount), err.Error()))
		c.JSON(http.StatusOK, gin.H{"message": "error", "data": "创建订单失败"})
		return
	}
	logger.LogInfo(c.Request.Context(), fmt.Sprintf("支付宝官方 充值订单创建成功 user_id=%d trade_no=%s amount=%s money=%.2f uri=%q params=%q", userID, tradeNo, formatTopupAmount(req.Amount), payMoney, uri, common.GetJsonString(params)))
	c.JSON(http.StatusOK, gin.H{"message": "success", "data": params, "url": uri})
}

func AlipayNotify(c *gin.Context) {
	params, ok := parseWebhookForm(c, "支付宝官方")
	if !ok {
		return
	}
	_, client, ok := loadOfficialAlipayNotifier(c, params)
	if !ok {
		return
	}
	if err := client.VerifyNotification(params); err != nil {
		logger.LogWarn(c.Request.Context(), fmt.Sprintf("支付宝官方 webhook 验签失败 path=%q client_ip=%s error=%q", c.Request.RequestURI, c.ClientIP(), err.Error()))
		_, _ = c.Writer.Write([]byte("fail"))
		return
	}
	logger.LogInfo(c.Request.Context(), fmt.Sprintf("支付宝官方 webhook 验签成功 trade_no=%s trade_status=%s client_ip=%s", params["out_trade_no"], params["trade_status"], c.ClientIP()))
	if !isSuccessfulAlipayTrade(params["trade_status"]) {
		_, _ = c.Writer.Write([]byte("success"))
		return
	}
	if !completeOfficialAlipayTopup(c, params) {
		_, _ = c.Writer.Write([]byte("fail"))
		return
	}
	_, _ = c.Writer.Write([]byte("success"))
}

func getOfficialAlipayClient(provider *model.PaymentProviderInstance) (*service.AlipayClient, error) {
	if provider == nil {
		provider, _ = model.FirstEnabledPaymentProviderByKey(model.PaymentProviderAlipay)
	}
	if provider == nil {
		return nil, fmt.Errorf("missing official alipay provider")
	}
	cfg, err := provider.ConfigMap()
	if err != nil {
		return nil, err
	}
	return service.NewAlipayClient(cfg)
}

func alipayCallbackURLs() (*url.URL, *url.URL) {
	returnURL := topupReturnURL()
	notifyURL, _ := url.Parse(service.GetCallbackAddress() + "/api/user/alipay/notify")
	return returnURL, notifyURL
}

func buildTopUpRecord(userID int, amount float64, payMoney float64, tradeNo, providerKey, paymentMethod string) *model.TopUp {
	creditedAmount := amount
	if isTokenDisplayMode() {
		dAmount := decimal.NewFromFloat(creditedAmount)
		creditedAmount = dAmount.Div(decimal.NewFromFloat(common.QuotaPerUnit)).InexactFloat64()
	}
	return &model.TopUp{
		UserId:          userID,
		Amount:          creditedAmount,
		Money:           payMoney,
		TradeNo:         tradeNo,
		PaymentMethod:   paymentMethod,
		PaymentProvider: providerKey,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
}

func parseWebhookForm(c *gin.Context, providerName string) (map[string]string, bool) {
	if err := c.Request.ParseForm(); err != nil {
		logger.LogError(c.Request.Context(), fmt.Sprintf("%s webhook 表单解析失败 path=%q client_ip=%s error=%q", providerName, c.Request.RequestURI, c.ClientIP(), err.Error()))
		_, _ = c.Writer.Write([]byte("fail"))
		return nil, false
	}
	params := lo.Reduce(lo.Keys(c.Request.PostForm), func(r map[string]string, key string, _ int) map[string]string {
		r[key] = c.Request.PostForm.Get(key)
		return r
	}, map[string]string{})
	if len(params) == 0 {
		_, _ = c.Writer.Write([]byte("fail"))
		return nil, false
	}
	return params, true
}

func loadOfficialAlipayNotifier(c *gin.Context, params map[string]string) (*model.PaymentProviderInstance, *service.AlipayClient, bool) {
	provider, err := model.FindEnabledPaymentProviderByKeyAndConfigValue(model.PaymentProviderAlipay, "appId", params["app_id"])
	if err != nil || provider == nil {
		logger.LogWarn(c.Request.Context(), fmt.Sprintf("支付宝官方 webhook 未找到 provider app_id=%q client_ip=%s error=%q", params["app_id"], c.ClientIP(), errorText(err)))
		_, _ = c.Writer.Write([]byte("fail"))
		return nil, nil, false
	}
	client, err := getOfficialAlipayClient(provider)
	if err != nil {
		_, _ = c.Writer.Write([]byte("fail"))
		return nil, nil, false
	}
	return provider, client, true
}

func completeOfficialAlipayTopup(c *gin.Context, params map[string]string) bool {
	tradeNo := params["out_trade_no"]
	paidMoney, err := strconv.ParseFloat(params["total_amount"], 64)
	if err != nil {
		logger.LogWarn(c.Request.Context(), fmt.Sprintf("支付宝官方 webhook 金额解析失败 trade_no=%s total_amount=%q client_ip=%s error=%q", tradeNo, params["total_amount"], c.ClientIP(), err.Error()))
		return false
	}

	LockOrder(tradeNo)
	defer UnlockOrder(tradeNo)

	result, err := model.CompleteTopUpPayment(tradeNo, model.PaymentProviderAlipay, model.PaymentTypeAlipay, paidMoney)
	if err != nil {
		logger.LogWarn(c.Request.Context(), fmt.Sprintf("支付宝官方 完成充值失败 trade_no=%s total_amount=%s client_ip=%s error=%q", tradeNo, params["total_amount"], c.ClientIP(), err.Error()))
		return false
	}
	if result == nil || result.TopUp == nil {
		return false
	}
	if result.AlreadyCompleted {
		logger.LogInfo(c.Request.Context(), fmt.Sprintf("支付宝官方 webhook 重复通知已忽略 trade_no=%s user_id=%d client_ip=%s", result.TopUp.TradeNo, result.TopUp.UserId, c.ClientIP()))
		return true
	}
	logger.LogInfo(c.Request.Context(), fmt.Sprintf("支付宝官方 充值成功 trade_no=%s user_id=%d quota_to_add=%d", result.TopUp.TradeNo, result.TopUp.UserId, result.QuotaToAdd))
	model.RecordTopupLog(result.TopUp.UserId, fmt.Sprintf("使用在线充值成功，充值金额: %v，支付金额：%f", logger.LogQuota(result.QuotaToAdd), result.TopUp.Money), c.ClientIP(), result.TopUp.PaymentMethod, model.PaymentProviderAlipay)
	return true
}

func isSuccessfulAlipayTrade(tradeStatus string) bool {
	return tradeStatus == alipayTradeStatusSuccess || tradeStatus == alipayTradeStatusFinished
}

func isOfficialAlipayMethod(method string) bool {
	if model.NormalizeVisiblePaymentMethod(method) != model.PaymentTypeAlipay {
		return false
	}
	return model.NormalizeVisibleMethodSource(
		model.PaymentTypeAlipay,
		common.OptionMap[model.PaymentVisibleMethodAlipaySourceKey],
	) == model.VisibleMethodSourceOfficialAlipay
}

func isTokenDisplayMode() bool {
	return operation_setting.GetQuotaDisplayType() == operation_setting.QuotaDisplayTypeTokens
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
