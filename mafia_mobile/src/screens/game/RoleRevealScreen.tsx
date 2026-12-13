import { StyleSheet, View } from 'react-native';

import { useGame } from '../../game';
import { AppText, Button, Card, colors, typography as typeScale } from '../../ui';
import { roleDescription, roleTitle } from './copy';
import { GameScreenFrame } from './GameScreenFrame';
import { OwnerControls } from './OwnerControls';

const ROLE_CARD_BG = '#211B3C';
const ROLE_CARD_BORDER = '#7556BD';

const ROLE_COLOR = {
  mafia: colors.danger,
  doctor: colors.success,
  civilian: colors.gold,
} as const;

export function RoleRevealScreen() {
  const { store, confirmRole } = useGame();
  const state = store.state;
  const pending = store.pendingCommand;

  if (!state) {
    return (
      <GameScreenFrame title="Ваша роль" subtitle="Нет активной партии">
        {null}
      </GameScreenFrame>
    );
  }

  const { me } = state;
  const title = roleTitle(me.role, me.role_title);
  const description = roleDescription(me.role, me.role_description);
  const confirmed = me.role_confirmed || me.action?.done === true;
  const accent = me.role ? ROLE_COLOR[me.role] : colors.text;
  const waiting = confirmed;

  return (
    <GameScreenFrame
      title="Ваша роль"
      subtitle="Запомните её. Не показывайте экран другим."
      footer={
        waiting ? (
          <>
            <Card>
              <AppText style={styles.waitTitle}>Роль подтверждена</AppText>
              <AppText style={styles.waitBody}>
                {me.hint ?? 'Ждём, пока остальные посмотрят свои роли'}
              </AppText>
            </Card>
            {me.is_owner ? (
              <OwnerControls pending={pending} showEndPhase showPause />
            ) : null}
          </>
        ) : (
          <>
            <Button
              label="Роль запомнил — продолжить"
              onPress={() => {
                void confirmRole().catch(() => undefined);
              }}
              disabled={pending}
              loading={pending}
            />
            <AppText style={styles.hint}>Никто не увидит вашу роль</AppText>
          </>
        )
      }
    >
      <View
        style={styles.card}
        accessibilityLabel={title ? `Ваша роль: ${title}` : 'Ваша роль'}
      >
        <View style={styles.glow} />
        <AppText style={styles.kicker}>ВАША РОЛЬ</AppText>
        {title ? <AppText style={[styles.role, { color: accent }]}>{title}</AppText> : null}
        {description ? <AppText style={styles.desc}>{description}</AppText> : null}
        <AppText style={styles.secret}>Действуйте тайно</AppText>
      </View>
    </GameScreenFrame>
  );
}

const styles = StyleSheet.create({
  card: {
    marginTop: 24,
    minHeight: 320,
    borderRadius: 24,
    backgroundColor: ROLE_CARD_BG,
    borderWidth: 1.5,
    borderColor: ROLE_CARD_BORDER,
    paddingHorizontal: 28,
    paddingVertical: 36,
    alignItems: 'center',
    justifyContent: 'center',
    overflow: 'hidden',
  },
  glow: {
    position: 'absolute',
    width: 180,
    height: 260,
    borderRadius: 90,
    backgroundColor: colors.accent,
    opacity: 0.22,
  },
  kicker: {
    color: colors.textOnAccent,
    fontSize: 12,
    lineHeight: 16,
    fontWeight: '700',
    letterSpacing: 1.2,
    marginBottom: 16,
  },
  role: {
    fontSize: 34,
    lineHeight: 42,
    fontWeight: '800',
    textAlign: 'center',
  },
  desc: {
    ...typeScale.body,
    fontWeight: '600',
    textAlign: 'center',
    marginTop: 18,
  },
  secret: {
    color: colors.gold,
    fontSize: 12,
    lineHeight: 16,
    fontWeight: '700',
    marginTop: 36,
  },
  waitTitle: {
    color: colors.success,
    fontSize: 14,
    lineHeight: 18,
    fontWeight: '700',
  },
  waitBody: {
    color: colors.textMuted,
    fontSize: 12,
    lineHeight: 16,
    marginTop: 6,
  },
  hint: {
    ...typeScale.hint,
    textAlign: 'center',
  },
});
