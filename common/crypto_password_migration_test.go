package common

import "testing"

func TestValidateAndUpgradePasswordSupportsLegacyPlaintextBcrypt(t *testing.T) {
	legacyHash, err := Password2Hash("LegacyPass123")
	if err != nil {
		t.Fatalf("failed to create legacy hash: %v", err)
	}

	valid, needsUpgrade, newHash, err := ValidateAndUpgradePassword("LegacyPass123", legacyHash)
	if err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
	if !valid {
		t.Fatal("expected legacy plaintext bcrypt hash to validate")
	}
	if !needsUpgrade {
		t.Fatal("expected legacy plaintext bcrypt hash to require upgrade")
	}
	if newHash == "" {
		t.Fatal("expected upgraded hash to be returned")
	}

	clientHash := ClientPasswordHash("LegacyPass123")
	if !ValidatePasswordAndHash(clientHash, newHash) {
		t.Fatal("expected upgraded hash to validate client-side sha256 password")
	}
}

func TestValidateAndUpgradePasswordSupportsClientSideSha256Bcrypt(t *testing.T) {
	newHash, err := Password2HashForLogin("ModernPass123")
	if err != nil {
		t.Fatalf("failed to create new hash: %v", err)
	}

	clientHash := ClientPasswordHash("ModernPass123")
	valid, needsUpgrade, upgradedHash, err := ValidateAndUpgradePassword(clientHash, newHash)
	if err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
	if !valid {
		t.Fatal("expected client-side sha256 bcrypt hash to validate")
	}
	if needsUpgrade {
		t.Fatalf("did not expect upgrade, got hash %q", upgradedHash)
	}
	if upgradedHash != "" {
		t.Fatalf("did not expect upgraded hash, got %q", upgradedHash)
	}
}
