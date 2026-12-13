import { Pressable, StyleSheet, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { AppText } from './AppText';
import { colors, layout } from './tokens';

export type BottomTabId = 'home' | 'history';

export type BottomTabItem = {
  id: BottomTabId;
  glyph: string;
  label: string;
};

export type BottomTabsProps = {
  active: BottomTabId;
  onHome: () => void;
  /** Absent callback disables the History tab. */
  onHistory?: () => void;
};

export const BOTTOM_TABS: BottomTabItem[] = [
  { id: 'home', glyph: '⌂', label: 'Главная' },
  { id: 'history', glyph: '◷', label: 'История' },
];

export function tabPressHandler(
  id: BottomTabId,
  handlers: Pick<BottomTabsProps, 'onHome' | 'onHistory'>,
): (() => void) | undefined {
  if (id === 'home') {
    return handlers.onHome;
  }
  return handlers.onHistory;
}

export function BottomTabs({ active, onHome, onHistory }: BottomTabsProps) {
  const insets = useSafeAreaInsets();

  return (
    <View
      style={[styles.bar, { paddingBottom: Math.max(insets.bottom, 8) }]}
      accessibilityRole="tablist"
    >
      {BOTTOM_TABS.map((tab) => {
        const onPress = tabPressHandler(tab.id, { onHome, onHistory });
        const selected = active === tab.id;
        const disabled = !onPress;
        return (
          <Pressable
            key={tab.id}
            onPress={onPress}
            disabled={disabled}
            accessibilityRole="tab"
            accessibilityLabel={tab.label}
            accessibilityState={{ selected, disabled }}
            style={styles.item}
          >
            <AppText style={[styles.glyph, selected && styles.active, disabled && styles.disabled]}>
              {tab.glyph}
            </AppText>
            <AppText style={[styles.label, selected && styles.active, disabled && styles.disabled]}>
              {tab.label}
            </AppText>
          </Pressable>
        );
      })}
    </View>
  );
}

const styles = StyleSheet.create({
  bar: {
    minHeight: layout.tabBarHeight,
    backgroundColor: colors.surfaceBar,
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-around',
    paddingTop: 10,
  },
  item: {
    flex: 1,
    minHeight: layout.minHit,
    alignItems: 'center',
    justifyContent: 'center',
    gap: 2,
  },
  glyph: {
    color: colors.textMuted,
    fontSize: 20,
    lineHeight: 24,
    fontWeight: '700',
  },
  label: {
    color: colors.textMuted,
    fontSize: 10,
    lineHeight: 13,
    fontWeight: '600',
  },
  active: {
    color: colors.accent,
  },
  disabled: {
    opacity: 0.35,
  },
});
