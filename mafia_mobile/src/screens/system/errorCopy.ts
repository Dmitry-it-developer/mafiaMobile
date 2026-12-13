import type { ConnectionStatus, ErrorField, RemovalEventType } from '../../types';
import type { RemovalEvent } from '../../ws/client';
import type { ValidationErrorInput } from './types';

export const JOIN_ERROR_CODES = [
  'room_not_found',
  'game_started',
  'room_full',
  'name_taken',
  'already_in_room',
] as const;

export type JoinErrorCode = (typeof JOIN_ERROR_CODES)[number];

export type ValidationCopy = {
  code: string;
  title: string;
  subtitle: string;
  message: string;
  tips: string[];
  editLabel: string;
  homeLabel: string;
};

const DEFAULT_MESSAGES: Record<JoinErrorCode, string> = {
  room_not_found: 'Комната не найдена или уже закрыта',
  game_started: 'Игра уже идёт, вход закрыт',
  room_full: 'Комната заполнена',
  name_taken: 'Имя занято в комнате',
  already_in_room: 'Вы уже в другой активной комнате',
};

type Variant = Omit<ValidationCopy, 'code' | 'message'>;

const SHARED_CHROME: Pick<Variant, 'title' | 'homeLabel'> = {
  title: 'Не удалось войти',
  homeLabel: 'На главный экран',
};

const VARIANTS: Record<JoinErrorCode, Variant> = {
  room_not_found: {
    ...SHARED_CHROME,
    subtitle: 'Проверьте данные комнаты',
    tips: ['Проверьте код из 6 символов', 'Уточните у создателя, запущена ли игра'],
    editLabel: 'Изменить код',
  },
  game_started: {
    ...SHARED_CHROME,
    subtitle: 'Игра уже запущена',
    tips: ['Вход закрыт после старта партии', 'Дождитесь окончания или попросите новую комнату'],
    editLabel: 'Изменить код',
  },
  room_full: {
    ...SHARED_CHROME,
    subtitle: 'Мест больше нет',
    tips: ['Попросите создателя увеличить лимит', 'Подождите, пока кто-то выйдет из лобби'],
    editLabel: 'Изменить код',
  },
  name_taken: {
    ...SHARED_CHROME,
    subtitle: 'Это имя уже занято',
    tips: ['Выберите другое имя в этой комнате', 'Имя должно отличаться от остальных игроков'],
    editLabel: 'Изменить имя',
  },
  already_in_room: {
    ...SHARED_CHROME,
    subtitle: 'Сначала выйдите из другой комнаты',
    tips: ['Вы уже находитесь в активной комнате', 'Выйдите из неё, затем войдите по новому коду'],
    editLabel: 'Изменить код',
  },
};

const GENERIC_VARIANT: Variant = {
  ...SHARED_CHROME,
  subtitle: 'Проверьте данные комнаты',
  tips: ['Проверьте код из 6 символов', 'Уточните у создателя, запущена ли игра'],
  editLabel: 'Изменить код',
};

export function isJoinErrorCode(code: string): code is JoinErrorCode {
  return (JOIN_ERROR_CODES as readonly string[]).includes(code);
}

export function mapValidationError(error: ValidationErrorInput): ValidationCopy {
  const variant = isJoinErrorCode(error.code) ? VARIANTS[error.code] : GENERIC_VARIANT;
  const fallback = isJoinErrorCode(error.code)
    ? DEFAULT_MESSAGES[error.code]
    : 'Не удалось войти в комнату';
  const message = error.message.trim() || fallback;
  return {
    code: error.code,
    ...variant,
    message,
  };
}

export const CONNECTION_STATUS_LABELS: Record<ConnectionStatus, string> = {
  idle: 'Нет активного соединения',
  connecting: 'Подключение…',
  open: 'Подключено',
  reconnecting: 'Переподключение…',
  closed: 'Нет соединения',
};

export type ConnectionCopy = {
  title: string;
  subtitle: string;
  heading: string;
  preserved: string;
  noLocalPlay: string;
  autoReconnect: string;
  connectionLabel: string;
  retryLabel: string;
};

export function isConnectionLost(status: ConnectionStatus): boolean {
  return status === 'reconnecting' || status === 'closed';
}

export function mapConnectionCopy(status: ConnectionStatus): ConnectionCopy {
  const auto =
    status === 'reconnecting' || status === 'connecting'
      ? 'Идёт автоматическое переподключение. После восстановления сети вы вернётесь в свою комнату с прежней ролью.'
      : 'После восстановления сети вы вернётесь в свою комнату с прежней ролью.';
  return {
    title: 'Нет соединения',
    subtitle: 'Не удалось связаться с сервером',
    heading: 'Соединение потеряно',
    preserved: 'Подтверждённое состояние сохранено.',
    noLocalPlay: 'Игра не продолжается локально.',
    autoReconnect: auto,
    connectionLabel: CONNECTION_STATUS_LABELS[status],
    retryLabel: 'Повторить подключение',
  };
}

export type RemovalCopy = {
  type: RemovalEventType;
  title: string;
  message: string;
  hint: string;
  actionLabel: string;
};

const REMOVAL_DEFAULTS: Record<RemovalEventType, { title: string; message: string; hint: string }> =
  {
    kicked: {
      title: 'Вас исключили',
      message: 'Создатель исключил вас из комнаты',
      hint: 'Вы можете войти снова по коду комнаты.',
    },
    left: {
      title: 'Вы вышли',
      message: 'Вы покинули комнату',
      hint: 'Можно создать новую комнату или войти по коду.',
    },
    room_closed: {
      title: 'Комната закрыта',
      message: 'Создатель закрыл комнату',
      hint: 'Лобби больше недоступно.',
    },
  };

export function mapRemovalCopy(
  type: RemovalEventType,
  message?: string,
): RemovalCopy {
  const defaults = REMOVAL_DEFAULTS[type];
  return {
    type,
    title: defaults.title,
    message: message?.trim() || defaults.message,
    hint: defaults.hint,
    actionLabel: 'На главный экран',
  };
}

export function resolveRemovalEvent(input: {
  event?: RemovalEvent | null;
  type?: RemovalEventType;
  message?: string;
  roomCode?: string;
  storeEvent?: RemovalEvent | null;
}): RemovalEvent | null {
  if (input.event) {
    return input.event;
  }
  if (input.type) {
    return {
      type: input.type,
      room_code: input.roomCode ?? '',
      message: input.message ?? '',
    };
  }
  return input.storeEvent ?? null;
}

export function applyRemovalDismiss(onDismiss: () => void, onHome?: () => void): void {
  onDismiss();
  onHome?.();
}

const FIELD_LABELS: Record<string, string> = {
  name: 'Имя',
  username: 'Логин',
  password: 'Пароль',
  max_players: 'Число игроков',
  mafia_count: 'Число мафии',
  doctor_count: 'Число докторов',
  players: 'Игроки',
  night_seconds: 'Ночь',
  discussion_seconds: 'Обсуждение',
  vote_seconds: 'Голосование',
  revote_seconds: 'Повторное голосование',
  code: 'Код комнаты',
};

export function fieldErrorLabel(field?: ErrorField | string): string | undefined {
  if (!field) {
    return undefined;
  }
  return FIELD_LABELS[field] ?? field;
}

export function formatInlineError(message: string, field?: string): string {
  const label = fieldErrorLabel(field);
  return label ? `${label}: ${message}` : message;
}
