# ADR 002: Safe Smart Accounts Over Custom Solidity Contracts

- **Status:** Accepted
- **Date:** 2026-12-31

## Context

Crypto Trust requires non-custodial `2-of-3` (and future `3-of-5`) programmable vaults for EVM estates (Ethereum, Base, Arbitrum). Writing custom inheritance smart contracts introduces smart-contract audit cost, upgrade/bug risk, and permanent vendor lock-in over 10–30 year estate horizons.

## Decision

Deploy standard **Safe v1.4.1** smart accounts via the canonical `SafeProxyFactory` (`createProxyWithNonce`) on EVM networks (starting with **Base Sepolia `84532`** in MVP) with zero custom Solidity contracts.

## Rationale

1. **Battle-tested security:** Safe secures billions in institutional and personal value and has undergone extensive formal audits.
2. **Sovereign Recovery / Zero Lock-In:** Every generated Letter of Instruction points heirs directly to `app.safe.global` — funds remain recoverable even if Crypto Trust ceases to exist.
3. **Future extensibility:** Safe modules (e.g., Delay/Recovery modules for Phase 6 Model C) and Safe Passkeys (WebAuthn / EIP-7212) can be enabled later without replacing the core account standard.

## Consequences

- Zero custom smart-contract audit cost in MVP.
- Platform acts strictly as an orchestration, cryptographic verification, and legal-documentation layer.
