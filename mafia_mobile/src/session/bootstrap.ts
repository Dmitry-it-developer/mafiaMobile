import { ApiClient } from '../api/client';
import { ApiError, isApiError } from '../api/errors';
import type { AuthResponse, State, User } from '../types';
import { clearToken, loadToken, saveToken } from './storage';

export type SessionSnapshot = {
  token: string;
  user: User;
  room: State | null;
};

async function persistAuth(auth: AuthResponse): Promise<void> {
  await saveToken(auth.token);
}

/**
 * No token → guest. Token → refresh, then active-room.
 * Unauthorized may clear the token and recreate a guest session once.
 */
export async function bootstrapSession(client: ApiClient): Promise<SessionSnapshot> {
  const existing = await loadToken();
  if (!existing) {
    return createGuest(client);
  }

  client.setToken(existing);
  try {
    const auth = await client.refresh();
    client.setToken(auth.token);
    await persistAuth(auth);
    const { room } = await client.getActiveRoom();
    return { token: auth.token, user: auth.user, room };
  } catch (err) {
    if (isApiError(err) && err.isUnauthorized) {
      await clearToken();
      client.setToken(null);
      return createGuest(client);
    }
    throw err;
  }
}

async function createGuest(client: ApiClient): Promise<SessionSnapshot> {
  const auth = await client.guest();
  client.setToken(auth.token);
  await persistAuth(auth);
  let room: State | null = null;
  try {
    const active = await client.getActiveRoom();
    room = active.room;
  } catch (err) {
    if (!(isApiError(err) && err.isUnauthorized)) {
      throw err;
    }
  }
  return { token: auth.token, user: auth.user, room };
}

export function asSessionError(err: unknown): ApiError {
  if (isApiError(err)) {
    return err;
  }
  const message = err instanceof Error ? err.message : 'Не удалось войти';
  return new ApiError('internal', message, 0);
}
