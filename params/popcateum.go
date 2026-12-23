package params

import (
	"errors"
	"math"
	"math/big"

	"github.com/popcateum/go-popcateum/common"
)

var (
	PopcateumChainConfig    = readChainSpec("chainspecs/popcateum.json")
	PopcateumGenesisHash    = common.HexToHash("0x07fd751edea3b3a2d790002e4712b14e2d0e43670f25952d4734ee31b526fa1b")
	PopcateumPrePopstarHash = common.HexToHash("0x185e96f351cdaf980c707b80b37097803d092bf36f9841ad384ea5b4dba4ab00")
)

const (
	PopcateumSecondsPerSlot           = 6
	PopcateumBeaconGenesisTime        = 1795942338
	PopcateumSecondsPerEpoch          = 32 * PopcateumSecondsPerSlot
	PopstarPoWDifficulty              = 941264
	PopcateumFirstPoSHeight           = 9000000
	PopcateumPrePopstarTD      uint64 = 7288670200714051
	PopcateumPopstarHeight            = 8905000
)

// PopcateumBuilderTime converts the configured beacon epoch to an execution fork timestamp.
func (c *ChainConfig) PopcateumBuilderTime() *uint64 {
	if c.BuilderContractsEpoch == nil || !c.IsPopcateumMainnet() ||
		*c.BuilderContractsEpoch > (math.MaxUint64-PopcateumBeaconGenesisTime)/PopcateumSecondsPerEpoch {
		return nil
	}
	at := PopcateumBeaconGenesisTime + *c.BuilderContractsEpoch*PopcateumSecondsPerEpoch
	return &at
}

func (c *ChainConfig) checkPopcateumBuilderSchedule() error {
	if c.BuilderContractsEpoch == nil {
		if c.AmsterdamTime != nil && c.HasPopcateumMainnetTransition() {
			return errors.New("Popcateum Amsterdam requires a builderContractsEpoch before activation")
		}
		return nil
	}
	at := c.PopcateumBuilderTime()
	if at == nil || c.OsakaTime == nil || *at <= *c.OsakaTime {
		return errors.New("builderContractsEpoch must be a valid Popcateum epoch after Osaka")
	}
	if c.AmsterdamTime != nil && (*c.AmsterdamTime <= *at ||
		(*c.AmsterdamTime-PopcateumBeaconGenesisTime)%PopcateumSecondsPerEpoch != 0) {
		return errors.New("Popcateum Amsterdam must start on an epoch boundary after builderContractsEpoch")
	}
	return nil
}

func (c *ChainConfig) IsPopSong(n *big.Int) bool { return isBlockForked(c.PopSongBlock, n) }
func (c *ChainConfig) IsPopcorn(n *big.Int) bool { return isBlockForked(c.PopcornBlock, n) }
func (c *ChainConfig) IsPopstar(n *big.Int) bool { return isBlockForked(c.PopstarBlock, n) }
func (c *ChainConfig) IsPopcateumMainnet() bool {
	return c.ChainID != nil && c.ChainID.Cmp(PopcateumChainConfig.ChainID) == 0 && c.PopstarBlock != nil
}

// HasPopcateumMainnetTransition identifies the fixed historical PoW schedule.
func (c *ChainConfig) HasPopcateumMainnetTransition() bool {
	return c.IsPopcateumMainnet() && c.PopstarBlock.Cmp(big.NewInt(PopcateumPopstarHeight)) == 0 &&
		c.TerminalTotalDifficulty != nil && c.TerminalTotalDifficulty.Cmp(PopcateumChainConfig.TerminalTotalDifficulty) == 0
}

// PopcateumTotalDifficulty returns the deterministic TD of the anchored Popstar
// segment and subsequent PoS blocks. Earlier history has variable difficulty.
func (c *ChainConfig) PopcateumTotalDifficulty(number uint64) (uint64, bool) {
	if !c.HasPopcateumMainnetTransition() || number < PopcateumPopstarHeight-1 {
		return 0, false
	}
	lastPoW := min(number, uint64(PopcateumFirstPoSHeight-1))
	return PopcateumPrePopstarTD + (lastPoW-(PopcateumPopstarHeight-1))*PopstarPoWDifficulty, true
}
