import { StyleSheet, View } from 'react-native';

import {
  AppText,
  Button,
  Card,
  colors,
  ErrorBanner,
  ScreenBackground,
  ScreenHeader,
} from '../../ui';
import { mapValidationError } from './errorCopy';
import type { ValidationErrorScreenProps } from './types';

export function ValidationErrorScreen({
  error,
  enteredCode,
  onEdit,
  onHome,
  onBack,
}: ValidationErrorScreenProps) {
  const copy = mapValidationError(error);

  return (
    <ScreenBackground
      footer={
        <>
          <Button label={copy.editLabel} variant="secondary" onPress={onEdit} />
          <Button label={copy.homeLabel} onPress={onHome} />
        </>
      }
    >
      <ScreenHeader
        title={copy.title}
        subtitle={copy.subtitle}
        onBack={onBack ?? onEdit}
      />

      {enteredCode ? (
        <Card style={styles.codePad}>
          <AppText style={styles.codeLabel}>Код комнаты</AppText>
          <AppText
            style={styles.codeValue}
            accessibilityLabel={`Код комнаты ${enteredCode}`}
          >
            {enteredCode}
          </AppText>
        </Card>
      ) : null}

      <View style={styles.banner}>
        <ErrorBanner message={copy.message} />
      </View>

      <AppText style={styles.tipsTitle}>Что можно сделать</AppText>
      <View style={styles.tips}>
        {copy.tips.map((tip) => (
          <AppText key={tip} style={styles.tip}>
            • {tip}
          </AppText>
        ))}
      </View>
    </ScreenBackground>
  );
}

const styles = StyleSheet.create({
  codePad: {
    paddingVertical: 16,
  },
  codeLabel: {
    color: colors.textMuted,
    fontSize: 12,
    lineHeight: 16,
  },
  codeValue: {
    color: colors.text,
    fontSize: 18,
    lineHeight: 24,
    fontWeight: '700',
    marginTop: 6,
  },
  banner: {
    marginTop: 18,
  },
  tipsTitle: {
    color: colors.text,
    fontSize: 16,
    lineHeight: 22,
    fontWeight: '700',
    marginTop: 36,
  },
  tips: {
    marginTop: 16,
    gap: 14,
  },
  tip: {
    color: colors.textMuted,
    fontSize: 13,
    lineHeight: 18,
  },
});
