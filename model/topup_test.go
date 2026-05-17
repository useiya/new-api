package model

import (
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/stretchr/testify/require"
)

func TestTopUpAutoMigrateAddsProviderIDColumn(t *testing.T) {
	truncateTables(t)
	var hasColumn bool
	rows, err := DB.Raw("PRAGMA table_info(top_ups)").Rows()
	require.NoError(t, err)
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt interface{}
		require.NoError(t, rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk))
		if name == "provider_id" {
			hasColumn = true
		}
	}
	require.True(t, hasColumn, "top_ups table must contain provider_id column after AutoMigrate")
}

func TestTopUpInsertPersistsProviderID(t *testing.T) {
	truncateTables(t)
	user := &User{Id: 4001, Username: "topup_user_1", Password: "x", Status: common.UserStatusEnabled, Group: "default", Quota: 0}
	require.NoError(t, DB.Create(user).Error)

	topUp := &TopUp{
		UserId:          user.Id,
		Amount:          50,
		Money:           365,
		TradeNo:         "T_PROVIDER_ID_4001",
		PaymentMethod:   PaymentTypeAlipay,
		PaymentProvider: PaymentProviderAlipay,
		ProviderId:      777,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
	require.NoError(t, topUp.Insert())

	loaded := GetTopUpByTradeNo("T_PROVIDER_ID_4001")
	require.NotNil(t, loaded)
	require.Equal(t, 777, loaded.ProviderId)
}

func TestCompleteTopUpPaymentRetainsProviderIDAfterSettlement(t *testing.T) {
	truncateTables(t)
	user := &User{Id: 4002, Username: "topup_user_2", Password: "x", Status: common.UserStatusEnabled, Group: "default", Quota: 0}
	require.NoError(t, DB.Create(user).Error)

	topUp := &TopUp{
		UserId:          user.Id,
		Amount:          50,
		Money:           365,
		TradeNo:         "T_PROVIDER_ID_4002",
		PaymentMethod:   PaymentTypeAlipay,
		PaymentProvider: PaymentProviderAlipay,
		ProviderId:      888,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
	require.NoError(t, topUp.Insert())

	result, err := CompleteTopUpPayment("T_PROVIDER_ID_4002", PaymentProviderAlipay, PaymentTypeAlipay, 365.00)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.NotNil(t, result.TopUp)
	require.False(t, result.AlreadyCompleted)
	require.Equal(t, 888, result.TopUp.ProviderId)
	require.Greater(t, result.QuotaToAdd, 0)

	reloaded := GetTopUpByTradeNo("T_PROVIDER_ID_4002")
	require.NotNil(t, reloaded)
	require.Equal(t, common.TopUpStatusSuccess, reloaded.Status)
	require.Equal(t, 888, reloaded.ProviderId)
}

func TestCompleteTopUpPaymentIsIdempotent(t *testing.T) {
	truncateTables(t)
	user := &User{Id: 4003, Username: "topup_user_3", Password: "x", Status: common.UserStatusEnabled, Group: "default", Quota: 0}
	require.NoError(t, DB.Create(user).Error)

	topUp := &TopUp{
		UserId:          user.Id,
		Amount:          50,
		Money:           365,
		TradeNo:         "T_IDEMPOTENT_4003",
		PaymentMethod:   PaymentTypeAlipay,
		PaymentProvider: PaymentProviderAlipay,
		ProviderId:      999,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
	require.NoError(t, topUp.Insert())

	first, err := CompleteTopUpPayment("T_IDEMPOTENT_4003", PaymentProviderAlipay, PaymentTypeAlipay, 365.00)
	require.NoError(t, err)
	require.False(t, first.AlreadyCompleted)
	originalQuota := first.QuotaToAdd

	second, err := CompleteTopUpPayment("T_IDEMPOTENT_4003", PaymentProviderAlipay, PaymentTypeAlipay, 365.00)
	require.NoError(t, err)
	require.NotNil(t, second.TopUp)
	require.True(t, second.AlreadyCompleted)
	require.Zero(t, second.QuotaToAdd)

	var reloaded User
	require.NoError(t, DB.Where("id = ?", user.Id).First(&reloaded).Error)
	require.Equal(t, originalQuota, reloaded.Quota)
}

func TestCompleteTopUpPaymentRejectsAmountMismatch(t *testing.T) {
	truncateTables(t)
	user := &User{Id: 4004, Username: "topup_user_4", Password: "x", Status: common.UserStatusEnabled, Group: "default", Quota: 0}
	require.NoError(t, DB.Create(user).Error)

	topUp := &TopUp{
		UserId:          user.Id,
		Amount:          50,
		Money:           365,
		TradeNo:         "T_AMOUNT_MISMATCH_4004",
		PaymentMethod:   PaymentTypeAlipay,
		PaymentProvider: PaymentProviderAlipay,
		ProviderId:      100,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
	require.NoError(t, topUp.Insert())

	_, err := CompleteTopUpPayment("T_AMOUNT_MISMATCH_4004", PaymentProviderAlipay, PaymentTypeAlipay, 1.00)
	require.ErrorIs(t, err, ErrTopUpAmountMismatch)

	reloaded := GetTopUpByTradeNo("T_AMOUNT_MISMATCH_4004")
	require.NotNil(t, reloaded)
	require.Equal(t, common.TopUpStatusPending, reloaded.Status)
}

func TestCompleteTopUpPaymentRejectsProviderMismatch(t *testing.T) {
	truncateTables(t)
	user := &User{Id: 4005, Username: "topup_user_5", Password: "x", Status: common.UserStatusEnabled, Group: "default", Quota: 0}
	require.NoError(t, DB.Create(user).Error)

	topUp := &TopUp{
		UserId:          user.Id,
		Amount:          50,
		Money:           365,
		TradeNo:         "T_PROVIDER_MISMATCH_4005",
		PaymentMethod:   PaymentTypeAlipay,
		PaymentProvider: PaymentProviderAlipay,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
	require.NoError(t, topUp.Insert())

	_, err := CompleteTopUpPayment("T_PROVIDER_MISMATCH_4005", PaymentProviderEpay, PaymentTypeAlipay, 365.00)
	require.ErrorIs(t, err, ErrPaymentMethodMismatch)
}

func TestCompleteTopUpPaymentReturnsNotFoundForMissingTradeNo(t *testing.T) {
	truncateTables(t)
	_, err := CompleteTopUpPayment("NONEXISTENT_TRADE_NO", PaymentProviderAlipay, PaymentTypeAlipay, 1.00)
	require.ErrorIs(t, err, ErrTopUpNotFound)
}

func TestGetTopUpByTradeNoReturnsNilForMissingRow(t *testing.T) {
	truncateTables(t)
	require.Nil(t, GetTopUpByTradeNo("DOES_NOT_EXIST"))
}

func TestTopUpRecordCanHaveZeroProviderID(t *testing.T) {
	truncateTables(t)
	user := &User{Id: 4006, Username: "topup_user_6", Password: "x", Status: common.UserStatusEnabled, Group: "default", Quota: 0}
	require.NoError(t, DB.Create(user).Error)

	topUp := &TopUp{
		UserId:          user.Id,
		Amount:          50,
		Money:           365,
		TradeNo:         "T_LEGACY_NO_PROVIDER_ID",
		PaymentMethod:   PaymentTypeAlipay,
		PaymentProvider: PaymentProviderEpay,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
	require.NoError(t, topUp.Insert())

	loaded := GetTopUpByTradeNo("T_LEGACY_NO_PROVIDER_ID")
	require.NotNil(t, loaded)
	require.Zero(t, loaded.ProviderId)
}

func TestTopUpProviderIDDefaultsToZeroForLegacyRows(t *testing.T) {
	truncateTables(t)
	user := &User{Id: 4008, Username: "topup_user_8", Password: "x", Status: common.UserStatusEnabled, Group: "default", Quota: 0}
	require.NoError(t, DB.Create(user).Error)

	require.NoError(t, DB.Exec(
		"INSERT INTO top_ups (user_id, amount, money, trade_no, payment_method, payment_provider, create_time, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		user.Id, 5.0, 36.5, "T_RAW_INSERT_NO_PROVIDER", PaymentTypeAlipay, PaymentProviderAlipay, time.Now().Unix(), common.TopUpStatusPending,
	).Error)

	loaded := GetTopUpByTradeNo("T_RAW_INSERT_NO_PROVIDER")
	require.NotNil(t, loaded)
	require.Zero(t, loaded.ProviderId, "rows inserted without provider_id column value must default to 0")
}
