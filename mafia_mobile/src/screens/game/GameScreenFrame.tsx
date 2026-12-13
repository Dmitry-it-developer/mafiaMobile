import { type ReactNode } from 'react';
import { StyleSheet, type StyleProp, type ViewStyle } from 'react-native';

import { useGame } from '../../game';
import {
  AppText,
  ErrorBanner,
  ScreenBackground,
  ScreenHeader,
  typography as typeScale,
  type BadgeTone,
} from '../../ui';
import { PhaseTimerBar } from './PhaseTimerBar';

export type GameScreenFrameProps = {
  title: string;
  subtitle?: string;
  phaseLabel?: string;
  phaseTone?: BadgeTone;
  remainingMs?: number;
  footer?: ReactNode;
  children: ReactNode;
  contentStyle?: StyleProp<ViewStyle>;
};

export function GameScreenFrame({
  title,
  subtitle,
  phaseLabel,
  phaseTone,
  remainingMs,
  footer,
  children,
  contentStyle,
}: GameScreenFrameProps) {
  const { store } = useGame();
  const connecting = store.connection === 'connecting' || store.connection === 'reconnecting';
  const disconnected = store.connection === 'closed';
  const error = store.error?.message;

  return (
    <ScreenBackground
      contentStyle={contentStyle}
      footer={
        <>
          {error ? <ErrorBanner message={error} /> : null}
          {footer}
        </>
      }
    >
      <ScreenHeader title={title} subtitle={subtitle} />
      {connecting ? <AppText style={styles.conn}>Подключаемся к комнате…</AppText> : null}
      {disconnected ? (
        <ErrorBanner message="Нет соединения с комнатой. Подтверждённое состояние сохранено." />
      ) : null}
      {phaseLabel != null && remainingMs != null ? (
        <PhaseTimerBar label={phaseLabel} remainingMs={remainingMs} tone={phaseTone} />
      ) : null}
      {children}
    </ScreenBackground>
  );
}

const styles = StyleSheet.create({
  conn: {
    ...typeScale.caption,
    marginBottom: 12,
  },
});
