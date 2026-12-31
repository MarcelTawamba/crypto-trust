// Zero-Custody Invariant:
// None of these types model private keys, BIP-39 mnemonics, xpriv strings,
// or plaintext physical wallet storage locations.

export type Role = 'firm_admin' | 'attorney' | 'client' | 'successor' | 'advisor';
export type InviteRole = 'client' | 'successor' | 'advisor';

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

export const ALLOWED_STATUS_TRANSITIONS: Record<CaseStatus, CaseStatus[]> = {
  draft: ['onboarding', 'archived'],
  onboarding: ['vault_pending', 'archived'],
  vault_pending: ['active', 'onboarding', 'archived'],
  active: ['check_in_due', 'triggered', 'archived'],
  check_in_due: ['active', 'triggered', 'archived'],
  triggered: ['archived'],
  archived: [],
};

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

export interface CaseInvitation {
  id: string;
  firm_id: string;
  trust_case_id: string;
  invited_by_user_id: string | null;
  email: string;
  role: InviteRole;
  expires_at: string;
  accepted_at: string | null;
  created_at: string;
}

export interface InvitationPreview {
  firm_name: string;
  firm_slug: string;
  brand_primary_color: string;
  trust_name: string;
  governing_state: string;
  role: InviteRole;
  email: string;
  expires_at: string;
  accepted_at: string | null;
}

export interface CreateInvitationResponse {
  invitation: CaseInvitation;
  invite_token: string;
  invite_url: string;
}

export interface AcceptInvitationResponse {
  invitation: CaseInvitation;
  trust_case_id: string;
  firm_slug: string;
  role: InviteRole;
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

export interface CreateAssetInventoryInput {
  asset_category: 'exchange_account' | 'hardware_wallet' | 'software_wallet' | 'other';
  institution_or_label: string;
  public_identifier?: string;
  network_hint?: string;
  encrypted_notes?: EncryptedEnvelope | null;
}

export type DocType =
  | 'digital_asset_schedule'
  | 'letter_of_instruction'
  | 'sovereign_recovery_kit';

export interface DocumentRecord {
  id: string;
  firm_id: string;
  trust_case_id: string;
  doc_type: DocType;
  storage_path: string;
  sha256_hash: string;
  version: number;
  generated_by_user_id: string | null;
  generated_at: string;
}

export interface VerifyDocumentResponse {
  document_id: string;
  doc_type: DocType;
  version: number;
  expected_sha256: string;
  actual_sha256: string;
  verified: boolean;
  size_bytes: number;
  checked_at: string;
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
  invitations: CaseInvitation[];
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

export type SignerRole =
  | 'grantor_primary'
  | 'grantor_backup'
  | 'successor_trustee'
  | 'backup_advisor';

export interface SignerChallengeInput {
  signer_role: SignerRole;
  signer_type: 'hardware_wallet' | 'passkey' | 'eoa';
  wallet_address: string;
  hardware_label?: string;
  chain_id?: number;
}

export interface SignerChallengeResponse {
  signer: VaultSigner;
  challenge_message: string;
  nonce: string;
  expires_at: string;
}

export interface DeployVaultInput {
  chain_id: number;
  vault_address: string;
  safe_version: string;
  deployment_tx_hash: string;
  threshold: number;
}

export interface VaultBalanceResponse {
  vault_id: string;
  vault_address: string;
  chain_id: number;
  eth_balance: string;
  usdc_balance: string;
  source: 'live_rpc' | 'sandbox_simulated';
  checked_at: string;
  rpc_error?: string;
}

export interface CheckInChallengeResponse {
  check_in: CheckIn;
  challenge_message: string;
  nonce: string;
  expires_at: string;
  signer_wallet_address: string;
  signer_role: SignerRole;
}

export interface VerifyCheckInResponse {
  check_in: CheckIn;
  next_check_in?: CheckIn;
  case_status: CaseStatus;
}

export interface CheckInSweepResult {
  checked_at: string;
  marked_overdue: number;
  cases_flagged_due: number;
}

export interface BillingPlan {
  id: 'pay_as_you_go' | 'firm_pro';
  name: string;
  monthly_cents: number;
  per_case_cents: number;
  estimated_total_cents: number;
  description: string;
  recommended: boolean;
}

export interface BillingSummaryResponse {
  firm_id: string;
  firm_name: string;
  billing_enabled: boolean;
  mode: 'beta_pilot' | 'stripe_test' | 'stripe_live';
  subscription_status: 'trialing' | 'active' | 'past_due' | 'canceled';
  has_stripe_customer: boolean;
  active_billable_cases: number;
  plans: BillingPlan[];
}

export interface CheckoutSessionResponse {
  checkout_url: string;
  session_id: string;
  plan: string;
}

export interface PortalSessionResponse {
  portal_url: string;
}
