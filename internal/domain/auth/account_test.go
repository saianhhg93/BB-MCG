// Open-sourced by BaoLT

package auth

import (
	"testing"

	"golang.org/x/crypto/bcrypt"
)

const (
	testLegacyDefaultMD5 = "e10adc3949ba59abbe56e057f20f883e"
	testCustomPassMD5    = "4297f44b13955235245b2497399d7a93"
)

func TestCheckSecondaryPassword_RejectsUnsetAccount(t *testing.T) {
	account := &Account{}

	if account.HasSecondaryPassword() {
		t.Fatalf("expected HasSecondaryPassword() to be false when unset")
	}

	if account.CheckSecondaryPassword(testLegacyDefaultMD5) {
		t.Fatalf("expected default 123456 hash to be rejected when secondary password is unset")
	}

	if account.CheckSecondaryPassword("") {
		t.Fatalf("expected empty secondary password hash to fail")
	}

	if account.CheckSecondaryPassword("bad-hash") {
		t.Fatalf("expected wrong secondary password hash to fail")
	}
}

func TestNewAccount_StartsWithInitialSecondaryPassword(t *testing.T) {
	account, err := NewAccount("alice", "secret", "alice@example.com")
	if err != nil {
		t.Fatalf("NewAccount() error = %v", err)
	}
	if account.SecondaryPassword != InitialSecondaryPasswordMD5 {
		t.Fatalf("expected SecondaryPassword %q, got %q", InitialSecondaryPasswordMD5, account.SecondaryPassword)
	}
	if !account.CheckSecondaryPassword(testLegacyDefaultMD5) {
		t.Fatalf("expected newly created account to accept initial 123456 secondary password")
	}
	if account.CheckSecondaryPassword(testCustomPassMD5) {
		t.Fatalf("expected newly created account to reject wrong secondary password")
	}
}

func TestSetSecondaryPassword_StoresExplicitValueAndVerifiesConstantTime(t *testing.T) {
	account := &Account{}

	account.SetSecondaryPassword(testCustomPassMD5)
	if !account.HasSecondaryPassword() {
		t.Fatalf("expected HasSecondaryPassword() to be true")
	}
	if !account.CheckSecondaryPassword(testCustomPassMD5) {
		t.Fatalf("expected matching secondary password hash to validate")
	}
	if account.CheckSecondaryPassword(testLegacyDefaultMD5) {
		t.Fatalf("expected mismatched hash to fail")
	}

	account.SetSecondaryPassword("")
	if account.SecondaryPassword != "" {
		t.Fatalf("expected empty secondary password to remain empty, got %q", account.SecondaryPassword)
	}
}

func TestCheckSecondaryPassword_SupportsBcrypt(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte(testCustomPassMD5), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("bcrypt.GenerateFromPassword() error = %v", err)
	}

	account := &Account{SecondaryPassword: string(hash)}
	if !account.CheckSecondaryPassword(testCustomPassMD5) {
		t.Fatalf("expected bcrypt secondary password to validate matching MD5")
	}
	if account.CheckSecondaryPassword(testLegacyDefaultMD5) {
		t.Fatalf("expected bcrypt secondary password to reject wrong MD5")
	}
}
