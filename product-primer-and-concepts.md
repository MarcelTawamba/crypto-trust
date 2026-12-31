# Crypto Trust — Plain-English Product Primer & Concept Guide

> **Companion Document to:** [`crypto-trust-b2b2c-antigravity-spec.md`](./crypto-trust-b2b2c-antigravity-spec.md)  
> **Purpose:** A jargon-free reference explaining *what* problem Crypto Trust solves, *how* inheritance works end-to-end in the real world, and *why* each technical decision in the Go + React/TS spec exists. Use this to internalize the domain, write `#buildInPublic` LinkedIn posts, talk to attorneys, and craft the flagship project write-up on [`marceltawamba.github.io`](https://marceltawamba.github.io/).

---

## 1. The 30-Second Pitch (Problem, Solution & Wedge)

**Portfolio / LinkedIn `#buildInPublic` Intro (2 sentences):**
> **The Problem:** A paper trust can say who *legally* inherits your crypto, but the blockchain only cares who holds the keys — leaving families either permanently locked out or forced to hide risky seed phrases in a binder.  
> **The Solution:** A white-labeled workflow portal for estate attorneys that guides clients through setting up a non-custodial `2-of-3` vault and generates the legal schedules and recovery playbook — without the law firm or the software ever touching a private key.

**Structured Problem & Wedge:**
> **Problem:** Estate attorneys can legally assign ownership of crypto in a trust, and clients can secure their own funds on hardware wallets — but nothing safely connects the two. Paper trusts can't unlock a blockchain wallet, and writing seed phrases into estate binders creates immediate theft risk.  
> **Wedge:** Sell a white-labeled workflow tool to boutique estate attorneys, CPAs, and RIAs — **Pay-As-You-Go (`$0/mo + $249/active trust`)** or **Firm Pro (`$99/mo + $149/active trust`)** — that guides their clients into a non-custodial `2-of-3` multi-sig vault, verifies every signer cryptographically, and outputs attorney-ready PDF schedules and step-by-step heir recovery guides — with zero custody and zero key exposure.

---

## 2. What "Broken Handoff Between Legal Intent and Technical Recovery" Means

The easiest way to understand this gap is to compare a **traditional bank account** against **self-custodied crypto**.

| Dimension | Bank / Brokerage (Chase, Fidelity) | Self-Custodied Crypto (Ledger, Trezor, Safe) |
| :--- | :--- | :--- |
| **Who enforces the trust?** | The bank's legal/estate department | Nobody — only cryptographic signatures |
| **What happens after death?** | Heir brings death certificate + trust deed; bank transfers control | Blockchain ignores death certificates and notarized trust deeds |
| **Can paper unlock the money?** | **Yes** | **No** |
| **Can someone steal it while you're alive?** | Protected by bank identity checks & fraud controls | **Yes**, if a seed phrase is written in a binder someone reads |

Because there is no bank and no customer support in self-custody, families fall into two bad failure modes:

1. **Failure Mode 1 — Permanently Locked Out:** You keep your seed phrase completely secret. When you pass away, your heir holds a 100% valid, notarized trust saying they legally own your `$500,000` in ETH — and zero technical way to move it. The funds are gone forever.
2. **Failure Mode 2 — Stolen While Alive:** To avoid locking your family out, you write your 24-word seed phrase inside the estate trust binder or hand a copy to your lawyer. Now anyone who opens that binder (or compromises the firm's filing cabinet) can drain the wallet tomorrow — *while you are still alive*.

That gap is the **broken handoff**:
- **Legal intent** = who *has the legal right* to inherit the assets (what estate attorneys handle on paper).
- **Technical recovery** = how your heir *actually moves the funds* safely — without being able to steal them while you're alive, and without needing to be a crypto engineer after you're gone.

Right now, **attorneys stop at the paper** (malpractice insurance and bar ethics rules prevent them from holding client keys) and **wallet makers stop at the hardware** (they don't generate legal trust schedules or fit into a law firm's client workflow). Clients are left improvising in the middle.

---

## 3. End-to-End Real-World Story: Alice, Her Attorney & Her Sister Sarah

Here is how the entire platform works without jargon:

- **Alice (Grantor / Client):** Holds `$500,000` in ETH and USDC and wants her sister **Sarah** to inherit it if anything happens to her.
- **Attorney:** Drafts Alice's revocable living trust and wants a repeatable, zero-liability way to include Alice's crypto without ever touching a key.
- **Sarah (Successor Trustee / Heir):** Smart, trustworthy, not a crypto engineer.

### Step 1 — White-Labeled Invite
Alice's attorney logs into **their own branded portal** (firm logo, firm accent colors), creates *"The Alice Revocable Trust"*, selects the default **Grantor-Majority `2-of-3`** setup, and sends magic-link invites to Alice and Sarah.

### Step 2 — Setting Up the `2-of-3` Vault (Why Nobody Can Cheat)
Think of a **`2-of-3` Safe multi-sig vault** as a digital safe deposit box that requires **any 2 out of 3 keys** to open. In **Model A (Grantor-Majority `2-of-3`)**, the 3 keys are split like this:

| Key | Who Holds It | Where It Lives | Purpose |
| :--- | :--- | :--- | :--- |
| **Key 1** | **Alice** | Her daily hardware wallet (e.g., Ledger) | Everyday control |
| **Key 2** | **Alice** | Her estate backup wallet in a bank safe deposit box | Unlocks legally to Sarah upon Alice's death |
| **Key 3** | **Sarah** | Sarah's hardware wallet (or Passkey in Phase 2) | Her heir key |
| *(Attorney)* | *0 keys* | *—* | *Zero custody, zero liability* |
| *(Crypto Trust)* | *0 keys* | *—* | *Zero custody, zero charter needed* |

Check both safety properties:
- **While Alice is alive:** Alice holds **Key 1 + Key 2 = 2 keys**. She has complete unilateral control to move her own funds whenever she wants. Sarah only holds **Key 3 = 1 key**, so Sarah **cannot move a penny** while Alice is alive. The attorney holds **0 keys**, so there is no collusion risk and no malpractice exposure.
- **When Alice passes away:** Sarah takes the death certificate and trust deed to the bank — which *does* respect legal paper — to unlock Alice's safe deposit box (**Key 2**). Now Sarah has **Key 2 + Key 3 = 2 keys** and can legally move the funds.

*(Note: Crypto Trust never sees Alice's or Sarah's private keys or seed phrases — only the **public** addresses and a quick cryptographic signature proving no one made a typo when setting up the vault.)*

### Step 3 — Generating the 3 Attorney-Ready PDFs
Once the vault is verified and deployed, the portal generates three versioned PDFs and stamps each with a **SHA-256 fingerprint** (a tamper-proof digital seal proving the PDF attached to the trust hasn't been altered later):

1. **Exhibit A — Digital Asset Schedule:** The formal inventory listing the trust name, governing state, `2-of-3` Safe contract address, chain ID, public signer addresses, and any non-vault holdings (like Coinbase accounts or standalone cold wallets). The attorney attaches this directly to the real trust document.
2. **Confidential Letter of Instruction:** A plain-English, step-by-step recovery guide written for Sarah (not engineers) explaining what accounts exist, who to contact, and how to proceed calmly.
3. **Sovereign Recovery Kit:** A platform-independent emergency manual showing Sarah how to recover the funds directly through `app.safe.global` — even if Crypto Trust shuts down years from now.

*(Physical location hints like "Chase Bank Safe Deposit Box #12" are encrypted inside the browser with a passphrase Alice keeps offline in her physical trust binder. Our database never sees the plaintext location.)*

### Step 4 — Annual Check-Ins (Preventing Silent Decay)
Estate plans sit in drawers for 10–30 years. People forget PINs, lose hardware wallets, or upgrade phones. Once a year, the platform sends Alice and Sarah a gentle reminder to perform a **60-second signed check-in** confirming their wallets still work and creating a timestamped compliance record in the firm's audit log.

### Step 5 — What If Crypto Trust Disappears in 3 Years?
Because Alice's vault is a **standard Safe smart account** living on a public blockchain (not a proprietary database), her funds are never locked inside our software. Sarah simply follows the **Sovereign Recovery Kit** inside the trust binder, opens `app.safe.global`, connects Key 2 + Key 3, and moves the funds directly.

---

## 4. Plain-English Architecture Decoder

Every technical component in [`crypto-trust-b2b2c-antigravity-spec.md`](./crypto-trust-b2b2c-antigravity-spec.md) exists to solve one specific real-world risk:

| Technical Term in Spec | Plain-English Translation | Real-World Problem It Solves |
| :--- | :--- | :--- |
| **Safe Smart Account (`2-of-3`)** | A battle-tested blockchain vault that needs 2 out of 3 keys to move money. | Removes single points of failure and avoids writing risky custom smart contracts from scratch. |
| **Grantor-Majority Topology** | Alice holds 2 keys (daily + bank box), Sarah holds 1, attorney holds 0. | Solves attorney malpractice refusal and prevents an heir + advisor from draining funds while Alice is alive. |
| **EIP-191 / SIWE `ecrecover` (in Go)** | Asking each wallet to sign a one-time challenge message and verifying the signature on our Go server. | Proves the signer actually controls the wallet — prevents a single typo in a pasted address from bricking inheritance forever. |
| **Browser Web Crypto `AES-256-GCM`** | Locking physical storage hints (like *"Bank Box #12"*) in Alice's browser *before* sending them to our server. | Defends against the **"$5 wrench attack"** — even if hackers steal our entire database, they cannot see where anyone hides their hardware wallets. |
| **Go Secret-Scanner Middleware** | A bouncer at the front door of our API that blocks anyone who accidentally pastes a seed phrase or private key. | Guarantees our **zero-custody invariant** in code (returning `422` without logging the secret), not just in a marketing promise. |
| **SHA-256 Document Hash** | A unique mathematical fingerprint computed from each generated PDF. | Gives attorneys tamper-evident proof that Exhibit A matches the exact version generated during onboarding. |
| **Append-Only Audit Log** | A write-only history table of every key event (`vault.created`, `signer.verified`, `schedule.exported`). | Gives firms defensible compliance records without storing sensitive secrets. |
| **UPL & Non-Custodial Safe Harbor** | Generating *draft exhibits* for licensed attorneys while holding *0 keys*. | Keeps the company pure B2B SaaS — no need to be a licensed law firm, bank, or regulated custodian. |
| **Chain-Family-Aware Schema** | Designing `vaults` with `chain_family = 'evm' | 'bitcoin'` from day 1. | Lets MVP ship fast on Ethereum/Base while leaving the door open for Bitcoin `2-of-3` descriptors & PSBT later without a rewrite. |

---

## 5. The Business Model & Why B2B2C Works

- **What "Wedge" Means:** Instead of trying to build a bank, a consumer wallet, and a legal firm all at once, a *wedge* is the narrow, high-value entry point you build first to earn trust and distribution.
- **Why Sell to Attorneys / CPAs / RIAs (B2B2C) Instead of Consumers (B2C):**
  - Finding individual crypto holders who are ready to do estate planning *right now* is expensive and slow.
  - One boutique estate law firm already sits on **dozens to hundreds of wealthy families** paying `$3,500–$15,000+` for estate plans and asking *"What do I do with my crypto?"*
  - With **Pay-As-You-Go (`$0/mo + $249/active trust case`)** for occasional crypto clients or **Firm Pro (`$99/mo + $149/active trust case`)** for higher-volume practices, small firms avoid fixed monthly overhead while easily passing the per-case fee through as a technology/onboarding line item.
  - **White-labeling** turns the attorney into the hero (clients see *their law firm's* brand, making the tool sticky and lowering churn).

### Competitive Landscape & Pricing

Why avoid a high fixed monthly fee (`$299/mo`) on day one? Comparing both halves of the market shows why **Pay-As-You-Go** removes small-firm adoption friction:

| Competitor | Category | Typical Pricing | Limitation / Gap |
| :--- | :--- | :--- | :--- |
| **Casa** | Consumer crypto inheritance | `$250/yr` entry (`2-of-3`, 6-mo wait); **`$2,100–$7,500/yr`** legal/white-glove | Consumer-facing (no law-firm white-label); Casa holds a key; death-cert verification locked behind `$7.5k/yr` tier |
| **Unchained** | Consumer collaborative custody | `$250/vault/yr`; thousands/yr for concierge & inheritance packages | Bitcoin-only; consumer-facing; Unchained holds a key |
| **Nunchuk** | Consumer BTC inheritance | `$480/yr` (*Honey Badger*); `$2,100/yr` (*Premier*) | Bitcoin-only; DIY/consumer-facing |
| **WealthCounsel** | B2B attorney drafting | `~$500–$750/mo` flat | Core legal drafting — firms hesitate to stack another heavy monthly SaaS fee for 3–5 crypto cases/year |
| **Vanilla** | B2B advisor estate platform | Starts at `$99/mo` (*Starter*) up to enterprise | Built for advisors/RIAs broadly, not non-custodial multi-sig workflows |
| **EncorEstate Plans** | B2B pay-as-you-go plans | **`$0/mo`** — `$400–$650/plan` | Proves pure pay-as-you-go removes friction for smaller estate practices |

Crypto Trust pairs **EncorEstate-style pay-as-you-go adoption** (`$0/mo + $249/case`) with a **multi-firm white-label portal** that stays **zero-custody** and massively undercuts Casa Private Client (`$7,500/yr`).

---

## 6. Reusable Copy Snippets

**For `marceltawamba.github.io` (Project Card Summary):**
> **Crypto Trust** — A zero-custody B2B2C workflow portal bridging legal estate trusts and `2-of-3` Safe smart-account vaults. Built with **Go (`chi`, `pgx`, `sqlc`, `go-ethereum`)**, **React/TypeScript**, and **browser-side Web Crypto (`AES-256-GCM`)**, it enforces zero key exposure at the API boundary, verifies signers cryptographically via EIP-191, and generates SHA-256-hashed legal schedules with a platform-independent Sovereign Recovery Kit.

**For LinkedIn `#buildInPublic` Kickoff Post:**
> A paper trust can say who *legally* inherits your crypto — but the blockchain only cares who holds the keys.
>
> That leaves families stuck between two bad options:
> 1. Keep keys totally secret → heirs are locked out forever.
> 2. Write seed phrases in a trust binder → theft risk while you're still alive.
>
> I'm building **Crypto Trust** in public — a white-labeled portal for estate attorneys that bridges paper trusts and non-custodial `2-of-3` Safe vaults, where neither the law firm nor the software *ever* touches a private key.
>
> Stack: Go (`chi` + `pgx` + `sqlc` + `go-ethereum`), React/TypeScript, PostgreSQL, and browser-side Web Crypto (`AES-256-GCM`).
>
> Follow along as I break down the architecture, threat model, and trade-offs one milestone at a time. `#buildInPublic` `#Go` `#Web3Security` `#SystemDesign`

**For Explaining It to a Non-Crypto Friend (1 sentence):**
> *"It's the missing bridge between your lawyer's trust document and your crypto wallet — letting your family inherit your coins safely if something happens to you, without ever handing your passwords to your lawyer or a company."*
