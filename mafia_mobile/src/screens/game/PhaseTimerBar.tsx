import { StyleSheet, View } from 'react-native';

import { AppText, Badge, colors, type BadgeTone } from '../../ui';
import { formatTimerDisplay } from './timerDisplay';

export type PhaseTimerBarProps = {
  label: string;
  remainingMs: number;
  tone?: BadgeTone;
};

export function PhaseTimerBar({ label, remainingMs, tone = 'accent' }: PhaseTimerBarProps) {
  const timer = formatTimerDisplay(remainingMs);
  return (
    <View style={styles.row}>
      <Badge label={label} tone={tone} />
      <AppText
        style={styles.timer}
        accessibilityRole="timer"
        accessibilityLabel={`Таймер ${timer}`}
      >
        {timer}
      </AppText>
    </View>
  );
}

const styles = StyleSheet.create({
  row: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    marginBottom: 16,
    gap: 12,
  },
  timer: {
    color: colors.gold,
    fontSize: 22,
    lineHeight: 28,
    fontWeight: '700',
  },
});
