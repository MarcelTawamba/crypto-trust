import { describe, expect, it } from 'vitest';
import { detectPotentialSecret } from './secretGuard';

describe('detectPotentialSecret', () => {
  it('flags 12-word lowercase mnemonic-shaped input', () => {
    const msg = detectPotentialSecret(
      'abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about',
    );
    expect(msg).toMatch(/seed phrase/i);
  });

  it('flags 64-hex private key strings', () => {
    const msg = detectPotentialSecret(
      '0x4c0883a69102937d6231471b5dbb6204fe5129617082792ae468d01a3f362318',
    );
    expect(msg).toMatch(/private key/i);
  });

  it('flags xprv extended private keys', () => {
    const msg = detectPotentialSecret(
      'xprv9s21ZrQH143K3QTDL4LXw2F7HEK3wJUD2nW2nRk4stbPy6cq3jPPqjiChkVvvNKmPGJxWUtg6LnF5kejMRNNU3TGtRBeJgk33yuGBxrMPHi',
    );
    expect(msg).toMatch(/xprv/i);
  });

  it('flags PEM private keys', () => {
    const msg = detectPotentialSecret('-----BEGIN EC PRIVATE KEY-----');
    expect(msg).toMatch(/PEM/i);
  });

  it('allows normal trust names and 40-hex public addresses', () => {
    expect(detectPotentialSecret('The Vance Family Revocable Trust')).toBeNull();
    expect(detectPotentialSecret('0x71C7656EC7ab88b098defB751B7401B5f6d8976F')).toBeNull();
  });
});
