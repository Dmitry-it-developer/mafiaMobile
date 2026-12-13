import { useState } from 'react';
import { StyleSheet, View } from 'react-native';

import { isApiError } from '../../api/errors';
import { useGame } from '../../game';
import {
  AppText,
  Button,
  Card,
  colors,
  ErrorBanner,
  ScreenBackground,
  ScreenHeader,
  TextField,
} from '../../ui';
import { NAME_MAX, validateName } from './createRoomForm';
import { usePrefillName } from './prefillName';
import { joinCodeError, joinHighlightField, sanitizeRoomCode } from './roomCode';
import type { JoinRoomScreenProps } from './types';

export function JoinRoomScreen({
  onBack,
  initialCode = '',
  onValidationError,
}: JoinRoomScreenProps) {
  const { store, joinRoom, preferredName } = useGame();
  const [code, setCode] = useState(() => sanitizeRoomCode(initialCode));
  const [name, setName] = usePrefillName(preferredName);
  const [localField, setLocalField] = useState<'name' | 'code' | null>(null);
  const [localMessage, setLocalMessage] = useState<string | null>(null);

  const highlight = joinHighlightField(store.error) ?? localField;
  const busy = store.pendingCommand;
  const nameError =
    highlight === 'name'
      ? (localField === 'name' ? localMessage : null) ?? store.error?.message
      : undefined;
  const codeError =
    highlight === 'code'
      ? (localField === 'code' ? localMessage : null) ?? store.error?.message
      : undefined;
  const banner =
    store.error?.message && highlight !== 'name' && highlight !== 'code'
      ? store.error.message
      : null;

  const onSubmit = async () => {
    const nextCode = sanitizeRoomCode(code);
    const codeErr = joinCodeError(nextCode);
    if (codeErr) {
      setLocalField('code');
      setLocalMessage(codeErr);
      return;
    }
    const nameErr = validateName(name);
    if (nameErr) {
      setLocalField('name');
      setLocalMessage(nameErr);
      return;
    }
    setLocalField(null);
    setLocalMessage(null);
    try {
      await joinRoom(nextCode, name.trim());
    } catch (error) {
      if (isApiError(error) && onValidationError) {
        onValidationError(error.body ?? { code: error.code, message: error.message }, nextCode);
      }
    }
  };

  return (
    <ScreenBackground
      keyboard
      footer={
        <>
          {banner ? <ErrorBanner message={banner} /> : null}
          <Button
            label="Подключиться"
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
        title="Войти в комнату"
        subtitle="Введите код, который сообщил создатель"
        onBack={onBack}
      />

      <View style={styles.stack}>
        <TextField
          label="Код комнаты"
          value={code}
          onChangeText={(raw) => {
            setLocalField(null);
            setCode(sanitizeRoomCode(raw));
          }}
          placeholder="A7K2MQ"
          maxLength={6}
          autoCapitalize="characters"
          autoCorrect={false}
          keyboardType="default"
          textAlign="center"
          large
          error={codeError}
          hint={!codeError ? 'Код состоит из 6 символов' : undefined}
          accessibilityLabel="Код комнаты"
        />

        <TextField
          label="Ваше имя"
          value={name}
          onChangeText={(raw) => {
            setLocalField(null);
            setName(raw);
          }}
          placeholder="Ваше имя"
          maxLength={NAME_MAX}
          error={nameError}
          accessibilityLabel="Ваше имя"
        />

        <Card>
          <AppText style={styles.tipTitle}>Перед входом</AppText>
          <AppText style={styles.tipBody}>Убедитесь, что создатель ещё не запустил игру</AppText>
        </Card>
      </View>
    </ScreenBackground>
  );
}

const styles = StyleSheet.create({
  stack: {
    gap: 20,
    marginTop: 12,
  },
  tipTitle: {
    color: colors.text,
    fontSize: 13,
    lineHeight: 18,
    fontWeight: '700',
  },
  tipBody: {
    color: colors.textMuted,
    fontSize: 12,
    lineHeight: 16,
    marginTop: 6,
  },
});
