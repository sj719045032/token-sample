/*
Copyright IBM Corp. All Rights Reserved.

SPDX-License-Identifier: Apache-2.0
*/

package common

import (
	common "github.com/hyperledger-labs/fabric-smart-client/platform/common/sdk/dig"
	"github.com/hyperledger-labs/fabric-smart-client/platform/common/services/logging"
	fabricxledger "github.com/hyperledger-labs/fabric-smart-client/platform/fabricx/core/ledger"
	"github.com/hyperledger-labs/fabric-smart-client/platform/view/services"
	fxdlog "github.com/hyperledger-labs/fabric-token-sdk/integration/token/common/sdk/fxdlog"
	"github.com/hyperledger/fabric-samples/token-sdk/common/ledger"
	"go.uber.org/dig"
)

var logger = logging.MustGetLogger()

func NewSDK(registry services.Registry) *SDK {
	println("444")
	// return &SDK{SDK: fts.NewFrom(fsc.NewFrom(fdlog.NewSDK(registry)))}
	return &SDK{SDK: fxdlog.NewSDK(registry)}
}

type SDK struct {
	common.SDK
}

func (p *SDK) Install() error {
	logger.Debugf("Installing FabricX token SDK11")
	err := p.SDK.Install()
	if err != nil {
		return err
	}
	logger.Debugf("Installing FabricX token SDK")
	p.Container().Provide(ledger.NewEventBasedProvider, dig.As(new(fabricxledger.Provider)))

	return err
}
