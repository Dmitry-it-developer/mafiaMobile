import type { IdMap, PlayerView } from '../../types';

/** Players the server listed as legal action targets, in `targets` order. */
export function legalTargetPlayers(
  players: PlayerView[],
  targets: number[] | undefined,
): PlayerView[] {
  if (!targets || targets.length === 0) {
    return [];
  }
  const byId = new Map(players.map((player) => [player.user_id, player]));
  const out: PlayerView[] = [];
  for (const id of targets) {
    const player = byId.get(id);
    if (player) {
      out.push(player);
    }
  }
  return out;
}

export function tablePlayers(players: PlayerView[]): PlayerView[] {
  return players.filter((player) => !player.is_host);
}

export function aliveTablePlayers(players: PlayerView[]): PlayerView[] {
  return tablePlayers(players).filter((player) => player.alive);
}

export function playerNameMap(players: PlayerView[]): Map<number, string> {
  return new Map(players.map((player) => [player.user_id, player.name]));
}

export function formatActorTargetLines(
  map: IdMap | undefined,
  players: PlayerView[],
): string[] {
  if (!map) {
    return [];
  }
  const names = playerNameMap(players);
  return Object.entries(map).map(([actor, target]) => {
    const from = names.get(Number(actor)) ?? `#${actor}`;
    const to = names.get(target) ?? `#${target}`;
    return `${from} → ${to}`;
  });
}

export function allyPlayers(players: PlayerView[], myUserId: number, myRole?: string): PlayerView[] {
  if (!myRole) {
    return [];
  }
  return players.filter(
    (player) => player.user_id !== myUserId && player.role === myRole && !player.is_host,
  );
}
