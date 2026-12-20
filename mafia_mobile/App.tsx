import { StatusBar } from 'expo-status-bar';
import { useEffect, useState, type ReactNode } from 'react';
import { Linking, StyleSheet, View } from 'react-native';
import { SafeAreaProvider } from 'react-native-safe-area-context';

import { GameProvider, useGame } from './src/game';
import { FontGate } from './src/ui/FontGate';
import { roomCodeFromUrl } from './src/navigation/deepLink';
import { GameFlowScreen } from './src/screens/game';
import { HistoryDetailScreen, HistoryListScreen } from './src/screens/history';
import {
  CreateRoomScreen,
  HomeScreen,
  JoinRoomScreen,
  LoadingScreen,
  LobbyScreen,
} from './src/screens/pregame';
import {
  ConnectionErrorOverlay,
  isConnectionLost,
  RemovalNotice,
  ValidationErrorScreen,
} from './src/screens/system';
import type { ApiErrorBody } from './src/types';

type LocalRoute =
  | { id: 'home' }
  | { id: 'create' }
  | { id: 'join'; code?: string }
  | { id: 'history' }
  | { id: 'history-detail'; gameId: number }
  | { id: 'validation'; error: ApiErrorBody; code: string };

function Shell() {
  const {
    screen,
    store,
    dismissError,
    dismissRemoval,
    retryConnection,
    exitToHome,
  } = useGame();
  const [localRoute, setLocalRoute] = useState<LocalRoute>({ id: 'home' });

  useEffect(() => {
    const handleUrl = (url: string | null | undefined) => {
      const code = roomCodeFromUrl(url);
      if (code) {
        setLocalRoute({ id: 'join', code });
      }
    };
    void Linking.getInitialURL().then(handleUrl);
    const subscription = Linking.addEventListener('url', ({ url }) => handleUrl(url));
    return () => subscription.remove();
  }, []);

  const navigate = (route: LocalRoute) => {
    dismissError();
    setLocalRoute(route);
  };
  const goHome = () => navigate({ id: 'home' });

  let content: ReactNode;
  if (store.lastRemoval) {
    content = (
      <RemovalNotice
        onDismiss={dismissRemoval}
        onHome={goHome}
      />
    );
  } else if (screen.id === 'boot' || store.status === 'error') {
    content = <LoadingScreen />;
  } else if (store.state) {
    content =
      screen.id === 'lobby' ? (
        <LobbyScreen onLeft={goHome} />
      ) : (
        <GameFlowScreen
          onHome={() => {
            exitToHome();
            goHome();
          }}
        />
      );
  } else {
    switch (localRoute.id) {
      case 'create':
        content = <CreateRoomScreen onBack={goHome} />;
        break;
      case 'join':
        content = (
          <JoinRoomScreen
            initialCode={localRoute.code}
            onBack={goHome}
            onValidationError={(error, code) =>
              setLocalRoute({ id: 'validation', error, code })
            }
          />
        );
        break;
      case 'history':
        content = (
          <HistoryListScreen
            onBack={goHome}
            onOpen={(gameId) => setLocalRoute({ id: 'history-detail', gameId })}
          />
        );
        break;
      case 'history-detail':
        content = (
          <HistoryDetailScreen
            gameId={localRoute.gameId}
            onBack={() => setLocalRoute({ id: 'history' })}
          />
        );
        break;
      case 'validation':
        content = (
          <ValidationErrorScreen
            error={localRoute.error}
            enteredCode={localRoute.code}
            onEdit={() => navigate({ id: 'join', code: localRoute.code })}
            onHome={goHome}
          />
        );
        break;
      default:
        content = (
          <HomeScreen
            onCreate={() => navigate({ id: 'create' })}
            onJoin={() => navigate({ id: 'join' })}
            onHistory={() => navigate({ id: 'history' })}
          />
        );
    }
  }

  const connectionLost = Boolean(
    store.state && isConnectionLost(store.connection) && !store.lastRemoval,
  );
  return (
    <View style={styles.root}>
      {content}
      <ConnectionErrorOverlay
        visible={connectionLost}
        onRetry={retryConnection}
        retrying={store.connection === 'connecting'}
      />
      <StatusBar style="light" />
    </View>
  );
}

export default function App() {
  return (
    <SafeAreaProvider>
      <GameProvider>
        <FontGate>
          <Shell />
        </FontGate>
      </GameProvider>
    </SafeAreaProvider>
  );
}

const styles = StyleSheet.create({
  root: {
    flex: 1,
    minHeight: 0,
    width: '100%',
    overflow: 'hidden',
    backgroundColor: '#090D19',
  },
});
