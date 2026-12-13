import type { OwnerMode, PlayerView } from '../../types';
import { pluralRu } from './historyPreview';

export function lobbySubtitle(isOwner: boolean, ownerMode: OwnerMode): string {
  if (!isOwner) {
    return 'Ожидаем начала игры';
  }
  return ownerMode === 'host'
    ? 'Ожидаем игроков · Создатель-ведущий'
    : 'Ожидаем игроков · Создатель-игрок';
}

export function roleSettingsLine(mafia: number, doctors: number): string {
  return `Настройки ролей: ${mafia} ${pluralRu(mafia, 'мафия', 'мафии', 'мафий')} · ${doctors} ${pluralRu(doctors, 'доктор', 'доктора', 'докторов')}`;
}

export function playerCountLabel(isOwner: boolean, current: number, max: number): string {
  const noun = isOwner ? 'Игроки' : 'Участники';
  return `${noun}  ${current}/${max}`;
}

export function capacityBadge(playerCount: number): { label: string; ready: boolean } {
  if (playerCount >= 5) {
    return { label: 'МИНИМУМ 5', ready: true };
  }
  return { label: `НУЖНО 5`, ready: false };
}

export function canKick(viewerIsOwner: boolean, player: PlayerView, myId: number): boolean {
  return viewerIsOwner && player.user_id !== myId;
}

export const OWNER_LEAVE_TITLE = 'Закрыть комнату?';
export const OWNER_LEAVE_MESSAGE =
  'Если вы выйдете, комната закроется для всех игроков.';
