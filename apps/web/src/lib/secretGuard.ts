// Lightweight browser-side pre-check so accidental secret pastes trigger
// an immediate warning before leaving the browser. The authoritative bouncer
// runs server-side in Go (internal/guardrails/secret_scanner.go).

const RE_64_HEX = /(?:^|[^0-9a-fA-F])(?:0x)?[0-9a-fA-F]{64}(?:$|[^0-9a-fA-F])/;
const RE_EXT_PRIV = /\b(?:xprv|yprv|zprv|tprv|uprv|vprv)[1-9A-HJ-NP-Za-km-z]{20,}\b/;
const RE_PEM = /-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----/;

export function detectPotentialSecret(input: string): string | null {
  const s = input.trim();
  if (!s) return null;

  if (RE_PEM.test(s)) {
    return 'Looks like a PEM private key. Never paste private keys into Crypto Trust.';
  }
  if (RE_EXT_PRIV.test(s)) {
    return 'Looks like an extended private key (xprv/tprv). Only public addresses or xpubs are allowed.';
  }
  if (RE_64_HEX.test(s)) {
    return 'Looks like a 64-character hex secret/private key. Never enter private keys here.';
  }

  const words = s.toLowerCase().split(/[\s,;]+/).filter(Boolean);
  const allLowerAlpha = words.every((w) => /^[a-z]+$/.test(w));
  if (allLowerAlpha && (words.length === 12 || words.length === 15 || words.length === 18 || words.length === 21 || words.length === 24)) {
    return `Warning: ${words.length}-word lowercase sequence resembles a recovery seed phrase. Do not paste mnemonics.`;
  }

  return null;
}
