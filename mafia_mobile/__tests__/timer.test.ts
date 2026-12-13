import { describe, expect, test } from '@jest/globals';

import { deriveRemainingMs } from '../src/game/timer';

describe('deriveRemainingMs', () => {
  const serverTime = '2026-12-06T18:10:00.000Z';
  const serverMs = Date.parse(serverTime);

  test('subtracts elapsed time from remaining_ms using server_time', () => {
    expect(
      deriveRemainingMs({
        remainingMs: 30_000,
        serverTime,
        nowMs: serverMs + 5_000,
      }),
    ).toBe(25_000);
  });

  test('freezes the snapshot while paused', () => {
    expect(
      deriveRemainingMs({
        remainingMs: 12_000,
        serverTime,
        paused: true,
        nowMs: serverMs + 8_000,
      }),
    ).toBe(12_000);
  });

  test('never goes below zero and does not invent a phase change', () => {
    expect(
      deriveRemainingMs({
        remainingMs: 4_000,
        serverTime,
        nowMs: serverMs + 9_000,
      }),
    ).toBe(0);
  });
});
