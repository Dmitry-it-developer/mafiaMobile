import { StyleSheet, View } from 'react-native';

import { AppText } from './AppText';
import { colors } from './tokens';

export type AvatarProps = {
  name: string;
  size?: number;
};

export function avatarInitial(name: string): string {
  const trimmed = name.trim();
  return trimmed ? trimmed[0]!.toUpperCase() : '?';
}

export function Avatar({ name, size = 30 }: AvatarProps) {
  return (
    <View
      style={[
        styles.circle,
        { width: size, height: size, borderRadius: size / 2 },
      ]}
      accessibilityLabel={`Аватар ${name}`}
    >
      <AppText style={[styles.letter, { fontSize: size * 0.43 }]}>{avatarInitial(name)}</AppText>
    </View>
  );
}

const styles = StyleSheet.create({
  circle: {
    backgroundColor: colors.avatar,
    alignItems: 'center',
    justifyContent: 'center',
  },
  letter: {
    color: colors.text,
    fontWeight: '700',
  },
});
