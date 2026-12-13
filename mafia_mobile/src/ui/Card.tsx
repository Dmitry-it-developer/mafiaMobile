import { type ReactNode } from 'react';
import { Pressable, StyleSheet, View, type StyleProp, type ViewStyle } from 'react-native';
import { LinearGradient } from 'expo-linear-gradient';

import { accentGradient, colors, layout } from './tokens';

export type CardProps = {
  children: ReactNode;
  accent?: boolean;
  bordered?: boolean;
  onPress?: () => void;
  accessibilityLabel?: string;
  /** Inner content box (padding). Margin here does not offset the chrome. */
  style?: StyleProp<ViewStyle>;
  /** Outer chrome. Use for external margin without changing inner padding. */
  containerStyle?: StyleProp<ViewStyle>;
};

export function Card({
  children,
  accent = false,
  bordered = false,
  onPress,
  accessibilityLabel,
  style,
  containerStyle,
}: CardProps) {
  const body = (
    <View style={[styles.pad, style]}>
      {children}
    </View>
  );

  const inner = accent ? (
    <LinearGradient
      colors={[...accentGradient]}
      start={{ x: 0, y: 0 }}
      end={{ x: 1, y: 1 }}
      style={[styles.card, styles.accent, onPress ? null : containerStyle]}
    >
      {body}
    </LinearGradient>
  ) : (
    <View style={[styles.card, bordered && styles.border, onPress ? null : containerStyle]}>
      {body}
    </View>
  );

  if (!onPress) {
    return inner;
  }

  return (
    <Pressable
      onPress={onPress}
      accessibilityRole="button"
      accessibilityLabel={accessibilityLabel}
      style={({ pressed }) => [containerStyle, pressed && styles.pressed]}
    >
      {inner}
    </Pressable>
  );
}

const styles = StyleSheet.create({
  card: {
    borderRadius: layout.radiusMd,
    backgroundColor: colors.surface,
    overflow: 'hidden',
  },
  accent: {
    backgroundColor: 'transparent',
    borderRadius: layout.radiusXl,
  },
  border: {
    borderWidth: 1,
    borderColor: colors.border,
  },
  pad: {
    paddingHorizontal: 22,
    paddingVertical: 18,
  },
  pressed: {
    opacity: 0.9,
  },
});
