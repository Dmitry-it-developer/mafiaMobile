import { Alert, Platform } from 'react-native';

export type ConfirmRequest = {
  title: string;
  message: string;
  cancelLabel: string;
  confirmLabel: string;
};

function webConfirmText(request: ConfirmRequest): string {
  const title = request.title.trim();
  const message = request.message.trim();
  return message ? `${title}\n\n${message}` : title;
}

/**
 * Destructive confirm: native Alert on iOS/Android, window.confirm on web.
 * Alert.alert is a no-op on Expo web, so the web branch is required.
 */
export function confirmDestructive(
  request: ConfirmRequest,
  onConfirm: () => void,
): void {
  if (Platform.OS === 'web') {
    const confirmFn = globalThis.confirm;
    if (typeof confirmFn === 'function' && confirmFn(webConfirmText(request))) {
      onConfirm();
    }
    return;
  }
  Alert.alert(request.title, request.message, [
    { text: request.cancelLabel, style: 'cancel' },
    {
      text: request.confirmLabel,
      style: 'destructive',
      onPress: onConfirm,
    },
  ]);
}
