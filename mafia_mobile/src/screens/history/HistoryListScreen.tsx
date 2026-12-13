import { useCallback, useEffect, useState } from 'react';
import { ActivityIndicator, StyleSheet, View } from 'react-native';

import { isApiError } from '../../api';
import { useGame } from '../../game';
import type { HistoryRecord } from '../../types';
import {
  AppText,
  Badge,
  BottomTabs,
  Button,
  Card,
  colors,
  ErrorBanner,
  ScreenBackground,
  ScreenHeader,
  typography as typeScale,
} from '../../ui';
import {
  canLoadMore,
  HISTORY_LIST_CHROME,
  HISTORY_LIST_PAD,
  HISTORY_PAGE_SIZE,
  historyNotice,
  mapHistoryCard,
  mergeHistoryPages,
} from './historyCopy';
import type { HistoryListScreenProps } from './types';

type LoadState = 'idle' | 'loading' | 'more' | 'error';

function historyLoadError(err: unknown): string {
  return isApiError(err) ? err.message : 'Не удалось загрузить историю';
}

export function HistoryListScreen({ onBack, onOpen }: HistoryListScreenProps) {
  const { listHistory } = useGame();
  const [items, setItems] = useState<HistoryRecord[]>([]);
  const [total, setTotal] = useState(0);
  const [notice, setNotice] = useState<string | undefined>(undefined);
  const [status, setStatus] = useState<LoadState>('loading');
  const [error, setError] = useState<string | null>(null);

  const applyPage = useCallback((mode: 'replace' | 'append', incoming: HistoryRecord[]) => {
    setItems((current) =>
      mode === 'append' ? mergeHistoryPages(current, incoming) : incoming.slice(),
    );
  }, []);

  const load = useCallback(
    async (offset: number, mode: 'replace' | 'append') => {
      setStatus(mode === 'append' ? 'more' : 'loading');
      setError(null);
      try {
        const res = await listHistory(HISTORY_PAGE_SIZE, offset);
        setTotal(res.total);
        setNotice(res.notice);
        applyPage(mode, res.items);
        setStatus('idle');
      } catch (err) {
        setStatus('error');
        setError(historyLoadError(err));
      }
    },
    // listHistory is not referentially stable on GameProvider.
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [applyPage],
  );

  useEffect(() => {
    let cancelled = false;
    listHistory(HISTORY_PAGE_SIZE, 0)
      .then((res) => {
        if (cancelled) {
          return;
        }
        setTotal(res.total);
        setNotice(res.notice);
        setItems(res.items.slice());
        setStatus('idle');
      })
      .catch((err: unknown) => {
        if (cancelled) {
          return;
        }
        setStatus('error');
        setError(historyLoadError(err));
      });
    return () => {
      cancelled = true;
    };
    // listHistory is not referentially stable on GameProvider.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const deviceNotice = historyNotice(notice);
  const empty = status === 'idle' && items.length === 0;
  const more = canLoadMore(items.length, total);

  return (
    <ScreenBackground
      footerPadded={false}
      footer={
        <BottomTabs active="history" onHome={onBack} onHistory={() => undefined} />
      }
    >
      <ScreenHeader
        title="История игр"
        subtitle="Ваши завершённые партии"
        onBack={onBack}
      />

      {status === 'loading' ? (
        <View style={styles.center} accessibilityLabel="Загрузка истории">
          <ActivityIndicator color={colors.accent} />
        </View>
      ) : null}

      {status === 'error' && items.length === 0 ? (
        <View style={styles.stack}>
          <ErrorBanner message={error ?? 'Не удалось загрузить историю'} />
          <Button
            label="Повторить"
            onPress={() => {
              void load(0, 'replace');
            }}
          />
        </View>
      ) : null}

      {empty ? (
        <Card bordered containerStyle={styles.afterHeader}>
          <AppText style={styles.emptyTitle}>Пока нет партий</AppText>
          <AppText style={styles.emptyBody}>Завершённые игры появятся здесь</AppText>
        </Card>
      ) : null}

      {items.length > 0 ? (
        <View style={styles.list}>
          {items.map((record) => {
            const card = mapHistoryCard(record);
            return (
              <Card
                key={record.game_id}
                bordered
                onPress={() => onOpen(record.game_id)}
                accessibilityLabel={`${card.title}. ${card.meta}`}
                style={styles.cardPad}
              >
                <Badge label={card.badge.label} tone={card.badge.tone} />
                <AppText style={styles.cardTitle}>{card.title}</AppText>
                <AppText style={styles.cardMeta}>{card.meta}</AppText>
              </Card>
            );
          })}
        </View>
      ) : null}

      {status === 'error' && items.length > 0 ? (
        <View style={styles.moreBlock}>
          <ErrorBanner message={error ?? 'Не удалось загрузить историю'} />
          <Button
            label="Повторить"
            variant="secondary"
            onPress={() => {
              void load(items.length, 'append');
            }}
          />
        </View>
      ) : null}

      {more && status !== 'error' ? (
        <View style={styles.moreBlock}>
          <Button
            label="Показать ещё"
            variant="secondary"
            loading={status === 'more'}
            disabled={status === 'more'}
            onPress={() => {
              void load(items.length, 'append');
            }}
          />
        </View>
      ) : null}

      {status !== 'loading' ? (
        <Card style={styles.noticePad} containerStyle={styles.noticeOffset}>
          <AppText style={styles.noticeTitle}>{deviceNotice.title}</AppText>
          <AppText style={styles.noticeBody}>{deviceNotice.body}</AppText>
        </Card>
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
  afterHeader: HISTORY_LIST_CHROME.afterHeader,
  list: HISTORY_LIST_CHROME.list,
  cardPad: HISTORY_LIST_PAD.card,
  cardTitle: {
    color: colors.text,
    fontSize: 17,
    lineHeight: 22,
    fontWeight: '700',
    marginTop: 14,
  },
  cardMeta: {
    ...typeScale.hint,
    marginTop: 6,
  },
  moreBlock: {
    marginTop: 16,
    gap: 12,
  },
  emptyTitle: {
    color: colors.text,
    fontSize: 15,
    lineHeight: 20,
    fontWeight: '700',
  },
  emptyBody: {
    ...typeScale.caption,
    marginTop: 6,
  },
  noticeOffset: HISTORY_LIST_CHROME.notice,
  noticePad: HISTORY_LIST_PAD.notice,
  noticeTitle: {
    color: colors.text,
    fontSize: 13,
    lineHeight: 18,
    fontWeight: '600',
  },
  noticeBody: {
    ...typeScale.hint,
    marginTop: 8,
  },
});
