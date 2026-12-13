import { afterEach, beforeEach, describe, expect, jest, test } from '@jest/globals';
import { Platform } from 'react-native';
import * as SecureStore from 'expo-secure-store';

import { clearToken, loadToken, saveToken } from '../storage';

jest.mock('expo-secure-store', () => ({
  getItemAsync: jest.fn(async () => null),
  setItemAsync: jest.fn(async () => undefined),
  deleteItemAsync: jest.fn(async () => undefined),
}));

const TOKEN_KEY = 'mafia.auth.token';
const originalOS = Platform.OS;

function setOS(os: typeof Platform.OS): void {
  Object.defineProperty(Platform, 'OS', { configurable: true, value: os });
}

function installMemoryLocalStorage(): Storage {
  const data = new Map<string, string>();
  const storage: Storage = {
    get length() {
      return data.size;
    },
    clear() {
      data.clear();
    },
    getItem(key) {
      return data.has(key) ? data.get(key)! : null;
    },
    key(index) {
      return [...data.keys()][index] ?? null;
    },
    removeItem(key) {
      data.delete(key);
    },
    setItem(key, value) {
      data.set(key, String(value));
    },
  };
  Object.defineProperty(globalThis, 'localStorage', {
    configurable: true,
    value: storage,
  });
  return storage;
}

beforeEach(() => {
  jest.clearAllMocks();
  if (typeof globalThis.localStorage?.clear === 'function') {
    globalThis.localStorage.clear();
  }
});

afterEach(() => {
  setOS(originalOS);
});

describe('session storage on native', () => {
  beforeEach(() => {
    setOS('ios');
  });

  test('читает, пишет и удаляет токен через SecureStore', async () => {
    const getItem = SecureStore.getItemAsync as jest.MockedFunction<
      typeof SecureStore.getItemAsync
    >;
    const setItem = SecureStore.setItemAsync as jest.MockedFunction<
      typeof SecureStore.setItemAsync
    >;
    const deleteItem = SecureStore.deleteItemAsync as jest.MockedFunction<
      typeof SecureStore.deleteItemAsync
    >;
    getItem.mockResolvedValueOnce('native-token');

    await expect(loadToken()).resolves.toBe('native-token');
    expect(getItem).toHaveBeenCalledWith(TOKEN_KEY);

    await saveToken('next-token');
    expect(setItem).toHaveBeenCalledWith(TOKEN_KEY, 'next-token');

    await clearToken();
    expect(deleteItem).toHaveBeenCalledWith(TOKEN_KEY);
    expect(globalThis.localStorage?.getItem(TOKEN_KEY) ?? null).toBeNull();
  });
});

describe('session storage on web', () => {
  beforeEach(() => {
    setOS('web');
    installMemoryLocalStorage();
  });

  test('хранит токен в localStorage и не трогает SecureStore', async () => {
    await expect(loadToken()).resolves.toBeNull();

    await saveToken('web-token');
    expect(globalThis.localStorage.getItem(TOKEN_KEY)).toBe('web-token');
    await expect(loadToken()).resolves.toBe('web-token');

    await clearToken();
    expect(globalThis.localStorage.getItem(TOKEN_KEY)).toBeNull();
    await expect(loadToken()).resolves.toBeNull();

    expect(SecureStore.getItemAsync).not.toHaveBeenCalled();
    expect(SecureStore.setItemAsync).not.toHaveBeenCalled();
    expect(SecureStore.deleteItemAsync).not.toHaveBeenCalled();
  });
});
