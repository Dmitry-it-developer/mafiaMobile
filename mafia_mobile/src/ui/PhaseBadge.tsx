import { Badge, type BadgeTone } from './Badge';

export type PhaseBadgeProps = {
  label: string;
  remainingMs?: number;
  tone?: BadgeTone;
};

export function formatMmSs(ms: number): string {
  const total = Math.max(0, Math.ceil(ms / 1000));
  const m = Math.floor(total / 60);
  const s = total % 60;
  return `${m}:${s.toString().padStart(2, '0')}`;
}

/** Pill for phase name, lobby capacity, or a live countdown. */
export function PhaseBadge({ label, remainingMs, tone = 'success' }: PhaseBadgeProps) {
  const text = remainingMs != null ? `${label}  ${formatMmSs(remainingMs)}` : label;
  return <Badge label={text} tone={tone} />;
}
