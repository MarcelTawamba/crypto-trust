import { useMemo, useState } from 'react';
import {
  CheckCircle2,
  Cpu,
  KeyRound,
  ShieldAlert,
  ShieldCheck,
  Wallet,
  X,
} from 'lucide-react';
import type { Address } from 'viem';
import { ApiError, api } from '../lib/api';
import type { SandboxContext } from '../lib/api';
import {
  BASE_SEPOLIA_CHAIN_ID,
  SAFE_VERSION,
  connectInjectedWallet,
  createSandboxSigner,
  deploySafeOnBaseSepolia,
  encodeCreateProxyWithNonceData,
  signWithInjectedWallet,
  simulateSandboxSafeDeployment,
  type EphemeralSandboxSigner,
} from '../lib/safeWizard';
import type { SignerRole, TrustCaseDetail } from '../types/domain';
import { shortenHex } from './StatusBadge';

interface Props {
  ctx: SandboxContext;
  detail: TrustCaseDetail;
  onClose: () => void;
  onDeployed: (caseId: string) => Promise<void>;
}

const REQUIRED_SLOTS: { role: SignerRole; title: string; defaultLabel: string }[] = [
  {
    role: 'grantor_primary',
    title: 'Key 1 · Grantor Daily Wallet',
    defaultLabel: 'Ledger Flex — Daily',
  },
  {
    role: 'grantor_backup',
    title: 'Key 2 · Grantor Estate Backup',
    defaultLabel: 'Trezor Safe 5 — Bank Box',
  },
  {
    role: 'successor_trustee',
    title: 'Key 3 · Successor Trustee',
    defaultLabel: 'Ledger Stax — Heir',
  },
];

export function SafeVaultWizard({ ctx, detail, onClose, onDeployed }: Props) {
  const [step, setStep] = useState<1 | 2 | 3>(1);
  const [mode, setMode] = useState<'sandbox' | 'wallet'>('sandbox');
  const [ephemeralKeys, setEphemeralKeys] = useState<Record<string, EphemeralSandboxSigner>>({});
  const [walletAddresses, setWalletAddresses] = useState<Record<string, string>>({});
  const [labels, setLabels] = useState<Record<string, string>>(() => ({
    grantor_primary: 'Ledger Flex — Daily',
    grantor_backup: 'Trezor Safe 5 — Bank Box',
    successor_trustee: 'Ledger Stax — Heir',
  }));
  const [busyRole, setBusyRole] = useState<string | null>(null);
  const [slotFeedback, setSlotFeedback] = useState<Record<string, { ok: boolean; msg: string }>>(
    {},
  );
  const [deployBusy, setDeployBusy] = useState(false);
  const [deployError, setDeployError] = useState<string | null>(null);
  const [saltNonce] = useState<bigint>(() => BigInt(Date.now()));

  const existingByRole = useMemo(() => {
    const map: Record<string, (typeof detail.signers)[number]> = {};
    for (const sg of detail.signers) {
      map[sg.signer_role] = sg;
    }
    return map;
  }, [detail.signers]);

  const verifiedCount = REQUIRED_SLOTS.filter((s) => !!existingByRole[s.role]?.verified_at).length;

  const ownerAddresses = useMemo(
    () =>
      REQUIRED_SLOTS.map(
        (s) =>
          (existingByRole[s.role]?.wallet_address ??
            ephemeralKeys[s.role]?.address ??
            walletAddresses[s.role]) as Address | undefined,
      ).filter((a): a is Address => !!a && /^0x[0-9a-fA-F]{40}$/.test(a)),
    [existingByRole, ephemeralKeys, walletAddresses],
  );

  const calldataPreview = useMemo(() => {
    if (ownerAddresses.length !== 3) return null;
    try {
      return encodeCreateProxyWithNonceData(ownerAddresses, 2, saltNonce);
    } catch {
      return null;
    }
  }, [ownerAddresses, saltNonce]);

  const handleSandboxVerify = async (role: SignerRole, useWrongSigner = false) => {
    setBusyRole(role);
    setSlotFeedback((p) => ({ ...p, [role]: { ok: true, msg: 'Issuing Go EIP-191 challenge…' } }));
    try {
      const signer = ephemeralKeys[role] ?? createSandboxSigner();
      if (!ephemeralKeys[role]) {
        setEphemeralKeys((p) => ({ ...p, [role]: signer }));
      }
      const ch = await api.issueSignerChallenge(ctx, detail.trust_case.id, {
        signer_role: role,
        signer_type: 'hardware_wallet',
        wallet_address: signer.address,
        hardware_label: labels[role],
        chain_id: BASE_SEPOLIA_CHAIN_ID,
      });

      const signingAccount = useWrongSigner ? createSandboxSigner() : signer;
      const sig = await signingAccount.signMessage(ch.challenge_message);

      await api.verifySignerSignature(ctx, detail.trust_case.id, ch.signer.id, sig);
      setSlotFeedback((p) => ({
        ...p,
        [role]: {
          ok: true,
          msg: `Verified server-side by Go ecrecover (${shortenHex(signer.address, 6, 4)}). Single-use nonce consumed.`,
        },
      }));
      await onDeployed(detail.trust_case.id);
    } catch (err) {
      if (err instanceof ApiError) {
        setSlotFeedback((p) => ({
          ...p,
          [role]: {
            ok: false,
            msg: useWrongSigner
              ? `Expected block! Go returned HTTP ${err.status} (${err.code}): forged signer rejected.`
              : `HTTP ${err.status} (${err.code}): ${err.message}`,
          },
        }));
      } else {
        setSlotFeedback((p) => ({
          ...p,
          [role]: { ok: false, msg: err instanceof Error ? err.message : 'Verification failed.' },
        }));
      }
    } finally {
      setBusyRole(null);
    }
  };

  const handleWalletVerify = async (role: SignerRole) => {
    setBusyRole(role);
    setSlotFeedback((p) => ({ ...p, [role]: { ok: true, msg: 'Connecting browser wallet…' } }));
    try {
      const addr = await connectInjectedWallet();
      setWalletAddresses((p) => ({ ...p, [role]: addr }));

      const ch = await api.issueSignerChallenge(ctx, detail.trust_case.id, {
        signer_role: role,
        signer_type: 'hardware_wallet',
        wallet_address: addr,
        hardware_label: labels[role],
        chain_id: BASE_SEPOLIA_CHAIN_ID,
      });

      setSlotFeedback((p) => ({
        ...p,
        [role]: { ok: true, msg: 'Approve EIP-191 personal_sign prompt in your wallet…' },
      }));
      const sig = await signWithInjectedWallet(addr, ch.challenge_message);
      await api.verifySignerSignature(ctx, detail.trust_case.id, ch.signer.id, sig);
      setSlotFeedback((p) => ({
        ...p,
        [role]: {
          ok: true,
          msg: `Verified via Go ecrecover (${shortenHex(addr, 6, 4)}).`,
        },
      }));
      await onDeployed(detail.trust_case.id);
    } catch (err) {
      setSlotFeedback((p) => ({
        ...p,
        [role]: { ok: false, msg: err instanceof Error ? err.message : 'Wallet verification failed.' },
      }));
    } finally {
      setBusyRole(null);
    }
  };

  const handleDeploy = async () => {
    if (ownerAddresses.length !== 3) return;
    setDeployBusy(true);
    setDeployError(null);
    try {
      const deployment =
        mode === 'wallet'
          ? await deploySafeOnBaseSepolia(
              await connectInjectedWallet(),
              ownerAddresses,
              2,
              saltNonce,
            )
          : simulateSandboxSafeDeployment(ownerAddresses, 2, saltNonce);

      await api.deployVault(ctx, detail.trust_case.id, {
        chain_id: BASE_SEPOLIA_CHAIN_ID,
        vault_address: deployment.vaultAddress,
        safe_version: SAFE_VERSION,
        deployment_tx_hash: deployment.deploymentTxHash,
        threshold: 2,
      });
      await onDeployed(detail.trust_case.id);
      onClose();
    } catch (err) {
      if (err instanceof ApiError) {
        setDeployError(`HTTP ${err.status} (${err.code}): ${err.message}`);
      } else {
        setDeployError(err instanceof Error ? err.message : 'Deployment failed.');
      }
    } finally {
      setDeployBusy(false);
    }
  };

  return (
    <div
      className="fixed inset-0 z-[60] flex items-center justify-center bg-slate-900/50 p-4 backdrop-blur-[2px] dark:bg-black/70"
      role="dialog"
      aria-modal="true"
      aria-label="2-of-3 Safe vault setup wizard"
      onClick={onClose}
    >
      <div
        className="flex max-h-[90vh] w-full max-w-2xl flex-col overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-2xl dark:border-slate-800 dark:bg-slate-900"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-start justify-between gap-4 border-b border-slate-200 px-6 py-4 dark:border-slate-800">
          <div>
            <h2 className="text-base font-semibold text-slate-900 dark:text-slate-100">
              Guided 2-of-3 Safe Vault Wizard (Base Sepolia)
            </h2>
            <p className="text-xs text-slate-500 dark:text-slate-400">
              {detail.trust_case.trust_name} · Safe v{SAFE_VERSION} · Platform holds 0 keys
            </p>
          </div>
          <button
            type="button"
            onClick={onClose}
            className="rounded-lg p-1.5 text-slate-500 hover:bg-slate-100 dark:text-slate-400 dark:hover:bg-slate-800"
            aria-label="Close wizard"
          >
            <X className="h-5 w-5" />
          </button>
        </div>

        {/* Stepper + Mode toggle */}
        <div className="flex flex-wrap items-center justify-between gap-3 border-b border-slate-100 bg-slate-50 px-6 py-3 text-xs dark:border-slate-800 dark:bg-slate-950/60">
          <div className="flex items-center gap-2 font-medium">
            {([1, 2, 3] as const).map((s) => (
              <button
                key={s}
                type="button"
                onClick={() => setStep(s)}
                className={`rounded-full px-3 py-1 transition ${
                  step === s
                    ? 'bg-brand-soft text-brand border border-brand-soft'
                    : 'text-slate-500 hover:bg-slate-200/70 dark:text-slate-400 dark:hover:bg-slate-800'
                }`}
              >
                {s === 1 && `1. Verify Signers (${verifiedCount}/3)`}
                {s === 2 && '2. Review 2-of-3 Safe'}
                {s === 3 && '3. Deploy & Activate'}
              </button>
            ))}
          </div>

          <div className="inline-flex rounded-lg border border-slate-200 bg-white p-0.5 dark:border-slate-700 dark:bg-slate-900">
            <button
              type="button"
              onClick={() => setMode('sandbox')}
              className={`inline-flex items-center gap-1 rounded-md px-2.5 py-1 text-[11px] font-medium ${
                mode === 'sandbox'
                  ? 'bg-slate-900 text-white dark:bg-slate-100 dark:text-slate-900'
                  : 'text-slate-600 dark:text-slate-400'
              }`}
            >
              <Cpu className="h-3 w-3" /> Sandbox Signer
            </button>
            <button
              type="button"
              onClick={() => setMode('wallet')}
              className={`inline-flex items-center gap-1 rounded-md px-2.5 py-1 text-[11px] font-medium ${
                mode === 'wallet'
                  ? 'bg-slate-900 text-white dark:bg-slate-100 dark:text-slate-900'
                  : 'text-slate-600 dark:text-slate-400'
              }`}
            >
              <Wallet className="h-3 w-3" /> MetaMask / Ledger
            </button>
          </div>
        </div>

        <div className="flex-1 overflow-y-auto px-6 py-5 space-y-4">
          {step === 1 && (
            <>
              <div className="rounded-xl border border-brand-soft bg-brand-soft px-4 py-3 text-xs text-slate-700 dark:text-slate-200">
                {mode === 'sandbox' ? (
                  <span>
                    <strong>Sandbox Signer Mode:</strong> Generates ephemeral secp256k1 keys strictly
                    in browser RAM so you can sign <em>real</em> EIP-191 messages verified by Go&apos;s{' '}
                    <code>ecrecover</code> — zero private keys ever leave your browser.
                  </span>
                ) : (
                  <span>
                    <strong>Live Wallet Mode:</strong> Connects your injected wallet (MetaMask /
                    Ledger / Rabby) to prove key control via EIP-191 <code>personal_sign</code>.
                  </span>
                )}
              </div>

              <div className="space-y-3">
                {REQUIRED_SLOTS.map((slot) => {
                  const existing = existingByRole[slot.role];
                  const isVerified = !!existing?.verified_at;
                  const fb = slotFeedback[slot.role];
                  const isBusy = busyRole === slot.role;

                  return (
                    <div
                      key={slot.role}
                      className="rounded-xl border border-slate-200 bg-white p-4 dark:border-slate-800 dark:bg-slate-950/40"
                    >
                      <div className="flex flex-wrap items-center justify-between gap-2">
                        <div className="flex items-center gap-2">
                          <KeyRound className="h-4 w-4 text-brand" />
                          <span className="text-sm font-semibold text-slate-900 dark:text-slate-100">
                            {slot.title}
                          </span>
                        </div>
                        {isVerified ? (
                          <span className="inline-flex items-center gap-1 rounded-full bg-emerald-50 border border-emerald-200 px-2.5 py-0.5 text-[11px] font-medium text-emerald-700 dark:border-emerald-800/70 dark:bg-emerald-950/60 dark:text-emerald-300">
                            <CheckCircle2 className="h-3.5 w-3.5" />
                            EIP-191 Verified
                          </span>
                        ) : (
                          <span className="text-[11px] text-slate-500 dark:text-slate-400">
                            Awaiting signature proof
                          </span>
                        )}
                      </div>

                      <div className="mt-2.5 flex flex-wrap items-center gap-2">
                        <input
                          value={labels[slot.role] ?? slot.defaultLabel}
                          onChange={(e) =>
                            setLabels((p) => ({ ...p, [slot.role]: e.target.value }))
                          }
                          placeholder="Hardware device label"
                          className="min-w-[160px] flex-1 rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs text-slate-900 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
                        />
                        {existing?.wallet_address && (
                          <span className="rounded bg-slate-100 px-2 py-1 font-mono text-[11px] text-slate-700 dark:bg-slate-800 dark:text-slate-300">
                            {shortenHex(existing.wallet_address, 6, 4)}
                          </span>
                        )}
                      </div>

                      <div className="mt-3 flex flex-wrap items-center gap-2">
                        {mode === 'sandbox' ? (
                          <>
                            <button
                              type="button"
                              disabled={isBusy}
                              onClick={() => void handleSandboxVerify(slot.role, false)}
                              style={{ backgroundColor: 'var(--firm-primary)' }}
                              className="rounded-lg px-3 py-1.5 text-xs font-medium text-white hover:opacity-90 disabled:opacity-60"
                            >
                              {isBusy
                                ? 'Signing & Verifying…'
                                : isVerified
                                  ? 'Re-verify with Fresh Signer'
                                  : 'Generate & Sign EIP-191'}
                            </button>
                            <button
                              type="button"
                              disabled={isBusy}
                              onClick={() => void handleSandboxVerify(slot.role, true)}
                              className="rounded-lg border border-rose-200 bg-rose-50 px-2.5 py-1.5 text-xs font-medium text-rose-700 hover:bg-rose-100 dark:border-rose-800/70 dark:bg-rose-950/40 dark:text-rose-300"
                            >
                              Test Wrong Signer (Expect 422)
                            </button>
                          </>
                        ) : (
                          <button
                            type="button"
                            disabled={isBusy}
                            onClick={() => void handleWalletVerify(slot.role)}
                            style={{ backgroundColor: 'var(--firm-primary)' }}
                            className="rounded-lg px-3 py-1.5 text-xs font-medium text-white hover:opacity-90 disabled:opacity-60"
                          >
                            {isBusy ? 'Waiting for Wallet…' : 'Connect & Sign EIP-191'}
                          </button>
                        )}
                      </div>

                      {fb && (
                        <div
                          className={`mt-2.5 flex items-start gap-1.5 rounded-lg border px-2.5 py-1.5 text-[11px] ${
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
                          <span>{fb.msg}</span>
                        </div>
                      )}
                    </div>
                  );
                })}
              </div>
            </>
          )}

          {step === 2 && (
            <div className="space-y-4">
              <div className="rounded-xl border border-slate-200 bg-slate-50 p-4 text-xs space-y-3 dark:border-slate-800 dark:bg-slate-950/60">
                <div className="grid grid-cols-2 sm:grid-cols-4 gap-3">
                  <div>
                    <div className="text-slate-500 dark:text-slate-400">Network</div>
                    <div className="font-semibold text-slate-900 dark:text-slate-100">
                      Base Sepolia ({BASE_SEPOLIA_CHAIN_ID})
                    </div>
                  </div>
                  <div>
                    <div className="text-slate-500 dark:text-slate-400">Contract</div>
                    <div className="font-semibold text-slate-900 dark:text-slate-100">
                      Safe v{SAFE_VERSION}
                    </div>
                  </div>
                  <div>
                    <div className="text-slate-500 dark:text-slate-400">Threshold</div>
                    <div className="font-semibold text-slate-900 dark:text-slate-100">2-of-3</div>
                  </div>
                  <div>
                    <div className="text-slate-500 dark:text-slate-400">Platform / Firm Keys</div>
                    <div className="font-semibold text-emerald-700 dark:text-emerald-400">0</div>
                  </div>
                </div>

                <div>
                  <div className="text-slate-500 mb-1 dark:text-slate-400">Verified Owners</div>
                  <div className="space-y-1">
                    {REQUIRED_SLOTS.map((slot) => (
                      <div
                        key={slot.role}
                        className="flex items-center justify-between font-mono text-[11px] rounded bg-white px-2.5 py-1.5 border border-slate-200 dark:border-slate-800 dark:bg-slate-900"
                      >
                        <span className="text-slate-600 dark:text-slate-400">{slot.role}</span>
                        <span className="text-slate-900 dark:text-slate-100">
                          {existingByRole[slot.role]?.wallet_address ?? 'Not verified'}
                        </span>
                      </div>
                    ))}
                  </div>
                </div>
              </div>

              {calldataPreview && (
                <div>
                  <div className="text-xs font-semibold uppercase tracking-wide text-slate-500 dark:text-slate-400">
                    SafeProxyFactory.createProxyWithNonce Calldata Preview
                  </div>
                  <pre className="mt-1.5 max-h-36 overflow-auto rounded-xl bg-slate-950 p-3 font-mono text-[10px] leading-relaxed text-emerald-300 border border-slate-800 break-all whitespace-pre-wrap">
                    {calldataPreview}
                  </pre>
                </div>
              )}
            </div>
          )}

          {step === 3 && (
            <div className="space-y-4">
              <div className="rounded-xl border border-slate-200 bg-slate-50 p-5 text-sm space-y-2 dark:border-slate-800 dark:bg-slate-950/60">
                <div className="flex items-center gap-2 font-semibold text-slate-900 dark:text-slate-100">
                  <ShieldCheck className="h-5 w-5 text-brand" />
                  Ready to Deploy 2-of-3 Safe Smart Account
                </div>
                <p className="text-xs text-slate-600 dark:text-slate-400">
                  {mode === 'sandbox'
                    ? 'Finalizes a deterministic Base Sepolia Sandbox Safe address and valid 64-hex transaction hash, marks all 3 signers verified, and transitions this trust case to Active.'
                    : 'Switches MetaMask to Base Sepolia (84532), submits SafeProxyFactory.createProxyWithNonce, records the deployment tx hash, and activates the trust case.'}
                </p>
              </div>

              {verifiedCount < 3 && (
                <div className="flex items-start gap-2 rounded-xl border border-amber-200 bg-amber-50 p-3.5 text-xs text-amber-900 dark:border-amber-800/70 dark:bg-amber-950/50 dark:text-amber-200">
                  <ShieldAlert className="mt-0.5 h-4 w-4 shrink-0 text-amber-600 dark:text-amber-400" />
                  <span>
                    Only {verifiedCount}/3 signers are verified. The Go API will fail closed with{' '}
                    <code>422 unverified_signers</code> until all 3 pass EIP-191 verification.
                  </span>
                </div>
              )}

              {deployError && (
                <div className="flex items-start gap-2 rounded-xl border border-rose-200 bg-rose-50 p-3.5 text-xs text-rose-800 dark:border-rose-800/70 dark:bg-rose-950/60 dark:text-rose-200">
                  <ShieldAlert className="mt-0.5 h-4 w-4 shrink-0 text-rose-600 dark:text-rose-400" />
                  <span>{deployError}</span>
                </div>
              )}

              <button
                type="button"
                disabled={deployBusy || verifiedCount < 3}
                onClick={() => void handleDeploy()}
                style={{ backgroundColor: 'var(--firm-primary)' }}
                className="w-full rounded-xl px-4 py-3 text-sm font-semibold text-white shadow-sm hover:opacity-90 disabled:opacity-50"
              >
                {deployBusy
                  ? 'Deploying 2-of-3 Safe…'
                  : mode === 'sandbox'
                    ? 'Finalize Sandbox 2-of-3 Safe & Activate Case'
                    : 'Deploy Safe on Base Sepolia & Activate Case'}
              </button>
            </div>
          )}
        </div>

        <div className="flex items-center justify-between border-t border-slate-200 px-6 py-3.5 dark:border-slate-800">
          <button
            type="button"
            disabled={step === 1}
            onClick={() => setStep((s) => (s > 1 ? ((s - 1) as 1 | 2 | 3) : s))}
            className="rounded-lg border border-slate-300 px-3.5 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50 disabled:opacity-40 dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-800"
          >
            Back
          </button>
          {step < 3 && (
            <button
              type="button"
              onClick={() => setStep((s) => (s < 3 ? ((s + 1) as 1 | 2 | 3) : s))}
              style={{ backgroundColor: 'var(--firm-primary)' }}
              className="rounded-lg px-4 py-1.5 text-xs font-medium text-white hover:opacity-90"
            >
              Next Step
            </button>
          )}
        </div>
      </div>
    </div>
  );
}
