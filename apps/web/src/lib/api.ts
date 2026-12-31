import type {
  AcceptInvitationResponse,
  AssetInventoryItem,
  AuditLog,
  BillingSummaryResponse,
  CaseStatus,
  CheckIn,
  CheckInChallengeResponse,
  CheckInSweepResult,
  CheckoutSessionResponse,
  CreateAssetInventoryInput,
  CreateInvitationResponse,
  CreateTrustCaseInput,
  DeployVaultInput,
  DocType,
  DocumentRecord,
  EncryptedEnvelope,
  Firm,
  HealthResponse,
  InvitationPreview,
  InviteRole,
  PortalSessionResponse,
  Role,
  SignerChallengeInput,
  SignerChallengeResponse,
  TrustCase,
  TrustCaseDetail,
  Vault,
  VaultBalanceResponse,
  VaultSigner,
  VerifyCheckInResponse,
  VerifyDocumentResponse,
} from '../types/domain';

export interface SandboxContext {
  firmSlug: string;
  role: Role;
}

export class ApiError extends Error {
  status: number;
  code: string;
  body: Record<string, unknown>;

  constructor(status: number, code: string, message: string, body: Record<string, unknown> = {}) {
    super(message);
    this.status = status;
    this.code = code;
    this.body = body;
  }
}

async function request<T>(
  path: string,
  ctx: SandboxContext | null,
  init?: RequestInit,
): Promise<T> {
  const headers = new Headers(init?.headers);
  if (!headers.has('Accept')) headers.set('Accept', 'application/json');
  if (init?.body && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json');
  }
  if (ctx) {
    headers.set('X-Sandbox-Firm', ctx.firmSlug);
    headers.set('X-Sandbox-Role', ctx.role);
  }

  const res = await fetch(path, { ...init, headers });
  if (res.status === 204) {
    return undefined as unknown as T;
  }
  const text = await res.text();
  let json: Record<string, unknown> = {};
  if (text) {
    try {
      json = JSON.parse(text) as Record<string, unknown>;
    } catch {
      json = { message: text };
    }
  }

  if (!res.ok) {
    const code = String(json.code ?? json.error ?? 'request_failed');
    const message = String(json.reason ?? json.message ?? `HTTP ${res.status}`);
    throw new ApiError(res.status, code, message, json);
  }
  return json as unknown as T;
}

export const api = {
  health(ctx: SandboxContext): Promise<HealthResponse> {
    return request<HealthResponse>('/health', ctx);
  },
  async listFirms(ctx: SandboxContext): Promise<Firm[]> {
    const res = await request<{ firms: Firm[] }>('/api/v1/firms', ctx);
    return res.firms;
  },
  async listTrustCases(ctx: SandboxContext): Promise<TrustCase[]> {
    const res = await request<{ trust_cases: TrustCase[] }>('/api/v1/trust-cases', ctx);
    return res.trust_cases;
  },
  getTrustCaseDetail(ctx: SandboxContext, id: string): Promise<TrustCaseDetail> {
    return request<TrustCaseDetail>(`/api/v1/trust-cases/${encodeURIComponent(id)}`, ctx);
  },
  createTrustCase(ctx: SandboxContext, input: CreateTrustCaseInput): Promise<TrustCase> {
    return request<TrustCase>('/api/v1/trust-cases', ctx, {
      method: 'POST',
      body: JSON.stringify(input),
    });
  },
  updateCaseStatus(ctx: SandboxContext, caseId: string, status: CaseStatus): Promise<TrustCase> {
    return request<TrustCase>(`/api/v1/trust-cases/${encodeURIComponent(caseId)}/status`, ctx, {
      method: 'PATCH',
      body: JSON.stringify({ status }),
    });
  },
  createInvitation(
    ctx: SandboxContext,
    caseId: string,
    email: string,
    role: InviteRole,
  ): Promise<CreateInvitationResponse> {
    return request<CreateInvitationResponse>(
      `/api/v1/trust-cases/${encodeURIComponent(caseId)}/invitations`,
      ctx,
      { method: 'POST', body: JSON.stringify({ email, role }) },
    );
  },
  getInvitationPreview(token: string): Promise<InvitationPreview> {
    return request<InvitationPreview>(`/api/v1/invitations/${encodeURIComponent(token)}`, null);
  },
  acceptInvitation(token: string, fullName: string): Promise<AcceptInvitationResponse> {
    return request<AcceptInvitationResponse>(
      `/api/v1/invitations/${encodeURIComponent(token)}/accept`,
      null,
      { method: 'POST', body: JSON.stringify({ full_name: fullName }) },
    );
  },
  addAssetInventory(
    ctx: SandboxContext,
    caseId: string,
    input: CreateAssetInventoryInput,
  ): Promise<AssetInventoryItem> {
    return request<AssetInventoryItem>(
      `/api/v1/trust-cases/${encodeURIComponent(caseId)}/assets`,
      ctx,
      { method: 'POST', body: JSON.stringify(input) },
    );
  },
  deleteAssetInventory(ctx: SandboxContext, caseId: string, assetId: string): Promise<void> {
    return request<void>(
      `/api/v1/trust-cases/${encodeURIComponent(caseId)}/assets/${encodeURIComponent(assetId)}`,
      ctx,
      { method: 'DELETE' },
    );
  },
  updateSignerEncryptedHint(
    ctx: SandboxContext,
    caseId: string,
    signerId: string,
    encryptedLocationHint: EncryptedEnvelope,
  ): Promise<VaultSigner> {
    return request<VaultSigner>(
      `/api/v1/trust-cases/${encodeURIComponent(caseId)}/signers/${encodeURIComponent(signerId)}/encrypted-hint`,
      ctx,
      { method: 'PUT', body: JSON.stringify({ encrypted_location_hint: encryptedLocationHint }) },
    );
  },
  issueSignerChallenge(
    ctx: SandboxContext,
    caseId: string,
    input: SignerChallengeInput,
  ): Promise<SignerChallengeResponse> {
    return request<SignerChallengeResponse>(
      `/api/v1/trust-cases/${encodeURIComponent(caseId)}/signers/challenge`,
      ctx,
      { method: 'POST', body: JSON.stringify(input) },
    );
  },
  verifySignerSignature(
    ctx: SandboxContext,
    caseId: string,
    signerId: string,
    signature: string,
  ): Promise<VaultSigner> {
    return request<VaultSigner>(
      `/api/v1/trust-cases/${encodeURIComponent(caseId)}/signers/${encodeURIComponent(signerId)}/verify`,
      ctx,
      { method: 'POST', body: JSON.stringify({ signature }) },
    );
  },
  deployVault(ctx: SandboxContext, caseId: string, input: DeployVaultInput): Promise<Vault> {
    return request<Vault>(
      `/api/v1/trust-cases/${encodeURIComponent(caseId)}/vaults/deploy`,
      ctx,
      { method: 'POST', body: JSON.stringify(input) },
    );
  },
  getVaultBalance(
    ctx: SandboxContext,
    caseId: string,
    vaultId: string,
  ): Promise<VaultBalanceResponse> {
    return request<VaultBalanceResponse>(
      `/api/v1/trust-cases/${encodeURIComponent(caseId)}/vaults/${encodeURIComponent(vaultId)}/balance`,
      ctx,
    );
  },
  generateDocument(
    ctx: SandboxContext,
    caseId: string,
    docType: DocType,
  ): Promise<DocumentRecord> {
    return request<DocumentRecord>(
      `/api/v1/trust-cases/${encodeURIComponent(caseId)}/documents/generate`,
      ctx,
      { method: 'POST', body: JSON.stringify({ doc_type: docType }) },
    );
  },
  verifyDocument(
    ctx: SandboxContext,
    caseId: string,
    docId: string,
  ): Promise<VerifyDocumentResponse> {
    return request<VerifyDocumentResponse>(
      `/api/v1/trust-cases/${encodeURIComponent(caseId)}/documents/${encodeURIComponent(docId)}/verify`,
      ctx,
    );
  },
  async downloadDocument(
    ctx: SandboxContext,
    caseId: string,
    docId: string,
    fallbackFilename: string,
  ): Promise<void> {
    const res = await fetch(
      `/api/v1/trust-cases/${encodeURIComponent(caseId)}/documents/${encodeURIComponent(docId)}/download`,
      {
        headers: {
          'X-Sandbox-Firm': ctx.firmSlug,
          'X-Sandbox-Role': ctx.role,
        },
      },
    );
    if (!res.ok) {
      throw new ApiError(res.status, 'download_failed', `Download failed (HTTP ${res.status})`);
    }
    const blob = await res.blob();
    const disposition = res.headers.get('Content-Disposition') ?? '';
    const match = disposition.match(/filename="([^"]+)"/);
    const filename = match ? match[1] : fallbackFilename;

    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = filename;
    document.body.appendChild(a);
    a.click();
    a.remove();
    URL.revokeObjectURL(url);
  },
  async listAuditLogs(ctx: SandboxContext, limit = 50): Promise<AuditLog[]> {
    const res = await request<{ audit_logs: AuditLog[] }>(
      `/api/v1/audit-logs?limit=${limit}`,
      ctx,
    );
    return res.audit_logs;
  },
  async exportAuditLogs(
    ctx: SandboxContext,
    format: 'csv' | 'json',
    caseId?: string,
  ): Promise<{ filename: string; sha256: string }> {
    const qs = new URLSearchParams({ format, limit: '500' });
    if (caseId) qs.set('case_id', caseId);
    const res = await fetch(`/api/v1/audit-logs/export?${qs.toString()}`, {
      headers: {
        'X-Sandbox-Firm': ctx.firmSlug,
        'X-Sandbox-Role': ctx.role,
      },
    });
    if (!res.ok) {
      let code = 'export_failed';
      let message = `Export failed (HTTP ${res.status})`;
      try {
        const j = (await res.json()) as Record<string, unknown>;
        if (j.error) code = String(j.error);
        if (j.message) message = String(j.message);
      } catch {
        // keep default message
      }
      throw new ApiError(res.status, code, message);
    }
    const sha256 = res.headers.get('X-Export-SHA256') ?? '';
    const disposition = res.headers.get('Content-Disposition') ?? '';
    const match = disposition.match(/filename="([^"]+)"/);
    const filename = match ? match[1] : `crypto-trust-audit.${format}`;
    const blob = await res.blob();

    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = filename;
    document.body.appendChild(a);
    a.click();
    a.remove();
    URL.revokeObjectURL(url);
    return { filename, sha256 };
  },
  scheduleCheckIn(
    ctx: SandboxContext,
    caseId: string,
    vaultSignerId: string,
    dueAt?: string,
  ): Promise<CheckIn> {
    return request<CheckIn>(
      `/api/v1/trust-cases/${encodeURIComponent(caseId)}/check-ins`,
      ctx,
      {
        method: 'POST',
        body: JSON.stringify({
          vault_signer_id: vaultSignerId,
          ...(dueAt ? { due_at: dueAt } : {}),
        }),
      },
    );
  },
  issueCheckInChallenge(
    ctx: SandboxContext,
    caseId: string,
    checkInId: string,
  ): Promise<CheckInChallengeResponse> {
    return request<CheckInChallengeResponse>(
      `/api/v1/trust-cases/${encodeURIComponent(caseId)}/check-ins/${encodeURIComponent(checkInId)}/challenge`,
      ctx,
      { method: 'POST' },
    );
  },
  verifyCheckIn(
    ctx: SandboxContext,
    caseId: string,
    checkInId: string,
    signature: string,
  ): Promise<VerifyCheckInResponse> {
    return request<VerifyCheckInResponse>(
      `/api/v1/trust-cases/${encodeURIComponent(caseId)}/check-ins/${encodeURIComponent(checkInId)}/verify`,
      ctx,
      { method: 'POST', body: JSON.stringify({ signature }) },
    );
  },
  skipCheckIn(ctx: SandboxContext, caseId: string, checkInId: string): Promise<CheckIn> {
    return request<CheckIn>(
      `/api/v1/trust-cases/${encodeURIComponent(caseId)}/check-ins/${encodeURIComponent(checkInId)}/skip`,
      ctx,
      { method: 'POST' },
    );
  },
  sweepOverdueCheckIns(ctx: SandboxContext): Promise<CheckInSweepResult> {
    return request<CheckInSweepResult>('/api/v1/check-ins/sweep', ctx, { method: 'POST' });
  },
  getBillingSummary(ctx: SandboxContext): Promise<BillingSummaryResponse> {
    return request<BillingSummaryResponse>('/api/v1/billing/summary', ctx);
  },
  createCheckoutSession(
    ctx: SandboxContext,
    plan: 'pay_as_you_go' | 'firm_pro',
  ): Promise<CheckoutSessionResponse> {
    return request<CheckoutSessionResponse>('/api/v1/billing/checkout-session', ctx, {
      method: 'POST',
      body: JSON.stringify({ plan }),
    });
  },
  createBillingPortalSession(ctx: SandboxContext): Promise<PortalSessionResponse> {
    return request<PortalSessionResponse>('/api/v1/billing/portal-session', ctx, {
      method: 'POST',
    });
  },
  testGuardrailScan(
    ctx: SandboxContext,
    rawJson: string,
  ): Promise<{ status: string; code: string; message: string }> {
    return request('/api/v1/guardrails/test-scan', ctx, {
      method: 'POST',
      body: rawJson,
    });
  },
};
