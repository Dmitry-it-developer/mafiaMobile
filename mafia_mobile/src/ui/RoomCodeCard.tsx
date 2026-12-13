import { useState } from 'react';
import { Pressable, StyleSheet, View } from 'react-native';
import * as Clipboard from 'expo-clipboard';
import { LinearGradient } from 'expo-linear-gradient';

import { AppText } from './AppText';
import { accentGradient, colors, hitSlop, layout, typography as typeScale } from './tokens';

export type RoomCodeCardProps = {
  code: string;
  onCopied?: () => void;
};

export function RoomCodeCard({ code, onCopied }: RoomCodeCardProps) {
  const [copied, setCopied] = useState(false);
  const display = code.toUpperCase();

  const copy = async () => {
    await Clipboard.setStringAsync(display);
    setCopied(true);
    onCopied?.();
    setTimeout(() => setCopied(false), 1600);
  };

  return (
    <LinearGradient
      colors={[...accentGradient]}
      start={{ x: 0, y: 0 }}
      end={{ x: 1, y: 1 }}
      style={styles.card}
    >
      <View style={styles.row}>
        <View style={styles.meta}>
          <AppText style={styles.kicker}>КОД КОМНАТЫ</AppText>
          <AppText
            style={styles.code}
            accessibilityRole="text"
            accessibilityLabel={`Код комнаты ${display}`}
          >
            {display}
          </AppText>
        </View>
        <Pressable
          onPress={() => {
            void copy();
          }}
          hitSlop={hitSlop}
          accessibilityRole="button"
          accessibilityLabel="Скопировать код комнаты"
          style={styles.copy}
        >
          <AppText style={styles.copyGlyph}>{copied ? '✓' : '⧉'}</AppText>
        </Pressable>
      </View>
    </LinearGradient>
  );
}

const styles = StyleSheet.create({
  card: {
    minHeight: 100,
    borderRadius: layout.radiusLg,
    paddingHorizontal: 20,
    paddingVertical: 16,
    justifyContent: 'center',
  },
  row: {
    flexDirection: 'row',
    alignItems: 'center',
  },
  meta: {
    flex: 1,
  },
  kicker: {
    color: colors.codeLabel,
    fontSize: 10,
    lineHeight: 13,
    fontWeight: '700',
    letterSpacing: 1.2,
  },
  code: {
    ...typeScale.code,
    marginTop: 6,
  },
  copy: {
    minWidth: layout.minHit,
    minHeight: layout.minHit,
    alignItems: 'center',
    justifyContent: 'center',
  },
  copyGlyph: {
    color: colors.text,
    fontSize: 22,
    fontWeight: '700',
  },
});
