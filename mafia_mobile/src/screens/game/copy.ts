import type {
  GameStatus,
  PauseReason,
  PersonalResult,
  Phase,
  Role,
  Side,
} from '../../types';
import type { PauseCopy, ResultsCopy } from './types';

export const ROLE_TITLES: Record<Role, string> = {
  mafia: 'Мафия',
  doctor: 'Доктор',
  civilian: 'Мирный житель',
};

export const ROLE_SHORT: Record<Role, string> = {
  mafia: 'Мафия',
  doctor: 'Доктор',
  civilian: 'Мирный',
};

export const ROLE_DESCRIPTIONS: Record<Role, string> = {
  mafia:
    'Ночью вместе с другими мафиози выберите, кого устранить. Днём не выдавайте себя и голосуйте против мирных.',
  doctor:
    'Ночью выберите, кого вылечить. Можно лечить себя и одного и того же игрока несколько ночей подряд.',
  civilian: 'Ночью у вас нет действия. Днём обсуждайте и голосуйте, чтобы вычислить мафию.',
};

export const PHASE_BADGE: Record<Phase, string> = {
  role_reveal: 'РОЛЬ',
  night: 'НОЧЬ',
  day: 'ОБСУЖДЕНИЕ',
  vote: 'ГОЛОСОВАНИЕ',
  revote: 'ПОВТОРНЫЙ ТУР',
  finished: 'ИТОГИ',
  aborted: 'ПРЕРВАНА',
};

export function roleTitle(role?: Role, serverTitle?: string): string | null {
  if (!role) {
    return null;
  }
  const titled = serverTitle?.trim();
  return titled || ROLE_TITLES[role];
}

export function roleDescription(role?: Role, serverDescription?: string): string | null {
  if (!role) {
    return null;
  }
  const text = serverDescription?.trim();
  return text || ROLE_DESCRIPTIONS[role];
}

export function shortRoleLabel(role?: Role): string | null {
  return role ? ROLE_SHORT[role] : null;
}

export function aliveTrailing(alive: boolean): string {
  return alive ? 'Жив' : 'Выбыл';
}

export function pauseCopy(reason?: PauseReason): PauseCopy {
  switch (reason) {
    case 'player_disconnected':
      return {
        title: 'Партия приостановлена',
        body: 'Причина: игрок отключился от сети',
        badge: 'СОЕДИНЕНИЕ',
        reason,
      };
    case 'owner_disconnected':
      return {
        title: 'Партия приостановлена',
        body: 'Причина: создатель отключился',
        badge: 'СОЕДИНЕНИЕ',
        reason,
      };
    case 'manual':
      return {
        title: 'Партия приостановлена',
        body: 'Таймер остановлен',
        badge: 'ПАУЗА',
        reason,
      };
    default:
      return {
        title: 'Партия приостановлена',
        body: 'Таймер остановлен',
        badge: 'ПАУЗА',
        reason,
      };
  }
}

export function resultsCopy(input: {
  winner?: Side;
  status?: GameStatus;
  phase?: Phase;
  result?: PersonalResult;
}): ResultsCopy {
  const aborted = input.status === 'aborted' || input.phase === 'aborted' || input.result === 'aborted';
  if (aborted) {
    return {
      headline: 'ПАРТИЯ ПРЕРВАНА',
      subtitle: 'Игра остановлена до победы',
      personal: personalResultLine('aborted'),
      personalTone: 'muted',
    };
  }
  if (input.winner === 'mafia') {
    return {
      headline: 'ПОБЕДА МАФИИ',
      subtitle: 'Город не успел найти мафию',
      personal: personalResultLine(input.result),
      personalTone: personalTone(input.result),
    };
  }
  if (input.winner === 'town') {
    return {
      headline: 'ПОБЕДА МИРНЫХ',
      subtitle: 'Мафия раскрыта — город спасён',
      personal: personalResultLine(input.result),
      personalTone: personalTone(input.result),
    };
  }
  return {
    headline: 'ИТОГИ ПАРТИИ',
    subtitle: 'Игра завершена',
    personal: personalResultLine(input.result),
    personalTone: personalTone(input.result),
  };
}

export function personalResultLine(result?: PersonalResult): string {
  switch (result) {
    case 'win':
      return 'Вы победили';
    case 'lose':
      return 'Вы проиграли';
    case 'aborted':
      return 'Партия прервана';
    case 'host':
      return 'Вы вели эту партию';
    default:
      return '';
  }
}

function personalTone(result?: PersonalResult): ResultsCopy['personalTone'] {
  switch (result) {
    case 'win':
      return 'success';
    case 'lose':
      return 'danger';
    case 'host':
      return 'gold';
    default:
      return 'muted';
  }
}

export const NIGHT_WAIT_COPY = 'Ночь. Ожидайте утра';

export function nightPrompt(actionType?: string): { title: string; subtitle: string } {
  if (actionType === 'heal') {
    return {
      title: 'Выберите игрока для лечения',
      subtitle: 'Можно выбрать себя или лечить повторно',
    };
  }
  if (actionType === 'night_kill') {
    return {
      title: 'Выберите, кого устранить',
      subtitle: 'Союзники мафии видят ваш выбор',
    };
  }
  return {
    title: 'Город спит',
    subtitle: NIGHT_WAIT_COPY,
  };
}

export function nightCardCopy(
  actionType?: string,
  hint?: string | null,
): { title: string; subtitle: string } {
  const prompt = nightPrompt(actionType);
  const title = hint?.trim() || prompt.title;
  return {
    title,
    subtitle: prompt.subtitle === title ? '' : prompt.subtitle,
  };
}

export type NightFooterKind = 'action' | 'owner' | 'none';

export function nightFooterKind(input: { canAct: boolean; isOwner: boolean }): NightFooterKind {
  if (input.canAct) {
    return 'action';
  }
  if (input.isOwner) {
    return 'owner';
  }
  return 'none';
}
