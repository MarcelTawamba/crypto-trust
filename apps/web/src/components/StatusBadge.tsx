import type { CaseStatus, KeyTopology } from '../types/domain';

const STATUS_META: Record<CaseStatus, { label: string; classes: string }> = {
  draft: {
    label: 'Draft',
    classes:
      'bg-slate-100 text-slate-700 border-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700',
  },
  onboarding: {
    label: 'Onboarding',
    classes:
      'bg-sky-50 text-sky-700 border-sky-200 dark:bg-sky-950/60 dark:text-sky-300 dark:border-sky-800/70',
  },
  vault_pending: {
    label: 'Vault Pending',
    classes:
      'bg-amber-50 text-amber-800 border-amber-200 dark:bg-amber-950/60 dark:text-amber-300 dark:border-amber-800/70',
  },
  active: {
    label: 'Active',
    classes:
      'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/60 dark:text-emerald-300 dark:border-emerald-800/70',
  },
  check_in_due: {
    label: 'Check-In Due',
    classes:
      'bg-orange-50 text-orange-700 border-orange-200 dark:bg-orange-950/60 dark:text-orange-300 dark:border-orange-800/70',
  },
  triggered: {
    label: 'Triggered',
    classes:
      'bg-rose-50 text-rose-700 border-rose-200 dark:bg-rose-950/60 dark:text-rose-300 dark:border-rose-800/70',
  },
  archived: {
    label: 'Archived',
    classes:
      'bg-slate-100 text-slate-500 border-slate-200 dark:bg-slate-800/70 dark:text-slate-400 dark:border-slate-700',
  },
};

const TOPOLOGY_LABELS: Record<KeyTopology, string> = {
  grantor_majority_2_of_3: 'Grantor-Majority 2-of-3',
  collaborative_advisor_2_of_3: 'Collaborative Advisor 2-of-3',
  timelocked_recovery: 'Timelocked Recovery',
};

export function StatusBadge({ status }: { status: CaseStatus }) {
  const meta = STATUS_META[status] ?? STATUS_META.draft;
  return (
    <span
      className={`inline-flex items-center rounded-full border px-2.5 py-0.5 text-xs font-medium whitespace-nowrap ${meta.classes}`}
    >
      {meta.label}
    </span>
  );
}

export function formatTopology(topology: KeyTopology): string {
  return TOPOLOGY_LABELS[topology] ?? topology;
}

export function shortenHex(addr: string, start = 6, end = 4): string {
  if (!addr || addr.length <= start + end + 3) return addr;
  return `${addr.slice(0, start)}…${addr.slice(-end)}`;
}

export function chainLabel(chainId?: number | null): string {
  if (!chainId) return 'Bitcoin';
  switch (chainId) {
    case 1:
      return 'Ethereum';
    case 8453:
      return 'Base';
    case 84532:
      return 'Base Sepolia';
    case 42161:
      return 'Arbitrum';
    default:
      return `Chain ${chainId}`;
  }
}
