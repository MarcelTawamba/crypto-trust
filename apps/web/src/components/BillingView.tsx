import { useCallback, useEffect, useState } from 'react';
import { CheckCircle2, CreditCard, ExternalLink, ShieldCheck } from 'lucide-react';
import { ApiError, api } from '../lib/api';
import type { SandboxContext } from '../lib/api';
import type { BillingSummaryResponse } from '../types/domain';

interface Props {
  ctx: SandboxContext;
}

function formatUSD(cents: number): string {
  return `$${(cents / 100).toLocaleString('en-US', { maximumFractionDigits: 0 })}`;
}

export function BillingView({ ctx }: Props) {
  const [summary, setSummary] = useState<BillingSummaryResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [actionMsg, setActionMsg] = useState<{ ok: boolean; msg: string } | null>(null);
  const [busyPlan, setBusyPlan] = useState<string | null>(null);

  const canView = ctx.role === 'firm_admin' || ctx.role === 'attorney';
  const canManage = ctx.role === 'firm_admin';

  const load = useCallback(async () => {
    if (!canView) {
      setSummary(null);
      setLoading(false);
      return;
    }
    setLoading(true);
    setError(null);
    try {
      const res = await api.getBillingSummary(ctx);
      setSummary(res);
    } catch (err) {
      setError(err instanceof ApiError ? `${err.code}: ${err.message}` : 'Failed to load billing.');
    } finally {
      setLoading(false);
    }
  }, [ctx, canView]);

  useEffect(() => {
    void load();
  }, [load]);

  const handleCheckout = async (planId: 'pay_as_you_go' | 'firm_pro') => {
    setBusyPlan(planId);
    setActionMsg(null);
    try {
      const sess = await api.createCheckoutSession(ctx, planId);
      setActionMsg({ ok: true, msg: `Stripe Checkout created (${sess.session_id}). Redirecting…` });
      window.open(sess.checkout_url, '_blank', 'noopener,noreferrer');
    } catch (err) {
      setActionMsg({
        ok: false,
        msg:
          err instanceof ApiError
            ? `${err.code}: ${err.message}`
            : 'Unable to start Stripe Checkout.',
      });
    } finally {
      setBusyPlan(null);
    }
  };

  const handlePortal = async () => {
    setBusyPlan('portal');
    setActionMsg(null);
    try {
      const sess = await api.createBillingPortalSession(ctx);
      window.open(sess.portal_url, '_blank', 'noopener,noreferrer');
    } catch (err) {
      setActionMsg({
        ok: false,
        msg:
          err instanceof ApiError
            ? `${err.code}: ${err.message}`
            : 'Unable to open Stripe Billing Portal.',
      });
    } finally {
      setBusyPlan(null);
    }
  };

  if (!canView) {
    return (
      <section className="rounded-2xl border border-slate-200 bg-white p-6 text-sm text-slate-600 dark:border-slate-800 dark:bg-slate-900 dark:text-slate-400">
        Switch role to <strong>Firm Admin</strong> or <strong>Attorney</strong> to inspect firm
        billing and Stripe feature-flag status (RBAC enforced server-side with HTTP 403).
      </section>
    );
  }

  return (
    <div className="space-y-6">
      <div className="rounded-2xl border border-amber-200 bg-amber-50 px-5 py-4 text-xs text-amber-900 dark:border-amber-800/70 dark:bg-amber-950/40 dark:text-amber-200">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <span>
            <strong>
              {summary?.billing_enabled ? 'Stripe Live/Test Mode Active' : 'Beta Pilot Mode (Feature Flag Off)'}:
            </strong>{' '}
            {summary?.billing_enabled
              ? 'Checkout sessions and HMAC-verified webhooks are enabled via stripe-go/v81.'
              : 'BILLING_ENABLED=false — zero charges are collected in sandbox/beta. Pricing previews reflect real active billable trust cases.'}
          </span>
          <span className="rounded-full border border-amber-300 bg-white px-2.5 py-0.5 font-mono text-[11px] font-medium text-amber-800 dark:border-amber-700 dark:bg-slate-900 dark:text-amber-300">
            mode: {summary?.mode ?? 'loading…'}
          </span>
        </div>
      </div>

      {error && (
        <div className="rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-800 dark:border-rose-800/70 dark:bg-rose-950/60 dark:text-rose-200">
          {error}
        </div>
      )}

      {actionMsg && (
        <div
          className={`rounded-xl border px-4 py-3 text-xs ${
            actionMsg.ok
              ? 'border-emerald-200 bg-emerald-50 text-emerald-800 dark:border-emerald-800/70 dark:bg-emerald-950/50 dark:text-emerald-200'
              : 'border-slate-300 bg-white text-slate-700 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200'
          }`}
        >
          {actionMsg.msg}
        </div>
      )}

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
        <div className="rounded-2xl border border-slate-200 bg-white p-4 dark:border-slate-800 dark:bg-slate-900">
          <div className="text-xs font-medium text-slate-500 dark:text-slate-400">Firm Tenant</div>
          <div className="mt-1.5 truncate text-base font-semibold text-slate-900 dark:text-slate-100">
            {summary?.firm_name ?? '—'}
          </div>
          <div className="mt-1 text-xs text-slate-500 dark:text-slate-400">
            Status:{' '}
            <span className="font-mono font-medium uppercase text-slate-700 dark:text-slate-200">
              {summary?.subscription_status ?? '—'}
            </span>
          </div>
        </div>
        <div className="rounded-2xl border border-slate-200 bg-white p-4 dark:border-slate-800 dark:bg-slate-900">
          <div className="text-xs font-medium text-slate-500 dark:text-slate-400">
            Active Billable Cases
          </div>
          <div className="mt-1.5 text-2xl font-semibold text-slate-900 dark:text-slate-100">
            {summary?.active_billable_cases ?? '—'}
          </div>
          <div className="mt-1 text-xs text-slate-500 dark:text-slate-400">
            active · check_in_due · triggered
          </div>
        </div>
        <div className="rounded-2xl border border-slate-200 bg-white p-4 dark:border-slate-800 dark:bg-slate-900">
          <div className="text-xs font-medium text-slate-500 dark:text-slate-400">
            Billing Portal
          </div>
          <div className="mt-2">
            {canManage ? (
              <button
                type="button"
                disabled={busyPlan === 'portal'}
                onClick={() => void handlePortal()}
                className="inline-flex items-center gap-1.5 rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-800 hover:bg-slate-50 disabled:opacity-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-100 dark:hover:bg-slate-700"
              >
                <ExternalLink className="h-3.5 w-3.5" />
                Manage Stripe Portal
              </button>
            ) : (
              <span className="text-xs text-slate-500 dark:text-slate-400">
                Requires <strong>Firm Admin</strong> role
              </span>
            )}
          </div>
        </div>
      </div>

      {loading ? (
        <div className="text-sm text-slate-500 dark:text-slate-400">Loading pricing catalog…</div>
      ) : (
        <div className="grid grid-cols-1 gap-5 md:grid-cols-2">
          {(summary?.plans ?? []).map((plan) => (
            <div
              key={plan.id}
              className={`flex flex-col rounded-2xl border bg-white p-6 dark:bg-slate-900 ${
                plan.recommended
                  ? 'border-brand ring-1 ring-brand-soft'
                  : 'border-slate-200 dark:border-slate-800'
              }`}
            >
              <div className="flex items-start justify-between gap-2">
                <div>
                  <h3 className="text-base font-semibold text-slate-900 dark:text-slate-100">
                    {plan.name}
                  </h3>
                  <p className="mt-1 text-xs text-slate-600 dark:text-slate-400">
                    {plan.description}
                  </p>
                </div>
                {plan.recommended && (
                  <span className="shrink-0 rounded-full bg-brand-soft px-2.5 py-0.5 text-[11px] font-medium text-brand">
                    Recommended
                  </span>
                )}
              </div>

              <div className="mt-5 flex items-baseline gap-2">
                <span className="text-3xl font-bold text-slate-900 dark:text-slate-100">
                  {formatUSD(plan.monthly_cents)}
                </span>
                <span className="text-xs text-slate-500 dark:text-slate-400">/mo</span>
                <span className="text-slate-300 dark:text-slate-700">+</span>
                <span className="text-xl font-semibold text-slate-900 dark:text-slate-100">
                  {formatUSD(plan.per_case_cents)}
                </span>
                <span className="text-xs text-slate-500 dark:text-slate-400">/ active case</span>
              </div>

              <div className="mt-4 rounded-xl border border-slate-100 bg-slate-50 px-3.5 py-2.5 text-xs text-slate-700 dark:border-slate-800 dark:bg-slate-950/60 dark:text-slate-300">
                Current firm estimate ({summary?.active_billable_cases ?? 0} active case
                {summary?.active_billable_cases === 1 ? '' : 's'}):{' '}
                <strong className="font-mono">{formatUSD(plan.estimated_total_cents)}</strong>
              </div>

              <ul className="mt-4 space-y-2 text-xs text-slate-600 dark:text-slate-400">
                <li className="flex items-center gap-2">
                  <CheckCircle2 className="h-3.5 w-3.5 text-emerald-600 dark:text-emerald-400" />
                  Zero-custody 2-of-3 Safe wizard &amp; EIP-191 signer proofs
                </li>
                <li className="flex items-center gap-2">
                  <CheckCircle2 className="h-3.5 w-3.5 text-emerald-600 dark:text-emerald-400" />
                  SHA-256 Exhibit A, Letter of Instruction &amp; Recovery Kit PDFs
                </li>
                <li className="flex items-center gap-2">
                  <CheckCircle2 className="h-3.5 w-3.5 text-emerald-600 dark:text-emerald-400" />
                  Annual EIP-191 check-ins &amp; tamper-evident CSV/JSON audit export
                </li>
              </ul>

              <div className="mt-auto pt-5">
                {canManage ? (
                  <button
                    type="button"
                    disabled={busyPlan === plan.id}
                    onClick={() => void handleCheckout(plan.id)}
                    style={plan.recommended ? { backgroundColor: 'var(--firm-primary)' } : undefined}
                    className={`inline-flex w-full items-center justify-center gap-2 rounded-lg px-4 py-2 text-xs font-semibold transition disabled:opacity-50 ${
                      plan.recommended
                        ? 'text-white hover:opacity-90'
                        : 'border border-slate-300 bg-white text-slate-800 hover:bg-slate-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-100 dark:hover:bg-slate-700'
                    }`}
                  >
                    <CreditCard className="h-3.5 w-3.5" />
                    {busyPlan === plan.id ? 'Creating Session…' : `Start ${plan.name} Checkout`}
                  </button>
                ) : (
                  <div className="rounded-lg border border-dashed border-slate-200 px-3 py-2 text-center text-[11px] text-slate-500 dark:border-slate-800 dark:text-slate-400">
                    Switch role to <strong>Firm Admin</strong> to launch Stripe Checkout
                  </div>
                )}
              </div>
            </div>
          ))}
        </div>
      )}

      <div className="flex items-center gap-2 rounded-xl border border-slate-200 bg-white px-4 py-3 text-xs text-slate-600 dark:border-slate-800 dark:bg-slate-900 dark:text-slate-400">
        <ShieldCheck className="h-4 w-4 shrink-0 text-emerald-600 dark:text-emerald-400" />
        <span>
          Stripe webhooks at <code>POST /api/v1/billing/webhook</code> fail closed with HTTP 503
          when unconfigured and verify <code>Stripe-Signature</code> HMAC before updating tenant
          subscription state.
        </span>
      </div>
    </div>
  );
}
