package model

import (
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/stretchr/testify/require"
)

func TestRechargeRejectsAmountMismatchInStripe(t *testing.T) {
	truncateTables(t)
	user := &User{Id: 7001, Username: "u_stripe_mismatch", Password: "x", Status: common.UserStatusEnabled, Group: "default", Quota: 0}
	require.NoError(t, DB.Create(user).Error)

	topUp := &TopUp{
		UserId:          user.Id,
		Amount:          50,
		Money:           50.00,
		TradeNo:         "ref_stripe_mismatch",
		PaymentMethod:   PaymentMethodStripe,
		PaymentProvider: PaymentProviderStripe,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
	require.NoError(t, topUp.Insert())

	err := Recharge("ref_stripe_mismatch", "cus_test", "127.0.0.1", 1.00, "USD")
	require.ErrorIs(t, err, ErrTopUpAmountMismatch, "Stripe webhook 上报 $1 但订单 $50 必须拒绝")

	reloaded := GetTopUpByTradeNo("ref_stripe_mismatch")
	require.Equal(t, common.TopUpStatusPending, reloaded.Status)

	var reloadedUser User
	require.NoError(t, DB.Where("id = ?", user.Id).First(&reloadedUser).Error)
	require.Zero(t, reloadedUser.Quota)
}

func TestRechargeAcceptsMatchingStripeAmount(t *testing.T) {
	truncateTables(t)
	user := &User{Id: 7002, Username: "u_stripe_ok", Password: "x", Status: common.UserStatusEnabled, Group: "default", Quota: 0}
	require.NoError(t, DB.Create(user).Error)

	topUp := &TopUp{
		UserId:          user.Id,
		Amount:          50,
		Money:           50.00,
		TradeNo:         "ref_stripe_ok",
		PaymentMethod:   PaymentMethodStripe,
		PaymentProvider: PaymentProviderStripe,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
	require.NoError(t, topUp.Insert())

	require.NoError(t, Recharge("ref_stripe_ok", "cus_test", "127.0.0.1", 50.00, "USD"))
	reloaded := GetTopUpByTradeNo("ref_stripe_ok")
	require.Equal(t, common.TopUpStatusSuccess, reloaded.Status)
}

func TestRechargeIsIdempotentInStripe(t *testing.T) {
	truncateTables(t)
	user := &User{Id: 7003, Username: "u_stripe_idem", Password: "x", Status: common.UserStatusEnabled, Group: "default", Quota: 0}
	require.NoError(t, DB.Create(user).Error)

	topUp := &TopUp{
		UserId:          user.Id,
		Amount:          50,
		Money:           50.00,
		TradeNo:         "ref_stripe_idem",
		PaymentMethod:   PaymentMethodStripe,
		PaymentProvider: PaymentProviderStripe,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
	require.NoError(t, topUp.Insert())

	require.NoError(t, Recharge("ref_stripe_idem", "cus_test", "127.0.0.1", 50.00, "USD"))
	require.NoError(t, Recharge("ref_stripe_idem", "cus_test", "127.0.0.1", 50.00, "USD"), "second delivery must be idempotent")

	var reloadedUser User
	require.NoError(t, DB.Where("id = ?", user.Id).First(&reloadedUser).Error)
	require.Equal(t, int(50.00*common.QuotaPerUnit), reloadedUser.Quota, "quota credited exactly once")
}

func TestRechargeCreemRejectsAmountMismatch(t *testing.T) {
	truncateTables(t)
	user := &User{Id: 7011, Username: "u_creem_mismatch", Password: "x", Status: common.UserStatusEnabled, Group: "default", Quota: 0}
	require.NoError(t, DB.Create(user).Error)

	topUp := &TopUp{
		UserId:          user.Id,
		Amount:          100000,
		Money:           5.00,
		TradeNo:         "ref_creem_mismatch",
		PaymentMethod:   PaymentMethodCreem,
		PaymentProvider: PaymentProviderCreem,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
	require.NoError(t, topUp.Insert())

	err := RechargeCreem("ref_creem_mismatch", "test@example.com", "Test User", "127.0.0.1", 0.01, "USD")
	require.ErrorIs(t, err, ErrTopUpAmountMismatch)
}

func TestRechargeCreemIdempotent(t *testing.T) {
	truncateTables(t)
	user := &User{Id: 7012, Username: "u_creem_idem", Password: "x", Status: common.UserStatusEnabled, Group: "default", Quota: 0}
	require.NoError(t, DB.Create(user).Error)

	topUp := &TopUp{
		UserId:          user.Id,
		Amount:          100000,
		Money:           5.00,
		TradeNo:         "ref_creem_idem",
		PaymentMethod:   PaymentMethodCreem,
		PaymentProvider: PaymentProviderCreem,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
	require.NoError(t, topUp.Insert())

	require.NoError(t, RechargeCreem("ref_creem_idem", "test@example.com", "Test User", "127.0.0.1", 5.00, "USD"))
	require.NoError(t, RechargeCreem("ref_creem_idem", "test@example.com", "Test User", "127.0.0.1", 5.00, "USD"))

	var reloadedUser User
	require.NoError(t, DB.Where("id = ?", user.Id).First(&reloadedUser).Error)
	require.Equal(t, 100000, reloadedUser.Quota, "Creem credits Amount as raw quota exactly once")
}

func TestRechargeWaffoRejectsAmountMismatch(t *testing.T) {
	truncateTables(t)
	user := &User{Id: 7021, Username: "u_waffo_mismatch", Password: "x", Status: common.UserStatusEnabled, Group: "default", Quota: 0}
	require.NoError(t, DB.Create(user).Error)

	topUp := &TopUp{
		UserId:          user.Id,
		Amount:          10,
		Money:           10.00,
		TradeNo:         "WAFFO-7021-mismatch",
		PaymentMethod:   PaymentMethodWaffo,
		PaymentProvider: PaymentProviderWaffo,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
	require.NoError(t, topUp.Insert())

	err := RechargeWaffo("WAFFO-7021-mismatch", "127.0.0.1", 0.50, "USD")
	require.ErrorIs(t, err, ErrTopUpAmountMismatch)
}

func TestRechargeWaffoPancakeRejectsAmountMismatch(t *testing.T) {
	truncateTables(t)
	user := &User{Id: 7031, Username: "u_pancake_mismatch", Password: "x", Status: common.UserStatusEnabled, Group: "default", Quota: 0}
	require.NoError(t, DB.Create(user).Error)

	topUp := &TopUp{
		UserId:          user.Id,
		Amount:          10,
		Money:           10.00,
		TradeNo:         "WPANCAKE-7031-mismatch",
		PaymentMethod:   PaymentMethodWaffoPancake,
		PaymentProvider: PaymentProviderWaffoPancake,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
	require.NoError(t, topUp.Insert())

	err := RechargeWaffoPancake("WPANCAKE-7031-mismatch", 0.50, "USD")
	require.ErrorIs(t, err, ErrTopUpAmountMismatch)
}

func TestRechargeWaffoPancakeIdempotent(t *testing.T) {
	truncateTables(t)
	user := &User{Id: 7032, Username: "u_pancake_idem", Password: "x", Status: common.UserStatusEnabled, Group: "default", Quota: 0}
	require.NoError(t, DB.Create(user).Error)

	topUp := &TopUp{
		UserId:          user.Id,
		Amount:          10,
		Money:           10.00,
		TradeNo:         "WPANCAKE-7032-idem",
		PaymentMethod:   PaymentMethodWaffoPancake,
		PaymentProvider: PaymentProviderWaffoPancake,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
	require.NoError(t, topUp.Insert())

	require.NoError(t, RechargeWaffoPancake("WPANCAKE-7032-idem", 10.00, "USD"))
	require.NoError(t, RechargeWaffoPancake("WPANCAKE-7032-idem", 10.00, "USD"))

	var reloadedUser User
	require.NoError(t, DB.Where("id = ?", user.Id).First(&reloadedUser).Error)
	require.Equal(t, 10*int(common.QuotaPerUnit), reloadedUser.Quota)
}

func TestRechargeAcceptsZeroPaidMoneyForBackwardCompat(t *testing.T) {
	truncateTables(t)
	user := &User{Id: 7041, Username: "u_back_compat", Password: "x", Status: common.UserStatusEnabled, Group: "default", Quota: 0}
	require.NoError(t, DB.Create(user).Error)

	topUp := &TopUp{
		UserId:          user.Id,
		Amount:          50,
		Money:           50.00,
		TradeNo:         "ref_back_compat",
		PaymentMethod:   PaymentMethodStripe,
		PaymentProvider: PaymentProviderStripe,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
	require.NoError(t, topUp.Insert())

	require.NoError(t, Recharge("ref_back_compat", "cus_test", "127.0.0.1", 0, ""),
		"paidMoney=0 表示调用方未传金额，必须放行以保持兼容性")
}
