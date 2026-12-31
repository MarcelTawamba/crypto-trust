import { useEffect, useState } from 'react';
import type { FormEvent } from 'react';
import { ArrowLeft, CheckCircle2, Lock, ShieldAlert, ShieldCheck } from 'lucide-react';
import { ApiError, api } from '../lib/api';
import type { AcceptInvitationResponse, InvitationPreview } from '../types/domain';

interface Props {
  token: string;
  onExit: (accepted?: AcceptInvitationResponse) => void;
}

export function InviteAcceptView({ token, onExit }: Props) {
  const [preview, setPreview] = useState<InvitationPreview | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [fullName, setFullName] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [accepted, setAccepted] = useState<AcceptInvitationResponse | null>(null);

  useEffect(() => {
    let active = true;
    setLoading(true);
    setError(null);
    api
      .getInvitationPreview(token)
      .then((p) => {
        if (!active) return;
        setPreview(p);
        if (p.brand_primary_color) {
          document.documentElement.style.setProperty('--firm-primary', p.brand_primary_color);
        }
      })
      .catch((err) => {
        if (!active) return;
        if (err instanceof ApiError) {
          setError(`${err.code}: ${err.message}`);
        } else {
          setError('Unable to load invitation details.');
        }
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [token]);

  const handleAccept = async (e: FormEvent) => {
    e.preventDefault();
    setSubmitting(true);
    setError(null);
    try {
      const res = await api.acceptInvitation(token, fullName.trim());
      setAccepted(res);
    } catch (err) {
      if (err instanceof ApiError) {
        setError(`${err.code}: ${err.message}`);
      } else {
        setError('Unable to accept invitation.');
      }
    } finally {
      setSubmitting(false);
    }
  };

  const alreadyUsed = !!preview?.accepted_at;
  const expired = preview ? new Date(preview.expires_at).getTime() < Date.now() : false;

  return (
    <div className="min-h-screen bg-slate-50 flex flex-col items-center justify-center px-4 py-12">
      <div className="w-full max-w-lg rounded-2xl border border-slate-200 bg-white shadow-sm overflow-hidden">
        <div
          style={{ backgroundColor: preview?.brand_primary_color ?? '#0f766e' }}
          className="px-6 py-5 text-white"
        >
          <div className="flex items-center gap-2.5">
            <ShieldCheck className="h-6 w-6" />
            <div>
              <div className="text-sm font-semibold">{preview?.firm_name ?? 'Crypto Trust'}</div>
              <div className="text-xs opacity-85">Zero-Custody Trust Case Invitation</div>
            </div>
          </div>
        </div>

        <div className="p-6 space-y-5">
          {loading ? (
            <div className="space-y-3">
              <div className="h-6 w-2/3 animate-pulse rounded bg-slate-200" />
              <div className="h-20 animate-pulse rounded-xl bg-slate-100" />
            </div>
          ) : accepted ? (
            <div className="space-y-4">
              <div className="flex items-start gap-3 rounded-xl border border-emerald-200 bg-emerald-50 p-4 text-sm text-emerald-900">
                <CheckCircle2 className="mt-0.5 h-5 w-5 shrink-0 text-emerald-600" />
                <div>
                  <div className="font-semibold">Invitation accepted</div>
                  <p className="mt-1 text-xs text-emerald-800">
                    You have joined <strong>{preview?.trust_name}</strong> as{' '}
                    <span className="font-mono">{accepted.role}</span>. This single-use magic link
                    is now consumed and cannot be replayed.
                  </p>
                </div>
              </div>
              <button
                type="button"
                onClick={() => onExit(accepted)}
                style={{ backgroundColor: preview?.brand_primary_color ?? '#0f766e' }}
                className="w-full rounded-lg px-4 py-2.5 text-sm font-medium text-white hover:opacity-90"
              >
                Open Trust Case Portal
              </button>
            </div>
          ) : preview ? (
            <>
              <div className="rounded-xl border border-slate-200 bg-slate-50 p-4 space-y-2 text-sm">
                <div className="text-xs font-semibold uppercase tracking-wide text-slate-500">
                  Invited Trust Case
                </div>
                <div className="text-base font-semibold text-slate-900">{preview.trust_name}</div>
                <div className="flex flex-wrap gap-2 text-xs text-slate-600">
                  <span className="rounded bg-white border border-slate-200 px-2 py-0.5">
                    State: {preview.governing_state}
                  </span>
                  <span className="rounded bg-white border border-slate-200 px-2 py-0.5 font-mono">
                    Role: {preview.role}
                  </span>
                  <span className="rounded bg-white border border-slate-200 px-2 py-0.5">
                    {preview.email}
                  </span>
                </div>
              </div>

              <div className="flex items-start gap-2.5 rounded-xl border border-brand-soft bg-brand-soft p-3.5 text-xs text-slate-700">
                <Lock className="mt-0.5 h-4 w-4 shrink-0 text-brand" />
                <span>
                  <strong>Zero-Custody Guarantee:</strong> This portal will never ask for your
                  seed phrase, private key, or exchange password. Physical storage hints are
                  encrypted directly in your browser.
                </span>
              </div>

              {alreadyUsed || expired ? (
                <div className="flex items-start gap-2 rounded-xl border border-amber-200 bg-amber-50 p-3.5 text-xs text-amber-900">
                  <ShieldAlert className="mt-0.5 h-4 w-4 shrink-0 text-amber-600" />
                  <span>
                    {alreadyUsed
                      ? 'This invitation has already been accepted and cannot be reused.'
                      : 'This invitation has expired. Ask your estate attorney to send a new link.'}
                  </span>
                </div>
              ) : (
                <form onSubmit={handleAccept} className="space-y-4">
                  <div>
                    <label
                      htmlFor="invite-full-name"
                      className="block text-xs font-medium text-slate-700"
                    >
                      Your Full Legal Name
                    </label>
                    <input
                      id="invite-full-name"
                      required
                      minLength={2}
                      value={fullName}
                      onChange={(e) => setFullName(e.target.value)}
                      placeholder="e.g., Sarah Vance"
                      className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:border-slate-500 focus:outline-none focus:ring-2 focus:ring-slate-200"
                    />
                  </div>
                  <button
                    type="submit"
                    disabled={submitting}
                    style={{ backgroundColor: preview.brand_primary_color }}
                    className="w-full rounded-lg px-4 py-2.5 text-sm font-medium text-white hover:opacity-90 disabled:opacity-60"
                  >
                    {submitting ? 'Accepting…' : 'Accept Invitation'}
                  </button>
                </form>
              )}

              {error && (
                <div className="flex items-start gap-2 rounded-lg border border-rose-200 bg-rose-50 px-3 py-2 text-xs text-rose-800">
                  <ShieldAlert className="mt-0.5 h-4 w-4 shrink-0 text-rose-600" />
                  <span>{error}</span>
                </div>
              )}
            </>
          ) : (
            <div className="flex items-start gap-2 rounded-xl border border-rose-200 bg-rose-50 p-4 text-sm text-rose-800">
              <ShieldAlert className="mt-0.5 h-5 w-5 shrink-0 text-rose-600" />
              <span>{error ?? 'Invitation not found.'}</span>
            </div>
          )}

          <button
            type="button"
            onClick={() => onExit()}
            className="inline-flex items-center gap-1.5 text-xs font-medium text-slate-500 hover:text-slate-800"
          >
            <ArrowLeft className="h-3.5 w-3.5" />
            Back to Attorney Portal
          </button>
        </div>
      </div>
    </div>
  );
}
