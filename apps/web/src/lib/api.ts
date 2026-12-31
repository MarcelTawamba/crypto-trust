import type {
  AuditLog,
  CreateTrustCaseInput,
  Firm,
  HealthResponse,
  Role,
  TrustCase,
  TrustCaseDetail,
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
  ctx: SandboxContext,
  init?: RequestInit,
): Promise<T> {
  const headers = new Headers(init?.headers);
  if (!headers.has('Accept')) headers.set('Accept', 'application/json');
  if (init?.body && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json');
  }
  headers.set('X-Sandbox-Firm', ctx.firmSlug);
  headers.set('X-Sandbox-Role', ctx.role);

  const res = await fetch(path, { ...init, headers });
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
  async listAuditLogs(ctx: SandboxContext, limit = 50): Promise<AuditLog[]> {
    const res = await request<{ audit_logs: AuditLog[] }>(
      `/api/v1/audit-logs?limit=${limit}`,
      ctx,
    );
    return res.audit_logs;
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
