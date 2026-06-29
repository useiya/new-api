package model

import "errors"

// Common errors
var (
	ErrDatabase = errors.New("database error")
)

// User auth errors
var (
	ErrInvalidCredentials   = errors.New("invalid credentials")
	ErrUserEmptyCredentials = errors.New("empty credentials")
	ErrUserDisabled         = errors.New("user disabled")
)

// Token auth errors
var (
	ErrTokenNotProvided = errors.New("token not provided")
	ErrTokenInvalid     = errors.New("token invalid")
)

// Redemption errors
var ErrRedeemFailed = errors.New("redeem.failed")

// Subscription billing errors
var (
	ErrNoActiveSubscription          = errors.New("no active subscription")
	ErrSubscriptionQuotaInsufficient = errors.New("subscription quota insufficient")
)

// 2FA errors
var ErrTwoFANotEnabled = errors.New("2fa not enabled")
