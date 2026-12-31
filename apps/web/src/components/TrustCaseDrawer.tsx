import { useEffect, useState } from 'react';
import type { FormEvent } from 'react';
import {
  CheckCircle2,
  Clock,
  Copy,
  Download,
  ExternalLink,
  Eye,
  EyeOff,
  FileText,
  KeyRound,
  Lock,
  Mail,
  Plus,
  RefreshCw,
  ShieldAlert,
  ShieldCheck,
  Trash2,
  Unlock,
  Wallet,
  X,
} from 'lucide-react';
import { ApiError, api } from '../lib/api';
import type { SandboxContext } from '../lib/api';
import {
  createSandboxSigner,
  getSessionSandboxSigner,
  signWithInjectedWallet,
} from '../lib/safeWizard';
import { decryptHint, encryptHint } from '../lib/webCrypto';
import { ALLOWED_STATUS_TRANSITIONS } from '../types/domain';
import type {
  CaseStatus,
  CreateInvitationResponse,
  DocType,
  EncryptedEnvelope,
  InviteRole,
  TrustCaseDetail,
  VaultBalanceResponse,
  VerifyDocumentResponse,
} from '../types/domain';
import { StatusBadge, chainLabel, formatTopology, shortenHex } from './StatusBadge';
import { SafeVaultWizard } from './SafeVaultWizard';

interface Props {
  ctx: SandboxContext;
  detail: TrustCaseDetail | null;
  loading: boolean;
  onClose: () => void;
  onRefresh: (caseId: string) => Promise<void>;
  onPreviewInvite: (token: string) => void;
}

const ROLE_LABELS: Record<string, string> = {
  grantor_primary: 'Key 1 · Grantor Daily',
  grantor_backup: 'Key 2 · Grantor Estate Backup',
  successor_trustee: 'Key 3 · Successor Trustee',
  backup_advisor: 'Backup Advisor',
};

const DOC_LABELS: Record<string, string> = {
  digital_asset_schedule: 'Exhibit A — Digital Asset Schedule',
  letter_of_instruction: 'Confidential Letter of Instruction',
  sovereign_recovery_kit: 'Sovereign Recovery Kit (app.safe.global)',
};

export function TrustCaseDrawer({
  ctx,
  detail,
  loading,
  onClose,
  onRefresh,
  onPreviewInvite,
}: Props) {
  const [expandedHints, setExpandedHints] = useState<Record<string, boolean>>({});
  const [hintMode, setHintMode] = useState<Record<string, 'encrypt' | 'decrypt' | null>>({});
  const [hintDraft, setHintDraft] = useState<Record<string, string>>({});
  const [hintPass, setHintPass] = useState<Record<string, string>>({});
  const [hintStatus, setHintStatus] = useState<Record<string, { ok: boolean; msg: string }>>({});
  const [hintBusy, setHintBusy] = useState<Record<string, boolean>>({});

  const [inviteEmail, setInviteEmail] = useState('');
  const [inviteRole, setInviteRole] = useState<InviteRole>('successor');
  const [inviteBusy, setInviteBusy] = useState(false);
  const [inviteError, setInviteError] = useState<string | null>(null);
  const [latestInvite, setLatestInvite] = useState<CreateInvitationResponse | null>(null);

  const [showAssetForm, setShowAssetForm] = useState(false);
  const [assetCategory, setAssetCategory] = useState<
    'exchange_account' | 'hardware_wallet' | 'software_wallet' | 'other'
  >('exchange_account');
  const [assetLabel, setAssetLabel] = useState('');
  const [assetPubId, setAssetPubId] = useState('');
  const [assetNetwork, setAssetNetwork] = useState('');
  const [assetNotes, setAssetNotes] = useState('');
  const [assetPassphrase, setAssetPassphrase] = useState('');
  const [assetBusy, setAssetBusy] = useState(false);
  const [assetError, setAssetError] = useState<string | null>(null);

  const [assetDecryptPass, setAssetDecryptPass] = useState<Record<string, string>>({});
  const [assetDecrypted, setAssetDecrypted] = useState<Record<string, string>>({});
  const [assetDecryptErr, setAssetDecryptErr] = useState<Record<string, string>>({});

  const [statusBusy, setStatusBusy] = useState(false);
  const [statusError, setStatusError] = useState<string | null>(null);
  const [wizardOpen, setWizardOpen] = useState(false);
  const [balances, setBalances] = useState<Record<string, VaultBalanceResponse>>({});
  const [balanceBusy, setBalanceBusy] = useState<Record<string, boolean>>({});
  const [docBusy, setDocBusy] = useState<string | null>(null);
  const [docError, setDocError] = useState<string | null>(null);
  const [docVerify, setDocVerify] = useState<Record<string, VerifyDocumentResponse>>({});

  const [ciShowForm, setCiShowForm] = useState(false);
  const [ciSignerId, setCiSignerId] = useState('');
  const [ciDueDate, setCiDueDate] = useState('');
  const [ciBusy, setCiBusy] = useState<string | null>(null);
  const [ciFeedback, setCiFeedback] = useState<Record<string, { ok: boolean; msg: string }>>({});
  const [ciGlobalMsg, setCiGlobalMsg] = useState<{ ok: boolean; msg: string } | null>(null);
  const [caseExportMsg, setCaseExportMsg] = useState<{ ok: boolean; msg: string } | null>(null);
  const [caseExportBusy, setCaseExportBusy] = useState<'csv' | 'json' | null>(null);

  const verifiedVault = detail?.vaults.find((v) => v.is_verified);

  const handleScheduleCheckIn = async (e: FormEvent) => {
    e.preventDefault();
    if (!detail) return;
    const signerId = ciSignerId || detail.signers[0]?.id;
    if (!signerId) return;
    setCiBusy('schedule');
    setCiGlobalMsg(null);
    try {
      const dueISO = ciDueDate ? new Date(`${ciDueDate}T12:00:00Z`).toISOString() : undefined;
      await api.scheduleCheckIn(ctx, detail.trust_case.id, signerId, dueISO);
      setCiShowForm(false);
      setCiDueDate('');
      setCiGlobalMsg({ ok: true, msg: 'Annual check-in scheduled.' });
      await onRefresh(detail.trust_case.id);
    } catch (err) {
      setCiGlobalMsg({
        ok: false,
        msg: err instanceof ApiError ? `${err.code}: ${err.message}` : 'Failed to schedule.',
      });
    } finally {
      setCiBusy(null);
    }
  };

  const handleSweepOverdue = async () => {
    if (!detail) return;
    setCiBusy('sweep');
    setCiGlobalMsg(null);
    try {
      const res = await api.sweepOverdueCheckIns(ctx);
      setCiGlobalMsg({
        ok: true,
        msg: `Sweep done: ${res.marked_overdue} overdue check-in(s), ${res.cases_flagged_due} case(s) flagged check_in_due.`,
      });
      await onRefresh(detail.trust_case.id);
    } catch (err) {
      setCiGlobalMsg({
        ok: false,
        msg: err instanceof ApiError ? `${err.code}: ${err.message}` : 'Sweep failed.',
      });
    } finally {
      setCiBusy(null);
    }
  };

  const handleCheckInSign = async (
    checkInId: string,
    signerWallet: string,
    mode: 'session' | 'wallet' | 'wrong',
  ) => {
    if (!detail) return;
    setCiBusy(`${mode}-${checkInId}`);
    setCiFeedback((p) => ({
      ...p,
      [checkInId]: { ok: true, msg: 'Issuing Go EIP-191 check-in challenge…' },
    }));
    try {
      const ch = await api.issueCheckInChallenge(ctx, detail.trust_case.id, checkInId);
      let sig: string;
      if (mode === 'session') {
        const s = getSessionSandboxSigner(signerWallet);
        if (!s) throw new Error('Session ephemeral key not in browser RAM for this wallet.');
        sig = await s.signMessage(ch.challenge_message);
      } else if (mode === 'wrong') {
        const wrong = createSandboxSigner();
        sig = await wrong.signMessage(ch.challenge_message);
      } else {
        sig = await signWithInjectedWallet(
          signerWallet as `0x${string}`,
          ch.challenge_message,
        );
      }
      const res = await api.verifyCheckIn(ctx, detail.trust_case.id, checkInId, sig);
      setCiFeedback((p) => ({
        ...p,
        [checkInId]: {
          ok: true,
          msg: `Verified via EIP-191. Next annual check-in due ${
            res.next_check_in ? new Date(res.next_check_in.due_at).toLocaleDateString() : '—'
          }.`,
        },
      }));
      await onRefresh(detail.trust_case.id);
    } catch (err) {
      setCiFeedback((p) => ({
        ...p,
        [checkInId]: {
          ok: false,
          msg:
            err instanceof ApiError
              ? `${err.code}: ${err.message}`
              : err instanceof Error
                ? err.message
                : 'Check-in verification failed.',
        },
      }));
    } finally {
      setCiBusy(null);
    }
  };

  const handleSkipCheckIn = async (checkInId: string) => {
    if (!detail) return;
    setCiBusy(`skip-${checkInId}`);
    setCiGlobalMsg(null);
    try {
      await api.skipCheckIn(ctx, detail.trust_case.id, checkInId);
      await onRefresh(detail.trust_case.id);
    } catch (err) {
      setCiGlobalMsg({
        ok: false,
        msg: err instanceof ApiError ? `${err.code}: ${err.message}` : 'Failed to skip check-in.',
      });
    } finally {
      setCiBusy(null);
    }
  };

  const handleExportCaseAudit = async (format: 'csv' | 'json') => {
    if (!detail) return;
    setCaseExportBusy(format);
    setCaseExportMsg(null);
    try {
      const res = await api.exportAuditLogs(ctx, format, detail.trust_case.id);
      setCaseExportMsg({
        ok: true,
        msg: `${res.filename} · SHA-256 ${res.sha256.slice(0, 12)}…`,
      });
      await onRefresh(detail.trust_case.id);
    } catch (err) {
      setCaseExportMsg({
        ok: false,
        msg: err instanceof ApiError ? `${err.code}: ${err.message}` : 'Export failed.',
      });
    } finally {
      setCaseExportBusy(null);
    }
  };

  const handleGenerateDoc = async (docType: DocType) => {
    if (!detail) return;
    setDocBusy(docType);
    setDocError(null);
    try {
      await api.generateDocument(ctx, detail.trust_case.id, docType);
      await onRefresh(detail.trust_case.id);
    } catch (err) {
      setDocError(
        err instanceof ApiError ? `${err.code}: ${err.message}` : 'Failed to generate PDF.',
      );
    } finally {
      setDocBusy(null);
    }
  };

  const handleDownloadDoc = async (docId: string, docType: DocType, version: number) => {
    if (!detail) return;
    setDocBusy(`dl-${docId}`);
    setDocError(null);
    try {
      await api.downloadDocument(
        ctx,
        detail.trust_case.id,
        docId,
        `crypto-trust-${docType}-v${version}.pdf`,
      );
    } catch (err) {
      setDocError(err instanceof Error ? err.message : 'Download failed.');
    } finally {
      setDocBusy(null);
    }
  };

  const handleVerifyDoc = async (docId: string) => {
    if (!detail) return;
    setDocBusy(`ver-${docId}`);
    setDocError(null);
    try {
      const res = await api.verifyDocument(ctx, detail.trust_case.id, docId);
      setDocVerify((p) => ({ ...p, [docId]: res }));
    } catch (err) {
      setDocError(err instanceof Error ? err.message : 'Verification failed.');
    } finally {
      setDocBusy(null);
    }
  };

  const loadVaultBalance = async (caseId: string, vaultId: string) => {
    setBalanceBusy((p) => ({ ...p, [vaultId]: true }));
    try {
      const bal = await api.getVaultBalance(ctx, caseId, vaultId);
      setBalances((p) => ({ ...p, [vaultId]: bal }));
    } catch {
      // Keep drawer resilient if balance RPC fails.
    } finally {
      setBalanceBusy((p) => ({ ...p, [vaultId]: false }));
    }
  };

  useEffect(() => {
    if (!detail || !verifiedVault) return;
    if (balances[verifiedVault.id]) return;
    void loadVaultBalance(detail.trust_case.id, verifiedVault.id);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [detail?.trust_case.id, verifiedVault?.id]);

  if (!loading && !detail) return null;

  const status = detail?.trust_case.status;
  const isArchived = status === 'archived';
  const isTriggered = status === 'triggered';
  const canManageCase = ctx.role === 'attorney' || ctx.role === 'firm_admin';
  const canManageInvites = canManageCase && !isArchived && !isTriggered;
  const canAddAssets = (canManageCase || ctx.role === 'client') && !isArchived;
  const canDeleteAssets = (canManageCase || ctx.role === 'client') && !isArchived && !isTriggered;
  const canEditHints = (canManageCase || ctx.role === 'client' || ctx.role === 'successor') && !isArchived;
  const canLaunchWizard =
    (canManageCase || ctx.role === 'client' || ctx.role === 'successor') &&
    !isArchived &&
    !isTriggered &&
    !verifiedVault;

  const handleStatusChange = async (nextStatus: CaseStatus) => {
    if (!detail) return;
    setStatusBusy(true);
    setStatusError(null);
    try {
      await api.updateCaseStatus(ctx, detail.trust_case.id, nextStatus);
      await onRefresh(detail.trust_case.id);
    } catch (err) {
      setStatusError(err instanceof ApiError ? `${err.code}: ${err.message}` : 'Status update failed.');
    } finally {
      setStatusBusy(false);
    }
  };

  const handleCreateInvite = async (e: FormEvent) => {
    e.preventDefault();
    if (!detail) return;
    setInviteBusy(true);
    setInviteError(null);
    try {
      const resp = await api.createInvitation(ctx, detail.trust_case.id, inviteEmail.trim(), inviteRole);
      setLatestInvite(resp);
      setInviteEmail('');
      await onRefresh(detail.trust_case.id);
    } catch (err) {
      setInviteError(err instanceof ApiError ? `${err.code}: ${err.message}` : 'Invite creation failed.');
    } finally {
      setInviteBusy(false);
    }
  };

  const handleAddAsset = async (e: FormEvent) => {
    e.preventDefault();
    if (!detail) return;
    setAssetBusy(true);
    setAssetError(null);
    try {
      let encryptedNotes: EncryptedEnvelope | null = null;
      if (assetNotes.trim()) {
        encryptedNotes = await encryptHint(assetNotes.trim(), assetPassphrase);
      }
      await api.addAssetInventory(ctx, detail.trust_case.id, {
        asset_category: assetCategory,
        institution_or_label: assetLabel.trim(),
        public_identifier: assetPubId.trim() || undefined,
        network_hint: assetNetwork.trim() || undefined,
        encrypted_notes: encryptedNotes,
      });
      setAssetLabel('');
      setAssetPubId('');
      setAssetNetwork('');
      setAssetNotes('');
      setAssetPassphrase('');
      setShowAssetForm(false);
      await onRefresh(detail.trust_case.id);
    } catch (err) {
      setAssetError(err instanceof Error ? err.message : 'Unable to save asset.');
    } finally {
      setAssetBusy(false);
    }
  };

  const handleDeleteAsset = async (assetId: string) => {
    if (!detail) return;
    try {
      await api.deleteAssetInventory(ctx, detail.trust_case.id, assetId);
      await onRefresh(detail.trust_case.id);
    } catch (err) {
      setAssetError(err instanceof ApiError ? err.message : 'Unable to remove asset.');
    }
  };

  const handleEncryptSignerHint = async (signerId: string) => {
    if (!detail) return;
    const plain = (hintDraft[signerId] ?? '').trim();
    const pass = hintPass[signerId] ?? '';
    setHintBusy((p) => ({ ...p, [signerId]: true }));
    setHintStatus((p) => ({
      ...p,
      [signerId]: { ok: true, msg: 'Encrypting in browser (PBKDF2 600k)…' },
    }));
    try {
      const env = await encryptHint(plain, pass);
      await api.updateSignerEncryptedHint(ctx, detail.trust_case.id, signerId, env);
      setHintDraft((p) => ({ ...p, [signerId]: '' }));
      setHintPass((p) => ({ ...p, [signerId]: '' }));
      setHintStatus((p) => ({
        ...p,
        [signerId]: {
          ok: true,
          msg: 'Encrypted in browser and saved as server-blind AES-256-GCM envelope.',
        },
      }));
      setExpandedHints((p) => ({ ...p, [signerId]: true }));
      await onRefresh(detail.trust_case.id);
    } catch (err) {
      setHintStatus((p) => ({
        ...p,
        [signerId]: { ok: false, msg: err instanceof Error ? err.message : 'Encryption failed.' },
      }));
    } finally {
      setHintBusy((p) => ({ ...p, [signerId]: false }));
    }
  };

  const handleDecryptSignerHint = async (signerId: string, env: EncryptedEnvelope) => {
    const pass = hintPass[signerId] ?? '';
    setHintBusy((p) => ({ ...p, [signerId]: true }));
    try {
      const plain = await decryptHint(env, pass);
      setHintStatus((p) => ({
        ...p,
        [signerId]: { ok: true, msg: `Decrypted locally: "${plain}"` },
      }));
    } catch (err) {
      setHintStatus((p) => ({
        ...p,
        [signerId]: { ok: false, msg: err instanceof Error ? err.message : 'Decryption failed.' },
      }));
    } finally {
      setHintBusy((p) => ({ ...p, [signerId]: false }));
    }
  };

  const nextStatuses = detail
    ? (ALLOWED_STATUS_TRANSITIONS[detail.trust_case.status] ?? []).filter((s) => {
        if (s === 'vault_pending' && detail.signers.length === 0) return false;
        if (s === 'onboarding' && detail.trust_case.status === 'vault_pending' && !!verifiedVault)
          return false;
        if (
          (s === 'active' || s === 'check_in_due' || s === 'triggered') &&
          !verifiedVault
        )
          return false;
        return true;
      })
    : [];

  return (
    <div
      className="fixed inset-0 z-50 flex justify-end bg-slate-900/35 backdrop-blur-[1px] dark:bg-black/60"
      onClick={onClose}
      role="dialog"
      aria-modal="true"
      aria-label="Trust case details"
    >
      <div
        className="flex h-full w-full max-w-2xl flex-col bg-white shadow-2xl border-l border-slate-200 dark:border-slate-800 dark:bg-slate-900"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-start justify-between gap-4 border-b border-slate-200 px-6 py-5 dark:border-slate-800">
          <div className="min-w-0">
            {detail ? (
              <>
                <div className="flex flex-wrap items-center gap-2">
                  <StatusBadge status={detail.trust_case.status} />
                  <span className="rounded bg-slate-100 px-2 py-0.5 text-xs font-medium text-slate-600 dark:bg-slate-800 dark:text-slate-300">
                    {detail.trust_case.governing_state} Law
                  </span>
                  <span className="rounded bg-brand-soft px-2 py-0.5 text-xs font-medium text-brand">
                    {formatTopology(detail.trust_case.key_topology)}
                  </span>
                </div>
                <h2 className="mt-2 truncate text-lg font-semibold text-slate-900 dark:text-slate-100">
                  {detail.trust_case.trust_name}
                </h2>
                <p className="mt-0.5 font-mono text-xs text-slate-500 dark:text-slate-400">
                  Case ID: {detail.trust_case.id}
                </p>
                {isArchived && (
                  <div className="mt-3 inline-flex items-center gap-1.5 rounded-lg border border-slate-300 bg-slate-100 px-3 py-1 text-xs font-medium text-slate-700 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300">
                    <Lock className="h-3.5 w-3.5" />
                    Archived — Read-Only Record
                  </div>
                )}
                {isTriggered && (
                  <div className="mt-3 inline-flex items-center gap-1.5 rounded-lg border border-rose-300 bg-rose-50 px-3 py-1 text-xs font-medium text-rose-800 dark:border-rose-800/70 dark:bg-rose-950/60 dark:text-rose-200">
                    <ShieldAlert className="h-3.5 w-3.5" />
                    Estate Recovery Triggered — Structural Changes Frozen
                  </div>
                )}
                <div className="mt-3 flex flex-wrap items-center gap-2">
                  {canLaunchWizard && (
                    <button
                      type="button"
                      onClick={() => setWizardOpen(true)}
                      style={{ backgroundColor: 'var(--firm-primary)' }}
                      className="inline-flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-semibold text-white shadow-sm hover:opacity-90"
                    >
                      <ShieldCheck className="h-3.5 w-3.5" />
                      Launch 2-of-3 Safe Wizard
                    </button>
                  )}
                  {canManageCase && nextStatuses.length > 0 && (
                    <div className="flex flex-wrap items-center gap-1.5">
                      <span className="text-[11px] font-medium text-slate-500 dark:text-slate-400">
                        Move to:
                      </span>
                      {nextStatuses.map((ns) => (
                        <button
                          key={ns}
                          type="button"
                          disabled={statusBusy}
                          onClick={() => void handleStatusChange(ns)}
                          className="rounded-md border border-slate-300 bg-white px-2.5 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-100 disabled:opacity-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
                        >
                          {ns.replace(/_/g, ' ')}
                        </button>
                      ))}
                    </div>
                  )}
                </div>
                {statusError && (
                  <div className="mt-2 text-xs text-rose-700 dark:text-rose-300">{statusError}</div>
                )}
              </>
            ) : (
              <div className="h-6 w-56 animate-pulse rounded bg-slate-200 dark:bg-slate-800" />
            )}
          </div>
          <button
            type="button"
            onClick={onClose}
            className="rounded-lg p-1.5 text-slate-500 hover:bg-slate-100 hover:text-slate-800 dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-slate-200"
            aria-label="Close drawer"
          >
            <X className="h-5 w-5" />
          </button>
        </div>

        <div className="flex-1 overflow-y-auto px-6 py-5 space-y-6">
          {loading || !detail ? (
            <div className="space-y-3">
              <div className="h-24 animate-pulse rounded-xl bg-slate-100 dark:bg-slate-800" />
              <div className="h-32 animate-pulse rounded-xl bg-slate-100 dark:bg-slate-800" />
              <div className="h-24 animate-pulse rounded-xl bg-slate-100 dark:bg-slate-800" />
            </div>
          ) : (
            <>
              {/* Magic-Link Invitations */}
              <section>
                <div className="mb-2 flex items-center gap-2 text-xs font-semibold uppercase tracking-wide text-slate-500 dark:text-slate-400">
                  <Mail className="h-4 w-4 text-brand" />
                  Magic-Link Case Invitations
                </div>
                {canManageInvites && (
                  <form
                    onSubmit={handleCreateInvite}
                    className="mb-3 flex flex-wrap items-center gap-2 rounded-xl border border-slate-200 bg-slate-50 p-3 dark:border-slate-800 dark:bg-slate-950/60"
                  >
                    <input
                      type="email"
                      required
                      value={inviteEmail}
                      onChange={(e) => setInviteEmail(e.target.value)}
                      placeholder="sarah@example.com"
                      className="min-w-[180px] flex-1 rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs text-slate-900 focus:outline-none focus:ring-2 focus:ring-slate-200 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100 dark:placeholder-slate-500 dark:focus:ring-slate-800"
                    />
                    <select
                      value={inviteRole}
                      onChange={(e) => setInviteRole(e.target.value as InviteRole)}
                      className="rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs text-slate-900 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
                    >
                      <option value="client">Client (Grantor)</option>
                      <option value="successor">Successor Trustee</option>
                      <option value="advisor">Backup Advisor</option>
                    </select>
                    <button
                      type="submit"
                      disabled={inviteBusy}
                      style={{ backgroundColor: 'var(--firm-primary)' }}
                      className="rounded-lg px-3 py-1.5 text-xs font-medium text-white hover:opacity-90 disabled:opacity-60"
                    >
                      {inviteBusy ? 'Sending…' : 'Create Invite'}
                    </button>
                  </form>
                )}

                {inviteError && (
                  <div className="mb-2 rounded-lg border border-rose-200 bg-rose-50 px-3 py-2 text-xs text-rose-800 dark:border-rose-800/70 dark:bg-rose-950/60 dark:text-rose-200">
                    {inviteError}
                  </div>
                )}

                {latestInvite && (
                  <div className="mb-3 rounded-xl border border-emerald-200 bg-emerald-50 p-3 text-xs text-emerald-900 space-y-2 dark:border-emerald-800/70 dark:bg-emerald-950/40 dark:text-emerald-200">
                    <div className="font-semibold">
                      One-time magic link created (only SHA-256 hash is stored on server):
                    </div>
                    <div className="flex flex-wrap items-center gap-2">
                      <code className="flex-1 truncate rounded bg-white px-2 py-1 font-mono text-[11px] border border-emerald-200 dark:border-emerald-800 dark:bg-slate-950 dark:text-emerald-300">
                        {window.location.origin}
                        {latestInvite.invite_url}
                      </code>
                      <button
                        type="button"
                        onClick={() =>
                          void navigator.clipboard?.writeText(
                            `${window.location.origin}${latestInvite.invite_url}`,
                          )
                        }
                        className="inline-flex items-center gap-1 rounded-md border border-emerald-300 bg-white px-2 py-1 font-medium text-emerald-800 hover:bg-emerald-100 dark:border-emerald-700 dark:bg-slate-900 dark:text-emerald-300 dark:hover:bg-slate-800"
                      >
                        <Copy className="h-3 w-3" /> Copy
                      </button>
                      <button
                        type="button"
                        onClick={() => onPreviewInvite(latestInvite.invite_token)}
                        className="inline-flex items-center gap-1 rounded-md bg-emerald-700 px-2.5 py-1 font-medium text-white hover:bg-emerald-800"
                      >
                        <ExternalLink className="h-3 w-3" /> Preview Invite
                      </button>
                    </div>
                  </div>
                )}

                {detail.invitations.length === 0 ? (
                  <p className="text-xs text-slate-500 dark:text-slate-400">
                    No invitations sent yet.
                  </p>
                ) : (
                  <div className="divide-y divide-slate-100 rounded-xl border border-slate-200 dark:divide-slate-800 dark:border-slate-800">
                    {detail.invitations.map((inv) => (
                      <div
                        key={inv.id}
                        className="flex flex-wrap items-center justify-between gap-2 px-3.5 py-2.5 text-xs"
                      >
                        <div>
                          <span className="font-medium text-slate-900 dark:text-slate-100">
                            {inv.email}
                          </span>
                          <span className="ml-2 rounded bg-slate-100 px-1.5 py-0.5 font-mono text-[11px] text-slate-600 dark:bg-slate-800 dark:text-slate-300">
                            {inv.role}
                          </span>
                        </div>
                        {inv.accepted_at ? (
                          <span className="inline-flex items-center gap-1 text-emerald-700 font-medium dark:text-emerald-400">
                            <CheckCircle2 className="h-3.5 w-3.5" /> Accepted
                          </span>
                        ) : (
                          <span className="inline-flex items-center gap-1 text-amber-700 font-medium dark:text-amber-400">
                            <Clock className="h-3.5 w-3.5" /> Pending (exp{' '}
                            {new Date(inv.expires_at).toLocaleDateString()})
                          </span>
                        )}
                      </div>
                    ))}
                  </div>
                )}
              </section>

              {/* Vault summary */}
              <section>
                <div className="mb-2 flex items-center justify-between gap-2">
                  <div className="flex items-center gap-2 text-xs font-semibold uppercase tracking-wide text-slate-500 dark:text-slate-400">
                    <ShieldCheck className="h-4 w-4 text-brand" />
                    Non-Custodial Multi-Sig Vault
                  </div>
                  {canLaunchWizard && (
                    <button
                      type="button"
                      onClick={() => setWizardOpen(true)}
                      style={{ backgroundColor: 'var(--firm-primary)' }}
                      className="rounded-md px-3 py-1 text-[11px] font-medium text-white hover:opacity-90"
                    >
                      Launch 2-of-3 Safe Wizard
                    </button>
                  )}
                </div>
                {detail.vaults.length === 0 ? (
                  <div className="rounded-xl border border-dashed border-slate-300 bg-slate-50 p-4 text-sm text-slate-600 dark:border-slate-700 dark:bg-slate-950/50 dark:text-slate-400">
                    Vault not deployed yet. Launch the guided wizard to verify all 3 signers via
                    EIP-191 and deploy a <span className="font-medium">2-of-3 Safe</span>.
                  </div>
                ) : (
                  detail.vaults.map((v) => {
                    const bal = balances[v.id];
                    return (
                      <div
                        key={v.id}
                        className="rounded-xl border border-slate-200 bg-slate-50 p-4 text-sm dark:border-slate-800 dark:bg-slate-950/60"
                      >
                        <div className="flex flex-wrap items-center justify-between gap-2">
                          <div className="font-mono text-xs font-medium text-slate-900 break-all dark:text-slate-100">
                            {v.vault_address}
                          </div>
                          {v.is_verified ? (
                            <span className="inline-flex items-center gap-1 rounded-full bg-emerald-50 border border-emerald-200 px-2 py-0.5 text-xs font-medium text-emerald-700 dark:border-emerald-800/70 dark:bg-emerald-950/60 dark:text-emerald-300">
                              <CheckCircle2 className="h-3.5 w-3.5" />
                              {v.threshold}-of-{v.signer_count} Verified
                            </span>
                          ) : (
                            <span className="inline-flex items-center gap-1 rounded-full bg-amber-50 border border-amber-200 px-2 py-0.5 text-xs font-medium text-amber-800 dark:border-amber-800/70 dark:bg-amber-950/60 dark:text-amber-300">
                              <Clock className="h-3.5 w-3.5" />
                              Pending Deployment ({detail.signers.filter((s) => !!s.verified_at).length}/3 verified)
                            </span>
                          )}
                        </div>
                        <div className="mt-3 grid grid-cols-2 sm:grid-cols-4 gap-3 text-xs">
                          <div>
                            <div className="text-slate-500 dark:text-slate-400">Network</div>
                            <div className="font-medium text-slate-900 dark:text-slate-100">
                              {chainLabel(v.chain_id)}
                            </div>
                          </div>
                          <div>
                            <div className="text-slate-500 dark:text-slate-400">Safe Version</div>
                            <div className="font-medium text-slate-900 dark:text-slate-100">
                              {v.safe_version ?? '—'}
                            </div>
                          </div>
                          <div>
                            <div className="text-slate-500 dark:text-slate-400">Firm Keys Held</div>
                            <div className="font-semibold text-emerald-700 dark:text-emerald-400">
                              0
                            </div>
                          </div>
                          <div>
                            <div className="text-slate-500 dark:text-slate-400">
                              Platform Keys Held
                            </div>
                            <div className="font-semibold text-emerald-700 dark:text-emerald-400">
                              0
                            </div>
                          </div>
                        </div>

                        {v.is_verified && (
                          <div className="mt-3 border-t border-slate-200 pt-3 dark:border-slate-800">
                            <div className="flex flex-wrap items-center justify-between gap-2 text-xs">
                              <div className="flex flex-wrap items-center gap-4">
                                <div>
                                  <span className="text-slate-500 dark:text-slate-400">ETH: </span>
                                  <span className="font-mono font-semibold text-slate-900 dark:text-slate-100">
                                    {bal ? bal.eth_balance : '…'}
                                  </span>
                                </div>
                                <div>
                                  <span className="text-slate-500 dark:text-slate-400">USDC: </span>
                                  <span className="font-mono font-semibold text-slate-900 dark:text-slate-100">
                                    {bal ? bal.usdc_balance : '…'}
                                  </span>
                                </div>
                                {bal && (
                                  <span className="rounded bg-white border border-slate-200 px-1.5 py-0.5 text-[10px] font-medium text-slate-600 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-300">
                                    {bal.source === 'live_rpc' ? 'Live RPC' : 'Sandbox Read-Only'}
                                  </span>
                                )}
                              </div>
                              <button
                                type="button"
                                disabled={!!balanceBusy[v.id]}
                                onClick={() => void loadVaultBalance(detail.trust_case.id, v.id)}
                                className="inline-flex items-center gap-1 rounded border border-slate-300 bg-white px-2 py-0.5 text-[11px] font-medium text-slate-700 hover:bg-slate-100 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200"
                              >
                                <RefreshCw
                                  className={`h-3 w-3 ${balanceBusy[v.id] ? 'animate-spin' : ''}`}
                                />
                                Refresh
                              </button>
                            </div>
                            {bal?.rpc_error && (
                              <div className="mt-1.5 text-[11px] text-amber-700 dark:text-amber-300">
                                RPC notice: {bal.rpc_error}
                              </div>
                            )}
                          </div>
                        )}
                      </div>
                    );
                  })
                )}
              </section>

              {/* Signers + Zero-Knowledge Encrypt/Decrypt/Inspect */}
              <section>
                <div className="mb-2 flex items-center gap-2 text-xs font-semibold uppercase tracking-wide text-slate-500 dark:text-slate-400">
                  <KeyRound className="h-4 w-4 text-brand" />
                  Verified Signers &amp; Zero-Knowledge Location Hints
                </div>
                {detail.signers.length === 0 ? (
                  <div className="rounded-xl border border-dashed border-slate-300 bg-slate-50 p-4 text-sm text-slate-600 dark:border-slate-700 dark:bg-slate-950/50 dark:text-slate-400">
                    No signers verified yet. Invitations are created during onboarding.
                  </div>
                ) : (
                  <div className="space-y-2.5">
                    {detail.signers.map((sg) => {
                      const isOpen = !!expandedHints[sg.id];
                      const mode = hintMode[sg.id] ?? null;
                      const st = hintStatus[sg.id];
                      return (
                        <div
                          key={sg.id}
                          className="rounded-xl border border-slate-200 bg-white p-3.5 dark:border-slate-800 dark:bg-slate-950/40"
                        >
                          <div className="flex flex-wrap items-center justify-between gap-2">
                            <div>
                              <div className="text-sm font-semibold text-slate-900 dark:text-slate-100">
                                {ROLE_LABELS[sg.signer_role] ?? sg.signer_role}
                              </div>
                              <div className="mt-0.5 text-xs text-slate-500 dark:text-slate-400">
                                {sg.hardware_label ?? sg.signer_type}
                              </div>
                            </div>
                            <div className="text-right">
                              <div className="font-mono text-xs text-slate-700 dark:text-slate-300">
                                {shortenHex(sg.wallet_address, 8, 6)}
                              </div>
                              {sg.verified_at ? (
                                <span className="mt-0.5 inline-flex items-center gap-1 text-[11px] font-medium text-emerald-700 dark:text-emerald-400">
                                  <CheckCircle2 className="h-3 w-3" />
                                  EIP-191 verified
                                </span>
                              ) : (
                                <span className="mt-0.5 inline-flex items-center gap-1 text-[11px] font-medium text-amber-700 dark:text-amber-400">
                                  <Clock className="h-3 w-3" />
                                  Pending proof
                                </span>
                              )}
                            </div>
                          </div>

                          <div className="mt-3 flex flex-wrap items-center gap-3 border-t border-slate-100 pt-2.5 text-xs dark:border-slate-800">
                            {sg.encrypted_location_hint && (
                              <button
                                type="button"
                                onClick={() =>
                                  setExpandedHints((p) => ({ ...p, [sg.id]: !p[sg.id] }))
                                }
                                className="inline-flex items-center gap-1 font-medium text-brand hover:underline"
                              >
                                {isOpen ? (
                                  <EyeOff className="h-3.5 w-3.5" />
                                ) : (
                                  <Eye className="h-3.5 w-3.5" />
                                )}
                                {isOpen ? 'Hide ciphertext' : 'Inspect server ciphertext'}
                              </button>
                            )}
                            {canEditHints && (
                              <button
                                type="button"
                                onClick={() =>
                                  setHintMode((p) => ({
                                    ...p,
                                    [sg.id]: p[sg.id] === 'encrypt' ? null : 'encrypt',
                                  }))
                                }
                                className="inline-flex items-center gap-1 font-medium text-slate-700 hover:underline dark:text-slate-300"
                              >
                                <Lock className="h-3.5 w-3.5" />
                                Encrypt &amp; update hint
                              </button>
                            )}
                            {sg.encrypted_location_hint && (
                              <button
                                type="button"
                                onClick={() =>
                                  setHintMode((p) => ({
                                    ...p,
                                    [sg.id]: p[sg.id] === 'decrypt' ? null : 'decrypt',
                                  }))
                                }
                                className="inline-flex items-center gap-1 font-medium text-slate-700 hover:underline dark:text-slate-300"
                              >
                                <Unlock className="h-3.5 w-3.5" />
                                Decrypt locally
                              </button>
                            )}
                          </div>

                          {isOpen && sg.encrypted_location_hint && (
                            <pre className="mt-2 overflow-x-auto rounded-lg bg-slate-950 p-3 font-mono text-[11px] leading-relaxed text-emerald-300 border border-slate-800">
                              {JSON.stringify(sg.encrypted_location_hint, null, 2)}
                            </pre>
                          )}

                          {mode === 'encrypt' && (
                            <div className="mt-3 space-y-2 rounded-lg border border-slate-200 bg-slate-50 p-3 text-xs dark:border-slate-800 dark:bg-slate-900">
                              <input
                                value={hintDraft[sg.id] ?? ''}
                                onChange={(e) =>
                                  setHintDraft((p) => ({ ...p, [sg.id]: e.target.value }))
                                }
                                placeholder="Physical location (stays in browser), e.g., Chase Safe Deposit Box #412"
                                className="w-full rounded border border-slate-300 bg-white px-2.5 py-1.5 text-xs text-slate-900 dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100 dark:placeholder-slate-500"
                              />
                              <input
                                type="password"
                                value={hintPass[sg.id] ?? ''}
                                onChange={(e) =>
                                  setHintPass((p) => ({ ...p, [sg.id]: e.target.value }))
                                }
                                placeholder="Case Recovery Passphrase (min 8 chars, never sent to server)"
                                className="w-full rounded border border-slate-300 bg-white px-2.5 py-1.5 text-xs text-slate-900 dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100 dark:placeholder-slate-500"
                              />
                              <button
                                type="button"
                                disabled={!!hintBusy[sg.id]}
                                onClick={() => void handleEncryptSignerHint(sg.id)}
                                style={{ backgroundColor: 'var(--firm-primary)' }}
                                className="rounded px-3 py-1.5 text-xs font-medium text-white hover:opacity-90 disabled:opacity-60"
                              >
                                {hintBusy[sg.id] ? 'Encrypting…' : 'Encrypt in Browser & Save'}
                              </button>
                            </div>
                          )}

                          {mode === 'decrypt' && sg.encrypted_location_hint && (
                            <div className="mt-3 flex flex-wrap items-center gap-2 rounded-lg border border-slate-200 bg-slate-50 p-3 text-xs dark:border-slate-800 dark:bg-slate-900">
                              <input
                                type="password"
                                value={hintPass[sg.id] ?? ''}
                                onChange={(e) =>
                                  setHintPass((p) => ({ ...p, [sg.id]: e.target.value }))
                                }
                                placeholder="Enter Case Recovery Passphrase"
                                className="min-w-[180px] flex-1 rounded border border-slate-300 bg-white px-2.5 py-1.5 text-xs text-slate-900 dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100 dark:placeholder-slate-500"
                              />
                              <button
                                type="button"
                                disabled={!!hintBusy[sg.id]}
                                onClick={() =>
                                  void handleDecryptSignerHint(sg.id, sg.encrypted_location_hint!)
                                }
                                className="rounded bg-slate-900 px-3 py-1.5 text-xs font-medium text-white hover:bg-slate-800 disabled:opacity-60 dark:bg-slate-100 dark:text-slate-900 dark:hover:bg-white"
                              >
                                Decrypt in Browser
                              </button>
                            </div>
                          )}

                          {st && (
                            <div
                              className={`mt-2 flex items-start gap-1.5 rounded-lg px-2.5 py-1.5 text-[11px] ${
                                st.ok
                                  ? 'bg-emerald-50 text-emerald-800 border border-emerald-200 dark:border-emerald-800/70 dark:bg-emerald-950/50 dark:text-emerald-200'
                                  : 'bg-rose-50 text-rose-800 border border-rose-200 dark:border-rose-800/70 dark:bg-rose-950/50 dark:text-rose-200'
                              }`}
                            >
                              {st.ok ? (
                                <CheckCircle2 className="mt-0.5 h-3.5 w-3.5 shrink-0" />
                              ) : (
                                <ShieldAlert className="mt-0.5 h-3.5 w-3.5 shrink-0" />
                              )}
                              <span className="break-words">{st.msg}</span>
                            </div>
                          )}
                        </div>
                      );
                    })}
                  </div>
                )}
              </section>

              {/* Non-Vault Asset Inventory */}
              <section>
                <div className="mb-2 flex items-center justify-between gap-2">
                  <div className="flex items-center gap-2 text-xs font-semibold uppercase tracking-wide text-slate-500 dark:text-slate-400">
                    <Wallet className="h-4 w-4 text-brand" />
                    Exhibit A Asset Inventory (Non-Vault Holdings)
                  </div>
                  {canAddAssets && (
                    <button
                      type="button"
                      onClick={() => setShowAssetForm((v) => !v)}
                      className="inline-flex items-center gap-1 rounded-md border border-slate-300 bg-white px-2.5 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
                    >
                      <Plus className="h-3 w-3" /> Add Asset
                    </button>
                  )}
                </div>

                {showAssetForm && (
                  <form
                    onSubmit={handleAddAsset}
                    className="mb-3 space-y-2.5 rounded-xl border border-slate-200 bg-slate-50 p-3.5 text-xs dark:border-slate-800 dark:bg-slate-950/60"
                  >
                    <div className="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
                      <select
                        value={assetCategory}
                        onChange={(e) =>
                          setAssetCategory(
                            e.target.value as
                              | 'exchange_account'
                              | 'hardware_wallet'
                              | 'software_wallet'
                              | 'other',
                          )
                        }
                        className="rounded border border-slate-300 bg-white px-2.5 py-1.5 text-xs text-slate-900 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
                      >
                        <option value="exchange_account">Exchange Account</option>
                        <option value="hardware_wallet">Standalone Hardware Wallet</option>
                        <option value="software_wallet">Software Wallet</option>
                        <option value="other">Other</option>
                      </select>
                      <input
                        required
                        minLength={2}
                        value={assetLabel}
                        onChange={(e) => setAssetLabel(e.target.value)}
                        placeholder="Institution / label (e.g., Kraken Pro)"
                        className="rounded border border-slate-300 bg-white px-2.5 py-1.5 text-xs text-slate-900 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100 dark:placeholder-slate-500"
                      />
                    </div>
                    <div className="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
                      <input
                        value={assetPubId}
                        onChange={(e) => setAssetPubId(e.target.value)}
                        placeholder="Public address / masked ref (never password)"
                        className="rounded border border-slate-300 bg-white px-2.5 py-1.5 text-xs text-slate-900 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100 dark:placeholder-slate-500"
                      />
                      <input
                        value={assetNetwork}
                        onChange={(e) => setAssetNetwork(e.target.value)}
                        placeholder="Network hint (e.g., Ethereum, Bitcoin)"
                        className="rounded border border-slate-300 bg-white px-2.5 py-1.5 text-xs text-slate-900 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100 dark:placeholder-slate-500"
                      />
                    </div>
                    <input
                      value={assetNotes}
                      onChange={(e) => setAssetNotes(e.target.value)}
                      placeholder="Optional sensitive note (encrypted in browser before upload)"
                      className="w-full rounded border border-slate-300 bg-white px-2.5 py-1.5 text-xs text-slate-900 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100 dark:placeholder-slate-500"
                    />
                    {assetNotes.trim() && (
                      <input
                        type="password"
                        required
                        minLength={8}
                        value={assetPassphrase}
                        onChange={(e) => setAssetPassphrase(e.target.value)}
                        placeholder="Case Recovery Passphrase (min 8 chars, never sent to server)"
                        className="w-full rounded border border-slate-300 bg-white px-2.5 py-1.5 text-xs text-slate-900 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100 dark:placeholder-slate-500"
                      />
                    )}
                    {assetError && (
                      <div className="text-rose-700 dark:text-rose-300">{assetError}</div>
                    )}
                    <div className="flex justify-end gap-2">
                      <button
                        type="button"
                        onClick={() => setShowAssetForm(false)}
                        className="rounded border border-slate-300 bg-white px-3 py-1 text-xs font-medium text-slate-700 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300"
                      >
                        Cancel
                      </button>
                      <button
                        type="submit"
                        disabled={assetBusy}
                        style={{ backgroundColor: 'var(--firm-primary)' }}
                        className="rounded px-3 py-1 text-xs font-medium text-white hover:opacity-90 disabled:opacity-60"
                      >
                        {assetBusy ? 'Saving…' : 'Save Asset'}
                      </button>
                    </div>
                  </form>
                )}

                {detail.asset_inventory.length === 0 ? (
                  <p className="rounded-xl border border-dashed border-slate-300 bg-slate-50 p-4 text-sm text-slate-600 dark:border-slate-700 dark:bg-slate-950/50 dark:text-slate-400">
                    No external exchange accounts or legacy wallets recorded yet.
                  </p>
                ) : (
                  <div className="divide-y divide-slate-100 rounded-xl border border-slate-200 dark:divide-slate-800 dark:border-slate-800">
                    {detail.asset_inventory.map((item) => (
                      <div key={item.id} className="p-3.5 space-y-2">
                        <div className="flex items-center justify-between gap-4">
                          <div className="min-w-0">
                            <div className="truncate text-sm font-medium text-slate-900 dark:text-slate-100">
                              {item.institution_or_label}
                            </div>
                            <div className="text-xs text-slate-500 dark:text-slate-400">
                              {item.asset_category.replace('_', ' ')} · {item.network_hint ?? '—'}
                            </div>
                          </div>
                          <div className="flex items-center gap-2 shrink-0">
                            <span className="font-mono text-xs text-slate-600 dark:text-slate-300">
                              {item.public_identifier ? shortenHex(item.public_identifier, 10, 6) : '—'}
                            </span>
                            {canDeleteAssets && (
                              <button
                                type="button"
                                onClick={() => void handleDeleteAsset(item.id)}
                                className="rounded p-1 text-slate-400 hover:bg-rose-50 hover:text-rose-600 dark:hover:bg-rose-950/60 dark:hover:text-rose-400"
                                aria-label={`Remove ${item.institution_or_label}`}
                              >
                                <Trash2 className="h-3.5 w-3.5" />
                              </button>
                            )}
                          </div>
                        </div>
                        {item.encrypted_notes && (
                          <div className="flex flex-wrap items-center gap-2 text-[11px]">
                            <span className="inline-flex items-center gap-1 rounded bg-slate-100 px-2 py-0.5 text-slate-600 dark:bg-slate-800 dark:text-slate-300">
                              <Lock className="h-3 w-3" /> Encrypted note (AES-256-GCM)
                            </span>
                            <input
                              type="password"
                              value={assetDecryptPass[item.id] ?? ''}
                              onChange={(e) =>
                                setAssetDecryptPass((p) => ({ ...p, [item.id]: e.target.value }))
                              }
                              placeholder="Passphrase"
                              className="w-32 rounded border border-slate-300 bg-white px-2 py-0.5 text-[11px] text-slate-900 dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                            />
                            <button
                              type="button"
                              onClick={async () => {
                                try {
                                  const plain = await decryptHint(
                                    item.encrypted_notes!,
                                    assetDecryptPass[item.id] ?? '',
                                  );
                                  setAssetDecrypted((p) => ({ ...p, [item.id]: plain }));
                                  setAssetDecryptErr((p) => ({ ...p, [item.id]: '' }));
                                } catch (err) {
                                  setAssetDecryptErr((p) => ({
                                    ...p,
                                    [item.id]: err instanceof Error ? err.message : 'Failed',
                                  }));
                                }
                              }}
                              className="font-medium text-brand hover:underline"
                            >
                              Decrypt
                            </button>
                            {assetDecrypted[item.id] && (
                              <span className="text-emerald-700 font-medium dark:text-emerald-400">
                                &ldquo;{assetDecrypted[item.id]}&rdquo;
                              </span>
                            )}
                            {assetDecryptErr[item.id] && (
                              <span className="text-rose-700 dark:text-rose-300">
                                {assetDecryptErr[item.id]}
                              </span>
                            )}
                          </div>
                        )}
                      </div>
                    ))}
                  </div>
                )}
              </section>

              {/* SHA-256 Documents */}
              <section>
                <div className="mb-2 flex flex-wrap items-center justify-between gap-2">
                  <div className="flex items-center gap-2 text-xs font-semibold uppercase tracking-wide text-slate-500 dark:text-slate-400">
                    <FileText className="h-4 w-4 text-brand" />
                    Versioned Legal Exhibits (SHA-256 Fingerprinted)
                  </div>
                  {canManageCase && !isArchived && (
                    <div className="flex flex-wrap gap-1.5">
                      {(
                        [
                          { type: 'digital_asset_schedule', label: '+ Exhibit A' },
                          { type: 'letter_of_instruction', label: '+ Letter' },
                          { type: 'sovereign_recovery_kit', label: '+ Recovery Kit' },
                        ] as const
                      ).map((btn) => (
                        <button
                          key={btn.type}
                          type="button"
                          disabled={docBusy === btn.type}
                          onClick={() => void handleGenerateDoc(btn.type)}
                          style={{ backgroundColor: 'var(--firm-primary)' }}
                          className="rounded-md px-2.5 py-1 text-[11px] font-medium text-white hover:opacity-90 disabled:opacity-50"
                        >
                          {docBusy === btn.type ? 'Generating…' : btn.label}
                        </button>
                      ))}
                    </div>
                  )}
                </div>
                {docError && (
                  <div className="mb-2 rounded-lg border border-rose-200 bg-rose-50 px-3 py-2 text-xs text-rose-800 dark:border-rose-800/70 dark:bg-rose-950/60 dark:text-rose-200">
                    {docError}
                  </div>
                )}
                {detail.documents.length === 0 ? (
                  <p className="rounded-xl border border-dashed border-slate-300 bg-slate-50 p-4 text-sm text-slate-600 dark:border-slate-700 dark:bg-slate-950/50 dark:text-slate-400">
                    No exhibits generated yet. Attorneys can generate provisional drafts anytime or
                    final PDFs once the 2-of-3 Safe vault is deployed.
                  </p>
                ) : (
                  <div className="divide-y divide-slate-100 rounded-xl border border-slate-200 dark:divide-slate-800 dark:border-slate-800">
                    {detail.documents.map((doc) => {
                      const vr = docVerify[doc.id];
                      return (
                        <div key={doc.id} className="p-3.5 space-y-2">
                          <div className="flex flex-wrap items-center justify-between gap-2">
                            <div className="flex items-center gap-2 min-w-0">
                              <span className="truncate text-sm font-medium text-slate-900 dark:text-slate-100">
                                {DOC_LABELS[doc.doc_type] ?? doc.doc_type}
                              </span>
                              <span className="rounded bg-slate-100 px-2 py-0.5 text-xs font-medium text-slate-600 dark:bg-slate-800 dark:text-slate-300">
                                v{doc.version}
                              </span>
                            </div>
                            <div className="flex items-center gap-1.5 shrink-0">
                              <button
                                type="button"
                                disabled={docBusy === `ver-${doc.id}`}
                                onClick={() => void handleVerifyDoc(doc.id)}
                                className="inline-flex items-center gap-1 rounded border border-slate-300 bg-white px-2 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-100 disabled:opacity-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
                              >
                                <ShieldCheck className="h-3 w-3" />
                                Verify SHA-256
                              </button>
                              <button
                                type="button"
                                disabled={docBusy === `dl-${doc.id}`}
                                onClick={() =>
                                  void handleDownloadDoc(doc.id, doc.doc_type, doc.version)
                                }
                                className="inline-flex items-center gap-1 rounded border border-slate-300 bg-white px-2 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-100 disabled:opacity-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
                              >
                                <Download className="h-3 w-3" />
                                PDF
                              </button>
                            </div>
                          </div>
                          <div className="font-mono text-[11px] text-slate-500 break-all dark:text-slate-400">
                            SHA-256: {doc.sha256_hash}
                          </div>
                          {vr && (
                            <div
                              className={`inline-flex items-center gap-1.5 rounded-md border px-2 py-0.5 text-[11px] font-medium ${
                                vr.verified
                                  ? 'border-emerald-200 bg-emerald-50 text-emerald-800 dark:border-emerald-800/70 dark:bg-emerald-950/50 dark:text-emerald-200'
                                  : 'border-rose-200 bg-rose-50 text-rose-800 dark:border-rose-800/70 dark:bg-rose-950/50 dark:text-rose-200'
                              }`}
                            >
                              {vr.verified ? (
                                <>
                                  <CheckCircle2 className="h-3.5 w-3.5" />
                                  SHA-256 Verified ({(vr.size_bytes / 1024).toFixed(1)} KB)
                                </>
                              ) : (
                                <>
                                  <ShieldAlert className="h-3.5 w-3.5" />
                                  Hash Mismatch Detected
                                </>
                              )}
                            </div>
                          )}
                        </div>
                      );
                    })}
                  </div>
                )}
              </section>

              {/* Annual Hardware-Wallet Check-Ins */}
              <section>
                <div className="mb-2 flex flex-wrap items-center justify-between gap-2">
                  <div className="flex items-center gap-2 text-xs font-semibold uppercase tracking-wide text-slate-500 dark:text-slate-400">
                    <Clock className="h-4 w-4 text-brand" />
                    Annual Hardware-Wallet Check-Ins
                  </div>
                  {canManageCase && verifiedVault && detail.trust_case.status !== 'archived' && detail.trust_case.status !== 'triggered' && (
                    <div className="flex flex-wrap gap-1.5">
                      <button
                        type="button"
                        disabled={ciBusy === 'sweep'}
                        onClick={() => void handleSweepOverdue()}
                        className="rounded-md border border-slate-300 bg-white px-2.5 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-50 disabled:opacity-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
                      >
                        {ciBusy === 'sweep' ? 'Sweeping…' : 'Run Overdue Check'}
                      </button>
                      <button
                        type="button"
                        onClick={() => {
                          if (!ciSignerId && detail.signers[0]) {
                            setCiSignerId(detail.signers[0].id);
                          }
                          setCiShowForm((v) => !v);
                        }}
                        style={{ backgroundColor: 'var(--firm-primary)' }}
                        className="inline-flex items-center gap-1 rounded-md px-2.5 py-1 text-[11px] font-medium text-white hover:opacity-90"
                      >
                        <Plus className="h-3 w-3" /> Schedule Check-In
                      </button>
                    </div>
                  )}
                </div>

                {ciGlobalMsg && (
                  <div
                    className={`mb-2 rounded-lg border px-3 py-2 text-xs ${
                      ciGlobalMsg.ok
                        ? 'border-emerald-200 bg-emerald-50 text-emerald-800 dark:border-emerald-800/70 dark:bg-emerald-950/50 dark:text-emerald-200'
                        : 'border-rose-200 bg-rose-50 text-rose-800 dark:border-rose-800/70 dark:bg-rose-950/60 dark:text-rose-200'
                    }`}
                  >
                    {ciGlobalMsg.msg}
                  </div>
                )}

                {ciShowForm && (
                  <form
                    onSubmit={handleScheduleCheckIn}
                    className="mb-3 space-y-2 rounded-xl border border-slate-200 bg-slate-50 p-3 text-xs dark:border-slate-800 dark:bg-slate-950/60"
                  >
                    <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
                      <select
                        value={ciSignerId || detail.signers[0]?.id || ''}
                        onChange={(e) => setCiSignerId(e.target.value)}
                        className="rounded border border-slate-300 bg-white px-2.5 py-1.5 text-xs text-slate-900 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
                      >
                        {detail.signers.map((sg) => (
                          <option key={sg.id} value={sg.id}>
                            {ROLE_LABELS[sg.signer_role] ?? sg.signer_role} (
                            {shortenHex(sg.wallet_address)})
                          </option>
                        ))}
                      </select>
                      <input
                        type="date"
                        value={ciDueDate}
                        onChange={(e) => setCiDueDate(e.target.value)}
                        title="Optional due date (defaults to +1 year)"
                        className="rounded border border-slate-300 bg-white px-2.5 py-1.5 text-xs text-slate-900 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
                      />
                    </div>
                    <div className="flex justify-end gap-2">
                      <button
                        type="button"
                        onClick={() => setCiShowForm(false)}
                        className="rounded border border-slate-300 bg-white px-2.5 py-1 text-[11px] font-medium text-slate-700 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300"
                      >
                        Cancel
                      </button>
                      <button
                        type="submit"
                        disabled={ciBusy === 'schedule'}
                        style={{ backgroundColor: 'var(--firm-primary)' }}
                        className="rounded px-3 py-1 text-[11px] font-medium text-white hover:opacity-90 disabled:opacity-60"
                      >
                        {ciBusy === 'schedule' ? 'Scheduling…' : 'Save Check-In'}
                      </button>
                    </div>
                  </form>
                )}

                {detail.check_ins.length === 0 ? (
                  <p className="rounded-xl border border-dashed border-slate-300 bg-slate-50 p-4 text-sm text-slate-600 dark:border-slate-700 dark:bg-slate-950/50 dark:text-slate-400">
                    No annual check-ins scheduled yet. Deploy a verified 2-of-3 vault to enable
                    proof-of-life EIP-191 check-ins.
                  </p>
                ) : (
                  <div className="divide-y divide-slate-100 rounded-xl border border-slate-200 dark:divide-slate-800 dark:border-slate-800">
                    {detail.check_ins.map((ci) => {
                      const sg = detail.signers.find((s) => s.id === ci.vault_signer_id);
                      const isOpen = ci.status === 'pending' || ci.status === 'overdue';
                      const canSignCI =
                        isOpen &&
                        !!sg &&
                        detail.trust_case.status !== 'archived' &&
                        detail.trust_case.status !== 'triggered' &&
                        (ctx.role === 'firm_admin' ||
                          ctx.role === 'attorney' ||
                          ctx.role === 'client' ||
                          ctx.role === 'successor');
                      const hasSessionKey = sg ? !!getSessionSandboxSigner(sg.wallet_address) : false;
                      const fb = ciFeedback[ci.id];
                      const badgeClass =
                        ci.status === 'completed'
                          ? 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/50 dark:text-emerald-300 dark:border-emerald-800/70'
                          : ci.status === 'overdue'
                            ? 'bg-rose-50 text-rose-700 border-rose-200 dark:bg-rose-950/50 dark:text-rose-300 dark:border-rose-800/70'
                            : ci.status === 'skipped'
                              ? 'bg-slate-100 text-slate-600 border-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700'
                              : 'bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-950/50 dark:text-amber-300 dark:border-amber-800/70';

                      return (
                        <div key={ci.id} className="p-3.5 space-y-2">
                          <div className="flex flex-wrap items-center justify-between gap-2">
                            <div className="min-w-0">
                              <div className="flex flex-wrap items-center gap-2">
                                <span className="text-sm font-medium text-slate-900 dark:text-slate-100">
                                  {sg ? ROLE_LABELS[sg.signer_role] ?? sg.signer_role : 'Vault Signer'}
                                </span>
                                <span
                                  className={`rounded-full border px-2 py-0.5 text-[10px] font-semibold uppercase ${badgeClass}`}
                                >
                                  {ci.status}
                                </span>
                              </div>
                              <div className="mt-0.5 text-xs text-slate-500 dark:text-slate-400">
                                Due {new Date(ci.due_at).toLocaleDateString()}
                                {sg && (
                                  <>
                                    {' · '}
                                    <span className="font-mono">{shortenHex(sg.wallet_address)}</span>
                                  </>
                                )}
                                {ci.completed_at && (
                                  <> · Signed {new Date(ci.completed_at).toLocaleDateString()}</>
                                )}
                              </div>
                            </div>
                            {canSignCI && sg && (
                              <div className="flex flex-wrap gap-1.5 shrink-0">
                                {hasSessionKey && (
                                  <button
                                    type="button"
                                    disabled={ciBusy !== null}
                                    onClick={() =>
                                      void handleCheckInSign(ci.id, sg.wallet_address, 'session')
                                    }
                                    style={{ backgroundColor: 'var(--firm-primary)' }}
                                    className="rounded px-2.5 py-1 text-[11px] font-medium text-white hover:opacity-90 disabled:opacity-50"
                                  >
                                    Sign (Session Key)
                                  </button>
                                )}
                                <button
                                  type="button"
                                  disabled={ciBusy !== null}
                                  onClick={() =>
                                    void handleCheckInSign(ci.id, sg.wallet_address, 'wallet')
                                  }
                                  className="rounded border border-slate-300 bg-white px-2 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-100 disabled:opacity-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
                                >
                                  Sign w/ Wallet
                                </button>
                                <button
                                  type="button"
                                  disabled={ciBusy !== null}
                                  onClick={() =>
                                    void handleCheckInSign(ci.id, sg.wallet_address, 'wrong')
                                  }
                                  className="rounded border border-rose-200 bg-rose-50 px-2 py-1 text-[11px] font-medium text-rose-700 hover:bg-rose-100 disabled:opacity-50 dark:border-rose-800/70 dark:bg-rose-950/50 dark:text-rose-300"
                                >
                                  Test Wrong Key
                                </button>
                                {canManageCase && (
                                  <button
                                    type="button"
                                    disabled={ciBusy !== null}
                                    onClick={() => void handleSkipCheckIn(ci.id)}
                                    className="rounded border border-slate-300 bg-white px-2 py-1 text-[11px] font-medium text-slate-600 hover:bg-slate-100 disabled:opacity-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300"
                                  >
                                    Skip
                                  </button>
                                )}
                              </div>
                            )}
                          </div>
                          {fb && (
                            <div
                              className={`flex items-start gap-1.5 rounded-lg border px-2.5 py-1.5 text-[11px] ${
                                fb.ok
                                  ? 'border-emerald-200 bg-emerald-50 text-emerald-800 dark:border-emerald-800/70 dark:bg-emerald-950/50 dark:text-emerald-200'
                                  : 'border-rose-200 bg-rose-50 text-rose-800 dark:border-rose-800/70 dark:bg-rose-950/50 dark:text-rose-200'
                              }`}
                            >
                              {fb.ok ? (
                                <CheckCircle2 className="mt-0.5 h-3.5 w-3.5 shrink-0" />
                              ) : (
                                <ShieldAlert className="mt-0.5 h-3.5 w-3.5 shrink-0" />
                              )}
                              <span className="break-words">{fb.msg}</span>
                            </div>
                          )}
                        </div>
                      );
                    })}
                  </div>
                )}
              </section>

              {/* Case Audit Trail */}
              <section>
                <div className="mb-2 flex flex-wrap items-center justify-between gap-2">
                  <div className="text-xs font-semibold uppercase tracking-wide text-slate-500 dark:text-slate-400">
                    Case Audit Events (Append-Only)
                  </div>
                  {canManageCase && (
                    <div className="flex gap-1.5">
                      <button
                        type="button"
                        disabled={caseExportBusy !== null}
                        onClick={() => void handleExportCaseAudit('csv')}
                        className="inline-flex items-center gap-1 rounded border border-slate-300 bg-white px-2 py-0.5 text-[11px] font-medium text-slate-700 hover:bg-slate-100 disabled:opacity-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200"
                      >
                        <Download className="h-3 w-3" /> CSV
                      </button>
                      <button
                        type="button"
                        disabled={caseExportBusy !== null}
                        onClick={() => void handleExportCaseAudit('json')}
                        className="inline-flex items-center gap-1 rounded border border-slate-300 bg-white px-2 py-0.5 text-[11px] font-medium text-slate-700 hover:bg-slate-100 disabled:opacity-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200"
                      >
                        <Download className="h-3 w-3" /> JSON
                      </button>
                    </div>
                  )}
                </div>
                {caseExportMsg && (
                  <div
                    className={`mb-2 rounded-lg border px-2.5 py-1.5 font-mono text-[11px] ${
                      caseExportMsg.ok
                        ? 'border-emerald-200 bg-emerald-50 text-emerald-800 dark:border-emerald-800/70 dark:bg-emerald-950/50 dark:text-emerald-200'
                        : 'border-rose-200 bg-rose-50 text-rose-800 dark:border-rose-800/70 dark:bg-rose-950/50 dark:text-rose-200'
                    }`}
                  >
                    {caseExportMsg.msg}
                  </div>
                )}
                {detail.audit_logs.length === 0 ? (
                  <p className="text-sm text-slate-500 dark:text-slate-400">
                    No audit events recorded yet.
                  </p>
                ) : (
                  <div className="space-y-2">
                    {detail.audit_logs.map((log) => (
                      <div
                        key={log.id}
                        className="flex items-start justify-between gap-3 rounded-lg border border-slate-100 bg-slate-50 px-3 py-2 text-xs dark:border-slate-800 dark:bg-slate-950/60"
                      >
                        <div>
                          <span className="font-mono font-medium text-slate-800 dark:text-slate-200">
                            {log.action}
                          </span>
                          <div className="mt-0.5 text-slate-500 dark:text-slate-400">
                            {Object.entries(log.metadata)
                              .map(([k, v]) => `${k}: ${String(v)}`)
                              .join(' · ')}
                          </div>
                        </div>
                        <span className="shrink-0 text-slate-400 dark:text-slate-500">
                          {new Date(log.created_at).toLocaleDateString()}
                        </span>
                      </div>
                    ))}
                  </div>
                )}
              </section>
            </>
          )}
        </div>
      </div>

      {wizardOpen && detail && (
        <SafeVaultWizard
          ctx={ctx}
          detail={detail}
          onClose={() => setWizardOpen(false)}
          onDeployed={onRefresh}
        />
      )}
    </div>
  );
}
