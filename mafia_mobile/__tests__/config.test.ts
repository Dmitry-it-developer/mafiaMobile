import { describe, expect, test } from '@jest/globals';

import { deriveWsUrl, normalizeApiUrl, reconnectDelayMs } from '../src/config';

describe('API URL transform', () => {
  test('maps http origin to ws /api/v1/ws', () => {
    expect(deriveWsUrl('http://10.0.2.2:8080')).toBe('ws://10.0.2.2:8080/api/v1/ws');
    expect(deriveWsUrl('http://localhost:8080/')).toBe('ws://localhost:8080/api/v1/ws');
    expect(deriveWsUrl('http://192.168.1.20:8080')).toBe('ws://192.168.1.20:8080/api/v1/ws');
  });

  test('maps https to wss and is idempotent on the ws path', () => {
    expect(deriveWsUrl('https://mafia.example.com')).toBe('wss://mafia.example.com/api/v1/ws');
    expect(deriveWsUrl('https://mafia.example.com/api/v1')).toBe(
      'wss://mafia.example.com/api/v1/ws',
    );
    expect(deriveWsUrl('wss://mafia.example.com/api/v1/ws')).toBe(
      'wss://mafia.example.com/api/v1/ws',
    );
  });

  test('trims trailing slashes on REST base', () => {
    expect(normalizeApiUrl('http://localhost:8080///')).toBe('http://localhost:8080');
  });
});

describe('reconnect backoff', () => {
  test('starts at 1s and caps at 10s', () => {
    expect(reconnectDelayMs(0)).toBe(1000);
    expect(reconnectDelayMs(1)).toBe(2000);
    expect(reconnectDelayMs(2)).toBe(4000);
    expect(reconnectDelayMs(3)).toBe(8000);
    expect(reconnectDelayMs(4)).toBe(10000);
    expect(reconnectDelayMs(8)).toBe(10000);
  });
});
