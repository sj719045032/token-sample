/*
Copyright IBM Corp. All Rights Reserved.

SPDX-License-Identifier: Apache-2.0
*/

package routes

import (
	"context"

	"github.com/hyperledger/fabric-samples/token-sdk/signer-config/service"
)

//go:generate go tool github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen --config=./oapi-server.yaml ../../swagger.yaml

type Server struct {
	signerService *service.SignerConfigService
}

func NewServer(signerService *service.SignerConfigService) Server {
	return Server{signerService: signerService}
}

// GenerateSignerConfig generates signer configuration for a new user account
// (POST /signer-config)
func (s Server) GenerateSignerConfig(ctx context.Context, request GenerateSignerConfigRequestObject) (GenerateSignerConfigResponseObject, error) {
	body := request.Body
	if body == nil || body.UserId == nil || *body.UserId == "" {
		return GenerateSignerConfigdefaultJSONResponse{
			Body:       Error{Message: "Invalid request", Payload: "request body is required"},
			StatusCode: 400,
		}, nil
	}

	// Generate signer config
	signerConfig, err := s.signerService.GenerateSignerConfig(ctx, *body.UserId)
	if err != nil {
		return GenerateSignerConfigdefaultJSONResponse{
			Body:       Error{Message: "Failed to generate Idemix signer config", Payload: err.Error()},
			StatusCode: 500,
		}, nil
	}

	return GenerateSignerConfig201JSONResponse{
		Message: "idemix signer config generated",
		Payload: struct {
			Cred                            *string `json:"Cred,omitempty"`
			Sk                              *string `json:"Sk,omitempty"`
			CredentialRevocationInformation *string `json:"credential_revocation_information,omitempty"`
			CurveID                         *string `json:"curveID,omitempty"`
			EnrollmentId                    *string `json:"enrollment_id,omitempty"`
			RevocationHandle                *string `json:"revocation_handle,omitempty"`
		}{
			Cred:                            &signerConfig.Cred,
			Sk:                              &signerConfig.Sk,
			CredentialRevocationInformation: &signerConfig.CredentialRevocationInformation,
			CurveID:                         &signerConfig.CurveID,
			EnrollmentId:                    &signerConfig.EnrollmentID,
			RevocationHandle:                &signerConfig.RevocationHandle,
		},
	}, nil
}

// Returns 200 if the service is healthy
// (GET /healthz)
func (s Server) Healthz(ctx context.Context, request HealthzRequestObject) (HealthzResponseObject, error) {
	return Healthz200JSONResponse{HealthSuccessJSONResponse{Message: "ok"}}, nil
}

// Returns 200 if the service is ready to accept calls
// (GET /readyz)
func (s Server) Readyz(ctx context.Context, request ReadyzRequestObject) (ReadyzResponseObject, error) {
	return Readyz200JSONResponse{HealthSuccessJSONResponse{Message: "ok"}}, nil
}
