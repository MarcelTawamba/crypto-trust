# ADR 003: Grantor-Majority `2-of-3` Key Topology as MVP Default

- **Status:** Accepted
- **Date:** 2026-12-31

## Context

A naive `2-of-3` estate multi-sig splitting keys across `Grantor + Successor Trustee + Attorney` fails in real-world legal practice:
1. Estate attorneys routinely refuse to hold client signing keys due to malpractice insurance exclusions, bar ethics rules, and firm continuity risk.
2. The Successor Trustee and Attorney together form a `2-of-3` quorum capable of moving funds while the Grantor is still alive.

## Decision

Default every new Trust Case to **Model A: Grantor-Majority `2-of-3`** (`grantor_majority_2_of_3`):
- **Key 1 (`grantor_primary`):** Grantor daily hardware wallet.
- **Key 2 (`grantor_backup`):** Grantor estate backup hardware wallet stored in a bank safe deposit box or estate vault unlocked legally via trust deed + death certificate.
- **Key 3 (`successor_trustee`):** Heir hardware wallet (or Passkey in future tiers).
- **Attorney:** `0` keys. **Crypto Trust:** `0` keys.

Model B (`collaborative_advisor_2_of_3`) remains opt-in for families working with an independent key agent, and Model C (`timelocked_recovery`) is planned for Phase 6.

## Consequences

- Grantor maintains unilateral `2-of-3` control while alive; Successor cannot spend alone.
- Upon death, legal authority unlocks Key 2 to combine with Key 3 (`2-of-3`), cleanly bridging paper trust law and on-chain execution.
- Eliminates custodial licensing requirements and attorney key-holding liability.
