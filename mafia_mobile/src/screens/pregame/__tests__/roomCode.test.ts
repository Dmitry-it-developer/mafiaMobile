import { describe, expect, test } from '@jest/globals';

import {
  isValidRoomCode,
  joinCodeError,
  joinHighlightField,
  ROOM_CODE_LENGTH,
  sanitizeRoomCode,
} from '../roomCode';

describe('join room code', () => {
  test('uppercases and keeps 6 A–Z0–9 characters', () => {
    expect(sanitizeRoomCode('a7k2mq')).toBe('A7K2MQ');
    expect(sanitizeRoomCode('a 7 k-2 m q extra')).toBe('A7K2MQ');
    expect(sanitizeRoomCode('абвA1')).toBe('A1');
    expect(ROOM_CODE_LENGTH).toBe(6);
    expect(isValidRoomCode('A7K2MQ')).toBe(true);
    expect(isValidRoomCode('a7k2mq')).toBe(false);
    expect(isValidRoomCode('A7K2M')).toBe(false);
    expect(joinCodeError('A7K2M')).toContain('6');
  });

  test('maps backend errors onto name or code fields', () => {
    expect(joinHighlightField({ field: 'name' })).toBe('name');
    expect(joinHighlightField({ code: 'room_not_found' })).toBe('code');
    expect(joinHighlightField({ code: 'game_started' })).toBe('code');
    expect(joinHighlightField({ code: 'room_full' })).toBe('code');
    expect(joinHighlightField({ code: 'already_in_room' })).toBe('code');
    expect(joinHighlightField({ code: 'network' })).toBeNull();
  });
});
