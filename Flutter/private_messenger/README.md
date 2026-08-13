# Private Messenger Flutter Client

Foundation scaffold aligned with PrivateMessengerBackend.

## Mint Green Theme Palette

- Primary deep: #16A34A
- Primary bright: #4ADE80
- Primary soft: #86EFAC
- Outgoing soft bubble: #DCFCE7
- Light background tint: #F0FDF4

## Backend Defaults

- API base URL: http://10.0.2.2:8080/api/v1
- WebSocket URL: ws://10.0.2.2:8080/ws

You can override both at build time:

flutter run \
  --dart-define=API_BASE_URL=http://YOUR_HOST:8080/api/v1 \
  --dart-define=WS_BASE_URL=ws://YOUR_HOST:8080/ws

## What Is Included

- Riverpod app shell
- GoRouter auth gate routes
- Dio client with secure token header injection
- Secure storage token service
- Semantic mint-green design tokens and light/dark themes
- Starter Login and Chats screens inspired by your reference
- Backend REST path constants and WebSocket event constants

## Required Next Step On Your Machine

Flutter SDK is not currently available in this terminal session, so generate platform folders and run tooling once Flutter is installed:

1. flutter --version
2. flutter create .
3. flutter pub get
4. flutter analyze
5. flutter test
6. flutter run
