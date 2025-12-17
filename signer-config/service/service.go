/*
Copyright IBM Corp. All Rights Reserved.

SPDX-License-Identifier: Apache-2.0
*/

package service

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/hyperledger-labs/fabric-smart-client/platform/common/services/logging"
)

var logger = logging.MustGetLogger()

// SignerConfigJSON represents the Idemix signer configuration
type SignerConfigJSON struct {
	Cred                            string `json:"Cred"`
	Sk                              string `json:"Sk"`
	EnrollmentID                    string `json:"enrollment_id"`
	CredentialRevocationInformation string `json:"credential_revocation_information"`
	CurveID                         string `json:"curveID"`
	RevocationHandle                string `json:"revocation_handle"`
}

// SignerConfigService handles signer configuration generation
type SignerConfigService struct {
	confRoot string
}

// NewSignerConfigService creates a new SignerConfigService
func NewSignerConfigService(confRoot string) (*SignerConfigService, error) {
	return &SignerConfigService{
		confRoot: confRoot,
	}, nil
}

// Close closes the service
func (s *SignerConfigService) Close() error {
	return nil
}

// GenerateSignerConfig generates signer configuration for a new user
func (s *SignerConfigService) GenerateSignerConfig(ctx context.Context, userID string) (SignerConfigJSON, error) {
	// 1. Ensure CA server is running
	if err := s.ensureCAServerRunning(); err != nil {
		return SignerConfigJSON{}, fmt.Errorf("failed to ensure CA server is running: %w", err)
	}

	// 2. Register Idemix user
	if err := s.registerIdemixUser(userID); err != nil {
		return SignerConfigJSON{}, fmt.Errorf("failed to register idemix user: %w", err)
	}

	// 3. Enroll Idemix user and return signer config
	signerConfig, err := s.enrollIdemixUser(userID)
	if err != nil {
		return SignerConfigJSON{}, fmt.Errorf("failed to enroll idemix user: %w", err)
	}

	return signerConfig, nil
}

// ensureCAServerRunning ensures that the CA server is running
func (s *SignerConfigService) ensureCAServerRunning() error {
	// Check if CA server is already running by trying to get CA info
	cmd := exec.Command("fabric-ca-client", "getcainfo", "-u", "localhost:7054")
	if err := cmd.Run(); err == nil {
		logger.Infof("CA server is already running")
		return nil
	}

	logger.Infof("Starting CA server...")

	// Start CA server in background
	caHome := filepath.Join(s.confRoot, "ca/keys/msp")
	cmd = exec.Command("fabric-ca-server", "start",
		"-H", caHome,
	)

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start CA server: %w", err)
	}

	// Wait for CA server to be ready
	logger.Infof("Waiting for CA server to start...")
	for i := 0; i < 30; i++ { // Wait up to 30 seconds
		cmd := exec.Command("fabric-ca-client", "getcainfo", "-u", "localhost:7054")
		if err := cmd.Run(); err == nil {
			logger.Infof("CA server started successfully")
			return nil
		}
		// Sleep for 1 second
		time.Sleep(time.Second)
	}

	return fmt.Errorf("CA server failed to start within timeout")
}

// registerIdemixUser registers an Idemix user with the CA
func (s *SignerConfigService) registerIdemixUser(userID string) error {
	mspDir := filepath.Join(s.confRoot, "ca/keys/ca-admin")
	logger.Infof("Registering Idemix user [%s] with MSP directory [%s]", userID, mspDir)
	cmd := exec.Command("fabric-ca-client", "register",
		"--id.name", userID,
		"--id.secret", "password",
		"--id.type", "client",
		"--enrollment.type", "idemix",
		"--idemix.curve", "gurvy.Bn254",
		"-u", "http://localhost:7054",
		"-M", mspDir,
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("fabric-ca-client register failed: %v, output: %s", err, string(output))
	}
	logger.Infof("Registered Idemix user [%s]", userID)
	return nil
}

// enrollIdemixUser enrolls an Idemix user and returns the signer config as JSON
func (s *SignerConfigService) enrollIdemixUser(userID string) (SignerConfigJSON, error) {
	var signerConfig SignerConfigJSON

	// Use consistent directory structure: ${CONF_ROOT}/keys/wallet/${userID}/msp
	mspDir := filepath.Join(s.confRoot, "keys", "wallet", userID, "msp")
	if err := os.MkdirAll(mspDir, 0755); err != nil {
		return signerConfig, fmt.Errorf("failed to create MSP directory: %w", err)
	}

	cmd := exec.Command("fabric-ca-client", "enroll",
		"-u", fmt.Sprintf("http://%s:password@localhost:7054", userID),
		"-M", mspDir,
		"--enrollment.type", "idemix",
		"--idemix.curve", "gurvy.Bn254",
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return signerConfig, fmt.Errorf("fabric-ca-client enroll failed: %v, output: %s", err, string(output))
	}
	logger.Infof("Enrolled Idemix user [%s] to [%s]", userID, mspDir)

	// Read the SignerConfig JSON file directly
	signerConfigPath := filepath.Join(mspDir, "user", "SignerConfig")
	configBytes, err := os.ReadFile(signerConfigPath)
	if err != nil {
		return signerConfig, fmt.Errorf("failed to read signer config file: %w", err)
	}

	// Parse the JSON directly into SignerConfigJSON
	err = json.Unmarshal(configBytes, &signerConfig)
	if err != nil {
		return signerConfig, fmt.Errorf("failed to parse signer config JSON: %w", err)
	}

	logger.Infof("Parsed signer config for user [%s]", userID)
	return signerConfig, nil
}
