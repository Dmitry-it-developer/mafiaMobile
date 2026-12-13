import type { Announcement, PauseReason, PersonalResult, PlayerView, Role } from '../../types';

export type GameFlowScreenProps = {
  /** Shell navigation after results. Does not leave the room by itself. */
  onHome?: () => void;
};

export type ResultsScreenProps = {
  onHome?: () => void;
};

export type PhaseResultBannerProps = {
  announcement: Announcement;
  players?: PlayerView[];
  onDismiss: () => void;
};

export type OwnerControlsProps = {
  pending: boolean;
  showResume?: boolean;
  showPause?: boolean;
  showEndPhase?: boolean;
  showFinish?: boolean;
  endPhaseLabel?: string;
};

export type PlayerTargetListProps = {
  players: PlayerView[];
  targets: number[] | undefined;
  selectedId: number | null;
  disabled?: boolean;
  myUserId?: number;
  onSelect: (userId: number) => void;
};

export type GameRosterRowProps = {
  name: string;
  isYou?: boolean;
  connected?: boolean;
  alive?: boolean;
  /** Rendered only when the server included a role for this viewer. */
  role?: Role;
  trailing?: string;
  trailingTone?: 'gold' | 'success' | 'danger' | 'muted';
  selected?: boolean;
  disabled?: boolean;
  onPress?: () => void;
  accessibilityLabel?: string;
};

export type BannerCopy = {
  key: string;
  title: string;
  subtitle: string;
  badge: string;
  badgeTone: 'success' | 'gold' | 'danger' | 'accent';
  dismissLabel: string;
  tallyLines: string[];
};

export type ResultsCopy = {
  headline: string;
  subtitle: string;
  personal: string;
  personalTone: 'success' | 'danger' | 'gold' | 'muted';
};

export type PauseCopy = {
  title: string;
  body: string;
  badge: string;
  reason: PauseReason | undefined;
};

export type PersonalResultCopy = PersonalResult;
