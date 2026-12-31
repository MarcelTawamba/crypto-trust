package ethrpc

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"time"

	"github.com/marceltawamba/crypto-trust/apps/api/internal/domain"
)

// Canonical USDC contract addresses (6 decimals).
var usdcContracts = map[int]string{
	1:     "0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48", // Ethereum Mainnet
	8453:  "0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913", // Base Mainnet
	84532: "0x036CbD53842c5426634e7929541eC2318f3dCF7e", // Base Sepolia
}

// BalanceReader performs strictly read-only ETH and USDC balance queries.
type BalanceReader struct {
	rpcURL     string
	httpClient *http.Client
}

func NewBalanceReader(rpcURL string) *BalanceReader {
	return &BalanceReader{
		rpcURL: strings.TrimSpace(rpcURL),
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

type rpcRequest struct {
	JSONRPC string `json:"jsonrpc"`
	Method  string `json:"method"`
	Params  []any  `json:"params"`
	ID      int    `json:"id"`
}

type rpcResponse struct {
	Result string `json:"result"`
	Error  *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// ReadVaultBalance queries ETH and USDC balances using exact big.Int arithmetic.
// If no RPC URL is configured, returns deterministic sandbox balances clearly marked
// as source="sandbox_simulated". RPC errors are isolated inside the response body.
func (r *BalanceReader) ReadVaultBalance(ctx context.Context, vault domain.Vault) domain.VaultBalanceResponse {
	chainID := 84532
	if vault.ChainID != nil {
		chainID = *vault.ChainID
	}

	resp := domain.VaultBalanceResponse{
		VaultID:      vault.ID,
		VaultAddress: vault.VaultAddress,
		ChainID:      chainID,
		ETHBalance:   "0.0000",
		USDCBalance:  "0.00",
		CheckedAt:    time.Now().UTC(),
	}

	if r.rpcURL == "" {
		resp.Source = "sandbox_simulated"
		if vault.IsVerified {
			// Deterministic non-sensitive demo figures for sandbox walkthroughs.
			switch strings.ToLower(vault.VaultAddress) {
			case "0x71c7656ec7ab88b098defb751b7401b5f6d8976f":
				resp.ETHBalance = "14.2500"
				resp.USDCBalance = "125000.00"
			default:
				resp.ETHBalance = "0.5000"
				resp.USDCBalance = "1000.00"
			}
		}
		return resp
	}

	resp.Source = "live_rpc"
	ethHex, err := r.call(ctx, "eth_getBalance", []any{vault.VaultAddress, "latest"})
	if err != nil {
		msg := err.Error()
		resp.RPCError = &msg
		return resp
	}
	if wei, ok := parseHexBigInt(ethHex); ok {
		resp.ETHBalance = formatUnits(wei, 18, 4)
	}

	if usdcAddr, supported := usdcContracts[chainID]; supported {
		addrNoPrefix := strings.TrimPrefix(strings.ToLower(vault.VaultAddress), "0x")
		if len(addrNoPrefix) == 40 {
			callData := "0x70a08231" + strings.Repeat("0", 24) + addrNoPrefix
			usdcHex, err := r.call(ctx, "eth_call", []any{
				map[string]string{"to": usdcAddr, "data": callData},
				"latest",
			})
			if err != nil {
				msg := err.Error()
				resp.RPCError = &msg
				return resp
			}
			if raw, ok := parseHexBigInt(usdcHex); ok {
				resp.USDCBalance = formatUnits(raw, 6, 2)
			}
		}
	}

	return resp
}

func (r *BalanceReader) call(ctx context.Context, method string, params []any) (string, error) {
	bodyBytes, err := json.Marshal(rpcRequest{
		JSONRPC: "2.0",
		Method:  method,
		Params:  params,
		ID:      1,
	})
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.rpcURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	httpResp, err := r.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("rpc request failed: %w", err)
	}
	defer func() { _ = httpResp.Body.Close() }()

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return "", fmt.Errorf("rpc returned HTTP %d", httpResp.StatusCode)
	}

	var parsed rpcResponse
	if err := json.NewDecoder(httpResp.Body).Decode(&parsed); err != nil {
		return "", fmt.Errorf("rpc decode failed: %w", err)
	}
	if parsed.Error != nil {
		return "", fmt.Errorf("rpc error %d: %s", parsed.Error.Code, parsed.Error.Message)
	}
	return parsed.Result, nil
}

func parseHexBigInt(hexStr string) (*big.Int, bool) {
	cleaned := strings.TrimPrefix(strings.TrimSpace(hexStr), "0x")
	cleaned = strings.TrimPrefix(cleaned, "0X")
	if cleaned == "" {
		return big.NewInt(0), true
	}
	v := new(big.Int)
	_, ok := v.SetString(cleaned, 16)
	return v, ok
}

// formatUnits formats an unsigned integer token amount with exact big.Int math
// (never floating-point) to displayDecimals decimal places.
func formatUnits(amount *big.Int, tokenDecimals, displayDecimals int) string {
	if amount == nil || amount.Sign() <= 0 {
		if displayDecimals <= 0 {
			return "0"
		}
		return "0." + strings.Repeat("0", displayDecimals)
	}

	base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(tokenDecimals)), nil)
	whole, rem := new(big.Int).QuoRem(amount, base, new(big.Int))

	if displayDecimals <= 0 {
		return whole.String()
	}

	fracStr := rem.String()
	if len(fracStr) < tokenDecimals {
		fracStr = strings.Repeat("0", tokenDecimals-len(fracStr)) + fracStr
	}
	if displayDecimals <= tokenDecimals {
		fracStr = fracStr[:displayDecimals]
	} else {
		fracStr += strings.Repeat("0", displayDecimals-tokenDecimals)
	}
	return whole.String() + "." + fracStr
}
