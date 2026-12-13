import { useMemo, useState } from 'react';
import { StyleSheet, View } from 'react-native';

import { useGame } from '../../game';
import type { OwnerMode } from '../../types';
import {
  AppText,
  Button,
  colors,
  ErrorBanner,
  ScreenBackground,
  ScreenHeader,
  SegmentedControl,
  Stepper,
  TextField,
  ToggleRow,
  typography as typeScale,
} from '../../ui';
import {
  buildCreateRoomRequest,
  civilianCount,
  clampRoles,
  DEFAULT_CREATE_FORM,
  isFieldHighlighted,
  PLAYERS_MAX,
  PLAYERS_MIN,
  roleBounds,
  TIMER_MAX,
  TIMER_MIN,
  TIMER_STEP,
  type CreateRoomForm,
  validateName,
} from './createRoomForm';
import { usePrefillName } from './prefillName';
import type { CreateRoomScreenProps } from './types';

const MODE_OPTIONS: { value: OwnerMode; label: string }[] = [
  { value: 'player', label: 'Игрок' },
  { value: 'host', label: 'Ведущий' },
];

export function CreateRoomScreen({ onBack }: CreateRoomScreenProps) {
  const { store, createRoom, preferredName } = useGame();
  const [name, setName] = usePrefillName(preferredName);
  const [form, setForm] = useState<CreateRoomForm>(DEFAULT_CREATE_FORM);
  const [localField, setLocalField] = useState<string | null>(null);
  const [localMessage, setLocalMessage] = useState<string | null>(null);

  const field = store.error?.field;
  const bounds = useMemo(
    () => roleBounds(form.maxPlayers, form.mafiaCount, form.doctorCount),
    [form.maxPlayers, form.mafiaCount, form.doctorCount],
  );
  const civilians = civilianCount(form.maxPlayers, form.mafiaCount, form.doctorCount);
  const busy = store.pendingCommand;
  const banner = store.error?.message ?? (localField === 'form' ? localMessage : null);

  const patch = (partial: Partial<CreateRoomForm>) => {
    setLocalField(null);
    setLocalMessage(null);
    setForm((prev) => clampRoles({ ...prev, ...partial }));
  };

  const onSubmit = async () => {
    const nameErr = validateName(name);
    if (nameErr) {
      setLocalField('name');
      setLocalMessage(nameErr);
      return;
    }
    try {
      await createRoom(buildCreateRoomRequest({ ...form, name }));
    } catch {
      // store.error is set by GameProvider
    }
  };

  const nameError =
    localField === 'name' && localMessage
      ? localMessage
      : field === 'name'
        ? store.error?.message
        : undefined;

  return (
    <ScreenBackground
      keyboard
      footer={
        <>
          {banner && localField !== 'name' && field !== 'name' ? (
            <ErrorBanner message={banner} />
          ) : null}
          <Button
            label="Создать комнату"
            onPress={() => {
              void onSubmit();
            }}
            loading={busy}
            disabled={busy}
          />
        </>
      }
    >
      <ScreenHeader
        title="Создать комнату"
        subtitle="Настройте игру перед приглашением друзей"
        onBack={onBack}
      />

      <View style={styles.stack}>
        <TextField
          label="Ваше имя"
          value={name}
          onChangeText={(value) => {
            setLocalField(null);
            setLocalMessage(null);
            setName(value);
          }}
          placeholder="Алекс"
          maxLength={20}
          error={nameError}
          accessibilityLabel="Ваше имя"
        />

        <SegmentedControl
          label="Режим создателя"
          value={form.mode}
          options={MODE_OPTIONS}
          onChange={(mode) => patch({ mode })}
        />

        <AppText style={styles.section}>Состав ролей</AppText>
        <Stepper
          label="Игроков"
          value={form.maxPlayers}
          onChange={(maxPlayers) => patch({ maxPlayers })}
          min={PLAYERS_MIN}
          max={PLAYERS_MAX}
          error={isFieldHighlighted(field, 'max_players', localField)}
          accessibilityLabel="Максимум игроков"
        />
        <Stepper
          label="Мафия"
          value={form.mafiaCount}
          onChange={(mafiaCount) => patch({ mafiaCount })}
          min={bounds.mafiaMin}
          max={bounds.mafiaMax}
          valueColor={colors.gold}
          error={isFieldHighlighted(field, 'mafia_count', localField)}
        />
        <Stepper
          label="Доктор"
          value={form.doctorCount}
          onChange={(doctorCount) => patch({ doctorCount })}
          min={bounds.doctorMin}
          max={bounds.doctorMax}
          valueColor={colors.success}
          error={isFieldHighlighted(field, 'doctor_count', localField)}
        />
        <View style={styles.autoRow}>
          <AppText style={styles.autoLabel}>Мирные жители</AppText>
          <AppText style={styles.autoValue}>{civilians} · авто</AppText>
        </View>

        <AppText style={styles.section}>Таймеры и правила</AppText>
        <Stepper
          compact
          label="Ночь"
          value={form.nightSeconds}
          onChange={(nightSeconds) => patch({ nightSeconds })}
          min={TIMER_MIN}
          max={TIMER_MAX}
          step={TIMER_STEP}
          suffix="с"
          error={isFieldHighlighted(field, 'night_seconds')}
        />
        <Stepper
          compact
          label="Обсуждение"
          value={form.discussionSeconds}
          onChange={(discussionSeconds) => patch({ discussionSeconds })}
          min={TIMER_MIN}
          max={TIMER_MAX}
          step={TIMER_STEP}
          suffix="с"
          error={isFieldHighlighted(field, 'discussion_seconds')}
        />
        <Stepper
          compact
          label="Голосование"
          value={form.voteSeconds}
          onChange={(voteSeconds) => patch({ voteSeconds })}
          min={TIMER_MIN}
          max={TIMER_MAX}
          step={TIMER_STEP}
          suffix="с"
          error={isFieldHighlighted(field, 'vote_seconds')}
        />
        <Stepper
          compact
          label="Повтор"
          value={form.revoteSeconds}
          onChange={(revoteSeconds) => patch({ revoteSeconds })}
          min={TIMER_MIN}
          max={TIMER_MAX}
          step={TIMER_STEP}
          suffix="с"
          error={isFieldHighlighted(field, 'revote_seconds')}
        />
        <ToggleRow
          label="Раскрывать роль при выбывании"
          hint="Иначе роль откроется только в конце партии"
          value={form.revealRoleOnDeath}
          onValueChange={(revealRoleOnDeath) => patch({ revealRoleOnDeath })}
        />
      </View>
    </ScreenBackground>
  );
}

const styles = StyleSheet.create({
  stack: {
    gap: 12,
    paddingBottom: 12,
  },
  section: {
    ...typeScale.section,
    marginTop: 8,
  },
  autoRow: {
    minHeight: 58,
    borderRadius: 16,
    backgroundColor: colors.surface,
    borderWidth: 1,
    borderColor: colors.border,
    paddingHorizontal: 20,
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
  },
  autoLabel: {
    flex: 1,
    color: colors.text,
    fontSize: 14,
    lineHeight: 18,
    fontWeight: '600',
  },
  autoValue: {
    color: colors.textMuted,
    fontSize: 12,
    lineHeight: 16,
    fontWeight: '600',
  },
});
