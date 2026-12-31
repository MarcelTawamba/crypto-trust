import { useCallback, useEffect, useMemo, useState } from 'react';
import {
  Activity,
  Building2,
  CreditCard,
  Download,
  FileCheck2,
  FolderKanban,
  Layers,
  Plus,
  Search,
  ShieldCheck,
  Terminal,
} from 'lucide-react';
import { ApiError, api } from './lib/api';
import { useTheme } from './lib/theme';
import type {
  AcceptInvitationResponse,
  AuditLog,
  CreateTrustCaseInput,
  Firm,
  HealthResponse,
  Role,
  TrustCase,
  TrustCaseDetail,
} from './types/domain';
import { StatusBadge, chainLabel, formatTopology, shortenHex } from './components/StatusBadge';
import { TrustCaseDrawer } from './components/TrustCaseDrawer';
import { NewTrustCaseModal } from './components/NewTrustCaseModal';
import { GuardrailLab } from './components/GuardrailLab';
import { ArchitectureView } from './components/ArchitectureView';
import { BillingView } from './components/BillingView';
import { InviteAcceptView } from './components/InviteAcceptView';
import { ThemeToggle } from './components/ThemeToggle';

type Tab = 'cases' | 'guardrails' | 'audit' | 'billing' | 'architecture';

function extractInviteToken(pathname: string): string | null {
  const m = pathname.match(/^\/invite\/([^/]+)\/?$/);
  return m ? decodeURIComponent(m[1]) : null;
}

export default function App() {
  const { theme, toggleTheme } = useTheme();
  const [inviteToken, setInviteToken] = useState<string | null>(() =>
    extractInviteToken(window.location.pathname),
  );
  const [tab, setTab] = useState<Tab>('cases');
  const [firms, setFirms] = useState<Firm[]>([]);
  const [firmSlug, setFirmSlug] = useState('apex-estate-counsel');
  const [role, setRole] = useState<Role>('attorney');
  const [health, setHealth] = useState<HealthResponse | null>(null);

  const [cases, setCases] = useState<TrustCase[]>([]);
  const [auditLogs, setAuditLogs] = useState<AuditLog[]>([]);
  const [search, setSearch] = useState('');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [selectedDetail, setSelectedDetail] = useState<TrustCaseDetail | null>(null);
  const [drawerLoading, setDrawerLoading] = useState(false);
  const [newModalOpen, setNewModalOpen] = useState(false);
  const [exportStatus, setExportStatus] = useState<{ ok: boolean; msg: string } | null>(null);
  const [exportBusy, setExportBusy] = useState<'csv' | 'json' | null>(null);

  const ctx = useMemo(() => ({ firmSlug, role }), [firmSlug, role]);
  const currentFirm = useMemo(
    () => firms.find((f) => f.slug === firmSlug) ?? firms[0] ?? null,
    [firms, firmSlug],
  );

  useEffect(() => {
    const onPop = () => setInviteToken(extractInviteToken(window.location.pathname));
    window.addEventListener('popstate', onPop);
    return () => window.removeEventListener('popstate', onPop);
  }, []);

  const navigateToInvite = (token: string) => {
    window.history.pushState({}, '', `/invite/${encodeURIComponent(token)}`);
    setInviteToken(token);
  };

  const exitInvite = (accepted?: AcceptInvitationResponse) => {
    window.history.pushState({}, '', '/');
    setInviteToken(null);
    setSelectedDetail(null);
    if (accepted) {
      setFirmSlug(accepted.firm_slug);
      setRole(accepted.role);
    }
  };

  useEffect(() => {
    if (inviteToken) return;
    const color = currentFirm?.brand_primary_color ?? '#0f766e';
    document.documentElement.style.setProperty('--firm-primary', color);
  }, [currentFirm, inviteToken]);

  const loadWorkspace = useCallback(async () => {
    if (inviteToken) return;
    setLoading(true);
    setError(null);
    try {
      const [h, fList, tcList] = await Promise.all([
        api.health(ctx),
        api.listFirms(ctx),
        api.listTrustCases(ctx),
      ]);
      setHealth(h);
      setFirms(fList);
      setCases(tcList);

      if (role === 'attorney' || role === 'firm_admin') {
        const logs = await api.listAuditLogs(ctx, 50);
        setAuditLogs(logs);
      } else {
        setAuditLogs([]);
      }
    } catch (err) {
      if (err instanceof ApiError) {
        setError(`${err.code}: ${err.message}`);
      } else {
        setError('Unable to reach Go API at /api/v1. Start it with `make dev-api`.');
      }
    } finally {
      setLoading(false);
    }
  }, [ctx, role, inviteToken]);

  useEffect(() => {
    void loadWorkspace();
  }, [loadWorkspace]);

  const openCase = async (caseId: string) => {
    setDrawerLoading(true);
    setSelectedDetail(null);
    try {
      const detail = await api.getTrustCaseDetail(ctx, caseId);
      setSelectedDetail(detail);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load case detail');
    } finally {
      setDrawerLoading(false);
    }
  };

  const refreshCase = async (caseId: string) => {
    const [detail] = await Promise.all([
      api.getTrustCaseDetail(ctx, caseId),
      loadWorkspace(),
    ]);
    setSelectedDetail(detail);
  };

  const handleCreateCase = async (input: CreateTrustCaseInput) => {
    await api.createTrustCase(ctx, input);
    await loadWorkspace();
  };

  const filteredCases = useMemo(() => {
    const q = search.trim().toLowerCase();
    if (!q) return cases;
    return cases.filter(
      (c) =>
        c.trust_name.toLowerCase().includes(q) ||
        c.governing_state.toLowerCase().includes(q) ||
        c.status.toLowerCase().includes(q),
    );
  }, [cases, search]);

  if (inviteToken) {
    return (
      <InviteAcceptView
        token={inviteToken}
        theme={theme}
        onToggleTheme={toggleTheme}
        onExit={exitInvite}
      />
    );
  }

  const activeCount = cases.filter((c) => c.status === 'active').length;
  const verifiedVaultCount = cases.filter((c) => c.verified_signers >= 3 && !!c.vault_address).length;
  const nextCheckIn = cases
    .map((c) => c.next_check_in_at)
    .filter((d): d is string => !!d)
    .sort()[0];

  const navItems: { id: Tab; label: string; icon: typeof FolderKanban }[] = [
    { id: 'cases', label: 'Trust Cases', icon: FolderKanban },
    { id: 'guardrails', label: 'Guardrail Lab', icon: Terminal },
    { id: 'audit', label: 'Audit Trail', icon: Activity },
    { id: 'billing', label: 'Billing', icon: CreditCard },
    { id: 'architecture', label: 'Architecture', icon: Layers },
  ];

  const handleExportAudit = async (format: 'csv' | 'json') => {
    setExportBusy(format);
    setExportStatus(null);
    try {
      const res = await api.exportAuditLogs(ctx, format);
      setExportStatus({
        ok: true,
        msg: `Downloaded ${res.filename} · SHA-256: ${res.sha256.slice(0, 16)}…${res.sha256.slice(-8)}`,
      });
      const logs = await api.listAuditLogs(ctx, 50);
      setAuditLogs(logs);
    } catch (err) {
      setExportStatus({
        ok: false,
        msg: err instanceof ApiError ? `${err.code}: ${err.message}` : 'Audit export failed.',
      });
    } finally {
      setExportBusy(null);
    }
  };

  return (
    <div className="min-h-screen flex bg-slate-50 dark:bg-slate-950 transition-colors">
      {/* Sidebar */}
      <aside className="hidden w-64 shrink-0 flex-col border-r border-slate-200 bg-white dark:border-slate-800 dark:bg-slate-900 lg:flex">
        <div className="border-b border-slate-200 px-5 py-5 dark:border-slate-800">
          <div className="flex items-center gap-2.5">
            <div
              style={{ backgroundColor: 'var(--firm-primary)' }}
              className="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl text-white shadow-sm"
            >
              <ShieldCheck className="h-5 w-5" />
            </div>
            <div className="min-w-0">
              <div className="truncate text-sm font-semibold text-slate-900 dark:text-slate-100">
                {currentFirm?.name ?? 'Crypto Trust'}
              </div>
              <div className="text-[11px] font-medium text-slate-500 dark:text-slate-400">
                Zero-Custody Estate Portal
              </div>
            </div>
          </div>
        </div>

        <nav className="flex-1 space-y-1 p-3">
          {navItems.map((item) => {
            const Icon = item.icon;
            const active = tab === item.id;
            return (
              <button
                key={item.id}
                type="button"
                onClick={() => setTab(item.id)}
                className={`flex w-full items-center gap-2.5 rounded-lg px-3 py-2 text-sm font-medium transition ${
                  active
                    ? 'bg-brand-soft text-brand'
                    : 'text-slate-600 hover:bg-slate-100 hover:text-slate-900 dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-slate-100'
                }`}
              >
                <Icon className="h-4 w-4" />
                {item.label}
              </button>
            );
          })}
        </nav>

        {/* Sandbox Tenant Switcher */}
        <div className="border-t border-slate-200 p-4 space-y-3 bg-slate-50/70 dark:border-slate-800 dark:bg-slate-950/60">
          <div className="flex items-center gap-1.5 text-[11px] font-semibold uppercase tracking-wide text-slate-500 dark:text-slate-400">
            <Building2 className="h-3.5 w-3.5" />
            Sandbox Tenant Switcher
          </div>
          <select
            aria-label="Select sandbox law firm"
            value={firmSlug}
            onChange={(e) => {
              setSelectedDetail(null);
              setFirmSlug(e.target.value);
            }}
            className="w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs font-medium text-slate-800 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
          >
            {firms.length === 0 ? (
              <option value="apex-estate-counsel">Apex Estate Counsel LLP</option>
            ) : (
              firms.map((f) => (
                <option key={f.id} value={f.slug}>
                  {f.name} ({f.jurisdiction_state ?? 'US'})
                </option>
              ))
            )}
          </select>
          <select
            aria-label="Select sandbox role"
            value={role}
            onChange={(e) => setRole(e.target.value as Role)}
            className="w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs text-slate-700 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200"
          >
            <option value="attorney">Role: Attorney</option>
            <option value="firm_admin">Role: Firm Admin</option>
            <option value="client">Role: Client (read-only cases)</option>
            <option value="successor">Role: Successor Trustee</option>
            <option value="advisor">Role: Backup Advisor</option>
          </select>
          <div className="text-[11px] text-slate-500 dark:text-slate-400">
            Mode:{' '}
            <span className="font-mono font-medium text-slate-700 dark:text-slate-200">
              {health?.mode ?? 'connecting…'}
            </span>
          </div>
        </div>
      </aside>

      {/* Main Content */}
      <div className="flex min-w-0 flex-1 flex-col">
        {/* Legal / Sandbox Banner */}
        <div className="border-b border-brand-soft bg-brand-soft px-4 py-2 text-xs text-slate-700 dark:text-slate-200 sm:px-6">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <span>
              <strong>Zero-Custody Invariant Active:</strong> Draft software workflow tool only —
              not legal, tax, or investment advice. Zero private keys or seed phrases are ever
              stored.
            </span>
            <span className="inline-flex items-center gap-1 rounded-full bg-white px-2.5 py-0.5 text-[11px] font-medium text-brand border border-brand-soft dark:bg-slate-900">
              Platform keys held: 0
            </span>
          </div>
        </div>

        {/* Header */}
        <header className="flex flex-wrap items-center justify-between gap-4 border-b border-slate-200 bg-white px-4 py-4 dark:border-slate-800 dark:bg-slate-900 sm:px-6">
          <div className="min-w-0">
            <h1 className="text-xl font-semibold text-slate-900 dark:text-slate-100">
              {tab === 'cases' && 'Trust Cases'}
              {tab === 'guardrails' && 'Guardrail Lab'}
              {tab === 'audit' && 'Audit Trail'}
              {tab === 'billing' && 'Billing & Plans'}
              {tab === 'architecture' && 'Architecture & Security'}
            </h1>
            <p className="text-xs text-slate-500 dark:text-slate-400">
              {currentFirm
                ? `${currentFirm.name} · Governing default: ${currentFirm.jurisdiction_state ?? 'US'}`
                : 'Loading firm workspace…'}
            </p>
          </div>

          <div className="flex flex-wrap items-center gap-2">
            <div className="flex gap-1 lg:hidden">
              {navItems.map((item) => (
                <button
                  key={item.id}
                  type="button"
                  onClick={() => setTab(item.id)}
                  className={`rounded-lg px-2.5 py-1.5 text-xs font-medium ${
                    tab === item.id
                      ? 'bg-brand-soft text-brand'
                      : 'text-slate-600 dark:text-slate-400'
                  }`}
                >
                  {item.label}
                </button>
              ))}
            </div>
            <ThemeToggle theme={theme} onToggle={toggleTheme} />
            {(role === 'attorney' || role === 'firm_admin') && tab === 'cases' && (
              <button
                type="button"
                onClick={() => setNewModalOpen(true)}
                style={{ backgroundColor: 'var(--firm-primary)' }}
                className="inline-flex items-center gap-1.5 rounded-lg px-4 py-2 text-sm font-medium text-white shadow-sm hover:opacity-90"
              >
                <Plus className="h-4 w-4" />
                New Trust Case
              </button>
            )}
          </div>
        </header>

        <main className="flex-1 p-4 sm:p-6 max-w-6xl w-full mx-auto space-y-6">
          {error && (
            <div className="rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-800 dark:border-rose-800/70 dark:bg-rose-950/60 dark:text-rose-200">
              {error}
            </div>
          )}

          {tab === 'cases' && (
            <>
              <div className="grid grid-cols-2 gap-4 lg:grid-cols-4">
                <div className="rounded-2xl border border-slate-200 bg-white p-4 dark:border-slate-800 dark:bg-slate-900">
                  <div className="text-xs font-medium text-slate-500 dark:text-slate-400">
                    Firm Trust Cases
                  </div>
                  <div className="mt-1.5 text-2xl font-semibold text-slate-900 dark:text-slate-100">
                    {cases.length}
                  </div>
                  <div className="mt-1 text-xs text-slate-500 dark:text-slate-400">
                    {activeCount} active
                  </div>
                </div>
                <div className="rounded-2xl border border-slate-200 bg-white p-4 dark:border-slate-800 dark:bg-slate-900">
                  <div className="text-xs font-medium text-slate-500 dark:text-slate-400">
                    Verified 2-of-3 Vaults
                  </div>
                  <div className="mt-1.5 text-2xl font-semibold text-slate-900 dark:text-slate-100">
                    {verifiedVaultCount}
                  </div>
                  <div className="mt-1 text-xs text-slate-500 dark:text-slate-400">
                    Safe smart accounts
                  </div>
                </div>
                <div className="rounded-2xl border border-slate-200 bg-white p-4 dark:border-slate-800 dark:bg-slate-900">
                  <div className="text-xs font-medium text-slate-500 dark:text-slate-400">
                    Keys Held by Platform
                  </div>
                  <div className="mt-1.5 text-2xl font-semibold text-emerald-700 dark:text-emerald-400">
                    0
                  </div>
                  <div className="mt-1 text-xs text-emerald-700 dark:text-emerald-400">
                    Zero-custody invariant
                  </div>
                </div>
                <div className="rounded-2xl border border-slate-200 bg-white p-4 dark:border-slate-800 dark:bg-slate-900">
                  <div className="text-xs font-medium text-slate-500 dark:text-slate-400">
                    Next Check-In
                  </div>
                  <div className="mt-1.5 text-lg font-semibold text-slate-900 dark:text-slate-100">
                    {nextCheckIn ? new Date(nextCheckIn).toLocaleDateString() : '—'}
                  </div>
                  <div className="mt-1 text-xs text-slate-500 dark:text-slate-400">
                    Annual wallet readiness
                  </div>
                </div>
              </div>

              <section className="rounded-2xl border border-slate-200 bg-white overflow-hidden dark:border-slate-800 dark:bg-slate-900">
                <div className="flex flex-wrap items-center justify-between gap-3 border-b border-slate-200 px-5 py-3.5 dark:border-slate-800">
                  <h2 className="text-sm font-semibold text-slate-900 dark:text-slate-100">
                    Tenant-Scoped Trust Cases
                  </h2>
                  <div className="relative w-full sm:w-64">
                    <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400 dark:text-slate-500" />
                    <input
                      value={search}
                      onChange={(e) => setSearch(e.target.value)}
                      placeholder="Filter trusts, state, status…"
                      className="w-full rounded-lg border border-slate-200 bg-slate-50 py-1.5 pl-9 pr-3 text-xs text-slate-900 focus:border-slate-400 focus:bg-white focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100 dark:placeholder-slate-500 dark:focus:border-slate-500 dark:focus:bg-slate-900"
                    />
                  </div>
                </div>

                {loading ? (
                  <div className="p-6 text-sm text-slate-500 dark:text-slate-400">
                    Loading trust cases…
                  </div>
                ) : filteredCases.length === 0 ? (
                  <div className="p-10 text-center">
                    <FileCheck2 className="mx-auto h-8 w-8 text-slate-300 dark:text-slate-700" />
                    <p className="mt-2 text-sm font-medium text-slate-700 dark:text-slate-300">
                      No trust cases found
                    </p>
                    <p className="mt-1 text-xs text-slate-500 dark:text-slate-400">
                      Create a new trust case to start onboarding a client and successor trustee.
                    </p>
                  </div>
                ) : (
                  <div className="overflow-x-auto">
                    <table className="w-full text-left text-sm">
                      <thead className="bg-slate-50 text-[11px] font-semibold uppercase tracking-wide text-slate-500 border-b border-slate-200 dark:border-slate-800 dark:bg-slate-950/60 dark:text-slate-400">
                        <tr>
                          <th className="px-5 py-3">Trust Name</th>
                          <th className="px-4 py-3">State</th>
                          <th className="px-4 py-3">Topology</th>
                          <th className="px-4 py-3">Vault</th>
                          <th className="px-4 py-3">Signers</th>
                          <th className="px-4 py-3">Status</th>
                        </tr>
                      </thead>
                      <tbody className="divide-y divide-slate-100 dark:divide-slate-800">
                        {filteredCases.map((tc) => (
                          <tr
                            key={tc.id}
                            onClick={() => void openCase(tc.id)}
                            className="cursor-pointer transition hover:bg-slate-50 dark:hover:bg-slate-800/60"
                          >
                            <td className="px-5 py-3.5">
                              <div className="font-medium text-slate-900 dark:text-slate-100">
                                {tc.trust_name}
                              </div>
                              {tc.client_email && (
                                <div className="text-xs text-slate-500 dark:text-slate-400">
                                  {tc.client_email}
                                </div>
                              )}
                            </td>
                            <td className="px-4 py-3.5 text-xs font-medium text-slate-700 dark:text-slate-300">
                              {tc.governing_state}
                            </td>
                            <td className="px-4 py-3.5 text-xs text-slate-600 whitespace-nowrap dark:text-slate-300">
                              {formatTopology(tc.key_topology)}
                            </td>
                            <td className="px-4 py-3.5">
                              {tc.vault_address ? (
                                <div>
                                  <div className="font-mono text-xs text-slate-800 dark:text-slate-200">
                                    {shortenHex(tc.vault_address)}
                                  </div>
                                  <div className="text-[11px] text-slate-500 dark:text-slate-400">
                                    {chainLabel(tc.chain_id)}
                                  </div>
                                </div>
                              ) : (
                                <span className="text-xs text-slate-400 dark:text-slate-500">
                                  Pending
                                </span>
                              )}
                            </td>
                            <td className="px-4 py-3.5 text-xs font-medium text-slate-700 dark:text-slate-300">
                              {tc.verified_signers}/{tc.signer_count} verified
                            </td>
                            <td className="px-4 py-3.5">
                              <StatusBadge status={tc.status} />
                            </td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                )}
              </section>
            </>
          )}

          {tab === 'guardrails' && <GuardrailLab ctx={ctx} />}

          {tab === 'audit' && (
            <section className="rounded-2xl border border-slate-200 bg-white overflow-hidden dark:border-slate-800 dark:bg-slate-900">
              <div className="flex flex-wrap items-center justify-between gap-3 border-b border-slate-200 px-5 py-3.5 dark:border-slate-800">
                <div>
                  <h2 className="text-sm font-semibold text-slate-900 dark:text-slate-100">
                    Append-Only Firm Audit Trail
                  </h2>
                  <p className="text-xs text-slate-500 dark:text-slate-400">
                    Protected by PostgreSQL trigger <code>trg_audit_logs_immutable</code>. Never
                    logs secrets or request bodies.
                  </p>
                </div>
                {(role === 'attorney' || role === 'firm_admin') && (
                  <div className="flex items-center gap-2">
                    <button
                      type="button"
                      disabled={exportBusy !== null}
                      onClick={() => void handleExportAudit('csv')}
                      className="inline-flex items-center gap-1.5 rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50 disabled:opacity-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
                    >
                      <Download className="h-3.5 w-3.5" />
                      {exportBusy === 'csv' ? 'Exporting…' : 'Export CSV'}
                    </button>
                    <button
                      type="button"
                      disabled={exportBusy !== null}
                      onClick={() => void handleExportAudit('json')}
                      className="inline-flex items-center gap-1.5 rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50 disabled:opacity-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
                    >
                      <Download className="h-3.5 w-3.5" />
                      {exportBusy === 'json' ? 'Exporting…' : 'Export JSON'}
                    </button>
                  </div>
                )}
              </div>
              {exportStatus && (
                <div
                  className={`border-b px-5 py-2.5 text-xs font-mono ${
                    exportStatus.ok
                      ? 'border-emerald-200 bg-emerald-50 text-emerald-800 dark:border-emerald-800/70 dark:bg-emerald-950/50 dark:text-emerald-200'
                      : 'border-rose-200 bg-rose-50 text-rose-800 dark:border-rose-800/70 dark:bg-rose-950/50 dark:text-rose-200'
                  }`}
                >
                  {exportStatus.msg}
                </div>
              )}
              {role !== 'attorney' && role !== 'firm_admin' ? (
                <div className="p-6 text-sm text-slate-600 dark:text-slate-400">
                  Switch role to <strong>Attorney</strong> or <strong>Firm Admin</strong> to view
                  firm audit logs (RBAC enforced server-side with HTTP 403).
                </div>
              ) : auditLogs.length === 0 ? (
                <div className="p-6 text-sm text-slate-500 dark:text-slate-400">
                  No audit events yet.
                </div>
              ) : (
                <div className="overflow-x-auto">
                  <table className="w-full text-left text-xs">
                    <thead className="bg-slate-50 uppercase tracking-wide text-slate-500 border-b border-slate-200 dark:border-slate-800 dark:bg-slate-950/60 dark:text-slate-400">
                      <tr>
                        <th className="px-5 py-3">Timestamp</th>
                        <th className="px-4 py-3">Action</th>
                        <th className="px-4 py-3">Metadata</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-100 dark:divide-slate-800">
                      {auditLogs.map((l) => (
                        <tr key={l.id}>
                          <td className="px-5 py-3 whitespace-nowrap text-slate-500 dark:text-slate-400">
                            {new Date(l.created_at).toLocaleString()}
                          </td>
                          <td className="px-4 py-3 font-mono font-medium text-slate-900 dark:text-slate-100">
                            {l.action}
                          </td>
                          <td className="px-4 py-3 font-mono text-slate-600 dark:text-slate-300 break-all max-w-md">
                            {JSON.stringify(l.metadata)}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
            </section>
          )}

          {tab === 'billing' && <BillingView ctx={ctx} />}

          {tab === 'architecture' && <ArchitectureView />}
        </main>
      </div>

      <TrustCaseDrawer
        ctx={ctx}
        detail={selectedDetail}
        loading={drawerLoading}
        onClose={() => {
          setSelectedDetail(null);
          setDrawerLoading(false);
        }}
        onRefresh={refreshCase}
        onPreviewInvite={navigateToInvite}
      />
      <NewTrustCaseModal
        open={newModalOpen}
        onClose={() => setNewModalOpen(false)}
        onCreate={handleCreateCase}
      />
    </div>
  );
}
