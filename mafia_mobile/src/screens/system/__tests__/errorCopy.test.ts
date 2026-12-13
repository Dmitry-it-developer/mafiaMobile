import { describe, expect, test } from '@jest/globals';

import {
  CONNECTION_STATUS_LABELS,
  fieldErrorLabel,
  formatInlineError,
  isConnectionLost,
  isJoinErrorCode,
  mapConnectionCopy,
  mapValidationError,
} from '../errorCopy';

describe('validation error copy', () => {
  test('maps room_not_found to the SVG 19 message and tips', () => {
    const copy = mapValidationError({
      code: 'room_not_found',
      message: 'Комната не найдена или уже закрыта',
    });
    expect(copy.title).toBe('Не удалось войти');
    expect(copy.subtitle).toBe('Проверьте данные комнаты');
    expect(copy.message).toBe('Комната не найдена или уже закрыта');
    expect(copy.editLabel).toBe('Изменить код');
    expect(copy.homeLabel).toBe('На главный экран');
    expect(copy.tips[0]).toContain('6 символов');
    expect(copy.tips[1]).toContain('запущена ли игра');
  });

  test('covers the remaining join variants', () => {
    expect(mapValidationError({ code: 'game_started', message: '' }).message).toBe(
      'Игра уже идёт, вход закрыт',
    );
    expect(mapValidationError({ code: 'room_full', message: '' }).subtitle).toBe('Мест больше нет');
    expect(mapValidationError({ code: 'name_taken', message: '' }).editLabel).toBe('Изменить имя');
    expect(mapValidationError({ code: 'already_in_room', message: '' }).tips[0]).toContain(
      'активной комнате',
    );
    expect(isJoinErrorCode('room_full')).toBe(true);
    expect(isJoinErrorCode('network')).toBe(false);
  });

  test('keeps a generic backend message for unknown codes', () => {
    const copy = mapValidationError({
      code: 'rate_limited',
      message: 'Слишком много попыток входа',
    });
    expect(copy.message).toBe('Слишком много попыток входа');
    expect(copy.title).toBe('Не удалось войти');
    expect(copy.editLabel).toBe('Изменить код');
  });
});

describe('connection copy', () => {
  test('explains preserved state and auto-reconnect', () => {
    const copy = mapConnectionCopy('reconnecting');
    expect(copy.title).toBe('Нет соединения');
    expect(copy.heading).toBe('Соединение потеряно');
    expect(copy.preserved).toContain('Подтверждённое состояние сохранено');
    expect(copy.noLocalPlay).toContain('не продолжается локально');
    expect(copy.autoReconnect).toContain('автоматическое переподключение');
    expect(copy.connectionLabel).toBe(CONNECTION_STATUS_LABELS.reconnecting);
    expect(copy.retryLabel).toBe('Повторить подключение');
    expect(isConnectionLost('reconnecting')).toBe(true);
    expect(isConnectionLost('closed')).toBe(true);
    expect(isConnectionLost('open')).toBe(false);
  });

  test('shows the current connection label when closed', () => {
    expect(mapConnectionCopy('closed').connectionLabel).toBe('Нет соединения');
    expect(mapConnectionCopy('closed').autoReconnect).toContain('прежней ролью');
  });
});

describe('inline field errors', () => {
  test('labels known API fields and falls back to the raw name', () => {
    expect(fieldErrorLabel('name')).toBe('Имя');
    expect(fieldErrorLabel('code')).toBe('Код комнаты');
    expect(fieldErrorLabel('unknown_field')).toBe('unknown_field');
    expect(formatInlineError('Имя занято в комнате', 'name')).toBe('Имя: Имя занято в комнате');
    expect(formatInlineError('Ошибка сервера')).toBe('Ошибка сервера');
  });
});
