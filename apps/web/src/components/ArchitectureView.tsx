import { ExternalLink, KeyRound, Lock, ShieldCheck } from 'lucide-react';

export function ArchitectureView() {
  return (
    <div className="space-y-6">
      <div className="rounded-2xl border border-slate-200 bg-white p-6 dark:border-slate-800 dark:bg-slate-900">
        <h2 className="text-lg font-semibold text-slate-900 dark:text-slate-100">
          Grantor-Majority 2-of-3 Topology (MVP Default)
        </h2>
        <p className="mt-1 text-sm text-slate-600 dark:text-slate-400">
          Solves both attorney malpractice refusal and live collusion risk. While the grantor is
          alive, the successor trustee cannot move a penny; upon death, legal authority unlocks Key
          2 inside the bank safe deposit box.
        </p>

        <div className="mt-5 grid grid-cols-1 gap-4 md:grid-cols-3">
          <div className="rounded-xl border border-slate-200 bg-slate-50 p-4 dark:border-slate-800 dark:bg-slate-950/60">
            <div className="flex items-center gap-2 text-xs font-semibold uppercase tracking-wide text-brand">
              <KeyRound className="h-4 w-4" />
              Key 1 of 3
            </div>
            <div className="mt-2 text-sm font-semibold text-slate-900 dark:text-slate-100">
              Grantor Daily Wallet
            </div>
            <p className="mt-1 text-xs text-slate-600 dark:text-slate-400">
              Hardware wallet held by the client for everyday governance and annual check-ins.
            </p>
          </div>
          <div className="rounded-xl border border-slate-200 bg-slate-50 p-4 dark:border-slate-800 dark:bg-slate-950/60">
            <div className="flex items-center gap-2 text-xs font-semibold uppercase tracking-wide text-brand">
              <Lock className="h-4 w-4" />
              Key 2 of 3
            </div>
            <div className="mt-2 text-sm font-semibold text-slate-900 dark:text-slate-100">
              Grantor Estate Backup
            </div>
            <p className="mt-1 text-xs text-slate-600 dark:text-slate-400">
              Stored in a bank safe deposit box or estate vault — unlocked legally via trust deed +
              death certificate.
            </p>
          </div>
          <div className="rounded-xl border border-slate-200 bg-slate-50 p-4 dark:border-slate-800 dark:bg-slate-950/60">
            <div className="flex items-center gap-2 text-xs font-semibold uppercase tracking-wide text-brand">
              <ShieldCheck className="h-4 w-4" />
              Key 3 of 3
            </div>
            <div className="mt-2 text-sm font-semibold text-slate-900 dark:text-slate-100">
              Successor Trustee
            </div>
            <p className="mt-1 text-xs text-slate-600 dark:text-slate-400">
              Heir hardware wallet (or Passkey in Phase 2). Cannot transact alone while grantor is
              alive.
            </p>
          </div>
        </div>

        <div className="mt-4 flex flex-wrap items-center justify-between gap-3 rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-xs text-emerald-900 dark:border-emerald-800/70 dark:bg-emerald-950/40 dark:text-emerald-200">
          <span>
            <strong>Law Firm holds 0 keys.</strong> <strong>Crypto Trust holds 0 keys.</strong>{' '}
            No regulated trust charter or custody license required.
          </span>
          <a
            href="https://app.safe.global"
            target="_blank"
            rel="noreferrer"
            className="inline-flex items-center gap-1 font-medium text-emerald-800 underline dark:text-emerald-300"
          >
            Sovereign escape hatch: app.safe.global
            <ExternalLink className="h-3.5 w-3.5" />
          </a>
        </div>
      </div>

      <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
        <div className="rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
          <h3 className="text-sm font-semibold text-slate-900 dark:text-slate-100">
            Active Security Invariants
          </h3>
          <ul className="mt-3 space-y-2 text-xs text-slate-600 dark:text-slate-400">
            <li>
              <strong className="text-slate-900 dark:text-slate-100">
                Zero-Custody Middleware:
              </strong>{' '}
              Rejects BIP-39 mnemonics, 64-hex private keys, xprv strings, PEM keys, and plaintext{' '}
              <code className="rounded bg-slate-100 px-1 py-0.5 dark:bg-slate-800 dark:text-slate-200">
                location_hint
              </code>{' '}
              fields with HTTP 422.
            </li>
            <li>
              <strong className="text-slate-900 dark:text-slate-100">
                Server-Blind Encryption (Phase 2):
              </strong>{' '}
              Physical location hints encrypted in browser via Web Crypto AES-256-GCM +
              PBKDF2-SHA256 before leaving the device.
            </li>
            <li>
              <strong className="text-slate-900 dark:text-slate-100">Tenant Isolation:</strong>{' '}
              Every PostgreSQL query and store method requires an explicit{' '}
              <code className="rounded bg-slate-100 px-1 py-0.5 dark:bg-slate-800 dark:text-slate-200">
                firm_id
              </code>{' '}
              parameter.
            </li>
            <li>
              <strong className="text-slate-900 dark:text-slate-100">
                Append-Only Audit Trail:
              </strong>{' '}
              Database trigger{' '}
              <code className="rounded bg-slate-100 px-1 py-0.5 dark:bg-slate-800 dark:text-slate-200">
                trg_audit_logs_immutable
              </code>{' '}
              forbids UPDATE/DELETE on{' '}
              <code className="rounded bg-slate-100 px-1 py-0.5 dark:bg-slate-800 dark:text-slate-200">
                audit_logs
              </code>
              .
            </li>
          </ul>
        </div>
        <div className="rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
          <h3 className="text-sm font-semibold text-slate-900 dark:text-slate-100">
            Stack &amp; Build Roadmap
          </h3>
          <ul className="mt-3 space-y-2 text-xs text-slate-600 dark:text-slate-400">
            <li>
              <strong className="text-slate-900 dark:text-slate-100">Phase 1:</strong> Go (
              <code>chi</code>, <code>pgx/v5</code>, <code>sqlc</code>), 11-table PG16 schema,
              secret scanner, white-label portal shell.
            </li>
            <li>
              <strong className="text-slate-900 dark:text-slate-100">Phase 2:</strong> Case
              lifecycle state machine, magic-link invitations, <code>asset_inventory</code> intake,
              Web Crypto AES-256-GCM browser encryptor.
            </li>
            <li>
              <strong className="text-slate-900 dark:text-slate-100">Phase 3:</strong> Safe{'{'}Core
              {'}'} 2-of-3 wizard on Base Sepolia + Go EIP-191 <code>ecrecover</code> signer
              verification &amp; read-only balances.
            </li>
            <li>
              <strong className="text-slate-900 dark:text-slate-100">Phase 4:</strong> Pure-Go
              SHA-256 PDF generator (Exhibit A, Letter of Instruction, Sovereign Recovery Kit).
            </li>
            <li>
              <strong className="text-slate-900 dark:text-slate-100">Phase 5 (Current):</strong>{' '}
              Annual EIP-191 check-ins &amp; overdue sweep, CSV/JSON audit export, feature-flagged{' '}
              <code>stripe-go/v81</code> billing, and distroless Cloud Run image.
            </li>
          </ul>
        </div>
      </div>
    </div>
  );
}
