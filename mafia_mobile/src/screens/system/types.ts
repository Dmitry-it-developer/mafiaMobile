import type { ApiErrorBody, ConnectionStatus, RemovalEventType } from '../../types';
import type { RemovalEvent } from '../../ws/client';

/** Structured join/validation error from the API envelope. */
export type ValidationErrorInput = Pick<ApiErrorBody, 'code' | 'message'> & {
  field?: string;
};

export type ConnectionErrorScreenProps = {
  onRetry: () => void;
  onBack?: () => void;
  retrying?: boolean;
};

export type ConnectionErrorOverlayProps = {
  /** Parent decides when to cover a room screen. */
  visible: boolean;
  onRetry: () => void;
  retrying?: boolean;
  /** Defaults to `store.connection`. */
  connection?: ConnectionStatus;
};

export type ValidationErrorScreenProps = {
  error: ValidationErrorInput;
  enteredCode?: string;
  onEdit: () => void;
  onHome: () => void;
  onBack?: () => void;
};

export type RemovalNoticeProps = {
  /** Defaults to `store.lastRemoval`. */
  event?: RemovalEvent | null;
  type?: RemovalEventType;
  message?: string;
  roomCode?: string;
  onDismiss: () => void;
  onHome?: () => void;
};

export type InlineErrorProps = {
  message: string;
  field?: string;
};
