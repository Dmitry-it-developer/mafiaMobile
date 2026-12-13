import { describe, expect, it } from '@jest/globals';

import { roomCodeFromUrl } from '../deepLink';

describe('roomCodeFromUrl', () => {
  it('extracts and normalizes a room code', () => {
    expect(roomCodeFromUrl('mafia://join/a7k2mq')).toBe('A7K2MQ');
    expect(roomCodeFromUrl('mafia:///join/K7Q2MX')).toBe('K7Q2MX');
  });

  it('rejects unsupported or incomplete links', () => {
    expect(roomCodeFromUrl('https://example.com/join/A7K2MQ')).toBeNull();
    expect(roomCodeFromUrl('mafia://join/SHORT')).toBeNull();
    expect(roomCodeFromUrl(null)).toBeNull();
  });
});
