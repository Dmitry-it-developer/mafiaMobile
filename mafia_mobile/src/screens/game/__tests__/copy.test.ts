import { describe, expect, test } from '@jest/globals';

import {
  nightCardCopy,
  nightFooterKind,
  NIGHT_WAIT_COPY,
  nightPrompt,
  pauseCopy,
  personalResultLine,
  resultsCopy,
  roleTitle,
  shortRoleLabel,
} from '../copy';

describe('results copy', () => {
  test('town win, mafia win, aborted, host, win, lose', () => {
    expect(resultsCopy({ winner: 'town', status: 'finished', result: 'win' })).toEqual({
      headline: 'ПОБЕДА МИРНЫХ',
      subtitle: 'Мафия раскрыта — город спасён',
      personal: 'Вы победили',
      personalTone: 'success',
    });
    expect(resultsCopy({ winner: 'mafia', status: 'finished', result: 'lose' })).toMatchObject({
      headline: 'ПОБЕДА МАФИИ',
      personal: 'Вы проиграли',
      personalTone: 'danger',
    });
    expect(resultsCopy({ status: 'aborted', phase: 'aborted', result: 'aborted' })).toMatchObject({
      headline: 'ПАРТИЯ ПРЕРВАНА',
      personal: 'Партия прервана',
    });
    expect(personalResultLine('host')).toBe('Вы вели эту партию');
    expect(resultsCopy({ winner: 'town', status: 'finished', result: 'host' }).personal).toBe(
      'Вы вели эту партию',
    );
  });

  test('does not mention a doctor save', () => {
    const copy = resultsCopy({ winner: 'town', status: 'finished', result: 'win' });
    expect(`${copy.headline} ${copy.subtitle} ${copy.personal}`.toLowerCase()).not.toMatch(
      /доктор спас/,
    );
  });
});

describe('pause and role labels', () => {
  test('pause_reason keys', () => {
    expect(pauseCopy('player_disconnected')).toMatchObject({
      badge: 'СОЕДИНЕНИЕ',
      body: 'Причина: игрок отключился от сети',
    });
    expect(pauseCopy('owner_disconnected').body).toMatch(/создатель отключился/);
    expect(pauseCopy('manual').badge).toBe('ПАУЗА');
  });

  test('role labels only when a role is present', () => {
    expect(roleTitle(undefined)).toBeNull();
    expect(shortRoleLabel(undefined)).toBeNull();
    expect(roleTitle('doctor', 'Доктор')).toBe('Доктор');
    expect(shortRoleLabel('civilian')).toBe('Мирный');
  });
});

describe('night copy without a repeated footer wait', () => {
  test('observers keep the wait hint once on the card, never in the footer', () => {
    const card = nightCardCopy(undefined, NIGHT_WAIT_COPY);
    expect(card.title).toBe(NIGHT_WAIT_COPY);
    expect(card.subtitle).toBe('');
    expect(nightFooterKind({ canAct: false, isOwner: false })).toBe('none');
    const surfaces = [card.title, card.subtitle].filter(Boolean);
    expect(surfaces.filter((line) => line === NIGHT_WAIT_COPY)).toHaveLength(1);
  });

  test('missing server hint still shows wait copy once in the card', () => {
    const prompt = nightPrompt();
    const card = nightCardCopy();
    expect(card.title).toBe(prompt.title);
    expect(card.subtitle).toBe(NIGHT_WAIT_COPY);
    expect(card.title).not.toBe(card.subtitle);
    expect(nightFooterKind({ canAct: false, isOwner: false })).toBe('none');
  });

  test('owner without a night action keeps owner controls, not a wait footer', () => {
    expect(nightFooterKind({ canAct: false, isOwner: true })).toBe('owner');
  });

  test('acting roles keep prompt copy and the action footer', () => {
    const kill = nightCardCopy('night_kill', 'Выберите цель');
    expect(kill.title).toBe('Выберите цель');
    expect(kill.subtitle).toBe(nightPrompt('night_kill').subtitle);
    expect(nightFooterKind({ canAct: true, isOwner: false })).toBe('action');
    expect(nightFooterKind({ canAct: true, isOwner: true })).toBe('action');

    const heal = nightCardCopy('heal');
    expect(heal).toEqual(nightPrompt('heal'));
  });
});
