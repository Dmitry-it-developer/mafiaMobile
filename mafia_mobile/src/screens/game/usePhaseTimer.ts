import { useEffect, useState } from 'react';

/**
 * Live countdown from the last confirmed `remainingMs()` snapshot.
 * Recomputes on an interval; does not advance the phase at 0.
 */
export function usePhaseTimer(remainingMs: (nowMs?: number) => number): number {
  const [nowMs, setNowMs] = useState(() => Date.now());

  useEffect(() => {
    const id = setInterval(() => {
      setNowMs(Date.now());
    }, 250);
    return () => clearInterval(id);
  }, []);

  return remainingMs(nowMs);
}
