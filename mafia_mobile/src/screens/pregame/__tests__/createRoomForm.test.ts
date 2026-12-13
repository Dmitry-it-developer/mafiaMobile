import { describe, expect, test } from '@jest/globals';

import {
  buildCreateRoomRequest,
  civilianCount,
  clampRoles,
  DEFAULT_CREATE_FORM,
  defaultMafiaCount,
  isFieldHighlighted,
  PLAYERS_MAX,
  PLAYERS_MIN,
  roleBounds,
  TIMER_MAX,
  TIMER_MIN,
  validateName,
} from '../createRoomForm';

describe('create room form', () => {
  test('defaults match API (10 players, mafia floor/4, classic timers)', () => {
    expect(DEFAULT_CREATE_FORM.maxPlayers).toBe(10);
    expect(DEFAULT_CREATE_FORM.mode).toBe('player');
    expect(DEFAULT_CREATE_FORM.mafiaCount).toBe(defaultMafiaCount(10));
    expect(DEFAULT_CREATE_FORM.doctorCount).toBe(1);
    expect(DEFAULT_CREATE_FORM.nightSeconds).toBe(60);
    expect(DEFAULT_CREATE_FORM.discussionSeconds).toBe(180);
    expect(DEFAULT_CREATE_FORM.voteSeconds).toBe(60);
    expect(DEFAULT_CREATE_FORM.revoteSeconds).toBe(30);
    expect(DEFAULT_CREATE_FORM.revealRoleOnDeath).toBe(false);
    expect(defaultMafiaCount(5)).toBe(1);
    expect(defaultMafiaCount(8)).toBe(2);
    expect(defaultMafiaCount(12)).toBe(3);
  });

  test('civilians are the remainder; list capacity is 5–12', () => {
    expect(PLAYERS_MIN).toBe(5);
    expect(PLAYERS_MAX).toBe(12);
    expect(civilianCount(10, 2, 1)).toBe(7);
    expect(civilianCount(5, 1, 1)).toBe(3);
    expect(civilianCount(12, 3, 1)).toBe(8);
  });

  test('clamps roles so mafia < others and civilians stay ≥ 1', () => {
    const tight = clampRoles({
      ...DEFAULT_CREATE_FORM,
      maxPlayers: 5,
      mafiaCount: 8,
      doctorCount: 8,
    });
    expect(tight.maxPlayers).toBe(5);
    expect(tight.mafiaCount).toBeLessThanOrEqual(2);
    expect(tight.doctorCount).toBeGreaterThanOrEqual(1);
    expect(civilianCount(tight.maxPlayers, tight.mafiaCount, tight.doctorCount)).toBeGreaterThanOrEqual(
      1,
    );
    const bounds = roleBounds(tight.maxPlayers, tight.mafiaCount, tight.doctorCount);
    expect(tight.mafiaCount).toBeLessThanOrEqual(bounds.mafiaMax);
  });

  test('timers stay in 15–600', () => {
    const form = clampRoles({
      ...DEFAULT_CREATE_FORM,
      nightSeconds: 1,
      discussionSeconds: 9999,
      voteSeconds: 15,
      revoteSeconds: 600,
    });
    expect(form.nightSeconds).toBe(TIMER_MIN);
    expect(form.discussionSeconds).toBe(TIMER_MAX);
    expect(form.voteSeconds).toBe(15);
    expect(form.revoteSeconds).toBe(600);
  });

  test('name length 2–20', () => {
    expect(validateName('А')).not.toBeNull();
    expect(validateName('Ан')).toBeNull();
    expect(validateName('  Олег  ')).toBeNull();
    expect(validateName('я'.repeat(21))).not.toBeNull();
  });

  test('submit payload uses exact CreateRoomRequest nesting', () => {
    const body = buildCreateRoomRequest({
      ...DEFAULT_CREATE_FORM,
      name: '  Олег  ',
      mode: 'host',
      maxPlayers: 8,
      mafiaCount: 2,
      doctorCount: 1,
      revealRoleOnDeath: true,
    });
    expect(body).toEqual({
      name: 'Олег',
      mode: 'host',
      max_players: 8,
      settings: {
        mafia_count: 2,
        doctor_count: 1,
        night_seconds: 60,
        discussion_seconds: 180,
        vote_seconds: 60,
        revote_seconds: 30,
        reveal_role_on_death: true,
      },
    });
    expect(body.settings && 'max_players' in body.settings).toBe(false);
  });

  test('highlights the field from ApiError.field', () => {
    expect(isFieldHighlighted('mafia_count', 'mafia_count')).toBe(true);
    expect(isFieldHighlighted('mafia_count', 'name')).toBe(false);
    expect(isFieldHighlighted(undefined, 'name', 'name')).toBe(true);
  });
});
