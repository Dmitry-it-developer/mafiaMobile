import { type ReactNode } from 'react';
import {
  KeyboardAvoidingView,
  Platform,
  ScrollView,
  StyleSheet,
  View,
  type StyleProp,
  type ViewStyle,
} from 'react-native';
import { LinearGradient } from 'expo-linear-gradient';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { AppText } from './AppText';
import { bgGradient, colors, layout, space, typography as typeScale } from './tokens';

export type ScreenBackgroundProps = {
  children: ReactNode;
  /** Wrap children in a vertical ScrollView. Default true. */
  scroll?: boolean;
  /** Pin actions above the home indicator. */
  footer?: ReactNode;
  /** Horizontal 24px gutter on the footer. Default true; false for edge-to-edge tabs. */
  footerPadded?: boolean;
  /** iOS keyboard avoiding for forms. */
  keyboard?: boolean;
  /** Top-left product kicker from the SVGs. Default true. */
  kicker?: boolean;
  contentStyle?: StyleProp<ViewStyle>;
  testID?: string;
};

/** SVG mock offsets: circles hang past the 390 canvas and must be clipped, not resized. */
export const DECORATIVE_CIRCLE_TOP = { size: 230, right: -70, top: -25 } as const;
export const DECORATIVE_CIRCLE_BOTTOM = { size: 290, left: -130, bottom: 40 } as const;

/** Clip hanging decorations at the screen root so web documentElement cannot grow horizontally. */
export const SCREEN_CLIP_OVERFLOW = 'hidden' as const;

/**
 * Unclipped, the top circle's `right: -70` expands document scrollWidth past the viewport.
 * With overflow hidden the clip box stays at `clientWidth`.
 */
export function documentScrollWidthWithDecorations(
  clientWidth: number,
  overflow: 'hidden' | 'visible' = SCREEN_CLIP_OVERFLOW,
): number {
  const rightHang = Math.max(0, -DECORATIVE_CIRCLE_TOP.right);
  return overflow === 'hidden' ? clientWidth : clientWidth + rightHang;
}

/**
 * Full-screen diagonal night gradient, decorative circles, SafeArea,
 * and a 390-wide column with 24px gutters.
 */
export function ScreenBackground({
  children,
  scroll = true,
  footer,
  footerPadded = true,
  keyboard = false,
  kicker = true,
  contentStyle,
  testID,
}: ScreenBackgroundProps) {
  const insets = useSafeAreaInsets();

  const column = (
    <View style={styles.column} testID={testID}>
      <View style={{ height: insets.top }} />
      {kicker ? <AppText style={styles.kicker}>MAFIA MOBILE</AppText> : null}
      {scroll ? (
        <ScrollView
          style={styles.flex}
          contentContainerStyle={[
            styles.content,
            !footer ? { paddingBottom: Math.max(insets.bottom, space.md) + space.md } : null,
            contentStyle,
          ]}
          keyboardShouldPersistTaps="handled"
          showsVerticalScrollIndicator={false}
          removeClippedSubviews={false}
        >
          {children}
        </ScrollView>
      ) : (
        <View style={[styles.flex, styles.content, contentStyle]}>{children}</View>
      )}
      {footer ? (
        <View
          style={[
            styles.footer,
            !footerPadded && styles.footerFlush,
            { paddingBottom: footerPadded ? Math.max(insets.bottom, space.md) : 0 },
          ]}
        >
          {footer}
        </View>
      ) : null}
    </View>
  );

  return (
    <View style={styles.root}>
      <LinearGradient
        pointerEvents="none"
        colors={[...bgGradient]}
        start={{ x: 0, y: 0 }}
        end={{ x: 1, y: 1 }}
        style={StyleSheet.absoluteFill}
      />
      <View pointerEvents="none" style={styles.circleTop} />
      <View pointerEvents="none" style={styles.circleBottom} />
      {keyboard ? (
        <KeyboardAvoidingView
          style={styles.flex}
          behavior={Platform.OS === 'ios' ? 'padding' : undefined}
        >
          {column}
        </KeyboardAvoidingView>
      ) : (
        column
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  root: {
    flex: 1,
    minHeight: 0,
    width: '100%',
    overflow: SCREEN_CLIP_OVERFLOW,
    backgroundColor: colors.bgEnd,
  },
  // minHeight: 0 lets the scroll region shrink below its content.
  // Without it Yoga keeps the list at full height, the footer is pushed
  // past the phone screen, and overflow:hidden clips the role and vote actions.
  flex: {
    flex: 1,
    minHeight: 0,
  },
  column: {
    flex: 1,
    minHeight: 0,
    width: '100%',
    maxWidth: layout.maxWidth,
    alignSelf: 'center',
  },
  content: {
    paddingHorizontal: space.gutter,
    flexGrow: 1,
  },
  footer: {
    flexShrink: 0,
    paddingHorizontal: space.gutter,
    gap: space.sm,
  },
  footerFlush: {
    paddingHorizontal: 0,
    gap: 0,
  },
  kicker: {
    ...typeScale.kicker,
    paddingHorizontal: space.gutter,
    paddingTop: 4,
    paddingBottom: 8,
  },
  circleTop: {
    position: 'absolute',
    width: DECORATIVE_CIRCLE_TOP.size,
    height: DECORATIVE_CIRCLE_TOP.size,
    borderRadius: DECORATIVE_CIRCLE_TOP.size / 2,
    backgroundColor: colors.circlePurple,
    opacity: 0.1,
    right: DECORATIVE_CIRCLE_TOP.right,
    top: DECORATIVE_CIRCLE_TOP.top,
  },
  circleBottom: {
    position: 'absolute',
    width: DECORATIVE_CIRCLE_BOTTOM.size,
    height: DECORATIVE_CIRCLE_BOTTOM.size,
    borderRadius: DECORATIVE_CIRCLE_BOTTOM.size / 2,
    backgroundColor: colors.circlePink,
    opacity: 0.045,
    left: DECORATIVE_CIRCLE_BOTTOM.left,
    bottom: DECORATIVE_CIRCLE_BOTTOM.bottom,
  },
});
