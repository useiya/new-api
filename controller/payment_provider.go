package controller

import (
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
)

type paymentProviderInstanceRequest struct {
	ProviderKey     string            `json:"provider_key"`
	Name            string            `json:"name"`
	Config          map[string]string `json:"config"`
	SupportedTypes  string            `json:"supported_types"`
	Enabled         bool              `json:"enabled"`
	PaymentMode     string            `json:"payment_mode"`
	SortOrder       int               `json:"sort_order"`
	Limits          string            `json:"limits"`
	RefundEnabled   bool              `json:"refund_enabled"`
	AllowUserRefund bool              `json:"allow_user_refund"`
}

type paymentProviderInstanceResponse struct {
	Id              int               `json:"id"`
	ProviderKey     string            `json:"provider_key"`
	Name            string            `json:"name"`
	Config          map[string]string `json:"config"`
	SupportedTypes  string            `json:"supported_types"`
	Enabled         bool              `json:"enabled"`
	PaymentMode     string            `json:"payment_mode"`
	SortOrder       int               `json:"sort_order"`
	Limits          string            `json:"limits"`
	RefundEnabled   bool              `json:"refund_enabled"`
	AllowUserRefund bool              `json:"allow_user_refund"`
	CreatedAt       int64             `json:"created_at"`
	UpdatedAt       int64             `json:"updated_at"`
}

func ListPaymentProviders(c *gin.Context) {
	providers, err := model.ListPaymentProviderInstances()
	if err != nil {
		common.ApiError(c, err)
		return
	}
	resp := make([]paymentProviderInstanceResponse, 0, len(providers))
	for _, provider := range providers {
		item, err := paymentProviderResponse(provider)
		if err != nil {
			common.ApiError(c, err)
			return
		}
		resp = append(resp, item)
	}
	common.ApiSuccess(c, resp)
}

func CreatePaymentProvider(c *gin.Context) {
	var req paymentProviderInstanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiError(c, err)
		return
	}
	rawConfig, err := model.MergePaymentProviderConfig("", req.Config)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	provider := &model.PaymentProviderInstance{
		ProviderKey:     strings.TrimSpace(req.ProviderKey),
		Name:            strings.TrimSpace(req.Name),
		Config:          rawConfig,
		SupportedTypes:  strings.TrimSpace(req.SupportedTypes),
		Enabled:         req.Enabled,
		PaymentMode:     strings.TrimSpace(req.PaymentMode),
		SortOrder:       req.SortOrder,
		Limits:          strings.TrimSpace(req.Limits),
		RefundEnabled:   req.RefundEnabled,
		AllowUserRefund: req.AllowUserRefund,
	}
	if err := model.CreatePaymentProviderInstance(provider); err != nil {
		common.ApiError(c, err)
		return
	}
	resp, err := paymentProviderResponse(provider)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, resp)
}

func UpdatePaymentProvider(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		common.ApiErrorMsg(c, "无效的支付服务商 ID")
		return
	}
	provider, err := model.GetPaymentProviderInstanceByID(id)
	if err != nil {
		common.ApiError(c, err)
		return
	}

	var req paymentProviderInstanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiError(c, err)
		return
	}
	rawConfig, err := model.MergePaymentProviderConfig(provider.Config, req.Config)
	if err != nil {
		common.ApiError(c, err)
		return
	}

	provider.ProviderKey = strings.TrimSpace(req.ProviderKey)
	provider.Name = strings.TrimSpace(req.Name)
	provider.Config = rawConfig
	provider.SupportedTypes = strings.TrimSpace(req.SupportedTypes)
	provider.Enabled = req.Enabled
	provider.PaymentMode = strings.TrimSpace(req.PaymentMode)
	provider.SortOrder = req.SortOrder
	provider.Limits = strings.TrimSpace(req.Limits)
	provider.RefundEnabled = req.RefundEnabled
	provider.AllowUserRefund = req.AllowUserRefund
	if err := model.UpdatePaymentProviderInstance(provider); err != nil {
		common.ApiError(c, err)
		return
	}
	resp, err := paymentProviderResponse(provider)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, resp)
}

func DeletePaymentProvider(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		common.ApiErrorMsg(c, "无效的支付服务商 ID")
		return
	}
	if err := model.DeletePaymentProviderInstance(id); err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, nil)
}

func paymentProviderResponse(provider *model.PaymentProviderInstance) (paymentProviderInstanceResponse, error) {
	cfg, err := provider.MaskedConfigMap()
	if err != nil {
		return paymentProviderInstanceResponse{}, err
	}
	return paymentProviderInstanceResponse{
		Id:              provider.Id,
		ProviderKey:     provider.ProviderKey,
		Name:            provider.Name,
		Config:          cfg,
		SupportedTypes:  provider.SupportedTypes,
		Enabled:         provider.Enabled,
		PaymentMode:     provider.PaymentMode,
		SortOrder:       provider.SortOrder,
		Limits:          provider.Limits,
		RefundEnabled:   provider.RefundEnabled,
		AllowUserRefund: provider.AllowUserRefund,
		CreatedAt:       provider.CreatedAt,
		UpdatedAt:       provider.UpdatedAt,
	}, nil
}
