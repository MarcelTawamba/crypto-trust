import { ExternalLink, KeyRound, Lock, ShieldCheck } from 'lucide-react';

export function ArchitectureView() {
  return (
    <div className="space-y-6">
      <div className="rounded-2xl border border-slate-200 bg-white p-6">
        <h2 className="text-lg font-semibold text-slate-900">
          Grantor-Majority 2-of-3 Topology (MVP Default)
        </h2>
        <p className="mt-1 text-sm text-slate-600">
          Solves both attorney malpractice refusal and live collusion risk. While the grantor is
          alive, the successor trustee cannot move a penny; upon death, legal authority unlocks Key
          2 inside the bank safe deposit box.
        </p>

        <div className="mt-5 grid grid-cols-1 gap-4 md:grid-cols-3">
          <div className="rounded-xl border border-slate-200 bg-slate-50 p-4">
            <div className="flex items-center gap-2 text-xs font-semibold uppercase tracking-wide text-brand">
              <KeyRound className="h-4 w-4" />
              Key 1 of 3
            </div>
            <div className="mt-2 text-sm font-semibold text-slate-900">Grantor Daily Wallet</div>
            <p className="mt-1 text-xs text-slate-600">
              Hardware wallet held by the client for everyday governance and annual check-ins.
            </p>
          </div>
          <div className="rounded-xl border border-slate-200 bg-slate-50 p-4">
            <div className="flex items-center gap-2 text-xs font-semibold uppercase tracking-wide text-brand">
              <Lock className="h-4 w-4" />
              Key 2 of 3
            </div>
            <div className="mt-2 text-sm font-semibold text-slate-900">
              Grantor Estate Backup
            </div>
            <p className="mt-1 text-xs text-slate-600">
              Stored in a bank safe deposit box or estate vault — unlocked legally via trust deed +
              death certificate.
            </p>
          </div>
          <div className="rounded-xl border border-slate-200 bg-slate-50 p-4">
            <div className="flex items-center gap-2 text-xs font-semibold uppercase tracking-wide text-brand">
              <ShieldCheck className="h-4 w-4" />
              Key 3 of 3
            </div>
            <div className="mt-2 text-sm font-semibold text-slate-900">Successor Trustee</div>
            <p className="mt-1 text-xs text-slate-600">
              Heir hardware wallet (or Passkey in Phase 2). Cannot transact alone while grantor is
              alive.
            </p>
          </div>
        </div>

        <div className="mt-4 flex flex-wrap items-center justify-between gap-3 rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-xs text-emerald-900">
          <span>
            <strong>Law Firm holds 0 keys.</strong> <strong>Crypto Trust holds 0 keys.</strong>{' '}
            No regulated trust charter or custody license required.
          </span>
          <a
            href="https://app.safe.global"
            target="_blank"
            rel="noreferrer"
            className="inline-flex items-center gap-1 font-medium text-emerald-800 underline"
          >
            Sovereign escape hatch: app.safe.global
            <ExternalLink className="h-3.5 w-3.5" />
          </a>
        </div>
      </div>

      <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
        <div className="rounded-2xl border border-slate-200 bg-white p-5">
          <h3 className="text-sm font-semibold text-slate-900">Active Security Invariants</h3>
          <ul className="mt-3 space-y-2 text-xs text-slate-600">
            <li>
              <strong className="text-slate-900">Zero-Custody Middleware:</strong> Rejects BIP-39
              mnemonics, 64-hex private keys, xprv strings, PEM keys, and plaintext{' '}
              <code>location_hint</code> fields with HTTP 422.
            </li>
            <li>
              <strong className="text-slate-900">Server-Blind Encryption (Phase 2):</strong>{' '}
              Physical location hints encrypted in browser via Web Crypto AES-256-GCM +
              PBKDF2-SHA256 before leaving the device.
            </li>
            <li>
              <strong className="text-slate-900">Tenant Isolation:</strong> Every PostgreSQL query
              and store method requires an explicit <code>firm_id</code> parameter.
            </li>
            <li>
              <strong className="text-slate-900">Append-Only Audit Trail:</strong> Database trigger{' '}
              <code>trg_audit_logs_immutable</code> forbids UPDATE/DELETE on{' '}
              <code>audit_logs</code>.
            </li>
          </ul>
        </div>
        <div className="rounded-2xl border border-slate-200 bg-white p-5">
          <h3 className="text-sm font-semibold text-slate-900">Stack & Build Roadmap</h3>
          <ul className="mt-3 space-y-2 text-xs text-slate-600">
            <li>
              <strong className="text-slate-900">Phase 1 (Current):</strong> Go (<code>chi</code>,{' '}
              <code>pgx/v5</code>, <code>sqlc</code>), 11-table PG16 schema, secret scanner,
              white-label portal shell.
            </li>
            <li>
              <strong className="text-slate-900">Phase 2:</strong> Magic-link invitations,{' '}
              <code>asset_inventory</code> intake, Web Crypto AES-256-GCM browser encryptor.
            </li>
            <li>
              <strong className="text-slate-900">Phase 3:</strong> Safe{'{'}Core{'}'} SDK on Base
              Sepolia + Go EIP-191 <code>ecrecover</code> signer verification.
            </li>
            <li>
              <strong className="text-slate-900">Phase 4–5:</strong> SHA-256 Exhibit A / Recovery
              Kit PDFs, annual check-ins, Pay-As-You-Go Stripe billing.
            </li>
          </ul>
        </div>
      </div>
    </div>
  );
}
