import { useState } from 'react';
import {
  CheckCircle2,
  Clock,
  Eye,
  EyeOff,
  FileText,
  KeyRound,
  Lock,
  ShieldCheck,
  Wallet,
  X,
} from 'lucide-react';
import type { TrustCaseDetail } from '../types/domain';
import { StatusBadge, chainLabel, formatTopology, shortenHex } from './StatusBadge';

interface Props {
  detail: TrustCaseDetail | null;
  loading: boolean;
  onClose: () => void;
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

export function TrustCaseDrawer({ detail, loading, onClose }: Props) {
  const [expandedHints, setExpandedHints] = useState<Record<string, boolean>>({});

  if (!loading && !detail) return null;

  const toggleHint = (id: string) =>
    setExpandedHints((prev) => ({ ...prev, [id]: !prev[id] }));

  return (
    <div
      className="fixed inset-0 z-50 flex justify-end bg-slate-900/35 backdrop-blur-[1px]"
      onClick={onClose}
      role="dialog"
      aria-modal="true"
      aria-label="Trust case details"
    >
      <div
        className="flex h-full w-full max-w-2xl flex-col bg-white shadow-2xl border-l border-slate-200"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-start justify-between gap-4 border-b border-slate-200 px-6 py-5">
          <div className="min-w-0">
            {detail ? (
              <>
                <div className="flex flex-wrap items-center gap-2">
                  <StatusBadge status={detail.trust_case.status} />
                  <span className="rounded bg-slate-100 px-2 py-0.5 text-xs font-medium text-slate-600">
                    {detail.trust_case.governing_state} Law
                  </span>
                  <span className="rounded bg-brand-soft px-2 py-0.5 text-xs font-medium text-brand">
                    {formatTopology(detail.trust_case.key_topology)}
                  </span>
                </div>
                <h2 className="mt-2 truncate text-lg font-semibold text-slate-900">
                  {detail.trust_case.trust_name}
                </h2>
                <p className="mt-0.5 font-mono text-xs text-slate-500">
                  Case ID: {detail.trust_case.id}
                </p>
              </>
            ) : (
              <div className="h-6 w-56 animate-pulse rounded bg-slate-200" />
            )}
          </div>
          <button
            type="button"
            onClick={onClose}
            className="rounded-lg p-1.5 text-slate-500 hover:bg-slate-100 hover:text-slate-800"
            aria-label="Close drawer"
          >
            <X className="h-5 w-5" />
          </button>
        </div>

        <div className="flex-1 overflow-y-auto px-6 py-5 space-y-6">
          {loading || !detail ? (
            <div className="space-y-3">
              <div className="h-24 animate-pulse rounded-xl bg-slate-100" />
              <div className="h-32 animate-pulse rounded-xl bg-slate-100" />
              <div className="h-24 animate-pulse rounded-xl bg-slate-100" />
            </div>
          ) : (
            <>
              {/* Vault summary */}
              <section>
                <div className="mb-2 flex items-center gap-2 text-xs font-semibold uppercase tracking-wide text-slate-500">
                  <ShieldCheck className="h-4 w-4 text-brand" />
                  Non-Custodial Multi-Sig Vault
                </div>
                {detail.vaults.length === 0 ? (
                  <div className="rounded-xl border border-dashed border-slate-300 bg-slate-50 p-4 text-sm text-slate-600">
                    Vault not deployed yet. Complete signer onboarding and EIP-191 verification in
                    Phase 3 to deploy the <span className="font-medium">2-of-3 Safe</span>.
                  </div>
                ) : (
                  detail.vaults.map((v) => (
                    <div
                      key={v.id}
                      className="rounded-xl border border-slate-200 bg-slate-50 p-4 text-sm"
                    >
                      <div className="flex flex-wrap items-center justify-between gap-2">
                        <div className="font-mono text-xs font-medium text-slate-900 break-all">
                          {v.vault_address}
                        </div>
                        <span className="inline-flex items-center gap-1 rounded-full bg-emerald-50 border border-emerald-200 px-2 py-0.5 text-xs font-medium text-emerald-700">
                          <CheckCircle2 className="h-3.5 w-3.5" />
                          {v.threshold}-of-{v.signer_count} Verified
                        </span>
                      </div>
                      <div className="mt-3 grid grid-cols-2 sm:grid-cols-4 gap-3 text-xs">
                        <div>
                          <div className="text-slate-500">Network</div>
                          <div className="font-medium text-slate-900">{chainLabel(v.chain_id)}</div>
                        </div>
                        <div>
                          <div className="text-slate-500">Safe Version</div>
                          <div className="font-medium text-slate-900">{v.safe_version ?? '—'}</div>
                        </div>
                        <div>
                          <div className="text-slate-500">Firm Keys Held</div>
                          <div className="font-semibold text-emerald-700">0</div>
                        </div>
                        <div>
                          <div className="text-slate-500">Platform Keys Held</div>
                          <div className="font-semibold text-emerald-700">0</div>
                        </div>
                      </div>
                    </div>
                  ))
                )}
              </section>

              {/* Signers + Server-Blind Ciphertext Inspector */}
              <section>
                <div className="mb-2 flex items-center gap-2 text-xs font-semibold uppercase tracking-wide text-slate-500">
                  <KeyRound className="h-4 w-4 text-brand" />
                  Verified Signers & Server-Blind Hints
                </div>
                {detail.signers.length === 0 ? (
                  <div className="rounded-xl border border-dashed border-slate-300 bg-slate-50 p-4 text-sm text-slate-600">
                    No signers verified yet. Invitations are created during onboarding.
                  </div>
                ) : (
                  <div className="space-y-2.5">
                    {detail.signers.map((sg) => {
                      const isOpen = !!expandedHints[sg.id];
                      return (
                        <div
                          key={sg.id}
                          className="rounded-xl border border-slate-200 bg-white p-3.5"
                        >
                          <div className="flex flex-wrap items-center justify-between gap-2">
                            <div>
                              <div className="text-sm font-semibold text-slate-900">
                                {ROLE_LABELS[sg.signer_role] ?? sg.signer_role}
                              </div>
                              <div className="mt-0.5 text-xs text-slate-500">
                                {sg.hardware_label ?? sg.signer_type}
                              </div>
                            </div>
                            <div className="text-right">
                              <div className="font-mono text-xs text-slate-700">
                                {shortenHex(sg.wallet_address, 8, 6)}
                              </div>
                              {sg.verified_at ? (
                                <span className="mt-0.5 inline-flex items-center gap-1 text-[11px] font-medium text-emerald-700">
                                  <CheckCircle2 className="h-3 w-3" />
                                  EIP-191 verified
                                </span>
                              ) : (
                                <span className="mt-0.5 inline-flex items-center gap-1 text-[11px] font-medium text-amber-700">
                                  <Clock className="h-3 w-3" />
                                  Pending proof
                                </span>
                              )}
                            </div>
                          </div>

                          {sg.encrypted_location_hint && (
                            <div className="mt-3 border-t border-slate-100 pt-2.5">
                              <button
                                type="button"
                                onClick={() => toggleHint(sg.id)}
                                className="inline-flex items-center gap-1.5 text-xs font-medium text-brand hover:underline"
                              >
                                <Lock className="h-3.5 w-3.5" />
                                {isOpen ? (
                                  <>
                                    <EyeOff className="h-3.5 w-3.5" /> Hide server-stored ciphertext
                                  </>
                                ) : (
                                  <>
                                    <Eye className="h-3.5 w-3.5" /> Inspect what the Go server actually stores
                                  </>
                                )}
                              </button>
                              {isOpen && (
                                <pre className="mt-2 overflow-x-auto rounded-lg bg-slate-900 p-3 font-mono text-[11px] leading-relaxed text-emerald-300">
                                  {JSON.stringify(sg.encrypted_location_hint, null, 2)}
                                </pre>
                              )}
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
                <div className="mb-2 flex items-center gap-2 text-xs font-semibold uppercase tracking-wide text-slate-500">
                  <Wallet className="h-4 w-4 text-brand" />
                  Exhibit A Asset Inventory (Non-Vault Holdings)
                </div>
                {detail.asset_inventory.length === 0 ? (
                  <p className="rounded-xl border border-dashed border-slate-300 bg-slate-50 p-4 text-sm text-slate-600">
                    No external exchange accounts or legacy wallets recorded yet.
                  </p>
                ) : (
                  <div className="divide-y divide-slate-100 rounded-xl border border-slate-200">
                    {detail.asset_inventory.map((item) => (
                      <div key={item.id} className="flex items-center justify-between gap-4 p-3.5">
                        <div className="min-w-0">
                          <div className="truncate text-sm font-medium text-slate-900">
                            {item.institution_or_label}
                          </div>
                          <div className="text-xs text-slate-500">
                            {item.asset_category.replace('_', ' ')} · {item.network_hint ?? '—'}
                          </div>
                        </div>
                        <div className="shrink-0 font-mono text-xs text-slate-600">
                          {item.public_identifier ? shortenHex(item.public_identifier, 10, 6) : '—'}
                        </div>
                      </div>
                    ))}
                  </div>
                )}
              </section>

              {/* SHA-256 Documents */}
              <section>
                <div className="mb-2 flex items-center gap-2 text-xs font-semibold uppercase tracking-wide text-slate-500">
                  <FileText className="h-4 w-4 text-brand" />
                  Versioned Legal Exhibits (SHA-256 Fingerprinted)
                </div>
                {detail.documents.length === 0 ? (
                  <p className="rounded-xl border border-dashed border-slate-300 bg-slate-50 p-4 text-sm text-slate-600">
                    Draft exhibits are generated in Phase 4 once the vault is verified.
                  </p>
                ) : (
                  <div className="divide-y divide-slate-100 rounded-xl border border-slate-200">
                    {detail.documents.map((doc) => (
                      <div key={doc.id} className="p-3.5">
                        <div className="flex items-center justify-between gap-2">
                          <span className="text-sm font-medium text-slate-900">
                            {DOC_LABELS[doc.doc_type] ?? doc.doc_type}
                          </span>
                          <span className="rounded bg-slate-100 px-2 py-0.5 text-xs font-medium text-slate-600">
                            v{doc.version}
                          </span>
                        </div>
                        <div className="mt-1 font-mono text-[11px] text-slate-500 break-all">
                          SHA-256: {doc.sha256_hash}
                        </div>
                      </div>
                    ))}
                  </div>
                )}
              </section>

              {/* Case Audit Trail */}
              <section>
                <div className="mb-2 text-xs font-semibold uppercase tracking-wide text-slate-500">
                  Case Audit Events (Append-Only)
                </div>
                {detail.audit_logs.length === 0 ? (
                  <p className="text-sm text-slate-500">No audit events recorded yet.</p>
                ) : (
                  <div className="space-y-2">
                    {detail.audit_logs.map((log) => (
                      <div
                        key={log.id}
                        className="flex items-start justify-between gap-3 rounded-lg border border-slate-100 bg-slate-50 px-3 py-2 text-xs"
                      >
                        <div>
                          <span className="font-mono font-medium text-slate-800">{log.action}</span>
                          <div className="mt-0.5 text-slate-500">
                            {Object.entries(log.metadata)
                              .map(([k, v]) => `${k}: ${String(v)}`)
                              .join(' · ')}
                          </div>
                        </div>
                        <span className="shrink-0 text-slate-400">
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
    </div>
  );
}
