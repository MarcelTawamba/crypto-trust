import { useState } from 'react';
import type { FormEvent } from 'react';
import { AlertTriangle, ShieldAlert, X } from 'lucide-react';
import type { CreateTrustCaseInput, KeyTopology } from '../types/domain';
import { ApiError } from '../lib/api';
import { detectPotentialSecret } from '../lib/secretGuard';

interface Props {
  open: boolean;
  onClose: () => void;
  onCreate: (input: CreateTrustCaseInput) => Promise<void>;
}

const US_STATES = ['TX', 'WY', 'DE', 'SD', 'NV', 'CA', 'NY', 'FL'];

export function NewTrustCaseModal({ open, onClose, onCreate }: Props) {
  const [trustName, setTrustName] = useState('');
  const [governingState, setGoverningState] = useState('TX');
  const [keyTopology, setKeyTopology] = useState<KeyTopology>('grantor_majority_2_of_3');
  const [clientEmail, setClientEmail] = useState('');
  const [successorEmail, setSuccessorEmail] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  if (!open) return null;

  const clientWarning = detectPotentialSecret(trustName);

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setError(null);
    setSubmitting(true);
    try {
      await onCreate({
        trust_name: trustName.trim(),
        governing_state: governingState,
        key_topology: keyTopology,
        client_email: clientEmail.trim() || undefined,
        successor_email: successorEmail.trim() || undefined,
      });
      setTrustName('');
      setClientEmail('');
      setSuccessorEmail('');
      onClose();
    } catch (err) {
      if (err instanceof ApiError) {
        setError(`${err.code}: ${err.message}`);
      } else {
        setError('Unable to create trust case.');
      }
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/40 p-4 backdrop-blur-[1px] dark:bg-black/60"
      role="dialog"
      aria-modal="true"
      aria-label="Create new trust case"
      onClick={onClose}
    >
      <div
        className="w-full max-w-lg rounded-2xl border border-slate-200 bg-white shadow-xl dark:border-slate-800 dark:bg-slate-900"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center justify-between border-b border-slate-200 px-6 py-4 dark:border-slate-800">
          <div>
            <h2 className="text-base font-semibold text-slate-900 dark:text-slate-100">
              New Trust Case
            </h2>
            <p className="text-xs text-slate-500 dark:text-slate-400">
              Creates a zero-custody workflow case. Never enter private keys or seed phrases.
            </p>
          </div>
          <button
            type="button"
            onClick={onClose}
            className="rounded-lg p-1.5 text-slate-500 hover:bg-slate-100 dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-slate-200"
            aria-label="Close modal"
          >
            <X className="h-5 w-5" />
          </button>
        </div>

        <form onSubmit={handleSubmit} className="space-y-4 px-6 py-5">
          <div>
            <label
              className="block text-xs font-medium text-slate-700 dark:text-slate-300"
              htmlFor="trust-name"
            >
              Trust Name
            </label>
            <input
              id="trust-name"
              required
              minLength={3}
              value={trustName}
              onChange={(e) => setTrustName(e.target.value)}
              placeholder="e.g., The Rivera Family Revocable Trust"
              className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-slate-500 focus:outline-none focus:ring-2 focus:ring-slate-200 dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100 dark:placeholder-slate-500 dark:focus:border-slate-500 dark:focus:ring-slate-800"
            />
            {clientWarning && (
              <div className="mt-2 flex items-start gap-2 rounded-lg border border-amber-300 bg-amber-50 px-3 py-2 text-xs text-amber-900 dark:border-amber-800 dark:bg-amber-950/60 dark:text-amber-200">
                <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0 text-amber-600 dark:text-amber-400" />
                <span>{clientWarning}</span>
              </div>
            )}
          </div>

          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div>
              <label
                className="block text-xs font-medium text-slate-700 dark:text-slate-300"
                htmlFor="gov-state"
              >
                Governing State
              </label>
              <select
                id="gov-state"
                value={governingState}
                onChange={(e) => setGoverningState(e.target.value)}
                className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-slate-500 focus:outline-none focus:ring-2 focus:ring-slate-200 dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100 dark:focus:ring-slate-800"
              >
                {US_STATES.map((st) => (
                  <option key={st} value={st}>
                    {st}
                  </option>
                ))}
              </select>
            </div>
            <div>
              <label
                className="block text-xs font-medium text-slate-700 dark:text-slate-300"
                htmlFor="key-topology"
              >
                Key Custody Topology
              </label>
              <select
                id="key-topology"
                value={keyTopology}
                onChange={(e) => setKeyTopology(e.target.value as KeyTopology)}
                className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-slate-500 focus:outline-none focus:ring-2 focus:ring-slate-200 dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100 dark:focus:ring-slate-800"
              >
                <option value="grantor_majority_2_of_3">Model A · Grantor-Majority 2-of-3</option>
                <option value="collaborative_advisor_2_of_3">
                  Model B · Collaborative Advisor 2-of-3
                </option>
                <option value="timelocked_recovery">Model C · Timelocked Recovery (Phase 2)</option>
              </select>
            </div>
          </div>

          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div>
              <label
                className="block text-xs font-medium text-slate-700 dark:text-slate-300"
                htmlFor="client-email"
              >
                Grantor (Client) Email
              </label>
              <input
                id="client-email"
                type="email"
                value={clientEmail}
                onChange={(e) => setClientEmail(e.target.value)}
                placeholder="client@example.com"
                className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-slate-500 focus:outline-none focus:ring-2 focus:ring-slate-200 dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100 dark:placeholder-slate-500 dark:focus:ring-slate-800"
              />
            </div>
            <div>
              <label
                className="block text-xs font-medium text-slate-700 dark:text-slate-300"
                htmlFor="successor-email"
              >
                Successor Trustee Email
              </label>
              <input
                id="successor-email"
                type="email"
                value={successorEmail}
                onChange={(e) => setSuccessorEmail(e.target.value)}
                placeholder="heir@example.com"
                className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-slate-500 focus:outline-none focus:ring-2 focus:ring-slate-200 dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100 dark:placeholder-slate-500 dark:focus:ring-slate-800"
              />
            </div>
          </div>

          {error && (
            <div className="flex items-start gap-2 rounded-lg border border-rose-200 bg-rose-50 px-3 py-2 text-xs text-rose-800 dark:border-rose-800 dark:bg-rose-950/60 dark:text-rose-200">
              <ShieldAlert className="mt-0.5 h-4 w-4 shrink-0 text-rose-600 dark:text-rose-400" />
              <span className="break-words">{error}</span>
            </div>
          )}

          <div className="flex items-center justify-end gap-2 border-t border-slate-100 pt-4 dark:border-slate-800">
            <button
              type="button"
              onClick={onClose}
              className="rounded-lg border border-slate-300 px-4 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50 dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-800"
            >
              Cancel
            </button>
            <button
              type="submit"
              disabled={submitting}
              style={{ backgroundColor: 'var(--firm-primary)' }}
              className="rounded-lg px-4 py-2 text-sm font-medium text-white shadow-sm hover:opacity-90 disabled:opacity-60"
            >
              {submitting ? 'Creating…' : 'Create Trust Case'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
