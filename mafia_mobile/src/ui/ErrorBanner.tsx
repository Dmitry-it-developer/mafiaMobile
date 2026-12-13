import { StyleSheet, View } from 'react-native';

import { AppText } from './AppText';
import { colors } from './tokens';

export type ErrorBannerProps = {
  message: string;
  /** Optional caption above the message (validation SVG). */
  title?: string;
};

export function ErrorBanner({ message, title }: ErrorBannerProps) {
  return (
    <View
      style={styles.box}
      accessibilityRole="alert"
      accessibilityLiveRegion="polite"
    >
      {title ? <AppText style={styles.title}>{title}</AppText> : null}
      <AppText style={styles.message}>{message}</AppText>
    </View>
  );
}

const styles = StyleSheet.create({
  box: {
    minHeight: 70,
    borderRadius: 15,
    backgroundColor: colors.dangerSurface,
    borderWidth: 1,
    borderColor: colors.dangerBorder,
    paddingHorizontal: 22,
    paddingVertical: 16,
    justifyContent: 'center',
  },
  title: {
    color: colors.dangerText,
    fontSize: 12,
    lineHeight: 16,
    fontWeight: '600',
    marginBottom: 4,
  },
  message: {
    color: colors.dangerText,
    fontSize: 12,
    lineHeight: 16,
    fontWeight: '600',
  },
});
