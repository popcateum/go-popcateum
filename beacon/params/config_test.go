package params

import (
	"bytes"
	"testing"

	"github.com/popcateum/go-popcateum/common"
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
	for _, f := range cfg.Forks {
		if bytes.Equal(f.Version, common.FromHex("0x909ca707")) || bytes.Equal(f.Version, common.FromHex("0x909ca708")) {
			t.Fatalf("%s reuses retired Popcateum fork version %x", f.Name, f.Version)
		}
	}
	if cfg.SecondsPerSlot != 6 || cfg.GenesisTime != 1795942338 {
		t.Fatal("incorrect Popcateum light client clock")
	}
	for i, want := range []string{"capella", "deneb", "electra", "fulu"} {
		slot := uint64((1500 + 10*i) * 32)
		if cfg.ForkNameAtSlot(slot) == cfg.ForkNameAtSlot(slot-1) || cfg.ForkNameAtSlot(slot) != want {
			t.Fatalf("wrong fork at slot %d", slot)
		}
	}
	for _, tt := range []struct {
		epoch                      uint64
		fork, version, signingRoot string
	}{
		{4499, "FULU", "0x909ca706", "0x4d7b76e403b566e1ba15610a826305722c1b4cb3a803740aea125532056ded16"},
		{4500, "POPPING", "0x909ca709", "0xbd33f50916bf2ddf1e4a4f9a17362a1fe07d904c89ffd1b93c99a13437c04c76"},
	} {
		fork := cfg.ForkAtEpoch(tt.epoch)
		if fork.Name != tt.fork || !bytes.Equal(fork.Version, common.FromHex(tt.version)) || cfg.ForkNameAtSlot(tt.epoch*EpochLength) != "fulu" {
			t.Fatalf("incorrect fork or beacon schema at epoch %d: %s %x", tt.epoch, fork.Name, fork.Version)
		}
		root, err := cfg.Forks.SigningRoot(tt.epoch, common.Hash{})
		if err != nil || root != common.HexToHash(tt.signingRoot) {
			t.Fatalf("sync committee signing root at epoch %d: %s, %v", tt.epoch, root, err)
		}
	}
}

func TestPopsicleSchedule(t *testing.T) {
	embedded := PopcateumLightConfig
	cfg := &ChainConfig{GenesisValidatorsRoot: PopcateumLightConfig.GenesisValidatorsRoot}
	if err := cfg.LoadForks([]byte(`
GENESIS_FORK_VERSION: 0x909ca700
POPPING_FORK_EPOCH: 4500
POPPING_FORK_VERSION: 0x909ca709
POPSICLE_FORK_EPOCH: 11000
POPSICLE_FORK_VERSION: 0x909ca70a
GLOAS_FORK_EPOCH: 11010
GLOAS_FORK_VERSION: 0x909ca70b
`)); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		epoch        uint64
		name, schema string
	}{
		{10999, "POPPING", "fulu"}, {11000, "POPSICLE", "fulu"}, {11009, "POPSICLE", "fulu"}, {11010, "GLOAS", "gloas"}, {11011, "GLOAS", "gloas"},
	} {
		if cfg.ForkAtEpoch(tt.epoch).Name != tt.name || cfg.ForkNameAtSlot(tt.epoch*EpochLength) != tt.schema {
			t.Fatalf("wrong fork at %d", tt.epoch)
		}
		if embedded.ForkAtEpoch(tt.epoch).Name != tt.name || embedded.ForkNameAtSlot(tt.epoch*EpochLength) != tt.schema {
			t.Fatalf("wrong embedded fork at %d", tt.epoch)
		}
		got, err := embedded.Forks.SigningRoot(tt.epoch, common.Hash{})
		want, yamlErr := cfg.Forks.SigningRoot(tt.epoch, common.Hash{})
		if err != nil || yamlErr != nil || got != want {
			t.Fatalf("signing root mismatch at %d: embedded %x (%v), YAML %x (%v)", tt.epoch, got, err, want, yamlErr)
		}
	}
}
