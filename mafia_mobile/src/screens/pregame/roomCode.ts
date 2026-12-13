export const ROOM_CODE_LENGTH = 6;
export const ROOM_CODE_PATTERN = /^[A-Z0-9]{6}$/;

/** Uppercase A–Z / 0–9, max 6 characters. */
export function sanitizeRoomCode(raw: string): string {
  return raw.toUpperCase().replace(/[^A-Z0-9]/g, '').slice(0, ROOM_CODE_LENGTH);
}

export function isValidRoomCode(code: string): boolean {
  return ROOM_CODE_PATTERN.test(code);
}

export function joinCodeError(code: string): string | null {
  if (!code) {
    return 'Введите код комнаты';
  }
  if (!isValidRoomCode(code)) {
    return 'Код состоит из 6 символов A–Z и 0–9';
  }
  return null;
}

/** Backend field names plus join-specific codes that should highlight the code input. */
export function joinHighlightField(
  error: { code?: string; field?: string } | null,
): 'name' | 'code' | null {
  if (!error) {
    return null;
  }
  if (error.field === 'name') {
    return 'name';
  }
  if (
    error.field === 'code' ||
    error.code === 'room_not_found' ||
    error.code === 'game_started' ||
    error.code === 'room_full' ||
    error.code === 'already_in_room'
  ) {
    return 'code';
  }
  return null;
}
