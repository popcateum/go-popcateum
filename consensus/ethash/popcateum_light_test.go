package ethash

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/popcateum/go-popcateum/core/types"
	"github.com/popcateum/go-popcateum/params"
)

func TestPopcateumHistoricalSeals(t *testing.T) {
	data, err := os.ReadFile("testdata/popstar-headers.json")
	if err != nil {
		t.Fatal(err)
	}
	var headers []*types.Header
	if err = json.Unmarshal(data, &headers); err != nil {
		t.Fatal(err)
	}
	if len(headers) != 2 || headers[0].Hash() != params.PopcateumPrePopstarHash || headers[1].ParentHash != headers[0].Hash() {
		t.Fatal("anchor mismatch")
	}
	engine := NewHistoricalVerifier()
	for _, h := range headers {
		if err := engine.verifyHistoricalSeal(h); err != nil {
			t.Fatalf("block %d: %v", h.Number, err)
		}
	}
	if difficulty := CalcDifficulty(params.PopcateumChainConfig, headers[1].Time, headers[0]); difficulty.Cmp(headers[1].Difficulty) != 0 {
		t.Fatalf("unexpected difficulty %v", difficulty)
	}
	bad := types.CopyHeader(headers[1])
	bad.Nonce[7] ^= 1
	if engine.verifyHistoricalSeal(bad) == nil {
		t.Fatal("accepted a changed nonce")
	}
}
