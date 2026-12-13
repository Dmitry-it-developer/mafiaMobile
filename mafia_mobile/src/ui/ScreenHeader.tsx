import { Pressable, StyleSheet, View } from 'react-native';

import { AppText } from './AppText';
import { colors, hitSlop, layout, typography as typeScale } from './tokens';

export type ScreenHeaderProps = {
  title: string;
  subtitle?: string;
  onBack?: () => void;
  backAccessibilityLabel?: string;
};

export function ScreenHeader({
  title,
  subtitle,
  onBack,
  backAccessibilityLabel = 'Назад',
}: ScreenHeaderProps) {
  return (
    <View style={styles.wrap}>
      {onBack ? (
        <Pressable
          onPress={onBack}
          hitSlop={hitSlop}
          accessibilityRole="button"
          accessibilityLabel={backAccessibilityLabel}
          style={styles.back}
        >
          <AppText style={styles.chevron}>‹</AppText>
        </Pressable>
      ) : (
        <View style={styles.backSpacer} />
      )}
      <AppText accessibilityRole="header" style={styles.title}>
        {title}
      </AppText>
      {subtitle ? <AppText style={styles.subtitle}>{subtitle}</AppText> : null}
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: {
    marginBottom: 16,
  },
  back: {
    minWidth: layout.minHit,
    minHeight: layout.minHit,
    justifyContent: 'center',
    marginLeft: -8,
  },
  backSpacer: {
    height: 8,
  },
  chevron: {
    color: colors.headerIcon,
    fontSize: 28,
    lineHeight: 32,
    fontWeight: '400',
  },
  title: {
    ...typeScale.title,
    marginTop: 0,
  },
  subtitle: {
    ...typeScale.subtitle,
    marginTop: 6,
  },
});
