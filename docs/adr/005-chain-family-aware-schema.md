# ADR 005: Chain-Family-Aware Vault Schema (EVM First, Bitcoin Ready)

- **Status:** Accepted
- **Date:** 2026-12-31

## Context

HNW self-custody crypto estates hold both EVM assets (ETH, USDC, ERC-20s on Ethereum/Base/Arbitrum) and native Bitcoin. Shipping Bitcoin `2-of-3` descriptors and PSBT coordination alongside EVM Safe vaults in MVP would double initial scope, yet ignoring Bitcoin in the schema would force destructive migrations later.

## Decision

Model `vaults` with explicit chain-family awareness from day 1:
- `chain_family`: `'evm' | 'bitcoin'` (default `'evm'`).
- `chain_id`: nullable `INTEGER` (populated for EVM networks such as `1`, `8453`, `84532`, `42161`; `NULL` for Bitcoin).
- `vault_address`: Safe contract address for EVM, primary receive address for Bitcoin.
- `descriptor`: nullable `TEXT` reserved for Phase 6 Bitcoin output descriptors (`wsh(sortedmulti(2,...))` / Taproot Miniscript).

## Consequences

- MVP ships fast with battle-tested Safe v1.4.1 smart accounts on Base Sepolia / Base / Ethereum.
- Phase 6 Bitcoin descriptor + PSBT support slots directly into `vaults` without altering existing EVM rows or foreign keys.
