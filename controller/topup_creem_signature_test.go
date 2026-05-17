package controller

import (
	"testing"

	"github.com/QuantumNous/new-api/setting"
	"github.com/stretchr/testify/require"
)

func TestCreemSignatureRejectedWhenSecretEmpty(t *testing.T) {
	originalSecret := setting.CreemWebhookSecret
	originalTestMode := setting.CreemTestMode
	t.Cleanup(func() {
		setting.CreemWebhookSecret = originalSecret
		setting.CreemTestMode = originalTestMode
	})

	setting.CreemWebhookSecret = ""
	setting.CreemTestMode = true

	require.False(t, verifyCreemSignature(`{"payload":"forged"}`, "any-signature", setting.CreemWebhookSecret),
		"空 secret 即使在 test_mode 下也必须拒绝验签")
}

func TestCreemSignatureAcceptedWithValidHmac(t *testing.T) {
	originalSecret := setting.CreemWebhookSecret
	t.Cleanup(func() { setting.CreemWebhookSecret = originalSecret })

	setting.CreemWebhookSecret = "test-secret"
	payload := `{"id":"evt_1","eventType":"checkout.completed"}`
	signature := generateCreemSignature(payload, setting.CreemWebhookSecret)

	require.True(t, verifyCreemSignature(payload, signature, setting.CreemWebhookSecret))
}

func TestCreemSignatureRejectsTamperedPayload(t *testing.T) {
	originalSecret := setting.CreemWebhookSecret
	t.Cleanup(func() { setting.CreemWebhookSecret = originalSecret })

	setting.CreemWebhookSecret = "test-secret"
	originalPayload := `{"id":"evt_1","amount_paid":100}`
	signature := generateCreemSignature(originalPayload, setting.CreemWebhookSecret)

	tampered := `{"id":"evt_1","amount_paid":99999}`
	require.False(t, verifyCreemSignature(tampered, signature, setting.CreemWebhookSecret))
}
