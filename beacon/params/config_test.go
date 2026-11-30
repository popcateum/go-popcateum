package params

import (
	"bytes"
	"testing"
)

func TestChainConfig_LoadForks(t *testing.T) {
	const config = `
GENESIS_FORK_VERSION: 0x00000000

ALTAIR_FORK_VERSION: 0x00000001
ALTAIR_FORK_EPOCH: 1

EIP7928_FORK_VERSION: 0xb0000038
EIP7928_FORK_EPOCH: 18446744073709551615

EIP7XXX_FORK_VERSION: 
EIP7XXX_FORK_EPOCH: 

BLOB_SCHEDULE: []
`
	c := &ChainConfig{}
	err := c.LoadForks([]byte(config))
	if err != nil {
		t.Fatal(err)
	}

	for _, fork := range c.Forks {
		if fork.Name == "GENESIS" && (fork.Epoch != 0) {
			t.Errorf("unexpected genesis fork epoch %d", fork.Epoch)
		}
		if fork.Name == "ALTAIR" && (fork.Epoch != 1 || !bytes.Equal(fork.Version, []byte{0, 0, 0, 1})) {
			t.Errorf("unexpected altair fork epoch %d version %x", fork.Epoch, fork.Version)
		}
	}
}

func TestPopcateumLightSchedule(t *testing.T) {
	cfg := PopcateumLightConfig
	if cfg.SecondsPerSlot != 6 || cfg.GenesisTime != 1795942338 {
		t.Fatal("incorrect Popcateum light client clock")
	}
	for i, want := range []string{"capella", "deneb", "electra", "fulu"} {
		slot := uint64((1500 + 10*i) * 32)
		if cfg.ForkNameAtSlot(slot) == cfg.ForkNameAtSlot(slot-1) || cfg.ForkNameAtSlot(slot) != want {
			t.Fatalf("wrong fork at slot %d", slot)
		}
	}
}
