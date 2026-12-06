package erc8301

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

func TestResolveReplyReceiptRevertedDoesNotFallback(t *testing.T) {
	// A nil rpc guarantees the test would panic if resolveReplyReceipt tried to
	// fall back to GetReplyHashByOperation on a reverted receipt.
	client := NewAgentWorkflowClient(nil, common.HexToAddress("0x1111111111111111111111111111111111111111"), nil)
	receipt := &types.Receipt{Status: types.ReceiptStatusFailed}
	txHash := common.HexToHash("0xdeadbeef")

	_, err := client.resolveReplyReceipt(context.Background(), receipt, txHash, AgentReply{})
	if err == nil {
		t.Fatal("resolveReplyReceipt(status=0) returned nil error, want revert error")
	}
	if !strings.Contains(err.Error(), "reverted") {
		t.Errorf("resolveReplyReceipt error = %q, want substring %q", err.Error(), "reverted")
	}
}

func TestParseAgentReplyAnchoredFiltersEmitter(t *testing.T) {
	a, err := AgentWorkflowABI()
	if err != nil {
		t.Fatalf("AgentWorkflowABI: %v", err)
	}
	evt := a.Events["AgentReplyAnchored"]

	workflowAddr := common.HexToAddress("0x1111111111111111111111111111111111111111")
	otherAddr := common.HexToAddress("0x2222222222222222222222222222222222222222")
	runID := common.HexToHash("0x01")
	spoofedHash := common.HexToHash("0xaaaa")
	realHash := common.HexToHash("0xbbbb")
	replierTopic := common.BytesToHash(common.HexToAddress("0x3333333333333333333333333333333333333333").Bytes())

	receipt := &types.Receipt{
		Status: types.ReceiptStatusSuccessful,
		Logs: []*types.Log{
			{
				Address: otherAddr,
				Topics:  []common.Hash{evt.ID, runID, spoofedHash, replierTopic},
			},
			{
				Address: workflowAddr,
				Topics:  []common.Hash{evt.ID, runID, realHash, replierTopic},
			},
		},
	}

	got, ok, err := parseAgentReplyAnchored(receipt, workflowAddr)
	if err != nil {
		t.Fatalf("parseAgentReplyAnchored: %v", err)
	}
	if !ok {
		t.Fatal("parseAgentReplyAnchored returned ok=false, want true")
	}
	if got != realHash {
		t.Errorf("parseAgentReplyAnchored = %s, want %s (must ignore other emitter)", got.Hex(), realHash.Hex())
	}
}
