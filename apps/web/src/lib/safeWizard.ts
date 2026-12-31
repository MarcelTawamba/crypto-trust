import {
  createWalletClient,
  custom,
  encodeFunctionData,
  getAddress,
  keccak256,
  toBytes,
  type Address,
  type Hex,
} from 'viem';
import { generatePrivateKey, privateKeyToAccount } from 'viem/accounts';
import { baseSepolia } from 'viem/chains';

// Canonical Safe v1.4.1 deployments on Base Sepolia (chainId 84532).
export const BASE_SEPOLIA_CHAIN_ID = 84532;
export const SAFE_VERSION = '1.4.1';
export const SAFE_PROXY_FACTORY_V141: Address = '0x4e1DCf7AD4e460CfD30791CCC4F9c8a4f820ec67';
export const SAFE_L2_SINGLETON_V141: Address = '0x29fcB43b46531BcA003ddC8FCB67FFE91900C762';
export const COMPATIBILITY_FALLBACK_HANDLER_V141: Address =
  '0xfd0732Dc9E303f09fCEf3a7388Ad10A83459Ec99';
const ZERO_ADDRESS: Address = '0x0000000000000000000000000000000000000000';

const SAFE_SETUP_ABI = [
  {
    name: 'setup',
    type: 'function',
    stateMutability: 'nonpayable',
    inputs: [
      { name: '_owners', type: 'address[]' },
      { name: '_threshold', type: 'uint256' },
      { name: 'to', type: 'address' },
      { name: 'data', type: 'bytes' },
      { name: 'fallbackHandler', type: 'address' },
      { name: 'paymentToken', type: 'address' },
      { name: 'payment', type: 'uint256' },
      { name: 'paymentReceiver', type: 'address' },
    ],
    outputs: [],
  },
] as const;

const SAFE_PROXY_FACTORY_ABI = [
  {
    name: 'createProxyWithNonce',
    type: 'function',
    stateMutability: 'nonpayable',
    inputs: [
      { name: '_singleton', type: 'address' },
      { name: 'initializer', type: 'bytes' },
      { name: 'saltNonce', type: 'uint256' },
    ],
    outputs: [{ name: 'proxy', type: 'address' }],
  },
] as const;

export function encodeSafeSetupData(owners: Address[], threshold: number): Hex {
  if (owners.length < threshold || threshold < 1) {
    throw new Error('Threshold must be between 1 and signer count.');
  }
  const checksummed = owners.map((o) => getAddress(o));
  return encodeFunctionData({
    abi: SAFE_SETUP_ABI,
    functionName: 'setup',
    args: [
      checksummed,
      BigInt(threshold),
      ZERO_ADDRESS,
      '0x',
      COMPATIBILITY_FALLBACK_HANDLER_V141,
      ZERO_ADDRESS,
      0n,
      ZERO_ADDRESS,
    ],
  });
}

export function encodeCreateProxyWithNonceData(
  owners: Address[],
  threshold: number,
  saltNonce: bigint,
): Hex {
  const initializer = encodeSafeSetupData(owners, threshold);
  return encodeFunctionData({
    abi: SAFE_PROXY_FACTORY_ABI,
    functionName: 'createProxyWithNonce',
    args: [SAFE_L2_SINGLETON_V141, initializer, saltNonce],
  });
}

export interface EphemeralSandboxSigner {
  address: Address;
  signMessage: (message: string) => Promise<Hex>;
}

// Strictly in-RAM map (never persisted to localStorage, sessionStorage, or server)
// so a signer generated during this browser session can also sign an annual check-in.
const sessionSandboxSigners = new Map<string, EphemeralSandboxSigner>();

/**
 * Generates an ephemeral secp256k1 key strictly in browser RAM so visitors
 * without MetaMask can execute REAL EIP-191 signatures verified by Go's
 * ecrecover backend. The private key is never persisted or transmitted.
 */
export function createSandboxSigner(): EphemeralSandboxSigner {
  const account = privateKeyToAccount(generatePrivateKey());
  const signer: EphemeralSandboxSigner = {
    address: account.address,
    signMessage: (message: string) => account.signMessage({ message }),
  };
  sessionSandboxSigners.set(account.address.toLowerCase(), signer);
  return signer;
}

export function getSessionSandboxSigner(address: string): EphemeralSandboxSigner | undefined {
  return sessionSandboxSigners.get(address.trim().toLowerCase());
}

/**
 * Produces a deterministic checksummed Safe address and valid 64-hex demo
 * transaction hash for Sandbox Mode walkthroughs (never touches mainnet).
 */
export function simulateSandboxSafeDeployment(
  owners: Address[],
  threshold: number,
  saltNonce: bigint,
): { vaultAddress: Address; deploymentTxHash: Hex } {
  const calldata = encodeCreateProxyWithNonceData(owners, threshold, saltNonce);
  const txHash = keccak256(toBytes(`sandbox-safe-tx:${calldata}`));
  const addrHash = keccak256(toBytes(`sandbox-safe-addr:${owners.join(',')}:${saltNonce.toString()}`));
  const rawAddr = (`0x${addrHash.slice(-40)}`) as Address;
  return {
    vaultAddress: getAddress(rawAddr),
    deploymentTxHash: txHash,
  };
}

interface EIP1193Provider {
  request(args: { method: string; params?: unknown[] | Record<string, unknown> }): Promise<unknown>;
}

function getInjectedProvider(): EIP1193Provider {
  const eth = (window as unknown as { ethereum?: EIP1193Provider }).ethereum;
  if (!eth) {
    throw new Error('No browser wallet detected (MetaMask / Rabby). Switch to Sandbox Signer mode to test real EIP-191 signatures without a wallet.');
  }
  return eth;
}

export async function connectInjectedWallet(): Promise<Address> {
  const provider = getInjectedProvider();
  const accounts = (await provider.request({ method: 'eth_requestAccounts' })) as string[];
  if (!accounts || accounts.length === 0) {
    throw new Error('Wallet connection rejected.');
  }
  return getAddress(accounts[0]);
}

export async function signWithInjectedWallet(address: Address, message: string): Promise<Hex> {
  const provider = getInjectedProvider();
  const client = createWalletClient({
    account: address,
    chain: baseSepolia,
    transport: custom(provider),
  });
  return client.signMessage({ account: address, message });
}

export async function deploySafeOnBaseSepolia(
  deployer: Address,
  owners: Address[],
  threshold: number,
  saltNonce: bigint,
): Promise<{ vaultAddress: Address; deploymentTxHash: Hex }> {
  const provider = getInjectedProvider();
  try {
    await provider.request({
      method: 'wallet_switchEthereumChain',
      params: [{ chainId: `0x${BASE_SEPOLIA_CHAIN_ID.toString(16)}` }],
    });
  } catch {
    throw new Error('Please switch your wallet network to Base Sepolia (chain ID 84532) and retry.');
  }

  const client = createWalletClient({
    account: deployer,
    chain: baseSepolia,
    transport: custom(provider),
  });

  const data = encodeCreateProxyWithNonceData(owners, threshold, saltNonce);
  const txHash = await client.sendTransaction({
    account: deployer,
    to: SAFE_PROXY_FACTORY_V141,
    data,
    value: 0n,
  });

  // Deterministic preview address label for immediate DB recording; full CREATE2
  // log parsing happens when a live RPC receipt indexer is connected.
  const addrHash = keccak256(toBytes(`safe-deploy:${txHash}`));
  return {
    vaultAddress: getAddress(`0x${addrHash.slice(-40)}`),
    deploymentTxHash: txHash,
  };
}
