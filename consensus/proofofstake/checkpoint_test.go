package proofofstake

import (
	"math/big"
	"testing"

	"github.com/quantumcoinproject/quantum-coin-go/consensus"
	"github.com/quantumcoinproject/quantum-coin-go/core/types"
	"github.com/quantumcoinproject/quantum-coin-go/defaults"
)

// cpTestChain answers only GetHeaderByNumber(0) with a fixed genesis header.
type cpTestChain struct {
	consensus.ChainHeaderReader
	genesis *types.Header
}

func (c *cpTestChain) GetHeaderByNumber(number uint64) *types.Header {
	if number == 0 {
		return c.genesis
	}
	return nil
}

func cpHeader(number uint64, time uint64) *types.Header {
	return &types.Header{Number: new(big.Int).SetUint64(number), Difficulty: new(big.Int).SetUint64(number), Time: time}
}

// TestVerifyBlockCheckpoint: on the checkpointed chain, a header at a checkpoint height is
// accepted only with the published hash; other heights and other chains are unaffected.
func TestVerifyBlockCheckpoint(t *testing.T) {
	orig := defaults.DefaultConfig.BlockCheckpoints
	defer func() { defaults.DefaultConfig.BlockCheckpoints = orig }()

	genesis := cpHeader(0, 1)
	good := cpHeader(7, 100)
	bad := cpHeader(7, 101) // same height, different hash
	defaults.DefaultConfig.BlockCheckpoints = []defaults.BlockCheckpoint{{Number: 0, Hash: genesis.Hash()}, {Number: 7, Hash: good.Hash()}}

	chain := &cpTestChain{genesis: genesis}
	if err := verifyBlockCheckpoint(chain, good, 7); err != nil {
		t.Fatalf("published hash rejected: %v", err)
	}
	if err := verifyBlockCheckpoint(chain, bad, 7); err != errCheckpointMismatch {
		t.Fatalf("mismatching hash: got %v, want errCheckpointMismatch", err)
	}
	if err := verifyBlockCheckpoint(chain, cpHeader(8, 100), 8); err != nil {
		t.Fatalf("non-checkpoint height rejected: %v", err)
	}
	// Full header verification path rejects the mismatch too.
	pos := &ProofOfStake{}
	if err := pos.verifyHeader(chain, bad, nil, false); err != errCheckpointMismatch {
		t.Fatalf("verifyHeader: got %v, want errCheckpointMismatch", err)
	}

	// A chain with a different genesis (tests, private networks) is not checkpointed.
	other := &cpTestChain{genesis: cpHeader(0, 2)}
	if err := verifyBlockCheckpoint(other, bad, 7); err != nil {
		t.Fatalf("other chain rejected: %v", err)
	}
	if err := verifyBlockCheckpoint(&cpTestChain{}, bad, 7); err != nil {
		t.Fatalf("missing genesis rejected: %v", err)
	}
}
