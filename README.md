# Privy Messenger

Privy Messenger is a messaging project with a Flutter client and a Go backend.
The backend provides REST and WebSocket APIs, including device-key and prekey
services for client-side end-to-end encryption.

The Flutter app is currently a foundation scaffold: sign-in is a placeholder
and the chats screen uses sample data. It is not yet a production-ready client
or a complete end-to-end encrypted messaging product.

## Repository layout

- `Flutter/private_messenger/` — Flutter client
- `PrivateMessengerBackend/` — Go API and background worker

## Backend quick start

Requirements: Go 1.25+, Docker Compose, and the `migrate` CLI.

```powershell
Set-Location PrivateMessengerBackend
Copy-Item .env.example .env
go mod download
docker compose up -d
make migrate-up
make run
```

Configure local credentials in `PrivateMessengerBackend/.env`. Do not commit
that file.

## Flutter checks

Requirements: Flutter stable.

```powershell
Set-Location Flutter/private_messenger
flutter pub get
flutter analyze
flutter test
```

This scaffold does not yet include generated platform runner directories. Use
`flutter create .` from the client directory when setting up a device-specific
runner.

## Security and encryption scope

The backend distributes device key material; message encryption and decryption
are intended to happen on clients. Review [the backend security notes](PrivateMessengerBackend/docs/security.md)
and [encryption notes](PrivateMessengerBackend/docs/encryption.md) before
deploying. Never commit `.env` files, service-account credentials, or private
keys.
