import { normalizePlayerName } from '../../game/preferredName';

export type HomeGreeting = {
  title: string;
  name: string | null;
};

/** Greeting copy for Home. Never falls back to username or «игрок». */
export function homeGreeting(preferredName?: string | null): HomeGreeting {
  const name = normalizePlayerName(preferredName);
  if (name) {
    return { title: 'Добро пожаловать,', name };
  }
  return { title: 'Добро пожаловать', name: null };
}
