import { StyleSheet, View } from 'react-native';
import { LinearGradient } from 'expo-linear-gradient';

import { AppText } from './AppText';
import { accentGradient, colors, typography as typeScale } from './tokens';

export type BrandMarkSize = 'sm' | 'lg';

export type BrandMarkProps = {
  size?: BrandMarkSize;
  /** Title + tagline under the crest (loading screen). */
  wordmark?: boolean;
  tagline?: string;
};

/** Shield crest with an M, matching 01_loading.svg. */
export function BrandMark({
  size = 'lg',
  wordmark = false,
  tagline = 'Игра начинается здесь',
}: BrandMarkProps) {
  const large = size === 'lg';
  const outer = large ? 200 : 72;
  const ring = large ? 150 : 56;
  const shield = large ? 82 : 36;
  const letter = large ? 48 : 20;

  return (
    <View style={styles.wrap} accessibilityRole="image" accessibilityLabel="Мафия">
      <View style={[styles.glow, { width: outer, height: outer, borderRadius: outer / 2 }]} />
      <View
        style={[
          styles.ring,
          {
            width: ring,
            height: ring,
            borderRadius: ring / 2,
          },
        ]}
      />
      <LinearGradient
        colors={[...accentGradient]}
        start={{ x: 0, y: 0 }}
        end={{ x: 1, y: 1 }}
        style={[
          styles.shield,
          {
            width: shield,
            height: large ? 136 : 58,
            borderRadius: large ? 28 : 12,
          },
        ]}
      >
        <AppText style={[styles.letter, { fontSize: letter }]}>M</AppText>
      </LinearGradient>
      {wordmark ? (
        <View style={styles.words}>
          <AppText style={styles.title}>МАФИЯ</AppText>
          {tagline ? <AppText style={styles.tagline}>{tagline}</AppText> : null}
        </View>
      ) : null}
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: {
    alignItems: 'center',
    justifyContent: 'center',
  },
  glow: {
    position: 'absolute',
    backgroundColor: colors.accent,
    opacity: 0.12,
  },
  ring: {
    position: 'absolute',
    borderWidth: 1.5,
    borderColor: colors.accent,
    opacity: 0.5,
  },
  shield: {
    alignItems: 'center',
    justifyContent: 'center',
  },
  letter: {
    color: colors.text,
    fontWeight: '700',
  },
  words: {
    marginTop: 36,
    alignItems: 'center',
    gap: 6,
  },
  title: {
    color: colors.text,
    fontSize: 32,
    lineHeight: 40,
    fontWeight: '800',
    letterSpacing: 1,
  },
  tagline: {
    ...typeScale.subtitle,
    fontSize: 14,
  },
});
