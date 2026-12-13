import { useEffect, useMemo } from 'react';
import { Animated, Pressable, StyleSheet, View } from 'react-native';

import { useGame } from '../../game';
import { AppText, BrandMark, colors, ErrorBanner, layout, ScreenBackground } from '../../ui';
import type { LoadingScreenProps } from './types';

function LoadingDots() {
  const dots = useMemo(
    () => [new Animated.Value(0.3), new Animated.Value(0.6), new Animated.Value(1)],
    [],
  );

  useEffect(() => {
    const pulse = (value: Animated.Value, delay: number) =>
      Animated.loop(
        Animated.sequence([
          Animated.delay(delay),
          Animated.timing(value, { toValue: 1, duration: 320, useNativeDriver: true }),
          Animated.timing(value, { toValue: 0.3, duration: 320, useNativeDriver: true }),
        ]),
      );
    const anim = Animated.parallel(dots.map((value, index) => pulse(value, index * 160)));
    anim.start();
    return () => anim.stop();
  }, [dots]);

  return (
    <View style={styles.dots} accessibilityLabel="Загрузка">
      {dots.map((opacity, index) => (
        <Animated.View key={index} style={[styles.dot, { opacity }]} />
      ))}
    </View>
  );
}

export function LoadingScreen({ onRetry }: LoadingScreenProps) {
  const { store, retryBootstrap } = useGame();
  const retry = onRetry ?? retryBootstrap;
  const failed = store.status === 'error';
  const message = store.error?.message;

  return (
    <ScreenBackground scroll={false}>
      <View style={styles.center}>
        <BrandMark size="lg" wordmark tagline="Игра начинается здесь" />
        {failed ? (
          <View style={styles.fail}>
            {message ? <ErrorBanner message={message} /> : null}
            <Pressable
              onPress={retry}
              accessibilityRole="button"
              accessibilityLabel="Повторить"
              style={styles.retry}
            >
              <AppText style={styles.retryText}>Повторить</AppText>
            </Pressable>
          </View>
        ) : (
          <LoadingDots />
        )}
      </View>
    </ScreenBackground>
  );
}

const styles = StyleSheet.create({
  center: {
    flex: 1,
    alignItems: 'center',
    justifyContent: 'center',
    paddingBottom: 48,
  },
  dots: {
    flexDirection: 'row',
    gap: 15,
    marginTop: 48,
  },
  dot: {
    width: 8,
    height: 8,
    borderRadius: 4,
    backgroundColor: colors.accentStart,
  },
  fail: {
    width: '100%',
    marginTop: 40,
    gap: 16,
  },
  retry: {
    minHeight: layout.minHit,
    alignItems: 'center',
    justifyContent: 'center',
  },
  retryText: {
    color: colors.accentStart,
    fontSize: 15,
    lineHeight: 20,
    fontWeight: '700',
  },
});
