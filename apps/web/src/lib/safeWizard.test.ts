import { describe, expect, it } from 'vitest';
import { verifyMessage } from 'viem';
import {
  createSandboxSigner,
  encodeCreateProxyWithNonceData,
  encodeSafeSetupData,
  getSessionSandboxSigner,
  simulateSandboxSafeDeployment,
} from './safeWizard';

describe('safeWizard helpers', () => {
  it('encodes Safe v1.4.1 setup and createProxyWithNonce calldata', () => {
    const owners = [
      '0x1111111111111111111111111111111111111111',
      '0x2222222222222222222222222222222222222222',
      '0x3333333333333333333333333333333333333333',
    ] as const;

    const setupData = encodeSafeSetupData([...owners], 2);
    expect(setupData.startsWith('0xb63e800d')).toBe(true); // setup() 4-byte selector

    const createData = encodeCreateProxyWithNonceData([...owners], 2, 12345n);
    expect(createData.startsWith('0x1688f0b9')).toBe(true); // createProxyWithNonce() 4-byte selector
  });

  it('creates ephemeral browser signers that produce verifiable EIP-191 signatures', async () => {
    const s1 = createSandboxSigner();
    const s2 = createSandboxSigner();
    expect(s1.address).not.toBe(s2.address);

    const msg = 'Crypto Trust — Signer Key Ownership Proof\nNonce: test1234';
    const sig = await s1.signMessage(msg);

    expect(await verifyMessage({ address: s1.address, message: msg, signature: sig })).toBe(true);
    expect(await verifyMessage({ address: s2.address, message: msg, signature: sig })).toBe(false);
  });

  it('produces valid checksummed address and 64-hex tx hash for sandbox deployment', () => {
    const owners = [
      '0x1111111111111111111111111111111111111111',
      '0x2222222222222222222222222222222222222222',
      '0x3333333333333333333333333333333333333333',
    ] as const;
    const out = simulateSandboxSafeDeployment([...owners], 2, 42n);
    expect(out.vaultAddress).toMatch(/^0x[0-9a-fA-F]{40}$/);
    expect(out.deploymentTxHash).toMatch(/^0x[0-9a-fA-F]{64}$/);
  });

  it('retrieves session-scoped ephemeral signer from RAM for annual check-in signing', async () => {
    const s = createSandboxSigner();
    const fetched = getSessionSandboxSigner(s.address.toLowerCase());
    expect(fetched).toBeDefined();
    expect(fetched?.address).toBe(s.address);

    const msg = 'Crypto Trust — Annual Hardware Wallet Check-In Proof\nNonce: ci1234';
    const sig = await fetched!.signMessage(msg);
    expect(await verifyMessage({ address: s.address, message: msg, signature: sig })).toBe(true);
    expect(getSessionSandboxSigner('0x000000000000000000000000000000000000dead')).toBeUndefined();
  });
});
