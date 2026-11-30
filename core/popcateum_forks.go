package core

import (
	"bytes"
	"math/big"

	"github.com/popcateum/go-popcateum/common"
	"github.com/popcateum/go-popcateum/core/tracing"
	"github.com/popcateum/go-popcateum/core/vm"
	"github.com/popcateum/go-popcateum/params"
)

// applyPopcateumForks also handles a first payload after several empty fork slots.
// The parent and child timestamps are consensus inputs on both import and proposal.
func applyPopcateumForks(config *params.ChainConfig, db vm.StateDB, number *big.Int, parentTime, blockTime uint64) {
	ApplyPopstar(config, number, db)
	if !config.IsPopcateumMainnet() {
		return
	}
	crosses := func(at *uint64) bool { return at != nil && parentTime < *at && *at <= blockTime }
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
	cancun, prague := crosses(config.CancunTime), crosses(config.PragueTime)
	if cancun {
		install(params.BeaconRootsAddress, params.BeaconRootsCode, false)
	}
	if prague {
		install(params.HistoryStorageAddress, params.HistoryStorageCode, false)
		install(params.WithdrawalQueueAddress, params.WithdrawalQueueCode, true)
		install(params.ConsolidationQueueAddress, params.ConsolidationQueueCode, true)
	}
	if cancun || prague {
		db.Finalise(config.Rules(number, true, blockTime))
	}
}
