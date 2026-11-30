package core

import (
	"bytes"
	"math/big"
	"testing"

	"github.com/holiman/uint256"
	"github.com/popcateum/go-popcateum/common"
	"github.com/popcateum/go-popcateum/core/state"
	"github.com/popcateum/go-popcateum/core/tracing"
	"github.com/popcateum/go-popcateum/core/types"
	"github.com/popcateum/go-popcateum/params"
)

func TestPopcateumMainnetForks(t *testing.T) {
	cfg := params.PopcateumChainConfig
	if hash := DefaultPopcateumGenesisBlock().ToBlock().Hash(); hash != params.PopcateumGenesisHash {
		t.Fatalf("genesis: %x", hash)
	}
	if err := cfg.CheckConfigForkOrder(); err != nil {
		t.Fatal(err)
	}
	times := []*uint64{cfg.ShanghaiTime, cfg.CancunTime, cfg.PragueTime, cfg.OsakaTime}
	for i, epoch := range []uint64{1500, 1510, 1520, 1530} {
		if times[i] == nil || *times[i] != 1795942338+epoch*32*6 {
			t.Fatalf("epoch %d: timestamp %v", epoch, times[i])
		}
	}
	for _, tc := range []struct{ n, td uint64 }{{8904999, 7288670200714051}, {8999998, 7288759620794051 - 941264}, {8999999, 7288759620794051}, {9000000, 7288759620794051}} {
		if td, ok := cfg.PopcateumTotalDifficulty(tc.n); !ok || td != tc.td {
			t.Fatalf("block %d TD %d", tc.n, td)
		}
	}
}

func TestPopcateumInstallAcrossMissedSlots(t *testing.T) {
	cfg := params.PopcateumChainConfig
	before := *cfg.CancunTime - 6
	for _, skipped := range []bool{false, true} {
		db, err := state.New(types.EmptyRootHash, state.NewDatabaseForTesting())
		if err != nil {
			t.Fatal(err)
		}
		n := big.NewInt(9000001)
		db.AddBalance(params.BeaconRootsAddress, uint256.NewInt(17), tracing.BalanceChangeUnspecified)
		applyPopcateumForks(cfg, db, n, before-6, before)
		if db.GetCodeSize(params.BeaconRootsAddress) != 0 {
			t.Fatal("installed before Cancun")
		}
		db.SetCode(params.BeaconRootsAddress, []byte{0x00}, tracing.CodeChangeUnspecified)
		if !skipped {
			applyPopcateumForks(cfg, db, n, before, *cfg.CancunTime)
			if db.GetCodeSize(params.WithdrawalQueueAddress) != 0 {
				t.Fatal("installed before Prague")
			}
			before = *cfg.CancunTime
		}
		applyPopcateumForks(cfg, db, n, before, *cfg.OsakaTime+6)
		for addr, code := range map[common.Address][]byte{params.BeaconRootsAddress: params.BeaconRootsCode, params.HistoryStorageAddress: params.HistoryStorageCode, params.WithdrawalQueueAddress: params.WithdrawalQueueCode, params.ConsolidationQueueAddress: params.ConsolidationQueueCode} {
			if !bytes.Equal(db.GetCode(addr), code) || db.GetNonce(addr) != 1 {
				t.Fatalf("invalid deployment %s", addr)
			}
		}
		if db.GetBalance(params.BeaconRootsAddress).Uint64() != 17 {
			t.Fatal("lost prefunding")
		}
		for _, a := range []common.Address{params.WithdrawalQueueAddress, params.ConsolidationQueueAddress} {
			if db.GetState(a, common.Hash{}) != common.MaxHash {
				t.Fatal("missing fee inhibitor")
			}
			db.SetState(a, common.Hash{}, common.HexToHash("0x27"))
		}
		applyPopcateumForks(cfg, db, n, *cfg.OsakaTime+6, *cfg.OsakaTime+12)
		if db.GetState(params.WithdrawalQueueAddress, common.Hash{}) != common.HexToHash("0x27") {
			t.Fatal("withdrawal queue reset")
		}
		before = *cfg.CancunTime - 6
	}
}
