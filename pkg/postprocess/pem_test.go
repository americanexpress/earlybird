package postprocess

import (
	"os"
	"path/filepath"
	"testing"

	cfgreader "github.com/americanexpress/earlybird/v4/pkg/config"
)

func TestIsPem(t *testing.T) {
	tests := []struct {
		name     string
		text     []byte
		isSecret bool
	}{
		{
			"Invalid private pem file",
			[]byte("Random Binary Data"),
			false,
		},
		{
			"Invalid private pem file",
			[]byte("This is not a pem file."),
			false,
		},
		{
			"Invalid private pem file",
			[]byte("Non-pem File"),
			false,
		},
		{
			"Valid private pem file",
			[]byte{45, 45, 45, 45, 45, 66, 69, 71, 73, 78, 32, 69, 78, 67, 82, 89, 80, 84, 69, 68, 32, 80, 82, 73, 86, 65, 84,
				69, 32, 75, 69, 89, 45, 45, 45, 45, 45, 10, 116, 101, 115, 116, 32,
				112, 97, 115, 115, 119, 111, 114, 100, 10, 45, 45, 45, 45, 45, 69, 78, 68, 32, 69, 78, 67,
				82, 89, 80, 84, 69, 68, 32, 80, 82, 73, 86, 65, 84, 69, 32, 75, 69, 89, 45, 45, 45, 45, 45},
			true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsPrivatePem(tt.text); got != tt.isSecret {
				t.Errorf("TestIsPem() = %v, want %v", got, tt.isSecret)
			}
		})
	}
}

// TestPEMPostprocessorInRules verifies that PEM postprocessor is applied to appropriate rules
func TestPEMPostprocessorInRules(t *testing.T) {
	// Load the filename rules
	cfg := cfgreader.EarlybirdConfig{
		ConfigDir:      filepath.Join("..", "..", "config"),
		RulesConfigDir: filepath.Join("..", "..", "config", "rules"),
	}

	var rules struct {
		Rules []struct {
			Code        int
			Postprocess string
		}
	}
	rulePath := filepath.Join(cfg.RulesConfigDir, "filename.yaml")
	err := cfgreader.LoadConfig(&rules, rulePath)
	if err != nil {
		t.Fatalf("Failed to load rules: %v", err)
	}

	// Define rules that should have pem postprocessor
	expectedPEMPostprocessor := map[int]string{
		4001: "_rsa SSH key",
		4002: "_dsa SSH key",
		4003: "_ed25519 SSH key",
		4004: "_ecdsa SSH key",
		4005: ".pem file",
	}

	// Check each rule that should have pem postprocessor
	for _, rule := range rules.Rules {
		if expectedName, shouldHavePEM := expectedPEMPostprocessor[rule.Code]; shouldHavePEM {
			if rule.Postprocess != "pem" {
				t.Errorf("Rule %d (%s) should have 'pem' postprocessor, got: '%s'",
					rule.Code, expectedName, rule.Postprocess)
			}
		}
	}
}

// TestPEMPostprocessorValidation tests that the pem postprocessor correctly validates PEM files
func TestPEMPostprocessorValidation(t *testing.T) {
	// Create a test directory
	tempDir := t.TempDir()

	// Test case 1: Valid private key PEM file
	privateKeyPEM := `-----BEGIN RSA PRIVATE KEY-----
MIIEpAIBAAKCAQEA0Z6nK7VqK8hZL3VlqGHD8UqHPVlqQFCPENV/7hqhGpH3OJ/H
-----END RSA PRIVATE KEY-----`

	privateKeyFile := filepath.Join(tempDir, "test_rsa")
	err := os.WriteFile(privateKeyFile, []byte(privateKeyPEM), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Test case 2: Public key PEM file (should not match)
	publicKeyPEM := `-----BEGIN PUBLIC KEY-----
MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA0Z6nK7VqK8hZL3VlqGHD
-----END PUBLIC KEY-----`

	publicKeyFile := filepath.Join(tempDir, "test_public.pem")
	err = os.WriteFile(publicKeyFile, []byte(publicKeyPEM), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Test case 3: Non-PEM file
	nonPEMFile := filepath.Join(tempDir, "test_rsa_notpem")
	err = os.WriteFile(nonPEMFile, []byte("This is not a PEM file"), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Test private key file with _rsa pattern
	content, err := os.ReadFile(privateKeyFile)
	if err != nil {
		t.Fatalf("Failed to read test file: %v", err)
	}
	if !IsPrivatePem(content) {
		t.Errorf("Expected private key PEM file to be detected as a hit")
	}

	// Test public key file (should not be a hit with pem postprocessor)
	content, err = os.ReadFile(publicKeyFile)
	if err != nil {
		t.Fatalf("Failed to read test file: %v", err)
	}
	if IsPrivatePem(content) {
		t.Errorf("Expected public key PEM file to NOT be detected as a hit")
	}

	// Test non-PEM file (should not be a hit with pem postprocessor)
	content, err = os.ReadFile(nonPEMFile)
	if err != nil {
		t.Fatalf("Failed to read test file: %v", err)
	}
	if IsPrivatePem(content) {
		t.Errorf("Expected non-PEM file to NOT be detected as a hit")
	}
}
