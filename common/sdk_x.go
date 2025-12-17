/*
Copyright IBM Corp. All Rights Reserved.

SPDX-License-Identifier: Apache-2.0
*/

package common

import (
	common "github.com/hyperledger-labs/fabric-smart-client/platform/common/sdk/dig"
	"github.com/hyperledger-labs/fabric-smart-client/platform/common/services/logging"
	"github.com/hyperledger-labs/fabric-smart-client/platform/view/services"
	fxdlog "github.com/hyperledger-labs/fabric-token-sdk/integration/token/common/sdk/fxdlog"
	"github.com/hyperledger/fabric-samples/token-sdk/common/ledger"
)

var logger = logging.MustGetLogger()

func NewSDK(registry services.Registry) *SDK {
	// return &SDK{SDK: fts.NewFrom(fsc.NewFrom(fdlog.NewSDK(registry)))}
	return &SDK{SDK: fxdlog.NewSDK(registry)}
}

type SDK struct {
	common.SDK
}

func (p *SDK) Install() error {
	err := p.SDK.Install()
	if err != nil {
		return err
	}
	logger.Infof("Installing FabricX token SDK")
	err = p.Container().Decorate(ledger.NewEventBasedProvider)
	if err != nil {
		logger.Errorf("Failed to decorate event based provider: %s", err)
		return err
	}
	logger.Infof("Decorated event based provider")

	return err
}
