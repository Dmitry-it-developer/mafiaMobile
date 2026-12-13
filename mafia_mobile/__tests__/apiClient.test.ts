import { afterEach, describe, expect, jest, test } from '@jest/globals';

import { ApiClient } from '../src/api/client';

afterEach(() => {
  jest.restoreAllMocks();
});

describe('ApiClient', () => {
  test('возвращает локализованную ошибку при недоступном backend', async () => {
    jest
      .spyOn(globalThis, 'fetch')
      .mockRejectedValue(new TypeError('Failed to fetch'));
    const client = new ApiClient('http://localhost:8080');

    await expect(client.guest()).rejects.toMatchObject({
      code: 'network',
      message: 'Не удалось подключиться к серверу. Проверьте сеть и адрес backend',
      status: 0,
    });
  });
});
