package ethrpc

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/domain"
)

func TestReadVaultBalanceLiveRPC(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req rpcRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		switch req.Method {
		case "eth_getBalance":
			// 2.5 ETH = 2500000000000000000 wei = 0x22b1c8c1227a0000
			_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": "0x22b1c8c1227a0000"})
		case "eth_call":
			// 1234.56 USDC = 1234560000 = 0x49960000
			_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": "0x0000000000000000000000000000000000000000000000000000000049960000"})
		default:
			t.Errorf("unexpected method: %s", req.Method)
		}
	}))
	defer srv.Close()

	chainID := 84532
	reader := NewBalanceReader(srv.URL)
	got := reader.ReadVaultBalance(context.Background(), domain.Vault{
		ID:           uuid.New(),
		VaultAddress: "0x71C7656EC7ab88b098defB751B7401B5f6d8976F",
		ChainID:      &chainID,
		IsVerified:   true,
	})

	if got.Source != "live_rpc" {
		t.Fatalf("source = %q, want live_rpc", got.Source)
	}
	if got.RPCError != nil {
		t.Fatalf("unexpected rpc_error: %s", *got.RPCError)
	}
	if got.ETHBalance != "2.5000" {
		t.Fatalf("eth = %q, want 2.5000", got.ETHBalance)
	}
	if got.USDCBalance != "1234.56" {
		t.Fatalf("usdc = %q, want 1234.56", got.USDCBalance)
	}
}

func TestReadVaultBalanceSandboxFallback(t *testing.T) {
	chainID := 84532
	reader := NewBalanceReader("")
	got := reader.ReadVaultBalance(context.Background(), domain.Vault{
		ID:           uuid.New(),
		VaultAddress: "0x71C7656EC7ab88b098defB751B7401B5f6d8976F",
		ChainID:      &chainID,
		IsVerified:   true,
	})
	if got.Source != "sandbox_simulated" {
		t.Fatalf("source = %q, want sandbox_simulated", got.Source)
	}
	if got.ETHBalance != "14.2500" || got.USDCBalance != "125000.00" {
		t.Fatalf("unexpected sandbox balances: %+v", got)
	}
}

func TestReadVaultBalanceIsolatesRPCError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer srv.Close()

	chainID := 84532
	reader := NewBalanceReader(srv.URL)
	got := reader.ReadVaultBalance(context.Background(), domain.Vault{
		ID:           uuid.New(),
		VaultAddress: "0x71C7656EC7ab88b098defB751B7401B5f6d8976F",
		ChainID:      &chainID,
		IsVerified:   true,
	})
	if got.RPCError == nil {
		t.Fatal("expected rpc_error on 502 response")
	}
}
