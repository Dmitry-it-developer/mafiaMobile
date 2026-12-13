/**
 * Navigation contracts for history screens (SVG 16–17).
 *
 * Records always come from `useGame().listHistory` / `getHistory`.
 * These callbacks are only for local stack navigation the shell owns.
 */

export type HistoryListScreenProps = {
  onBack: () => void;
  onOpen: (gameId: number) => void;
};

export type HistoryDetailScreenProps = {
  gameId: number;
  onBack: () => void;
};
