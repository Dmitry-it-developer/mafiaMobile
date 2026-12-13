import { describe, expect, test } from '@jest/globals';

import type { RemovalEvent } from '../../../ws/client';
import {
  applyRemovalDismiss,
  mapRemovalCopy,
  resolveRemovalEvent,
} from '../errorCopy';

describe('removal handling', () => {
  test('maps kicked, left and room_closed copy', () => {
    expect(mapRemovalCopy('kicked').title).toBe('Вас исключили');
    expect(mapRemovalCopy('kicked').message).toBe('Создатель исключил вас из комнаты');
    expect(mapRemovalCopy('left').title).toBe('Вы вышли');
    expect(mapRemovalCopy('room_closed').title).toBe('Комната закрыта');
    expect(mapRemovalCopy('room_closed').actionLabel).toBe('На главный экран');
  });

  test('prefers the server payload message', () => {
    expect(mapRemovalCopy('kicked', 'Вас выгнали из K7Q2MX').message).toBe('Вас выгнали из K7Q2MX');
  });

  test('resolves explicit props over the store event', () => {
    const stored: RemovalEvent = {
      type: 'left',
      room_code: 'AAAAAA',
      message: 'store',
    };
    const explicit: RemovalEvent = {
      type: 'kicked',
      room_code: 'K7Q2MX',
      message: 'explicit',
    };
    expect(resolveRemovalEvent({ event: explicit, storeEvent: stored })).toEqual(explicit);
    expect(
      resolveRemovalEvent({
        type: 'room_closed',
        roomCode: 'BBBBBB',
        message: 'закрыта',
        storeEvent: stored,
      }),
    ).toEqual({
      type: 'room_closed',
      room_code: 'BBBBBB',
      message: 'закрыта',
    });
    expect(resolveRemovalEvent({ storeEvent: stored })?.type).toBe('left');
    expect(resolveRemovalEvent({})).toBeNull();
  });

  test('dismiss calls home after clearing the notice', () => {
    const calls: string[] = [];
    applyRemovalDismiss(
      () => calls.push('dismiss'),
      () => calls.push('home'),
    );
    expect(calls).toEqual(['dismiss', 'home']);
    const onlyDismiss: string[] = [];
    applyRemovalDismiss(() => onlyDismiss.push('dismiss'));
    expect(onlyDismiss).toEqual(['dismiss']);
  });
});
