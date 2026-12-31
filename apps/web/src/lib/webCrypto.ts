import type { EncryptedEnvelope } from '../types/domain';

// Browser-native Zero-Knowledge encryption for physical hardware-wallet
// storage hints and sensitive Exhibit A notes.
// Neither the plaintext hint nor the Case Recovery Passphrase ever leaves the browser.

const DEFAULT_ITERATIONS = 600_000;

function bytesToBase64(bytes: Uint8Array): string {
  let binary = '';
  for (let i = 0; i < bytes.length; i += 1) {
    binary += String.fromCharCode(bytes[i]);
  }
  return btoa(binary);
}

function base64ToBytes(b64: string): Uint8Array<ArrayBuffer> {
  const binary = atob(b64);
  const out = new Uint8Array(new ArrayBuffer(binary.length));
  for (let i = 0; i < binary.length; i += 1) {
    out[i] = binary.charCodeAt(i);
  }
  return out;
}

async function deriveAesKey(
  passphrase: string,
  salt: Uint8Array<ArrayBuffer>,
  iterations: number,
  usages: KeyUsage[],
): Promise<CryptoKey> {
  const enc = new TextEncoder();
  const baseKey = await globalThis.crypto.subtle.importKey(
    'raw',
    enc.encode(passphrase),
    { name: 'PBKDF2' },
    false,
    ['deriveKey'],
  );

  return globalThis.crypto.subtle.deriveKey(
    {
      name: 'PBKDF2',
      salt,
      iterations,
      hash: 'SHA-256',
    },
    baseKey,
    { name: 'AES-GCM', length: 256 },
    false,
    usages,
  );
}

export async function encryptHint(
  plaintext: string,
  passphrase: string,
  iterations = DEFAULT_ITERATIONS,
): Promise<EncryptedEnvelope> {
  if (!plaintext.trim()) {
    throw new Error('Hint text cannot be empty.');
  }
  if (passphrase.length < 8) {
    throw new Error('Case Recovery Passphrase must be at least 8 characters.');
  }
  if (iterations < 100_000) {
    throw new Error('PBKDF2 iterations must be at least 100,000.');
  }

  const salt = new Uint8Array(new ArrayBuffer(16));
  const iv = new Uint8Array(new ArrayBuffer(12));
  globalThis.crypto.getRandomValues(salt);
  globalThis.crypto.getRandomValues(iv);

  const key = await deriveAesKey(passphrase, salt, iterations, ['encrypt']);
  const encoded = new TextEncoder().encode(plaintext);
  const cipherBuffer = await globalThis.crypto.subtle.encrypt(
    { name: 'AES-GCM', iv },
    key,
    encoded,
  );

  return {
    v: 1,
    alg: 'AES-256-GCM',
    kdf: 'PBKDF2-SHA256',
    iterations,
    salt: bytesToBase64(salt),
    iv: bytesToBase64(iv),
    ciphertext: bytesToBase64(new Uint8Array(cipherBuffer)),
  };
}

export async function decryptHint(
  envelope: EncryptedEnvelope,
  passphrase: string,
): Promise<string> {
  if (envelope.v !== 1 || envelope.alg !== 'AES-256-GCM' || envelope.kdf !== 'PBKDF2-SHA256') {
    throw new Error('Unsupported encrypted envelope format.');
  }
  if (!passphrase) {
    throw new Error('Enter the Case Recovery Passphrase to decrypt.');
  }

  const salt = base64ToBytes(envelope.salt);
  const iv = base64ToBytes(envelope.iv);
  const ciphertext = base64ToBytes(envelope.ciphertext);

  const key = await deriveAesKey(passphrase, salt, envelope.iterations, ['decrypt']);
  try {
    const plainBuffer = await globalThis.crypto.subtle.decrypt(
      { name: 'AES-GCM', iv },
      key,
      ciphertext,
    );
    return new TextDecoder().decode(plainBuffer);
  } catch {
    throw new Error('Decryption failed — wrong passphrase or tampered ciphertext.');
  }
}
