import type { ActionType, WsCommandType } from '../types';

/** night_kill and heal are sent as the night_action command. */
export function wsCommandForAction(type: ActionType): WsCommandType {
  if (type === 'night_kill' || type === 'heal') {
    return 'night_action';
  }
  if (type === 'vote') {
    return 'vote';
  }
  return 'confirm_role';
}

export function isLegalTarget(targets: number[] | undefined, targetId: number): boolean {
  return !!targets && targets.includes(targetId);
}
