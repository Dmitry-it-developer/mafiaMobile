import { StyleSheet, View } from 'react-native';

import { AppText, Badge, Button, Card, colors, typography as typeScale } from '../../ui';
import { bannerCopy } from './announcement';
import { GameScreenFrame } from './GameScreenFrame';
import type { PhaseResultBannerProps } from './types';

export function PhaseResultBanner({ announcement, players = [], onDismiss }: PhaseResultBannerProps) {
  const copy = bannerCopy(announcement, players);
  const death = Boolean(announcement.eliminated_id);
  const mark = announcement.type === 'revote' ? 'Ⅱ' : death ? '✕' : '☀';

  return (
    <GameScreenFrame
      title={titleFor(announcement.type)}
      subtitle={copy.subtitle}
      footer={<Button label={copy.dismissLabel} onPress={onDismiss} />}
    >
      <Card style={styles.hero}>
        <AppText style={styles.mark} accessibilityLabel={copy.title}>
          {mark}
        </AppText>
        <AppText style={styles.title}>{copy.title}</AppText>
        {copy.subtitle ? <AppText style={styles.sub}>{copy.subtitle}</AppText> : null}
        <View style={styles.badge}>
          <Badge label={copy.badge} tone={copy.badgeTone} />
        </View>
      </Card>
      {copy.tallyLines.length > 0 ? (
        <View style={styles.tally} accessibilityLabel="Итоги голосования">
          <AppText style={styles.section}>Голоса</AppText>
          {copy.tallyLines.map((line) => (
            <AppText key={line} style={styles.tallyLine}>
              {line}
            </AppText>
          ))}
        </View>
      ) : null}
    </GameScreenFrame>
  );
}

function titleFor(type: string): string {
  switch (type) {
    case 'night_result':
      return 'Итоги ночи';
    case 'revote':
      return 'Ничья';
    case 'vote_result':
      return 'Итоги голосования';
    default:
      return 'Объявление';
  }
}

const styles = StyleSheet.create({
  hero: {
    alignItems: 'center',
    paddingVertical: 28,
  },
  mark: {
    color: colors.gold,
    fontSize: 42,
    fontWeight: '700',
    textAlign: 'center',
  },
  title: {
    ...typeScale.section,
    fontSize: 24,
    textAlign: 'center',
    marginTop: 12,
  },
  sub: {
    ...typeScale.subtitle,
    textAlign: 'center',
    marginTop: 10,
  },
  badge: {
    marginTop: 16,
    alignItems: 'center',
  },
  tally: {
    marginTop: 28,
    gap: 8,
  },
  section: {
    ...typeScale.section,
    marginBottom: 4,
  },
  tallyLine: {
    ...typeScale.body,
    color: colors.textMuted,
  },
});
