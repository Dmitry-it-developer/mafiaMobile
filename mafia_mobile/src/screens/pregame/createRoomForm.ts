import type { CreateRoomRequest, OwnerMode } from '../../types';

export const NAME_MIN = 2;
export const NAME_MAX = 20;
export const PLAYERS_MIN = 5;
export const PLAYERS_MAX = 12;
export const TIMER_MIN = 15;
export const TIMER_MAX = 600;
export const TIMER_STEP = 15;

export type CreateRoomForm = {
  name: string;
  mode: OwnerMode;
  maxPlayers: number;
  mafiaCount: number;
  doctorCount: number;
  nightSeconds: number;
  discussionSeconds: number;
  voteSeconds: number;
  revoteSeconds: number;
  revealRoleOnDeath: boolean;
};

export const DEFAULT_CREATE_FORM: CreateRoomForm = {
  name: '',
  mode: 'player',
  maxPlayers: 10,
  mafiaCount: 2,
  doctorCount: 1,
  nightSeconds: 60,
  discussionSeconds: 180,
  voteSeconds: 60,
  revoteSeconds: 30,
  revealRoleOnDeath: false,
};

export function defaultMafiaCount(maxPlayers: number): number {
  return Math.max(1, Math.floor(maxPlayers / 4));
}

export function civilianCount(maxPlayers: number, mafia: number, doctors: number): number {
  return maxPlayers - mafia - doctors;
}

export function clampInt(value: number, min: number, max: number): number {
  return Math.min(max, Math.max(min, value));
}

export type RoleBounds = {
  mafiaMin: number;
  mafiaMax: number;
  doctorMin: number;
  doctorMax: number;
};

/** ≥1 mafia, ≥1 doctor, ≥1 civilian, mafia < everyone else. */
export function roleBounds(maxPlayers: number, mafia: number, doctors: number): RoleBounds {
  const mafiaMax = Math.max(
    1,
    Math.min(Math.floor((maxPlayers - 1) / 2), maxPlayers - doctors - 1),
  );
  const doctorMax = Math.max(1, maxPlayers - mafia - 1);
  return {
    mafiaMin: 1,
    mafiaMax,
    doctorMin: 1,
    doctorMax,
  };
}

export function clampRoles(form: CreateRoomForm): CreateRoomForm {
  const maxPlayers = clampInt(form.maxPlayers, PLAYERS_MIN, PLAYERS_MAX);
  let mafia = form.mafiaCount;
  let doctors = form.doctorCount;
  const first = roleBounds(maxPlayers, mafia, doctors);
  mafia = clampInt(mafia, first.mafiaMin, first.mafiaMax);
  const second = roleBounds(maxPlayers, mafia, doctors);
  doctors = clampInt(doctors, second.doctorMin, second.doctorMax);
  const third = roleBounds(maxPlayers, mafia, doctors);
  mafia = clampInt(mafia, third.mafiaMin, third.mafiaMax);
  return {
    ...form,
    maxPlayers,
    mafiaCount: mafia,
    doctorCount: doctors,
    nightSeconds: clampInt(form.nightSeconds, TIMER_MIN, TIMER_MAX),
    discussionSeconds: clampInt(form.discussionSeconds, TIMER_MIN, TIMER_MAX),
    voteSeconds: clampInt(form.voteSeconds, TIMER_MIN, TIMER_MAX),
    revoteSeconds: clampInt(form.revoteSeconds, TIMER_MIN, TIMER_MAX),
  };
}

export function withMaxPlayers(form: CreateRoomForm, maxPlayers: number): CreateRoomForm {
  return clampRoles({ ...form, maxPlayers });
}

export function validateName(name: string): string | null {
  const trimmed = name.trim();
  if (trimmed.length < NAME_MIN || trimmed.length > NAME_MAX) {
    return 'Имя должно быть от 2 до 20 символов';
  }
  return null;
}

/** Exact CreateRoomRequest nesting expected by POST /api/v1/rooms. */
export function buildCreateRoomRequest(form: CreateRoomForm): CreateRoomRequest {
  const clamped = clampRoles(form);
  return {
    name: clamped.name.trim(),
    mode: clamped.mode,
    max_players: clamped.maxPlayers,
    settings: {
      mafia_count: clamped.mafiaCount,
      doctor_count: clamped.doctorCount,
      night_seconds: clamped.nightSeconds,
      discussion_seconds: clamped.discussionSeconds,
      vote_seconds: clamped.voteSeconds,
      revote_seconds: clamped.revoteSeconds,
      reveal_role_on_death: clamped.revealRoleOnDeath,
    },
  };
}

export function isFieldHighlighted(
  field: string | undefined,
  key: string,
  localKey?: string | null,
): boolean {
  return field === key || localKey === key;
}
