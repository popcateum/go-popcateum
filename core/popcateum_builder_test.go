package core

import (
	"bytes"
	"encoding/binary"
	"math/big"
	"testing"

	"github.com/holiman/uint256"
	"github.com/popcateum/go-popcateum/common"
	"github.com/popcateum/go-popcateum/core/state"
	"github.com/popcateum/go-popcateum/core/tracing"
	"github.com/popcateum/go-popcateum/core/types"
	"github.com/popcateum/go-popcateum/core/types/bal"
	"github.com/popcateum/go-popcateum/core/vm"
	"github.com/popcateum/go-popcateum/params"
)

func builderForkTest(t *testing.T) (*params.ChainConfig, *state.StateDB) {
	t.Helper()
	cfg := *params.PopcateumChainConfig
	db, err := state.New(types.EmptyRootHash, state.NewDatabaseForTesting())
	if err != nil {
		t.Fatal(err)
	}
	return &cfg, db
}

func TestPopcateumBuilderInstallation(t *testing.T) {
	number := big.NewInt(9000100)
	for _, name := range []string{"exact", "missed", "unscheduled", "other chain", "same block as Amsterdam"} {
		t.Run(name, func(t *testing.T) {
			cfg, db := builderForkTest(t)
			at := *cfg.PopcateumBuilderTime()
			blockTime := at
			switch name {
			case "missed":
				blockTime += 192
			case "unscheduled":
				cfg.BuilderContractsEpoch = nil
				cfg.AmsterdamTime = nil
			case "other chain":
				cfg.ChainID = big.NewInt(1)
			case "same block as Amsterdam":
				blockTime = *cfg.AmsterdamTime
			}
			db.AddBalance(params.BuilderDepositAddress, uint256.NewInt(73), tracing.BalanceChangeUnspecified)
			ApplyPopstar(cfg, cfg.PopstarBlock, db)
			oldDeposit, oldBatch := db.GetCodeHash(popstarDeposit), db.GetCodeHash(popstarBatch)
			if _, err := applyPopcateumForks(cfg, db, number, at-12, at-6); err != nil {
				t.Fatal(err)
			}
			contracts := map[common.Address][]byte{
				params.DeterministicFactoryAddress: params.DeterministicFactoryCode,
				params.BuilderDepositAddress:       params.BuilderDepositCode,
				params.BuilderExitAddress:          params.BuilderExitCode,
			}
			for a := range contracts {
				if db.GetCodeSize(a) != 0 {
					t.Fatalf("early install %s", a)
				}
			}
			changes, err := applyPopcateumForks(cfg, db, number, at-6, blockTime)
			if err != nil {
				t.Fatal(err)
			}
			if db.GetCodeHash(popstarDeposit) != oldDeposit || db.GetCodeHash(popstarBatch) != oldBatch || db.GetBalance(params.BuilderDepositAddress).Uint64() != 73 {
				t.Fatal("existing state changed")
			}
			for a, code := range contracts {
				if name == "unscheduled" || name == "other chain" {
					if db.GetCodeSize(a) != 0 || db.GetNonce(a) != 0 {
						t.Fatalf("unexpected install %s", a)
					}
					continue
				}
				if !bytes.Equal(db.GetCode(a), code) || db.GetNonce(a) != 1 {
					t.Fatalf("incorrect predeployment %s", a)
				}
				if name == "same block as Amsterdam" {
					if changes == nil || changes.Accounts[a] == nil || !bytes.Equal(changes.Accounts[a].CodeChange[0], code) || changes.Accounts[a].NonceChanges[0] != 1 {
						t.Fatalf("missing pre-execution access list for %s", a)
					}
				}
			}
			if name == "unscheduled" || name == "other chain" {
				return
			}
			if db.GetState(params.BuilderDepositAddress, common.Hash{}) != (common.Hash{}) || db.GetState(params.BuilderExitAddress, common.Hash{}) != common.MaxHash {
				t.Fatal("incorrect constructor state")
			}
			if _, err := applyPopcateumForks(cfg, db, number, blockTime, blockTime+6); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestPopcateumPreserveExistingBuilderContracts(t *testing.T) {
	cfg, db := builderForkTest(t)
	at := *cfg.PopcateumBuilderTime()
	addr := params.BuilderExitAddress
	db.SetCode(addr, params.BuilderExitCode, tracing.CodeChangeUnspecified)
	db.SetNonce(addr, 1, tracing.NonceChangeUnspecified)
	db.SetState(addr, common.Hash{}, common.HexToHash("0x07"))
	if _, err := applyPopcateumForks(cfg, db, big.NewInt(9000100), at-6, at); err != nil {
		t.Fatal(err)
	}
	if db.GetState(addr, common.Hash{}) != common.HexToHash("0x07") || db.GetCodeSize(params.BuilderDepositAddress) == 0 {
		t.Fatal("queue reset or sibling contract missing")
	}
}

// Replay from the same parent on two branches, one of which misses the target epoch.
func TestPopcateumBuilderReplay(t *testing.T) {
	cfg, parent := builderForkTest(t)
	at := *cfg.PopcateumBuilderTime()
	n := big.NewInt(9000100)
	rules := cfg.Rules(n, true, at)
	var root common.Hash
	for i, now := range []uint64{at, at + 192} {
		branch := parent.Copy()
		if _, err := applyPopcateumForks(cfg, branch, n, at-6, now); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			root = branch.IntermediateRoot(rules)
		} else if branch.IntermediateRoot(rules) != root {
			t.Fatal("installation depended on a previous branch")
		}
		if parent.GetCodeSize(params.BuilderExitAddress) != 0 {
			t.Fatal("modified the parent state")
		}
	}
}

func TestPopcateumRejectBuilderCollision(t *testing.T) {
	for _, name := range []string{"code", "nonce"} {
		t.Run(name, func(t *testing.T) {
			cfg, db := builderForkTest(t)
			at := *cfg.PopcateumBuilderTime()
			addr := params.BuilderExitAddress
			if name == "code" {
				db.SetCode(addr, []byte{0x00}, tracing.CodeChangeUnspecified)
			} else {
				db.SetNonce(addr, 7, tracing.NonceChangeUnspecified)
			}
			before := db.IntermediateRoot(cfg.Rules(big.NewInt(9000100), true, at-6))
			if _, err := applyPopcateumForks(cfg, db, big.NewInt(9000100), at-6, at); err == nil {
				t.Fatal("accepted conflicting account")
			}
			if db.IntermediateRoot(cfg.Rules(big.NewInt(9000100), true, at)) != before {
				t.Fatal("partial predeployment")
			}
		})
	}
}

// Exercise the actual EVM bytecode before activation and drain the deposit exactly once.
func TestPopcateumBuilderQueues(t *testing.T) {
	cfg, db := builderForkTest(t)
	at := *cfg.PopcateumBuilderTime()
	n := big.NewInt(9000100)
	sender := common.HexToAddress("0x123456")
	db.AddBalance(sender, uint256.NewInt(2*params.Ether), tracing.BalanceChangeUnspecified)
	if _, err := applyPopcateumForks(cfg, db, n, at-6, at); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: n, Time: at, Difficulty: common.Big0, GasLimit: 30000000, BaseFee: big.NewInt(1)}
	evm := vm.NewEVM(NewEVMBlockContext(header, nil, &sender), db, cfg, vm.Config{})
	defer evm.Release()
	call := func(addr common.Address, data []byte, value uint64) error {
		db.Prepare(evm.GetRules(), sender, common.Address{}, &addr, nil, nil)
		_, _, err := evm.Call(sender, addr, data, vm.NewGasBudget(2_000_000, 0), uint256.NewInt(value))
		db.Finalise(evm.GetRules())
		return err
	}
	if err := call(params.BuilderExitAddress, make([]byte, 48), 1); err == nil {
		t.Fatal("exit allowed before activation")
	}
	// Synthetic EL record only. BLS signature verification belongs to the consensus layer.
	data := make([]byte, 184)
	data[0], data[48] = 0x42, 0xb0
	binary.BigEndian.PutUint64(data[80:88], params.GWei)
	if err := call(params.BuilderDepositAddress, data, params.Ether+1); err != nil {
		t.Fatal(err)
	}
	if _, err := applyPopcateumForks(cfg, db, n, at, at+6); err != nil {
		t.Fatal(err)
	}
	header.Time = *cfg.AmsterdamTime
	active := vm.NewEVM(NewEVMBlockContext(header, nil, &sender), db, cfg, vm.Config{})
	defer active.Release()
	var reqs [][]byte
	changes := bal.NewConstructionBlockAccessList()
	if err := ProcessBuilderDepositQueue(&reqs, active.GetRules(), active, 1, changes); err != nil {
		t.Fatal(err)
	}
	binary.LittleEndian.PutUint64(data[80:88], params.GWei)
	if len(reqs) != 1 || !bytes.Equal(reqs[0], append([]byte{3}, data...)) {
		t.Fatalf("unexpected deposit request %x", reqs)
	}
	if err := ProcessBuilderExitQueue(&reqs, active.GetRules(), active, 1, changes); err != nil {
		t.Fatal(err)
	}
	if db.GetState(params.BuilderExitAddress, common.Hash{}) != (common.Hash{}) {
		t.Fatal("exit queue still inhibited")
	}
	if err := ProcessBuilderDepositQueue(&reqs, active.GetRules(), active, 1, changes); err != nil {
		t.Fatal(err)
	}
	if len(reqs) != 1 {
		t.Fatal("unexpected duplicate or exit request")
	}
}
