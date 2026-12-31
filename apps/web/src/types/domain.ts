// Zero-Custody Invariant:
// None of these types model private keys, BIP-39 mnemonics, xpriv strings,
// or plaintext physical wallet storage locations.

export type Role = 'firm_admin' | 'attorney' | 'client' | 'successor' | 'advisor';

export type KeyTopology =
  | 'grantor_majority_2_of_3'
  | 'collaborative_advisor_2_of_3'
  | 'timelocked_recovery';

export type CaseStatus =
  | 'draft'
  | 'onboarding'
  | 'vault_pending'
  | 'active'
  | 'check_in_due'
  | 'triggered'
  | 'archived';

export interface EncryptedEnvelope {
  v: number;
  alg: string;
  kdf: string;
  iterations: number;
  salt: string;
  iv: string;
  ciphertext: string;
}

export interface Firm {
  id: string;
  name: string;
  slug: string;
  brand_primary_color: string;
  logo_url: string | null;
  jurisdiction_state: string | null;
  subscription_status: 'trialing' | 'active' | 'past_due' | 'canceled';
  created_at: string;
  updated_at: string;
}

export interface TrustCase {
  id: string;
  firm_id: string;
  client_id: string | null;
  attorney_id: string | null;
  trust_name: string;
  governing_state: string;
  key_topology: KeyTopology;
  status: CaseStatus;
  signer_count: number;
  verified_signers: number;
  vault_address?: string;
  chain_id?: number;
  client_email?: string;
  next_check_in_at?: string;
  created_at: string;
  updated_at: string;
}

export interface Vault {
  id: string;
  firm_id: string;
  trust_case_id: string;
  chain_family: 'evm' | 'bitcoin';
  chain_id: number | null;
  vault_address: string;
  descriptor: string | null;
  safe_version: string | null;
  deployment_tx_hash: string | null;
  threshold: number;
  signer_count: number;
  is_verified: boolean;
  created_at: string;
  updated_at: string;
}

export interface VaultSigner {
  id: string;
  firm_id: string;
  vault_id: string;
  user_id: string | null;
  signer_role: 'grantor_primary' | 'grantor_backup' | 'successor_trustee' | 'backup_advisor';
  signer_type: 'hardware_wallet' | 'passkey' | 'eoa';
  wallet_address: string;
  hardware_label: string | null;
  encrypted_location_hint: EncryptedEnvelope | null;
  verification_signature?: string;
  verified_at: string | null;
  created_at: string;
}

export interface AssetInventoryItem {
  id: string;
  firm_id: string;
  trust_case_id: string;
  asset_category: 'exchange_account' | 'hardware_wallet' | 'software_wallet' | 'other';
  institution_or_label: string;
  public_identifier: string | null;
  network_hint: string | null;
  encrypted_notes: EncryptedEnvelope | null;
  created_at: string;
  updated_at: string;
}

export interface DocumentRecord {
  id: string;
  firm_id: string;
  trust_case_id: string;
  doc_type: 'digital_asset_schedule' | 'letter_of_instruction' | 'sovereign_recovery_kit';
  storage_path: string;
  sha256_hash: string;
  version: number;
  generated_by_user_id: string | null;
  generated_at: string;
}

export interface CheckIn {
  id: string;
  firm_id: string;
  trust_case_id: string;
  vault_signer_id: string;
  due_at: string;
  completed_at: string | null;
  verification_signature?: string;
  status: 'pending' | 'completed' | 'overdue' | 'skipped';
  created_at: string;
}

export interface AuditLog {
  id: string;
  firm_id: string;
  trust_case_id: string | null;
  actor_user_id: string | null;
  action: string;
  metadata: Record<string, unknown>;
  created_at: string;
}

export interface TrustCaseDetail {
  trust_case: TrustCase;
  vaults: Vault[];
  signers: VaultSigner[];
  asset_inventory: AssetInventoryItem[];
  documents: DocumentRecord[];
  check_ins: CheckIn[];
  audit_logs: AuditLog[];
}

export interface CreateTrustCaseInput {
  trust_name: string;
  governing_state: string;
  key_topology: KeyTopology;
  client_email?: string;
  successor_email?: string;
}

export interface HealthResponse {
  status: string;
  mode: 'sandbox' | 'postgres';
  sandbox_auth: boolean;
  zero_custody_guardrail: string;
  platform_keys_held: number;
}
