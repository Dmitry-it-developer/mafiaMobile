import { afterEach, beforeEach, describe, expect, jest, test } from '@jest/globals';
import { Alert, Platform } from 'react-native';

import { confirmDestructive } from '../confirm';

const originalOS = Platform.OS;
const originalConfirm = globalThis.confirm;

function setOS(os: typeof Platform.OS): void {
  Object.defineProperty(Platform, 'OS', { configurable: true, value: os });
}

const request = {
  title: 'Закрыть комнату?',
  message: 'Если вы выйдете, комната закроется для всех игроков.',
  cancelLabel: 'Отмена',
  confirmLabel: 'Выйти',
};

beforeEach(() => {
  jest.restoreAllMocks();
});

afterEach(() => {
  setOS(originalOS);
  globalThis.confirm = originalConfirm;
});

describe('confirmDestructive on native', () => {
  beforeEach(() => {
    setOS('ios');
  });

  test('показывает Alert с русскими кнопками и вызывает колбэк только по подтверждению', () => {
    const onConfirm = jest.fn();
    const alert = jest.spyOn(Alert, 'alert').mockImplementation(() => undefined);
    const webConfirm = jest.fn<(message?: string) => boolean>();
    globalThis.confirm = webConfirm;

    confirmDestructive(request, onConfirm);

    expect(webConfirm).not.toHaveBeenCalled();
    expect(alert).toHaveBeenCalledTimes(1);
    const [title, message, buttons] = alert.mock.calls[0]!;
    expect(title).toBe(request.title);
    expect(message).toBe(request.message);
    expect(buttons).toEqual([
      { text: 'Отмена', style: 'cancel' },
      { text: 'Выйти', style: 'destructive', onPress: onConfirm },
    ]);
    expect(onConfirm).not.toHaveBeenCalled();

    const confirmBtn = buttons?.[1];
    confirmBtn?.onPress?.();
    expect(onConfirm).toHaveBeenCalledTimes(1);
  });
});

describe('confirmDestructive on web', () => {
  beforeEach(() => {
    setOS('web');
  });

  test('использует window.confirm и не трогает Alert', () => {
    const onConfirm = jest.fn();
    const alert = jest.spyOn(Alert, 'alert').mockImplementation(() => undefined);
    const webConfirm = jest.fn<(message?: string) => boolean>(() => true);
    globalThis.confirm = webConfirm;

    confirmDestructive(request, onConfirm);

    expect(alert).not.toHaveBeenCalled();
    expect(webConfirm).toHaveBeenCalledWith(
      `${request.title}\n\n${request.message}`,
    );
    expect(onConfirm).toHaveBeenCalledTimes(1);
  });

  test('отмена в confirm не вызывает колбэк', () => {
    const onConfirm = jest.fn();
    const webConfirm = jest.fn<(message?: string) => boolean>(() => false);
    globalThis.confirm = webConfirm;

    confirmDestructive(request, onConfirm);

    expect(onConfirm).not.toHaveBeenCalled();
  });
});
