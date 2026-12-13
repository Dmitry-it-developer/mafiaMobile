import {
  StyleSheet,
  Text,
  TextInput,
  type StyleProp,
  type TextInputProps,
  type TextProps,
  type TextStyle,
} from 'react-native';

import {
  DEFAULT_MAX_FONT_SIZE_MULTIPLIER,
  defaultLineHeight,
  resolveFontFamily,
} from './fonts';

export type AppTextProps = TextProps;

export type AppTextInputProps = TextInputProps;

function textFaceStyle(style: StyleProp<TextStyle> | undefined): TextStyle {
  const flat = (StyleSheet.flatten(style) ?? {}) as TextStyle;
  const { fontWeight, fontFamily: explicitFamily, lineHeight, fontSize, ...rest } = flat;
  const family = resolveFontFamily(fontWeight, explicitFamily);
  const resolvedLineHeight =
    lineHeight ?? (fontSize != null ? defaultLineHeight(fontSize) : undefined);
  return {
    ...rest,
    fontSize,
    ...(resolvedLineHeight != null ? { lineHeight: resolvedLineHeight } : null),
    fontFamily: family,
  };
}

export function AppText({
  style,
  maxFontSizeMultiplier,
  allowFontScaling,
  ...props
}: AppTextProps) {
  return (
    <Text
      {...props}
      allowFontScaling={allowFontScaling ?? true}
      maxFontSizeMultiplier={maxFontSizeMultiplier ?? DEFAULT_MAX_FONT_SIZE_MULTIPLIER}
      style={textFaceStyle(style)}
    />
  );
}

export function AppTextInput({
  style,
  maxFontSizeMultiplier,
  allowFontScaling,
  ...props
}: AppTextInputProps) {
  return (
    <TextInput
      {...props}
      allowFontScaling={allowFontScaling ?? true}
      maxFontSizeMultiplier={maxFontSizeMultiplier ?? DEFAULT_MAX_FONT_SIZE_MULTIPLIER}
      style={textFaceStyle(style)}
    />
  );
}
