import { StyleSheet, View, type TextInputProps } from 'react-native';

import { AppText, AppTextInput } from './AppText';
import { colors, layout, typography as typeScale } from './tokens';

export type TextFieldProps = {
  label: string;
  value: string;
  onChangeText: (text: string) => void;
  placeholder?: string;
  error?: string;
  hint?: string;
  maxLength?: number;
  autoCapitalize?: TextInputProps['autoCapitalize'];
  autoCorrect?: boolean;
  keyboardType?: TextInputProps['keyboardType'];
  textAlign?: TextInputProps['textAlign'];
  large?: boolean;
  editable?: boolean;
  accessibilityLabel?: string;
  testID?: string;
};

export function TextField({
  label,
  value,
  onChangeText,
  placeholder,
  error,
  hint,
  maxLength,
  autoCapitalize = 'sentences',
  autoCorrect = true,
  keyboardType,
  textAlign = 'left',
  large = false,
  editable = true,
  accessibilityLabel,
  testID,
}: TextFieldProps) {
  const invalid = Boolean(error);
  return (
    <View style={styles.wrap}>
      <AppText style={styles.label}>{label}</AppText>
      <View
        style={[
          styles.box,
          large && styles.boxLarge,
          invalid && styles.boxError,
        ]}
      >
        <AppTextInput
          value={value}
          onChangeText={onChangeText}
          placeholder={placeholder}
          placeholderTextColor={colors.textMuted}
          maxLength={maxLength}
          autoCapitalize={autoCapitalize}
          autoCorrect={autoCorrect}
          keyboardType={keyboardType}
          textAlign={textAlign}
          editable={editable}
          accessibilityLabel={accessibilityLabel ?? label}
          testID={testID}
          style={[styles.input, large && styles.inputLarge, textAlign === 'center' && styles.center]}
        />
      </View>
      {error ? <AppText style={styles.error}>{error}</AppText> : null}
      {!error && hint ? <AppText style={styles.hint}>{hint}</AppText> : null}
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: {
    gap: 8,
  },
  label: {
    ...typeScale.label,
  },
  box: {
    minHeight: layout.inputHeight,
    borderRadius: layout.radiusSm,
    backgroundColor: colors.surface,
    borderWidth: 1,
    borderColor: colors.border,
    justifyContent: 'center',
    paddingHorizontal: 16,
  },
  boxLarge: {
    minHeight: layout.codeInputHeight,
    borderRadius: layout.radiusMd,
  },
  boxError: {
    backgroundColor: colors.dangerSurface,
    borderColor: colors.dangerBorder,
  },
  input: {
    ...typeScale.body,
    paddingVertical: 12,
    minHeight: layout.minHit,
  },
  inputLarge: {
    fontSize: 25,
    lineHeight: 32,
    fontWeight: '700',
    letterSpacing: 4,
    color: colors.text,
  },
  center: {
    textAlign: 'center',
  },
  error: {
    fontSize: 12,
    lineHeight: 16,
    fontWeight: '600',
    color: colors.dangerText,
  },
  hint: {
    ...typeScale.hint,
  },
});
