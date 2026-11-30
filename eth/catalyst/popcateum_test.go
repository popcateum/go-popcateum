package catalyst

import (
	"bytes"
	"context"
	"math/big"
	"testing"

	"github.com/popcateum/go-popcateum/beacon/engine"
	"github.com/popcateum/go-popcateum/common"
	"github.com/popcateum/go-popcateum/common/hexutil"
	"github.com/popcateum/go-popcateum/core"
	"github.com/popcateum/go-popcateum/core/types"
	"github.com/popcateum/go-popcateum/params"
)

func TestPopcateumForkPayloads(t *testing.T) {
	cfg := *params.PopcateumChainConfig
	// Start an isolated post-Merge EL at the parent slot of epoch 1500.
	cfg.LondonBlock = big.NewInt(0)
	cfg.PopstarBlock = big.NewInt(0)
	cfg.TerminalTotalDifficulty = big.NewInt(0)
	gen := &core.Genesis{Config: &cfg, Timestamp: *cfg.ShanghaiTime - 6, GasLimit: 30000000, Difficulty: big.NewInt(0), BaseFee: big.NewInt(params.InitialBaseFee), Alloc: types.GenesisAlloc{testAddr: {Balance: testBalance}}}
	node, producer := startEthService(t, gen, nil)
	defer node.Close()
	other, verifier := startEthService(t, gen, nil)
	defer other.Close()
	builder, importer := newConsensusAPIWithoutHeartbeat(producer), newConsensusAPIWithoutHeartbeat(verifier)
	ctx := context.Background()
	fc := engine.ForkchoiceStateV1{HeadBlockHash: gen.ToBlock().Hash()}
	root := common.HexToHash("0x1234")
	for i, ts := range []uint64{*cfg.ShanghaiTime, *cfg.CancunTime + 6, *cfg.PragueTime + 12, *cfg.OsakaTime + 6} {
		// Submit one withdrawal and one consolidation on the contracts installed
		// in the preceding Prague block. Verify the EL-to-CL request envelopes.
		if i == 3 {
			for nonce, action := range []struct {
				address common.Address
				input   []byte
			}{
				{params.WithdrawalQueueAddress, bytes.Repeat([]byte{1}, 56)},
				{params.ConsolidationQueueAddress, bytes.Repeat([]byte{2}, 96)},
			} {
				tx := types.MustSignNewTx(testKey, types.LatestSigner(&cfg), &types.LegacyTx{
					Nonce: uint64(nonce), To: &action.address, Gas: 200000,
					GasPrice: big.NewInt(2 * params.InitialBaseFee), Value: big.NewInt(1), Data: action.input,
				})
				if err := producer.TxPool().Add([]*types.Transaction{tx}, true)[0]; err != nil {
					t.Fatal(err)
				}
			}
		}
		attrs := &engine.PayloadAttributes{Timestamp: ts, Withdrawals: types.Withdrawals{}}
		var choice engine.ForkChoiceResponse
		var err error
		if i == 0 {
			choice, err = builder.ForkchoiceUpdatedV2(ctx, fc, attrs)
		} else {
			attrs.BeaconRoot = &root
			choice, err = builder.ForkchoiceUpdatedV3(ctx, fc, attrs)
		}
		if err != nil || choice.PayloadID == nil {
			t.Fatalf("fork %d build: %v %v", i, choice, err)
		}
		get := []func(engine.PayloadID) (*engine.ExecutionPayloadEnvelope, error){builder.GetPayloadV2, builder.GetPayloadV3, builder.GetPayloadV4, builder.GetPayloadV5}
		if i == 3 {
			if _, err := builder.getPayload(*choice.PayloadID, true, nil, nil); err != nil {
				t.Fatal(err)
			}
		}
		payload, err := get[i](*choice.PayloadID)
		if err != nil {
			t.Fatalf("fork %d getPayload: %v", i, err)
		}
		requests := make([]hexutil.Bytes, len(payload.Requests))
		for n, request := range payload.Requests {
			requests[n] = request
		}
		if i == 3 {
			if len(requests) != 2 || len(requests[0]) != 77 || requests[0][0] != 1 ||
				len(requests[1]) != 117 || requests[1][0] != 2 ||
				!bytes.Equal(requests[0][1:21], testAddr[:]) || !bytes.Equal(requests[1][1:21], testAddr[:]) {
				t.Fatalf("unexpected withdrawal and consolidation requests: %x", requests)
			}
		}
		for _, api := range []*ConsensusAPI{importer, builder} {
			var status engine.PayloadStatusV1
			switch i {
			case 0:
				status, err = api.NewPayloadV2(ctx, *payload.ExecutionPayload)
			case 1:
				status, err = api.NewPayloadV3(ctx, *payload.ExecutionPayload, []common.Hash{}, &root)
			default:
				status, err = api.NewPayloadV4(ctx, *payload.ExecutionPayload, []common.Hash{}, &root, requests)
			}
			if err != nil || status.Status != engine.VALID {
				t.Fatalf("fork %d newPayload: %+v %v", i, status, err)
			}
			update := engine.ForkchoiceStateV1{HeadBlockHash: payload.ExecutionPayload.BlockHash, SafeBlockHash: fc.HeadBlockHash, FinalizedBlockHash: fc.HeadBlockHash}
			var reply engine.ForkChoiceResponse
			if i == 0 {
				reply, err = api.ForkchoiceUpdatedV2(ctx, update, nil)
			} else {
				reply, err = api.ForkchoiceUpdatedV3(ctx, update, nil)
			}
			if err != nil || reply.PayloadStatus.Status != engine.VALID {
				t.Fatalf("fork %d forkchoice: %v %v", i, reply, err)
			}
		}
		fc.HeadBlockHash = payload.ExecutionPayload.BlockHash
		st, err := verifier.BlockChain().StateAt(payload.ExecutionPayload.StateRoot, new(big.Int).SetUint64(payload.ExecutionPayload.Number), ts)
		if err != nil {
			t.Fatal(err)
		}
		if i >= 1 {
			key := common.BigToHash(new(big.Int).SetUint64(ts%8191 + 8191))
			if st.GetState(params.BeaconRootsAddress, key) != root {
				t.Fatal("first Cancun system call did not persist beacon root")
			}
		}
		if i >= 2 {
			key := common.BigToHash(new(big.Int).SetUint64((payload.ExecutionPayload.Number - 1) % 8191))
			if st.GetState(params.HistoryStorageAddress, key) != payload.ExecutionPayload.ParentHash {
				t.Fatal("missing historical block hash")
			}
			for _, addr := range []common.Address{params.WithdrawalQueueAddress, params.ConsolidationQueueAddress} {
				if st.GetCodeSize(addr) == 0 || st.GetState(addr, common.Hash{}) != (common.Hash{}) {
					t.Fatalf("queue %s still inhibited after Prague", addr)
				}
			}
		}
		t.Logf("fork %d verified payload %d %s", i, payload.ExecutionPayload.Number, fc.HeadBlockHash)
	}
}
