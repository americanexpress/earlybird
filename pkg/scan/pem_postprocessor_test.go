/*
 * Copyright 2021 American Express
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 * http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express
 * or implied. See the License for the specific language governing
 * permissions and limitations under the License.
 */

package scan

import (
	"os"
	"path/filepath"
	"testing"

	cfgreader "github.com/americanexpress/earlybird/v4/pkg/config"
)

// TestPEMPostprocessorInRules verifies that PEM postprocessor is applied to appropriate rules
func TestPEMPostprocessorInRules(t *testing.T) {
	// Load the filename rules
	cfg := cfgreader.EarlybirdConfig{
		ConfigDir:      filepath.Join("..", "..", "config"),
		RulesConfigDir: filepath.Join("..", "..", "config", "rules"),
	}

	var rules Rules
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
	cfg := &cfgreader.EarlybirdConfig{
		SeverityDisplayLevel:   5,
		ConfidenceDisplayLevel: 5,
		LevelMap:               map[string]int{"critical": 1, "high": 2, "medium": 3, "low": 4, "info": 5},
	}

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

	// Create rules for testing
	privateKeyRule := Rule{
		Code:       4001,
		Pattern:    "(?i).*_rsa$",
		Category:   "key",
		Severity:   1,
		Confidence: 2,
		Postprocess: "pem",
	}

	pemFileRule := Rule{
		Code:       4005,
		Pattern:    "(?i).*\\.pem$",
		Category:   "key",
		Severity:   4,
		Confidence: 2,
		Postprocess: "pem",
	}

	// Test private key file with _rsa pattern
	privateFile := File{
		Name: "test_rsa",
		Path: privateKeyFile,
	}
	
	var hit Hit
	hit.Code = privateKeyRule.Code
	hit.Filename = privateFile.Path
	
	isHit := hit.filePostProcess(cfg, &privateKeyRule, privateFile)
	if !isHit {
		t.Errorf("Expected private key PEM file to be detected as a hit")
	}

	// Test public key file (should not be a hit with pem postprocessor)
	publicFile := File{
		Name: "test_public.pem",
		Path: publicKeyFile,
	}
	
	hit2 := Hit{
		Code:     pemFileRule.Code,
		Filename: publicFile.Path,
	}
	
	isHit = hit2.filePostProcess(cfg, &pemFileRule, publicFile)
	if isHit {
		t.Errorf("Expected public key PEM file to NOT be detected as a hit")
	}

	// Test non-PEM file (should not be a hit with pem postprocessor)
	nonPEMFileStruct := File{
		Name: "test_rsa_notpem",
		Path: nonPEMFile,
	}
	
	hit3 := Hit{
		Code:     privateKeyRule.Code,
		Filename: nonPEMFileStruct.Path,
	}
	
	isHit = hit3.filePostProcess(cfg, &privateKeyRule, nonPEMFileStruct)
	if isHit {
		t.Errorf("Expected non-PEM file to NOT be detected as a hit")
	}
}
