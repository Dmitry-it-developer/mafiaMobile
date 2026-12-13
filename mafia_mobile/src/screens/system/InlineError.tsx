import { StyleSheet, View } from 'react-native';

import { AppText, colors } from '../../ui';
import { fieldErrorLabel, formatInlineError } from './errorCopy';
import type { InlineErrorProps } from './types';

export function InlineError({ message, field }: InlineErrorProps) {
  const label = fieldErrorLabel(field);
  const spoken = formatInlineError(message, field);

  return (
    <View
      style={styles.box}
      accessibilityRole="alert"
      accessibilityLiveRegion="polite"
      accessibilityLabel={spoken}
    >
      {label ? <AppText style={styles.field}>{label}</AppText> : null}
      <AppText style={styles.message}>{message}</AppText>
    </View>
  );
}

const styles = StyleSheet.create({
  box: {
    minHeight: 48,
    borderRadius: 13,
    backgroundColor: colors.dangerSurface,
    borderWidth: 1,
    borderColor: colors.dangerBorder,
    paddingHorizontal: 16,
    paddingVertical: 12,
    justifyContent: 'center',
  },
  field: {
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
