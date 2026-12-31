import { describe, expect, it } from 'vitest';
import { decryptHint, encryptHint } from './webCrypto';

// Use 100k iterations in unit tests to keep CI fast while staying above the server floor.
const TEST_ITERATIONS = 100_000;

describe('webCrypto zero-knowledge hint encryption', () => {
  it('round-trips plaintext with AES-256-GCM and hides plaintext in envelope', async () => {
    const plaintext = 'Chase Bank Safe Deposit Box #412 — Austin Downtown';
    const passphrase = 'binder-correct-horse-battery';

    const env = await encryptHint(plaintext, passphrase, TEST_ITERATIONS);
    expect(env.v).toBe(1);
    expect(env.alg).toBe('AES-256-GCM');
    expect(env.kdf).toBe('PBKDF2-SHA256');
    expect(env.iterations).toBe(TEST_ITERATIONS);
    expect(JSON.stringify(env)).not.toContain('Chase');
    expect(JSON.stringify(env)).not.toContain('412');

    const recovered = await decryptHint(env, passphrase);
    expect(recovered).toBe(plaintext);
  });

  it('produces unique salt, IV, and ciphertext on repeated encryptions', async () => {
    const env1 = await encryptHint('Same hint', 'strong-passphrase-1', TEST_ITERATIONS);
    const env2 = await encryptHint('Same hint', 'strong-passphrase-1', TEST_ITERATIONS);
    expect(env1.salt).not.toBe(env2.salt);
    expect(env1.iv).not.toBe(env2.iv);
    expect(env1.ciphertext).not.toBe(env2.ciphertext);
  });

  it('fails cleanly with wrong passphrase', async () => {
    const env = await encryptHint('Home safe top shelf', 'correct-passphrase', TEST_ITERATIONS);
    await expect(decryptHint(env, 'wrong-passphrase')).rejects.toThrow(/wrong passphrase/i);
  });

  it('fails GCM tag verification if ciphertext is tampered', async () => {
    const env = await encryptHint('Home safe top shelf', 'correct-passphrase', TEST_ITERATIONS);
    const tampered = {
      ...env,
      ciphertext: env.ciphertext.slice(0, -2) + (env.ciphertext.endsWith('AA') ? 'BB' : 'AA'),
    };
    await expect(decryptHint(tampered, 'correct-passphrase')).rejects.toThrow(/Decryption failed/i);
  });
});
