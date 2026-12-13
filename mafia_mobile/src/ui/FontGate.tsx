import { useFonts } from 'expo-font';
import { useEffect, useState, type ReactNode } from 'react';
import { View } from 'react-native';

import { APP_FONT_MAP } from './fontAssets';
import { FONT_LOAD_TIMEOUT_MS, shouldRevealUi } from './fonts';
import { colors } from './tokens';

export type FontGateProps = {
  children: ReactNode;
};

/**
 * Hide UI until Inter is ready so the first paint does not mix system and Inter.
 * Errors and a timeout fail open — never spin forever.
 */
export function FontGate({ children }: FontGateProps) {
  const [loaded, error] = useFonts(APP_FONT_MAP);
  const [timedOut, setTimedOut] = useState(false);

  useEffect(() => {
    const id = setTimeout(() => setTimedOut(true), FONT_LOAD_TIMEOUT_MS);
    return () => clearTimeout(id);
  }, []);

  if (!shouldRevealUi({ loaded, error, timedOut })) {
    return (
      <View
        style={{ flex: 1, backgroundColor: colors.bgEnd }}
        accessibilityLabel="Загрузка шрифтов"
      />
    );
  }

  return children;
}
