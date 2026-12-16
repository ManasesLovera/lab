package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestGeneratePasswordPolicy(t *testing.T) {
	words := forbiddenPasswordWords("mlovera")
	avoid := []string{"AvoidedPass123"}
	for i := 0; i < 100; i++ {
		pw, err := generatePassword(words, avoid)
		if err != nil {
			t.Fatalf("generatePassword: %v", err)
		}
		if len(pw) < passwordMinLength || len(pw) > passwordMaxLength {
			t.Fatalf("length out of range: %q (%d)", pw, len(pw))
		}
		if err := validatePasswordPolicy(pw, words); err != nil {
			t.Fatalf("policy rejected generated password %q: %v", pw, err)
		}
		if pw == avoid[0] {
			t.Fatalf("generated an avoided password")
		}
	}
}

func TestValidatePasswordPolicy(t *testing.T) {
	words := forbiddenPasswordWords("mlovera")
	cases := []struct {
		name     string
		password string
		words    []string
		ok       bool
	}{
		{"short", "Ab1cdefghij", words, false},
		{"long", "Ab1" + strings.Repeat("x", 38), words, false},
		{"missing lower", "ABCDEF123456", words, false},
		{"missing upper", "abcdef123456", words, false},
		{"missing digit", "Abcdefghijkl", words, false},
		{"valid", "Abcdef123456", words, true},
		{"first name", "XxManases123", []string{"manases"}, false},
		{"leet first name", "XxM4n4s3s123", []string{"manases"}, false},
		{"accented first name", "XxManasés123", []string{"manasés"}, false},
		{"last name", "XxLovera1234", []string{"lovera"}, false},
		{"username", "XxBob1234567", []string{"bob"}, false},
		{"leet username", "XxB0b1245678", []string{"bob"}, false},
	}
	for _, tc := range cases {
		err := validatePasswordPolicy(tc.password, tc.words)
		if tc.ok && err != nil {
			t.Errorf("%s: expected valid, got %v", tc.name, err)
		}
		if !tc.ok && err == nil {
			t.Errorf("%s: expected rejection for %q", tc.name, tc.password)
		}
	}
}

func TestUpsertRejectsLastFourPasswords(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SECRETS_DB", filepath.Join(dir, "secrets.db"))
	t.Setenv("LAB_DIR", dir)

	passwords := []string{
		"AlphaPass1234",
		"BravoPass1234",
		"CharliePass12",
		"DeltaPass123",
		"EchoPass1234",
	}
	if _, err := upsertSecret(secretMutation{Name: "demo", Username: ptr("bob"), Password: ptr(passwords[0])}); err != nil {
		t.Fatalf("create: %v", err)
	}
	for _, pw := range passwords[1:] {
		if _, err := upsertSecret(secretMutation{Name: "demo", Password: ptr(pw)}); err != nil {
			t.Fatalf("update with %s: %v", pw, err)
		}
	}
	if _, err := upsertSecret(secretMutation{Name: "demo", Password: ptr(passwords[1])}); err == nil {
		t.Fatal("expected reuse of one of the last 4 passwords to be rejected")
	}
	if _, err := upsertSecret(secretMutation{Name: "demo", Password: ptr(passwords[0])}); err != nil {
		t.Fatalf("expected password older than the last 4 to be allowed: %v", err)
	}
	if _, err := upsertSecret(secretMutation{Name: "demo", Password: ptr("Badpw")}); err == nil {
		t.Fatal("expected weak password to be rejected")
	}
	if _, err := upsertSecret(secretMutation{Name: "demo", GeneratePassword: true}); err != nil {
		t.Fatalf("generate on upsert: %v", err)
	}
}

func ptr(s string) *string { return &s }
