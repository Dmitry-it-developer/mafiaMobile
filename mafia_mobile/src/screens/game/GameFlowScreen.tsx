import { useState, type ReactNode } from 'react';
import { StyleSheet, View } from 'react-native';

import { useGame } from '../../game';
import { markBannerSeen, shouldShowBanner } from './announcement';
import { DiscussionScreen } from './DiscussionScreen';
import { HostGameScreen } from './HostGameScreen';
import { NightScreen } from './NightScreen';
import { PauseScreen } from './PauseScreen';
import { PhaseResultBanner } from './PhaseResultBanner';
import { ResultsScreen } from './ResultsScreen';
import { RoleRevealScreen } from './RoleRevealScreen';
import { VoteScreen } from './VoteScreen';
import type { GameFlowScreenProps } from './types';

/**
 * In-game router. Hosts always see HostGameScreen for live phases.
 * Night/vote/revote announcements are a one-shot overlay, never a phase.
 */
export function GameFlowScreen({ onHome }: GameFlowScreenProps) {
  const { screen, store } = useGame();
  const [seenKeys, setSeenKeys] = useState<ReadonlySet<string>>(() => new Set());
  const banner = screen.banner;
  const showBanner = shouldShowBanner(banner, seenKeys);

  const onDismissBanner = () => {
    if (!banner) {
      return;
    }
    setSeenKeys((prev) => markBannerSeen(prev, banner));
  };

  let phase: ReactNode = null;
  switch (screen.id) {
    case 'paused':
      phase = <PauseScreen />;
      break;
    case 'results':
      phase = <ResultsScreen onHome={onHome} />;
      break;
    case 'role_reveal':
      phase = screen.isHost ? <HostGameScreen /> : <RoleRevealScreen />;
      break;
    case 'night':
      phase = screen.isHost ? <HostGameScreen /> : <NightScreen />;
      break;
    case 'day':
      phase = screen.isHost ? <HostGameScreen /> : <DiscussionScreen />;
      break;
    case 'vote':
      phase = screen.isHost ? <HostGameScreen /> : <VoteScreen />;
      break;
    default:
      phase = null;
  }

  return (
    <View style={styles.root}>
      {phase}
      {showBanner && banner ? (
        <View
          style={styles.overlay}
          accessibilityViewIsModal
          accessibilityLabel="Объявление"
        >
          <PhaseResultBanner
            announcement={banner}
            players={store.state?.players}
            onDismiss={onDismissBanner}
          />
        </View>
      ) : null}
    </View>
  );
}

const styles = StyleSheet.create({
  root: {
    flex: 1,
    minHeight: 0,
  },
  overlay: {
    ...StyleSheet.absoluteFill,
    zIndex: 20,
  },
});
