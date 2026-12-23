package core

import (
	"bytes"
	"fmt"
	"math/big"

	"github.com/popcateum/go-popcateum/common"
	"github.com/popcateum/go-popcateum/core/tracing"
	"github.com/popcateum/go-popcateum/core/types/bal"
	"github.com/popcateum/go-popcateum/core/vm"
	"github.com/popcateum/go-popcateum/params"
)

// applyPopcateumForks also handles a first payload after several empty fork slots.
// The parent and child timestamps are consensus inputs on both import and proposal.
func applyPopcateumForks(config *params.ChainConfig, db vm.StateDB, number *big.Int, parentTime, blockTime uint64) (*bal.ConstructionBlockAccessList, error) {
	ApplyPopstar(config, number, db)
	if !config.IsPopcateumMainnet() {
		return nil, nil
	}
	crosses := func(at *uint64) bool { return at != nil && parentTime < *at && *at <= blockTime }
	cancun, prague := crosses(config.CancunTime), crosses(config.PragueTime)
	builders := crosses(config.PopcateumBuilderTime())
	if !cancun && !prague && !builders {
		return nil, nil
	}
	rules := config.Rules(number, true, blockTime)
	if rules.IsAmsterdam {
		// A long gap can put the installation and the first queue drain in the same block.
		db.Prepare(rules, common.Address{}, common.Address{}, nil, nil, nil)
		db.SetTxContext(common.Hash{}, 0, 0)
	}
	install := func(addr common.Address, code []byte, queue bool) {
		// A canonical deployment can already have live history or queue entries.
		if bytes.Equal(db.GetCode(addr), code) {
			return
		}
		db.SetCode(addr, code, tracing.CodeChangeUnspecified)
		db.SetNonce(addr, 1, tracing.NonceChangeUnspecified)
		if queue {
			db.SetState(addr, common.Hash{}, common.MaxHash)
		}
	}
	if builders {
		contracts := [...]struct {
			address common.Address
			code    []byte
			inhibit bool
		}{
			{params.DeterministicFactoryAddress, params.DeterministicFactoryCode, false},
			{params.BuilderDepositAddress, params.BuilderDepositCode, false},
			{params.BuilderExitAddress, params.BuilderExitCode, true},
		}
		// Check all addresses before writing. Prefunding alone is harmless.
		for _, contract := range contracts {
			code := db.GetCode(contract.address)
			if !bytes.Equal(code, contract.code) && (len(code) != 0 || db.GetNonce(contract.address) != 0) {
				return nil, fmt.Errorf("Popcateum builder predeployment conflict at %s", contract.address)
			}
		}
		for _, contract := range contracts {
			install(contract.address, contract.code, contract.inhibit)
		}
	}
	if cancun {
		install(params.BeaconRootsAddress, params.BeaconRootsCode, false)
	}
	if prague {
		install(params.HistoryStorageAddress, params.HistoryStorageCode, false)
		install(params.WithdrawalQueueAddress, params.WithdrawalQueueCode, true)
		install(params.ConsolidationQueueAddress, params.ConsolidationQueueCode, true)
	}
	return db.Finalise(rules), nil
}
