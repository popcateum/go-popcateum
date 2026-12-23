package params

import (
	"encoding/json"
	"math"
	"math/big"
	"testing"
)

func TestPopcateumBuilderSchedule(t *testing.T) {
	cfg := *PopcateumChainConfig
	const at = 1798054338
	if cfg.BuilderContractsEpoch == nil || *cfg.BuilderContractsEpoch != 11000 ||
		cfg.AmsterdamTime == nil || *cfg.AmsterdamTime != 1798056258 {
		t.Fatal("incorrect Popcateum mainnet schedule")
	}
	if ts := cfg.PopcateumBuilderTime(); ts == nil || *ts != at || *cfg.AmsterdamTime-*ts != 10*PopcateumSecondsPerEpoch {
		t.Fatalf("incorrect predeployment time: %v", ts)
	}
	if err := cfg.CheckConfigForkOrder(); err != nil {
		t.Fatal(err)
	}
	legacy := cfg
	if err := json.Unmarshal([]byte(`{"builderContractsEpoch":null,"amsterdamTime":null}`), &legacy); err != nil {
		t.Fatal(err)
	}
	if legacy.PopcateumBuilderTime() != nil || legacy.AmsterdamTime != nil {
		t.Fatal("null must leave the schedule disabled")
	}
	if err := legacy.CheckCompatible(&cfg, 9000003, at-1); err != nil {
		t.Fatal(err)
	}
	if err := legacy.CheckCompatible(&cfg, 9000004, at); err == nil || err.RewindToTime != at-1 {
		t.Fatalf("missing historical schedule conflict: %v", err)
	}
	for _, test := range []struct {
		name   string
		change func(*ChainConfig)
	}{
		{"foreign chain", func(c *ChainConfig) { c.ChainID = big.NewInt(1) }},
		{"no Popstar", func(c *ChainConfig) { c.PopstarBlock = nil }},
		{"missing schedule", func(c *ChainConfig) { c.BuilderContractsEpoch = nil }},
		{"too early", func(c *ChainConfig) { c.BuilderContractsEpoch = newUint64(1530) }},
		{"overflow", func(c *ChainConfig) { c.BuilderContractsEpoch = newUint64(math.MaxUint64) }},
		{"simultaneous", func(c *ChainConfig) { c.AmsterdamTime = newUint64(at) }},
		{"too late", func(c *ChainConfig) { c.AmsterdamTime = newUint64(at - 192) }},
		{"partial epoch", func(c *ChainConfig) { c.AmsterdamTime = newUint64(at + 6) }},
	} {
		t.Run(test.name, func(t *testing.T) {
			bad := cfg
			test.change(&bad)
			if err := bad.CheckConfigForkOrder(); err == nil {
				t.Fatal("invalid schedule accepted")
			}
		})
	}
	for _, epoch := range []*uint64{nil, newUint64(11001)} {
		next := cfg
		next.BuilderContractsEpoch = epoch
		if err := cfg.CheckCompatible(&next, 9000003, at-1); err != nil {
			t.Fatal(err)
		}
		if err := cfg.CheckCompatible(&next, 9000004, at); err == nil || err.RewindToTime != at-1 {
			t.Fatalf("retroactive change not detected: %v", err)
		}
	}
}
