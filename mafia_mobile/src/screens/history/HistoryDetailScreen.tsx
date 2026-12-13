import { useEffect, useState } from 'react';
import { ActivityIndicator, StyleSheet, View } from 'react-native';

import { isApiError } from '../../api';
import { useGame } from '../../game';
import type { HistoryRecord, RosterEntry } from '../../types';
import {
  AppText,
  Avatar,
  Badge,
  Button,
  Card,
  colors,
  ErrorBanner,
  ScreenBackground,
  ScreenHeader,
} from '../../ui';
import { formatRole, mapHistoryDetail, rosterStatus } from './historyCopy';
import type { HistoryDetailScreenProps } from './types';

const TONE_COLOR = {
  success: colors.success,
  danger: colors.danger,
  gold: colors.gold,
} as const;

function RosterRow({ entry }: { entry: RosterEntry }) {
  const status = rosterStatus(entry);
  const role = formatRole(entry.role, entry.is_host);
  return (
    <View
      style={styles.row}
      accessibilityLabel={`${entry.name}, ${status.label}${role ? `, ${role}` : ''}`}
    >
      <Avatar name={entry.name} />
      <AppText style={styles.rowName} numberOfLines={1}>
        {entry.name}
      </AppText>
      <View style={styles.rowMeta}>
        <AppText style={[styles.rowStatus, { color: TONE_COLOR[status.tone] }]}>{status.label}</AppText>
        {role && !entry.is_host ? <AppText style={styles.rowRole}>{role}</AppText> : null}
      </View>
    </View>
  );
}

export function HistoryDetailScreen({ gameId, onBack }: HistoryDetailScreenProps) {
  const { getHistory } = useGame();
  const [fetchId, setFetchId] = useState(0);
  const [snap, setSnap] = useState<{
    gameId: number;
    fetchId: number;
    record: HistoryRecord | null;
    error: string | null;
  }>({ gameId, fetchId: -1, record: null, error: null });

  const loading = snap.fetchId !== fetchId || snap.gameId !== gameId;
  const error = loading ? null : snap.error;
  const record = loading ? null : snap.record;
  const view = record ? mapHistoryDetail(record) : null;

  useEffect(() => {
    const id = fetchId;
    const requested = gameId;
    let cancelled = false;
    getHistory(requested)
      .then((next) => {
        if (!cancelled) {
          setSnap({ gameId: requested, fetchId: id, record: next, error: null });
        }
      })
      .catch((err: unknown) => {
        if (!cancelled) {
          setSnap({
            gameId: requested,
            fetchId: id,
            record: null,
            error: isApiError(err) ? err.message : 'Не удалось загрузить партию',
          });
        }
      });
    return () => {
      cancelled = true;
    };
    // getHistory is not referentially stable on GameProvider.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [gameId, fetchId]);

  return (
    <ScreenBackground
      footer={
        <Button label="Назад к истории" variant="secondary" onPress={onBack} />
      }
    >
      <ScreenHeader
        title="Детали партии"
        subtitle={view?.subtitle}
        onBack={onBack}
      />

      {loading ? (
        <View style={styles.center} accessibilityLabel="Загрузка партии">
          <ActivityIndicator color={colors.accent} />
        </View>
      ) : null}

      {error ? (
        <View style={styles.stack}>
          <ErrorBanner message={error} />
          <Button
            label="Повторить"
            onPress={() => {
              setFetchId((id) => id + 1);
            }}
          />
        </View>
      ) : null}

      {view ? (
        <View style={styles.stack}>
          <Card style={styles.heroPad}>
            <Badge label={view.badge.label} tone={view.badge.tone} />
            <AppText style={styles.heroTitle}>{view.heroTitle}</AppText>
          </Card>

          <View>
            <AppText style={styles.sectionCaption}>Ваш результат</AppText>
            <AppText
              style={[styles.personal, { color: TONE_COLOR[view.personalTone] }]}
              accessibilityRole="text"
            >
              {view.personalLine}
            </AppText>
          </View>

          <AppText style={styles.sectionTitle}>Состав игроков</AppText>
          <View style={styles.roster}>
            {view.roster.map((entry) => (
              <RosterRow key={entry.user_id} entry={entry} />
            ))}
          </View>
        </View>
      ) : null}
    </ScreenBackground>
  );
}

const styles = StyleSheet.create({
  center: {
    minHeight: 120,
    alignItems: 'center',
    justifyContent: 'center',
  },
  stack: {
    gap: 16,
  },
  heroPad: {
    paddingVertical: 20,
  },
  heroTitle: {
    color: colors.text,
    fontSize: 18,
    lineHeight: 24,
    fontWeight: '700',
    marginTop: 14,
  },
  sectionCaption: {
    color: colors.textMuted,
    fontSize: 14,
    lineHeight: 18,
  },
  personal: {
    fontSize: 22,
    lineHeight: 28,
    fontWeight: '700',
    marginTop: 8,
  },
  sectionTitle: {
    color: colors.text,
    fontSize: 17,
    lineHeight: 22,
    fontWeight: '700',
    marginTop: 8,
  },
  roster: {
    gap: 8,
  },
  row: {
    minHeight: 54,
    borderRadius: 13,
    backgroundColor: colors.surface,
    paddingLeft: 12,
    paddingRight: 16,
    flexDirection: 'row',
    alignItems: 'center',
    gap: 10,
  },
  rowName: {
    flex: 1,
    color: colors.text,
    fontSize: 14,
    lineHeight: 18,
    fontWeight: '600',
  },
  rowMeta: {
    flexShrink: 1,
    alignItems: 'flex-end',
  },
  rowStatus: {
    fontSize: 12,
    lineHeight: 16,
    fontWeight: '600',
    textAlign: 'right',
  },
  rowRole: {
    color: colors.textMuted,
    fontSize: 12,
    lineHeight: 16,
    fontWeight: '400',
    marginTop: 2,
    textAlign: 'right',
  },
});
