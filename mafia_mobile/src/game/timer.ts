/**
 * Phase countdown from the last confirmed state.
 * Use remaining_ms + server_time; do not treat the phone clock as phase end
 * and do not advance phases locally when this hits 0.
 */
export function deriveRemainingMs(input: {
  remainingMs: number;
  serverTime: string;
  paused?: boolean;
  nowMs: number;
}): number {
  const remaining = Math.max(0, input.remainingMs);
  if (input.paused) {
    return remaining;
  }
  const serverMs = Date.parse(input.serverTime);
  if (Number.isNaN(serverMs)) {
    return remaining;
  }
  const elapsed = input.nowMs - serverMs;
  return Math.max(0, remaining - elapsed);
}
