import { describe, expect, test } from '@jest/globals';

import { formatTimerDisplay } from '../timerDisplay';

describe('formatTimerDisplay', () => {
  test('pads MM:SS like the SVG timer', () => {
    expect(formatTimerDisplay(42_000)).toBe('00:42');
    expect(formatTimerDisplay(154_000)).toBe('02:34');
    expect(formatTimerDisplay(0)).toBe('00:00');
  });

  test('ceils remaining millis and never goes negative', () => {
    expect(formatTimerDisplay(500)).toBe('00:01');
    expect(formatTimerDisplay(2_400)).toBe('00:03');
    expect(formatTimerDisplay(-4_000)).toBe('00:00');
  });
});
