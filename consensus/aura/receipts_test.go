package aura

import (
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/state"
	"github.com/ethereum/go-ethereum/core/types"
)

// Tests that the per-transaction log groups used for epoch-end detection follow
// the block's transaction order even if the logs carry no derived fields, which
// is the case during block building.
func TestReceiptsFromLogs(t *testing.T) {
	statedb, err := state.New(types.EmptyRootHash, state.NewDatabaseForTesting())
	if err != nil {
		t.Fatal(err)
	}
	var txs []*types.Transaction
	for i := 0; i < 16; i++ {
		tx := types.NewTx(&types.LegacyTx{Nonce: uint64(i)})
		txs = append(txs, tx)
		statedb.SetTxContext(tx.Hash(), i, uint32(i+1))
		for j := 0; j < i%3; j++ {
			statedb.AddLog(&types.Log{Data: []byte{byte(i), byte(j)}})
		}
	}
	// Logs of system calls are not part of any receipt.
	statedb.SetTxContext(common.Hash{}, 0, uint32(len(txs)+1))
	statedb.AddLog(&types.Log{Data: []byte{0xff, 0xff}})

	receipts := receiptsFromLogs(statedb, txs)
	if len(receipts) != len(txs) {
		t.Fatalf("wrong receipt count: have %d, want %d", len(receipts), len(txs))
	}
	for i, receipt := range receipts {
		if len(receipt.Logs) != i%3 {
			t.Fatalf("receipt %d: wrong log count: have %d, want %d", i, len(receipt.Logs), i%3)
		}
		for j, l := range receipt.Logs {
			if l.Data[0] != byte(i) || l.Data[1] != byte(j) {
				t.Errorf("receipt %d log %d: unexpected log %x", i, j, l.Data)
			}
		}
	}
}
