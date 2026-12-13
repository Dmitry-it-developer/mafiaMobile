import { describe, expect, test } from '@jest/globals';

import { wsCommandForAction } from '../src/game/commands';

describe('wsCommandForAction', () => {
  test('sends night_kill and heal as night_action', () => {
    expect(wsCommandForAction('night_kill')).toBe('night_action');
    expect(wsCommandForAction('heal')).toBe('night_action');
    expect(wsCommandForAction('vote')).toBe('vote');
    expect(wsCommandForAction('confirm_role')).toBe('confirm_role');
  });
});
