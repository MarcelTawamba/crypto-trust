import { useState } from 'react';
import { CheckCircle2, Play, ShieldAlert, ShieldCheck } from 'lucide-react';
import { ApiError, api } from '../lib/api';
import type { SandboxContext } from '../lib/api';

interface Preset {
  label: string;
  expectBlock: boolean;
  payload: string;
}

const PRESETS: Preset[] = [
  {
    label: '12-Word BIP-39 Seed Phrase',
    expectBlock: true,
    payload: JSON.stringify(
      {
        trust_name:
          'abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about',
      },
      null,
      2,
    ),
  },
  {
    label: '64-Hex Raw Private Key',
    expectBlock: true,
    payload: JSON.stringify(
      {
        wallet_address: '0x4c0883a69102937d6231471b5dbb6204fe5129617082792ae468d01a3f362318',
      },
      null,
      2,
    ),
  },
  {
    label: 'Extended Private Key (xprv)',
    expectBlock: true,
    payload: JSON.stringify(
      {
        key: 'xprv9s21ZrQH143K3QTDL4LXw2F7HEK3wJUD2nW2nRk4stbPy6cq3jPPqjiChkVvvNKmPGJxWUtg6LnF5kejMRNNU3TGtRBeJgk33yuGBxrMPHi',
      },
      null,
      2,
    ),
  },
  {
    label: 'Plaintext location_hint Field',
    expectBlock: true,
    payload: JSON.stringify({ location_hint: 'Home safe behind hallway painting' }, null, 2),
  },
  {
    label: 'Valid Safe Public Address',
    expectBlock: false,
    payload: JSON.stringify(
      { vault_address: '0x71C7656EC7ab88b098defB751B7401B5f6d8976F', chain_id: 84532 },
      null,
      2,
    ),
  },
  {
    label: 'Allowlisted deployment_tx_hash',
    expectBlock: false,
    payload: JSON.stringify(
      {
        deployment_tx_hash: '0x8b4c5e9f1a2d3c4b5e6f7a8b9c0d1e2f3a4b5c6d7e8f9a0b1c2d3e4f5a6b7c8d',
      },
      null,
      2,
    ),
  },
];

export function GuardrailLab({ ctx }: { ctx: SandboxContext }) {
  const [payload, setPayload] = useState(PRESETS[0].payload);
  const [running, setRunning] = useState(false);
  const [result, setResult] = useState<{
    status: number;
    ok: boolean;
    body: Record<string, unknown>;
  } | null>(null);

  const runScan = async (raw = payload) => {
    setRunning(true);
    setResult(null);
    try {
      const res = await api.testGuardrailScan(ctx, raw);
      setResult({ status: 200, ok: true, body: res });
    } catch (err) {
      if (err instanceof ApiError) {
        setResult({ status: err.status, ok: false, body: err.body });
      } else {
        setResult({
          status: 500,
          ok: false,
          body: { error: 'network_error', message: 'Go API unreachable on /api/v1/guardrails/test-scan' },
        });
      }
    } finally {
      setRunning(false);
    }
  };

  return (
    <div className="space-y-6">
      <div className="rounded-2xl border border-slate-200 bg-white p-6">
        <div className="flex flex-wrap items-start justify-between gap-4">
          <div>
            <h2 className="text-lg font-semibold text-slate-900">
              Zero-Custody Guardrail Lab
            </h2>
            <p className="mt-1 max-w-2xl text-sm text-slate-600">
              Every mutating HTTP request passes through the Go middleware{' '}
              <code className="rounded bg-slate-100 px-1.5 py-0.5 font-mono text-xs">
                internal/guardrails/secret_scanner.go
              </code>
              . Forbidden secrets fail closed with{' '}
              <code className="rounded bg-rose-50 px-1.5 py-0.5 font-mono text-xs text-rose-700">
                422 ZERO_CUSTODY_VIOLATION
              </code>{' '}
              and are never logged or echoed back.
            </p>
          </div>
          <span className="inline-flex items-center gap-1.5 rounded-full border border-emerald-200 bg-emerald-50 px-3 py-1 text-xs font-medium text-emerald-700">
            <ShieldCheck className="h-3.5 w-3.5" />
            Live Go Middleware
          </span>
        </div>

        <div className="mt-5 flex flex-wrap gap-2">
          {PRESETS.map((preset) => (
            <button
              key={preset.label}
              type="button"
              onClick={() => {
                setPayload(preset.payload);
                void runScan(preset.payload);
              }}
              className={`rounded-lg border px-3 py-1.5 text-xs font-medium transition ${
                preset.expectBlock
                  ? 'border-rose-200 bg-rose-50/70 text-rose-800 hover:bg-rose-100'
                  : 'border-emerald-200 bg-emerald-50/70 text-emerald-800 hover:bg-emerald-100'
              }`}
            >
              {preset.expectBlock ? 'Block: ' : 'Allow: '}
              {preset.label}
            </button>
          ))}
        </div>

        <div className="mt-5 grid grid-cols-1 gap-5 lg:grid-cols-2">
          <div>
            <label
              htmlFor="guardrail-payload"
              className="block text-xs font-semibold uppercase tracking-wide text-slate-500"
            >
              Request JSON Payload
            </label>
            <textarea
              id="guardrail-payload"
              rows={8}
              value={payload}
              onChange={(e) => setPayload(e.target.value)}
              className="mt-2 w-full rounded-xl border border-slate-300 bg-slate-950 p-3.5 font-mono text-xs leading-relaxed text-slate-100 focus:outline-none focus:ring-2 focus:ring-slate-400"
            />
            <button
              type="button"
              disabled={running}
              onClick={() => void runScan()}
              style={{ backgroundColor: 'var(--firm-primary)' }}
              className="mt-3 inline-flex items-center gap-2 rounded-lg px-4 py-2 text-sm font-medium text-white shadow-sm hover:opacity-90 disabled:opacity-60"
            >
              <Play className="h-4 w-4" />
              {running ? 'Scanning…' : 'Send to Go Middleware'}
            </button>
          </div>

          <div>
            <div className="text-xs font-semibold uppercase tracking-wide text-slate-500">
              Server Response
            </div>
            {result ? (
              <div
                className={`mt-2 rounded-xl border p-4 ${
                  result.ok
                    ? 'border-emerald-200 bg-emerald-50/60'
                    : 'border-rose-200 bg-rose-50/60'
                }`}
              >
                <div className="flex items-center gap-2 text-sm font-semibold">
                  {result.ok ? (
                    <>
                      <CheckCircle2 className="h-5 w-5 text-emerald-600" />
                      <span className="text-emerald-800">HTTP {result.status} — Accepted</span>
                    </>
                  ) : (
                    <>
                      <ShieldAlert className="h-5 w-5 text-rose-600" />
                      <span className="text-rose-800">
                        HTTP {result.status} — Blocked Before Handler
                      </span>
                    </>
                  )}
                </div>
                <pre className="mt-3 overflow-x-auto rounded-lg bg-slate-950 p-3 font-mono text-xs text-slate-100">
                  {JSON.stringify(result.body, null, 2)}
                </pre>
              </div>
            ) : (
              <div className="mt-2 flex h-[184px] items-center justify-center rounded-xl border border-dashed border-slate-300 bg-slate-50 text-sm text-slate-500">
                Select a preset or click &ldquo;Send to Go Middleware&rdquo;
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
