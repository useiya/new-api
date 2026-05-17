package model

import (
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
)

type PaymentProviderInstance struct {
	Id              int    `json:"id"`
	ProviderKey     string `json:"provider_key" gorm:"type:varchar(30);index;not null"`
	Name            string `json:"name" gorm:"type:varchar(100);not null;default:''"`
	Config          string `json:"config" gorm:"type:text;not null"`
	SupportedTypes  string `json:"supported_types" gorm:"type:varchar(200);not null;default:''"`
	Enabled         bool   `json:"enabled" gorm:"default:true;index"`
	PaymentMode     string `json:"payment_mode" gorm:"type:varchar(20);not null;default:''"`
	SortOrder       int    `json:"sort_order" gorm:"default:0"`
	Limits          string `json:"limits" gorm:"type:text;not null"`
	RefundEnabled   bool   `json:"refund_enabled" gorm:"default:false"`
	AllowUserRefund bool   `json:"allow_user_refund" gorm:"default:false"`
	CreatedAt       int64  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt       int64  `json:"updated_at" gorm:"autoUpdateTime"`
}

func (p *PaymentProviderInstance) ConfigMap() (map[string]string, error) {
	cfg := map[string]string{}
	if strings.TrimSpace(p.Config) == "" {
		return cfg, nil
	}
	if err := common.Unmarshal([]byte(p.Config), &cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (p *PaymentProviderInstance) MaskedConfigMap() (map[string]string, error) {
	cfg, err := p.ConfigMap()
	if err != nil {
		return nil, err
	}
	for key := range cfg {
		if IsSensitivePaymentProviderConfigField(p.ProviderKey, key) {
			delete(cfg, key)
		}
	}
	return cfg, nil
}

func IsSensitivePaymentProviderConfigField(providerKey, key string) bool {
	fields := map[string]map[string]struct{}{
		PaymentProviderEpay:   {"pkey": {}},
		PaymentProviderAlipay: {"privatekey": {}, "publickey": {}, "alipaypublickey": {}},
		PaymentProviderWxpay:  {"privatekey": {}, "apiv3key": {}, "publickey": {}},
	}
	_, ok := fields[providerKey][strings.ToLower(key)]
	return ok
}

func MergePaymentProviderConfig(currentRaw string, next map[string]string) (string, error) {
	current := map[string]string{}
	if strings.TrimSpace(currentRaw) != "" {
		if err := common.Unmarshal([]byte(currentRaw), &current); err != nil {
			return "", err
		}
	}
	for key, value := range next {
		if strings.TrimSpace(value) == "" {
			continue
		}
		current[key] = value
	}
	raw, err := common.Marshal(current)
	return string(raw), err
}

func CreatePaymentProviderInstance(provider *PaymentProviderInstance) error {
	if provider.CreatedAt == 0 {
		provider.CreatedAt = time.Now().Unix()
	}
	provider.UpdatedAt = time.Now().Unix()
	return DB.Create(provider).Error
}

func ListPaymentProviderInstances() ([]*PaymentProviderInstance, error) {
	var providers []*PaymentProviderInstance
	err := DB.Order("sort_order asc, id asc").Find(&providers).Error
	return providers, err
}

func GetPaymentProviderInstanceByID(id int) (*PaymentProviderInstance, error) {
	var provider PaymentProviderInstance
	if err := DB.Where("id = ?", id).First(&provider).Error; err != nil {
		return nil, err
	}
	return &provider, nil
}

func UpdatePaymentProviderInstance(provider *PaymentProviderInstance) error {
	provider.UpdatedAt = time.Now().Unix()
	return DB.Save(provider).Error
}

func DeletePaymentProviderInstance(id int) error {
	return DB.Delete(&PaymentProviderInstance{}, id).Error
}

func FindEnabledPaymentProviderByKeyAndConfigValue(providerKey, configKey, expected string) (*PaymentProviderInstance, error) {
	var providers []*PaymentProviderInstance
	err := DB.Where("provider_key = ? AND enabled = ?", strings.TrimSpace(providerKey), true).
		Order("sort_order asc, id asc").Find(&providers).Error
	if err != nil {
		return nil, err
	}
	expected = strings.TrimSpace(expected)
	for _, provider := range providers {
		cfg, cfgErr := provider.ConfigMap()
		if cfgErr != nil {
			return nil, cfgErr
		}
		if strings.TrimSpace(cfg[configKey]) == expected {
			return provider, nil
		}
	}
	return nil, ErrPaymentProviderNotFound
}
