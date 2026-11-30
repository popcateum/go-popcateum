package beacon

import (
	"math/big"
	"strings"
	"testing"

	"github.com/popcateum/go-popcateum/common"
	"github.com/popcateum/go-popcateum/consensus"
	"github.com/popcateum/go-popcateum/consensus/ethash"
	"github.com/popcateum/go-popcateum/consensus/misc/eip1559"
	"github.com/popcateum/go-popcateum/core/state"
	"github.com/popcateum/go-popcateum/core/types"
	"github.com/popcateum/go-popcateum/params"
)

type transitionChain struct {
	consensus.ChainHeaderReader
	parent *types.Header
}

func (c transitionChain) Config() *params.ChainConfig { return params.PopcateumChainConfig }
func (c transitionChain) GetHeader(h common.Hash, n uint64) *types.Header {
	if c.parent.Hash() == h && c.parent.Number.Uint64() == n {
		return c.parent
	}
	return nil
}

func TestPopcateumTTDTransition(t *testing.T) {
	parent := &types.Header{Number: big.NewInt(8_999_999), Time: 100, Difficulty: big.NewInt(params.PopstarPoWDifficulty), GasLimit: 30000000, BaseFee: big.NewInt(params.InitialBaseFee), UncleHash: types.EmptyUncleHash}
	chain := transitionChain{parent: parent}
	engine := New(ethash.NewFaker())
	header := &types.Header{ParentHash: parent.Hash(), Number: big.NewInt(9_000_000), Time: 112, Difficulty: new(big.Int), GasLimit: parent.GasLimit, BaseFee: eip1559.CalcBaseFee(chain.Config(), parent), UncleHash: types.EmptyUncleHash}
	if err := engine.VerifyHeader(chain, header); err != nil {
		t.Fatal(err)
	}
	header.Difficulty.SetInt64(131072)
	if err := engine.VerifyHeader(chain, header); err == nil || !strings.Contains(err.Error(), "PoW after the Popcateum transition") {
		t.Fatalf("accepted PoW child of terminal block: %v", err)
	}
	parent.Number.SetUint64(8_999_998)
	header.Number.SetUint64(8_999_999)
	header.ParentHash = parent.Hash()
	header.Difficulty.SetInt64(0)
	if err := engine.VerifyHeader(chain, header); err == nil || !strings.Contains(err.Error(), "PoS before the Popcateum transition") {
		t.Fatal("accepted PoS before TTD")
	}
	parent.Number.SetUint64(8_999_999)
	header.Number.SetUint64(9_000_000)
	header.ParentHash = parent.Hash()
	db, err := state.New(types.EmptyRootHash, state.NewDatabaseForTesting())
	if err != nil {
		t.Fatal(err)
	}
	header.Coinbase = common.Address{1}
	engine.Finalize(chain, header, db, &types.Body{})
	if db.GetBalance(header.Coinbase).Sign() != 0 {
		t.Fatal("issued PoW reward after Merge")
	}
}
