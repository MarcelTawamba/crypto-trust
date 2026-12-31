# ADR 004: Client-Side Web Crypto (`AES-256-GCM`) for Physical Storage Hints

- **Status:** Accepted
- **Date:** 2026-12-31

## Context

In crypto estate workflows, heirs need to know *where* physical hardware wallets and estate backup keys are stored (e.g., `"Chase Bank Safe Deposit Box #12 — Austin Downtown"` or `"Fireproof home safe, upstairs study"`). Storing these hints in plaintext alongside client PII and live wallet addresses creates a high-value breach and physical coercion ("$5 wrench attack") liability.

## Decision

Physical wallet location hints (`vault_signers.encrypted_location_hint`) and sensitive non-vault asset notes (`asset_inventory.encrypted_notes`) are **never** transmitted to or persisted on the backend in plaintext.

Instead, they are encrypted **in the browser** using the native **Web Crypto API**:
- **Cipher:** `AES-256-GCM` (authenticated encryption with random 12-byte IV per encryption).
- **KDF:** `PBKDF2-SHA256` with `>= 600,000` iterations (API validates `>= 100,000` minimum) and a random 16-byte salt per encryption.
- **Passphrase Custody:** Derived from a **Case Recovery Passphrase** stored offline in the physical trust binder and never sent to the server.
- **Envelope Validation:** The Go API validates envelope structure (`v`, `alg`, `kdf`, `iterations`, valid base64 `salt`/`iv`/`ciphertext` lengths) and the global secret-scanner middleware blocks forbidden plaintext keys such as `location_hint`.

## Consequences

- **Positive:** Even a full database dump or subpoena yields zero physical wallet locations. Zero external JavaScript crypto dependencies required.
- **Positive:** Tampered ciphertexts or wrong passphrases fail deterministically at the GCM authentication tag check.
- **Trade-off:** If a family loses the offline Case Recovery Passphrase, the server cannot recover the hint (by design). The Letter of Instruction explicitly guides families to keep the passphrase inside their executed physical trust binder.
