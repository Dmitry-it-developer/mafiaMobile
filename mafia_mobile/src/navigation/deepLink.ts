import { sanitizeRoomCode } from '../screens/pregame';

export function roomCodeFromUrl(url: string | null | undefined): string | null {
  if (!url) {
    return null;
  }
  try {
    const parsed = new URL(url);
    if (parsed.protocol !== 'mafia:') {
      return null;
    }
    const parts = [parsed.hostname, ...parsed.pathname.split('/')].filter(Boolean);
    const joinIndex = parts.findIndex((part) => part.toLowerCase() === 'join');
    const raw = joinIndex >= 0 ? parts[joinIndex + 1] : undefined;
    if (!raw) {
      return null;
    }
    const code = sanitizeRoomCode(raw);
    return code.length === 6 ? code : null;
  } catch {
    return null;
  }
}
