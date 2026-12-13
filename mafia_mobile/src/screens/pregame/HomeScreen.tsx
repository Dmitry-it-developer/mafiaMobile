import { Pressable, StyleSheet, View } from 'react-native';

import { useGame } from '../../game';
import {
  AppText,
  Badge,
  BottomTabs,
  Button,
  Card,
  colors,
  ErrorBanner,
  ScreenBackground,
  typography as typeScale,
} from '../../ui';
import { formatLastGame, LAST_GAME_CHROME, LAST_GAME_PAD } from './historyPreview';
import { homeGreeting } from './homeGreeting';
import type { HomeScreenProps } from './types';

export function HomeScreen({ onCreate, onJoin, onHistory }: HomeScreenProps) {
  const { store, lastHistory, preferredName, dismissRemoval, retryBootstrap } = useGame();
  const greeting = homeGreeting(preferredName);
  const preview = lastHistory ? formatLastGame(lastHistory) : null;
  const banner = store.error?.message ?? store.lastRemoval?.message;

  const onDismissBanner = () => {
    if (store.lastRemoval) {
      dismissRemoval();
    }
  };

  return (
    <ScreenBackground
      footerPadded={false}
      footer={
        <BottomTabs
          active="home"
          onHome={() => undefined}
          onHistory={onHistory}
        />
      }
    >
      {greeting.name ? (
        <>
          <AppText style={styles.hello}>{greeting.title}</AppText>
          <AppText accessibilityRole="header" style={styles.name}>
            {greeting.name}
          </AppText>
        </>
      ) : (
        <AppText accessibilityRole="header" style={[styles.hello, styles.helloSolo]}>
          {greeting.title}
        </AppText>
      )}

      <Card accent style={styles.heroPad}>
        <AppText style={styles.heroKicker}>ГОТОВЫ К ИГРЕ?</AppText>
        <AppText style={styles.heroTitle}>Соберите компанию</AppText>
        <AppText style={styles.heroSub}>и найдите мафию среди друзей</AppText>
      </Card>

      {banner ? (
        <Pressable onPress={onDismissBanner} accessibilityRole="button">
          <ErrorBanner message={banner} />
        </Pressable>
      ) : null}

      {store.status === 'error' ? (
        <Button label="Повторить вход" onPress={retryBootstrap} />
      ) : null}

      <View style={styles.actions}>
        <Button label="＋  Создать комнату" onPress={onCreate} />
        <Button label="Войти по коду" variant="secondary" onPress={onJoin} />
      </View>

      {preview ? (
        <Card
          bordered
          onPress={onHistory}
          accessibilityLabel="Последняя партия"
          style={styles.lastPad}
          containerStyle={styles.lastOffset}
        >
          <View style={styles.lastTop}>
            <View style={styles.lastCopy}>
              <AppText style={styles.lastCaption}>Последняя партия</AppText>
              <AppText style={styles.lastTitle}>{preview.title}</AppText>
            </View>
            <Badge label={preview.badge} tone={preview.badgeTone} />
          </View>
          <AppText style={styles.lastMeta}>{preview.meta}</AppText>
        </Card>
      ) : null}

      <AppText style={styles.tagline}>Играй честно. Подозревай всех.</AppText>
    </ScreenBackground>
  );
}

const styles = StyleSheet.create({
  hello: {
    ...typeScale.subtitle,
    fontSize: 14,
    marginTop: 8,
  },
  helloSolo: {
    marginBottom: 20,
  },
  name: {
    ...typeScale.hero,
    marginBottom: 20,
  },
  heroPad: {
    paddingVertical: 22,
  },
  heroKicker: {
    color: colors.textOnAccent,
    fontSize: 12,
    lineHeight: 16,
    fontWeight: '700',
    letterSpacing: 0.6,
  },
  heroTitle: {
    color: colors.text,
    fontSize: 23,
    lineHeight: 28,
    fontWeight: '700',
    marginTop: 12,
  },
  heroSub: {
    color: colors.textOnAccentSoft,
    fontSize: 13,
    lineHeight: 18,
    marginTop: 6,
  },
  actions: {
    marginTop: 24,
    gap: 16,
  },
  lastOffset: LAST_GAME_CHROME,
  lastPad: LAST_GAME_PAD,
  lastTop: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 12,
  },
  lastCopy: {
    flex: 1,
  },
  lastCaption: {
    ...typeScale.caption,
  },
  lastTitle: {
    color: colors.text,
    fontSize: 17,
    lineHeight: 22,
    fontWeight: '700',
    marginTop: 6,
  },
  lastMeta: {
    ...typeScale.hint,
    marginTop: 8,
  },
  tagline: {
    ...typeScale.caption,
    marginTop: 28,
  },
});
