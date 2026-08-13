# AGENT.md — Flutter Private Messenger

> Authoritative implementation guide for all AI agents and contributors working on the Flutter client.
>
> Goal: build a premium, privacy-first, WhatsApp-inspired messenger that is smooth, familiar, minimal, reliable, accessible, and visually refined without copying WhatsApp pixel-for-pixel.
>
> Design rule: avoid stereotypical AI aesthetics such as purple/blue neon gradients, glowing borders, excessive glassmorphism, floating blobs, gradient text, or oversized SaaS cards. The app should feel like a mature mobile product.
>
> Design references: the project owner will add screenshots/images inside `design-reference/` (or `assets/design-reference/`). Agents MUST inspect those files before implementing or changing UI. They are the visual source of truth for composition, spacing, hierarchy, colors, component proportions, and interaction feel.

---

## 1. Agent Rules

Before coding:
1. Read this file completely.
2. Inspect repository structure, `pubspec.yaml`, existing architecture, theme, assets, components, API models, tests, and design references.
3. Inspect backend REST/WebSocket documentation before implementing integration.
4. Reuse existing components/tokens instead of creating competing variants.
5. Never silently change backend contracts.
6. Never hardcode secrets, API tokens, R2 credentials, private keys, or production URLs.
7. Never log plaintext messages, passwords, refresh tokens, private keys, decrypted files, or attachment keys.
8. Do not implement fake buttons/screens for unsupported features.
9. Do not invent cryptography.
10. Do not mark a feature complete until loading, success, empty, error, offline, accessibility, light mode, and dark mode have been considered.

Definition of done:
- implementation complete
- `flutter analyze` clean
- tests pass
- no debug prints
- no duplicated business logic
- backend contract matched
- offline/reconnect considered
- visual QA against references completed
- keyboard tested
- accessibility considered
- dark/light theme tested
- no sensitive logging

---

## 2. Product Direction

The product should communicate:
- privacy
- trust
- calmness
- speed
- reliability
- intimacy
- quality

It must NOT look like:
- an AI assistant
- crypto dashboard
- fintech dashboard
- gaming UI
- enterprise admin panel
- neon futuristic concept

Use WhatsApp/Signal/iMessage/Telegram only as interaction inspiration: familiar chat density, composer ergonomics, delivery indicators, scanning, replies, media behavior, and navigation. Do not clone exact brand colors, icons, logos, wallpapers, or proprietary layout.

---

## 3. Technology

Preferred stack:
- Flutter stable
- Dart stable
- Riverpod
- GoRouter
- Dio
- Drift
- `flutter_secure_storage`
- Firebase Messaging
- maintained WebSocket client compatible with backend
- `path_provider`
- `image_picker`
- `file_picker`
- `permission_handler`
- `local_auth`
- `intl`
- UUID package
- platform-safe media/video packages only when needed

Do not add dependencies without a clear reason.

---

## 4. Project Structure

```text
lib/
  main.dart
  bootstrap.dart
  app/
    app.dart
    router.dart
    lifecycle.dart
  core/
    config/
    errors/
    logging/
    network/
    security/
    storage/
    widgets/
  design_system/
    theme/
    colors/
    typography/
    spacing/
    radius/
    motion/
    icons/
    components/
  features/
    auth/
    conversations/
    chat/
    messages/
    media/
    encryption/
    notifications/
    profile/
    privacy/
    devices/
    sessions/
    settings/
    blocking/
  data/
    api/
    websocket/
    database/
    repositories/
    models/
  domain/
    entities/
    repositories/
```

Avoid giant generic `utils.dart`, `helpers.dart`, or `widgets.dart` files containing unrelated logic.

---

## 5. Architecture

Use pragmatic feature-first clean architecture.

```text
UI
 ↓
Controller / Riverpod Notifier
 ↓
Repository
 ↓
REST / WebSocket / Local DB / Secure Storage
```

Rules:
- UI remains declarative.
- No API calls directly inside screen widgets.
- No SQL inside UI.
- No crypto operations inside visual widgets.
- Backend DTOs are mapped deliberately.
- Local database is the immediate UI source of truth.
- Backend is durable remote truth.
- WebSocket is real-time mutation transport.
- Push is a wake-up signal, never canonical message state.

---

## 6. Design Reference Workflow

The owner may add:
```text
design-reference/
```

Before a screen is built, inspect relevant images and derive:
- background tone
- app-bar proportions
- typography hierarchy
- list density
- avatar size
- bubble shape
- spacing
- icon weight
- input/composer geometry
- border/radius system
- timestamps
- media treatment
- navigation style
- dark/light balance

Priority:
1. security/correctness
2. accessibility
3. platform usability
4. consistency
5. reference fidelity

Do not mix unrelated visual languages from different screenshots.

---

## 7. Visual System

Desired aesthetic:
- modern
- minimal
- warm
- premium
- calm
- compact
- easy to scan
- low visual noise

### Colors

Use semantic theme tokens only:
```text
background
surface
surfaceElevated
surfaceMuted
primary
primarySoft
textPrimary
textSecondary
textMuted
divider
bubbleOutgoing
bubbleIncoming
bubbleOutgoingText
bubbleIncomingText
iconPrimary
iconSecondary
success
warning
danger
overlay
```

Light direction:
- warm white/light neutral background
- white surfaces
- deep muted green or teal accent
- pale green outgoing bubbles
- subtle neutral incoming bubbles
- charcoal text
- soft gray metadata

Dark direction:
- near-black charcoal background
- dark neutral surfaces
- deep muted green outgoing bubbles
- slightly lighter neutral incoming bubbles
- off-white text
- subdued dividers

Do NOT use neon purple/cyan, aurora gradients, mesh gradients, glowing outlines, or random per-screen colors unless references explicitly require them.

### Typography

Use platform/system typography unless a selected brand font is clearly superior.

Suggested hierarchy:
```text
Onboarding title      28–34
Page title            20–24
Conversation name     16–18
Message/body          15–17
Metadata              12–14
Timestamp             11–12
```

### Spacing

Use consistent tokens:
```text
2, 4, 6, 8, 12, 16, 20, 24, 32, 40, 48
```

Default page horizontal padding is generally 16.

### Radius

```text
small controls        8–10
inputs/cards          12–16
message bubbles       14–20
bottom sheets         20–28 top radius
avatars               circular
```

Avoid giant pill-shaped everything.

### Shadows

Use sparingly. Prefer spacing, surface contrast, and dividers over floating-card shadows.

---

## 8. Motion & Smoothness

Animations must be subtle:
- tap scale
- fade
- slide
- message insertion
- keyboard/composer transitions
- image-to-viewer Hero where stable

Typical durations:
```text
tap feedback        100–160ms
normal transition   180–260ms
sheet/modal         220–320ms
```

Avoid flashy transitions and repeated bounce effects.

Performance goals:
- no obvious frame drops
- smooth 60/120Hz scrolling where device supports it
- no rebuild storms
- no full-list rebuild for one receipt update
- lazy image decode
- no loading of entire message history
- bounded memory usage

---

## 9. Accessibility

Every screen must support:
- TalkBack / VoiceOver
- semantic labels
- 44–48px touch targets
- text scaling
- sufficient contrast
- reduced motion where possible
- RTL
- keyboard/focus navigation where relevant

Do not communicate state by color alone.

---

## 10. Localization & RTL

Prepare localization from the beginning. Do not scatter hardcoded strings.

Support:
- English initially
- Urdu later
- Arabic/RTL-safe layout

Messages themselves must detect/respect text direction. Do not force all bubbles to LTR.

Server timestamps remain UTC; display uses device locale/timezone.

---

## 11. App Bootstrap

```text
Native splash
 ↓
load configuration
 ↓
initialize secure storage
 ↓
initialize local DB
 ↓
restore auth state
 ↓
initialize crypto identity state
 ↓
route to login or chats
```

Do not block splash on avatars, full history, analytics, or non-critical network calls.

---

## 12. Navigation

Use GoRouter.

Suggested routes:
```text
/login
/register
/chats
/chat/:conversationId
/profile
/profile/:userId
/settings
/settings/privacy
/settings/devices
/settings/sessions
/settings/notifications
/settings/appearance
/settings/storage
/settings/blocked
```

Never put plaintext message content or secrets in route URLs.

For MVP main navigation, keep it simple:
- Chats
- Settings/Profile

Do not add Status/Calls/Communities tabs until those features actually exist.

---

## 13. Authentication UX

Required:
- welcome/login
- register if backend mode allows
- invite flow only if backend supports invite mode
- secure token persistence
- auth route guards
- logout
- logout-all
- session-revoked handling

Forms must include:
- proper labels
- autofill
- password show/hide
- inline validation
- correct keyboard type
- focus behavior
- preserved input on errors
- accessible error messages

Token refresh:
- only one refresh request runs at a time
- concurrent failed API calls wait for it
- requests retry after successful refresh
- failed refresh clears session safely

Access/refresh tokens must use secure storage, never plain preferences.

---

## 14. Conversation List

This is a primary screen.

Each row:
- avatar
- display name
- latest local decrypted preview
- timestamp
- unread count
- mute indicator
- outgoing status indicator where useful
- draft indicator if local draft exists

Design:
- flat, scan-friendly list
- no card-per-chat dashboard look
- compact but breathable
- stable avatar size around 48–52
- subtle separator/spacing
- clean truncation
- skeleton only on first uncached load
- cached list remains visible during refresh

Features:
- open conversation
- search
- archive
- mute
- new chat
- empty state

Search for E2EE message content must be local. Do not send plaintext search queries to backend.

---

## 15. Chat Screen

The most important screen.

Must include:
- compact app bar
- avatar
- name
- typing/online/last-seen status where allowed
- performant message list
- date separators
- unread divider if needed
- composer
- attachment action
- send/voice action
- reply/edit state
- scroll-to-bottom button

Chat background should be flat neutral or a very subtle low-contrast pattern. No loud gradients.

---

## 16. Message Bubbles

Rules:
- outgoing and incoming immediately distinguishable
- max width approximately 75–82%
- content-driven width
- moderate radius
- compact padding
- subtle timestamp
- reply preview
- edited marker
- consistent media corners

Outgoing: soft primary-tinted bubble.
Incoming: neutral surface bubble.

Group consecutive messages visually:
- reduced vertical gap for same sender/time group
- larger gap when sender/time group changes
- no repeated avatar in 1:1 chat unless design references demand it

Bubble tails are optional and should be subtle.

Support:
- multiline
- links
- emoji
- Unicode
- RTL
- copy/select
- long URLs
- deleted tombstones
- unsupported payload fallback

---

## 17. Message Status

Client-visible lifecycle:
```text
pending
sending
sent
delivered
read
failed
```

Failed messages must have retry UX.

A server publish attempt is not the same as `delivered`.

Use familiar check/status patterns without copying proprietary iconography exactly.

---

## 18. Optimistic Messaging

Sending must feel instant.

```text
tap Send
 ↓
generate client_message_id
 ↓
encrypt locally
 ↓
write local pending message
 ↓
render immediately
 ↓
send WS/REST
 ↓
receive ack
 ↓
reconcile same local row
```

Never create a second bubble when ack arrives.

Offline:
- keep pending locally
- allow user to continue composing
- retry with same `client_message_id`
- survive app navigation/restart
- no duplicates

---

## 19. Pagination & Scroll

Use lazy message history.

When loading older messages:
- prepend
- preserve viewport anchor
- do not jump scroll position

When new message arrives:
- if user is at bottom, follow naturally
- if user is reading older history, do not steal scroll
- show scroll-to-bottom/new-message indicator

Sending own message usually scrolls to bottom.

Keyboard appearance must not produce sudden history jumps.

---

## 20. Dates & Timestamps

Use subtle separators:
```text
Today
Yesterday
Monday
12 August 2026
```

Message timestamps use local device time, no seconds.

---

## 21. Composer

Composer components:
- attachment button
- auto-growing multiline field
- microphone when empty if voice notes are enabled
- send button when content is ready

Requirements:
- smooth keyboard
- max reasonable lines
- stable safe-area behavior
- no giant floating glass card
- subtle filled rounded input
- send button uses restrained primary accent

Drafts persist locally per conversation and clear only after successful send.

---

## 22. Reply

Support:
- swipe-to-reply
- long-press → Reply
- composer reply preview
- cancel reply
- quoted preview in bubble

Swipe interaction:
- resistance
- reply icon reveal
- haptic at activation threshold
- avoid conflict with iOS/Android back gestures

Reply target must handle deleted/media/unavailable messages gracefully.

---

## 23. Edit

When editing:
- composer enters explicit edit mode
- existing local plaintext loaded
- cancel available
- send becomes update
- same bubble updates
- small `edited` marker
- no duplicate row

---

## 24. Delete

Provide clear destructive confirmation when required.

Deleted-for-everyone message becomes a tombstone, not a removed layout hole.

Do not expose stale plaintext after deletion.

---

## 25. Message Actions

Long-press menu/bottom sheet may include:
- Reply
- Copy
- Edit
- Delete
- Message info
- Save/share media where allowed

Only show applicable actions.

---

## 26. Typing & Presence

Typing:
- ephemeral
- header `typing…` or reference-approved indicator
- automatically expires
- no push notification

Presence:
- online/last seen is best-effort
- do not fabricate exactness
- privacy settings must be respected

---

## 27. Read Receipts

Read receipts must update subtly.

Never mark read because push notification arrived.

Conversation-level read cursor is preferred where backend supports it.

---

## 28. Media

Supported progressively:
- image
- video
- voice/audio
- file

Attachment sheet should only show implemented options.

Image:
- immediate local thumbnail
- preserved aspect ratio
- rounded corners
- progress/retry
- full-screen viewer

Video:
- thumbnail
- play icon
- duration
- progress
- full-screen controls

File:
- icon
- filename
- size
- download/open state

Do not autoplay videos in the chat.

---

## 29. Cloudflare R2 Security

Flutter must NEVER contain permanent R2 credentials.

Correct:
```text
Flutter → authenticated Go backend
        ← short-lived presigned URL
Flutter → Cloudflare R2 encrypted upload/download
```

Wrong:
```text
Flutter → bundled R2 access key/secret
```

---

## 30. Encrypted Media

Required:
```text
pick file
 ↓
generate random file key
 ↓
encrypt locally
 ↓
request presigned upload
 ↓
upload ciphertext to R2
 ↓
confirm attachment
 ↓
send attachment key/metadata through E2EE message
```

Receiver:
```text
presigned download
 ↓
download ciphertext
 ↓
integrity verification
 ↓
decrypt locally
 ↓
display
```

Plaintext media must not be uploaded to R2 in E2EE mode.

Temporary decrypted files must be handled carefully and cleaned.

---

## 31. Full-Screen Media Viewer

Image viewer:
- dark immersive background
- pinch zoom
- double tap zoom
- swipe dismiss where appropriate
- sender/time metadata
- share/save only by explicit user action

Hero transition may be used if stable.

---

## 32. Voice Notes

When implemented:
- microphone permission requested contextually
- visible recording state
- timer
- cancel
- send
- waveform/level where practical
- local encryption before upload
- playback progress
- seek/duration

Do not request microphone permission at first launch.

---

## 33. Notifications

Use FCM/APNs.

Push payload is a wake-up hint, not authoritative message content.

Privacy-safe default:
```text
New message
```

Flow:
```text
push arrives
 ↓
app wakes/opens
 ↓
authenticate
 ↓
sync
 ↓
decrypt locally
 ↓
render
```

Notification tap deep-links only after auth and authorization.

Do not request notification permission immediately without context.

---

## 34. WebSocket Manager

Use one central connection manager.

Responsibilities:
- authentication
- connect/disconnect
- typed event parsing
- heartbeat
- backoff
- reconnect
- session revoked
- sync after reconnect
- state exposure

Do not scatter WebSocket handling across screens.

Typed events include:
```text
connection.ready
message.ack
message.new
message.edited
message.deleted
receipt.delivered
receipt.read
typing.started
typing.stopped
presence.updated
session.revoked
sync.result
error
```

Unknown events must not crash the app.

---

## 35. Reconnect

Use exponential backoff + jitter, conceptually:
```text
0.5s → 1s → 2s → 4s → 8s → 15s → 30s max
```

After reconnect:
- authenticate
- request sync
- reconcile into local DB
- deduplicate
- reset backoff after stable connection

Do not run a tight reconnect loop.

---

## 36. Local Database

Use Drift.

Suggested tables:
```text
users
conversations
messages
receipts
attachments
sync_state
pending_operations
drafts
```

UI watches local DB streams.

Sensitive decrypted content must be protected at rest. If plain Drift storage is used initially, do not call the local store secure until encryption-at-rest is implemented.

Local schema migrations must be versioned and tested.

---

## 37. E2EE

Actual encryption belongs on Flutter.

Backend stores/distributes public key material and ciphertext only.

Before coding protocol:
- select a vetted protocol
- select maintained Flutter-compatible implementation
- confirm identity key format
- signed prekeys
- one-time prekeys
- session establishment
- multi-device behavior
- device verification
- key rotation
- backup/recovery policy
- protocol versioning

Never invent homemade Signal/Double-Ratchet cryptography.

Private keys must never be stored in SharedPreferences, logs, source code, crash reports, or plaintext SQLite.

Use platform Keychain/Keystore-backed storage; encrypt larger crypto state using a protected key.

---

## 38. Multi-Device

Assume users may have multiple devices.

Sending may require:
- fetching recipient active device bundles
- sessions per recipient device
- encrypting for multiple devices
- syncing sender's linked devices

Do not assume one user equals one cryptographic device.

Revoked devices must stop receiving new encrypted destinations.

---

## 39. Device & Session Screens

Device screen:
- device name
- platform
- current device badge
- last active
- revoke action
- confirmation

Session screen:
- device
- last used
- current session badge
- revoke

Never show token values.

On `session.revoked`:
- stop WS
- clear session secrets
- clear sensitive in-memory state
- route to login
- show concise explanation

---

## 40. Settings

Use grouped native-style rows, not dashboard cards.

Sections may include:
- Profile
- Privacy
- Linked devices
- Sessions
- Blocked users
- Notifications
- Appearance
- Storage
- Security/App lock
- Logout

Do not expose unsupported settings.

---

## 41. App Lock

When implemented:
- biometrics
- device credential fallback if appropriate
- optional timeout
- obscure app-switcher preview
- keep decrypted chat hidden while locked

---

## 42. Dark Mode

Support:
```text
System
Light
Dark
```

Dark mode is designed intentionally, not inverted.

Test:
- chats
- bubbles
- composer
- settings
- auth
- dialogs
- sheets
- media
- system bars

---

## 43. Permission Strategy

Request contextually.

Never ask camera + microphone + photos + notifications + contacts on first launch.

Examples:
- camera → when user taps Camera
- microphone → when user starts voice note
- notifications → after onboarding/auth with explanation
- contacts → only if contact sync feature actually exists

---

## 44. Privacy

No analytics by default.

If crash reporting is added:
- redact sensitive data
- no message bodies
- no tokens
- no crypto keys
- no decrypted files

Link previews are out of MVP because auto-fetching URLs can leak metadata.

Do not send plaintext messages to AI/analytics APIs.

---

## 45. Error UX

Use typed backend error codes, not raw message-string matching.

Examples:
```text
unauthenticated
token_expired
session_revoked
forbidden
conversation_not_found
blocked
rate_limited
payload_too_large
invalid_encryption_envelope
service_unavailable
```

User-facing examples:
```text
Couldn't connect. Retrying…
Message not sent. Tap to retry.
Upload failed. Retry.
Session expired. Sign in again.
```

Never expose raw stack traces/server errors.

---

## 46. Loading & Empty States

Avoid blocking full-screen spinners for small actions.

Use:
- cached-first UI
- skeletons only on true first load
- inline media progress
- button-level loading
- optimistic messages

Empty states:
- no conversations
- no search results
- no archived chats
- no blocked users
- no extra linked devices

Keep them short and mature.

---

## 47. Haptics

Use lightly:
- send
- long press
- swipe-to-reply threshold
- successful destructive confirmation

Never vibrate for every tap.

---

## 48. App Lifecycle

Handle foreground/background/resume carefully.

On resume:
- validate/refresh session when necessary
- reconnect WS
- sync missed state
- update presence

Background:
- avoid excessive polling
- preserve drafts/pending messages
- rely on push where platform requires it

---

## 49. Platform UX

Android:
- edge-to-edge
- predictive back
- correct notification/media permissions
- adaptive icon
- safe network config

iOS:
- edge-back gesture
- Keychain
- Face ID description if used
- APNs
- ATS
- photo picker/camera/mic permissions

Do not force both platforms into awkward identical behavior where native conventions differ.

---

## 50. Performance Rules

- lazy lists
- stable keys
- granular Riverpod watchers
- avoid whole-screen rebuilds for typing/receipt changes
- lazy media decode
- thumbnail dimensions
- dispose controllers/subscriptions
- no unbounded caches
- no aggressive presence polling
- no endless background reconnecting
- profile with Flutter DevTools before speculative optimization

---

## 51. Testing

Required:
- unit tests
- Riverpod/controller tests
- repository tests
- Drift tests
- widget tests
- golden tests
- integration tests
- end-to-end staging tests

Critical unit cases:
- optimistic reconciliation
- duplicate event handling
- retry
- pagination merge
- read status
- token refresh race
- draft persistence
- media upload state
- reconnect sync merge

Widget/golden coverage:
- conversation row
- incoming/outgoing bubble
- reply
- failed message
- composer
- chat list light/dark
- chat screen light/dark
- settings
- media bubble

Integration flows:
```text
login
open/create conversation
send
ack
incoming
delivered/read
offline send
reconnect/sync
reply/edit/delete
media
logout
session revoke
```

---

## 52. Design QA Checklist

Before completing any screen:
- [ ] inspected relevant design references
- [ ] correct hierarchy
- [ ] consistent spacing
- [ ] semantic theme tokens only
- [ ] light mode
- [ ] dark mode
- [ ] keyboard tested
- [ ] no overflow
- [ ] loading state
- [ ] empty state
- [ ] error state
- [ ] accessibility semantics
- [ ] text scaling
- [ ] RTL considered
- [ ] touch targets
- [ ] subtle motion
- [ ] no AI neon/glow aesthetic
- [ ] screenshot visually compared against references

---

## 53. Security Checklist

Before production:
- [ ] secure token storage
- [ ] no R2 permanent credentials in client
- [ ] no plaintext logging
- [ ] vetted E2EE
- [ ] private keys Keychain/Keystore protected
- [ ] local DB security reviewed
- [ ] deep links validated
- [ ] token-refresh races tested
- [ ] session revoke tested
- [ ] notification privacy tested
- [ ] decrypted temp media cleanup
- [ ] release dependency audit
- [ ] Android/iOS network security reviewed

---

## 54. Environments

Use:
```text
development
staging
production
```

Prefer Flutter flavors:
```text
dev
staging
prod
```

Separate:
- application IDs
- app names
- API base URL
- WS base URL
- push config where needed

Anything shipped inside Flutter can be extracted; do not treat compile-time constants as secret.

---

## 55. Recommended Development Phases

### Phase 0 — Foundation
- Flutter bootstrap
- Riverpod
- GoRouter
- Dio
- Drift
- secure storage
- flavors
- localization
- lifecycle
- error model
- CI

### Phase 1 — Design System
- inspect design references
- semantic colors
- typography
- spacing/radius
- icons
- buttons
- inputs
- app bars
- avatars
- sheets
- dialogs
- loading/empty/error
- light/dark themes
- golden tests

### Phase 2 — Authentication
- welcome/login/register
- API
- secure tokens
- refresh coordination
- route guards
- logout
- session revoked

### Phase 3 — Conversations
- local models
- cached-first list
- conversation row
- search
- new direct chat
- archive/mute
- drafts

### Phase 4 — Chat UI
- message list
- bubbles
- grouping
- composer
- pagination
- optimistic send
- statuses
- reply
- edit/delete
- long press
- swipe reply
- scroll behavior

### Phase 5 — Realtime
- central WebSocket manager
- heartbeat
- backoff
- reconnect
- sync
- ack/incoming
- receipts
- typing
- presence
- session revocation

### Phase 6 — E2EE
- vetted protocol
- device identity
- key bundles/prekeys
- secure crypto storage
- encrypt/decrypt
- multi-device
- verification
- protocol versioning

### Phase 7 — Media
- picker
- local encryption
- R2 presigned URLs
- progress/retry
- image/video/file bubbles
- viewer
- cleanup

### Phase 8 — Push
- FCM/APNs
- token registration
- privacy-safe notifications
- deep links
- foreground/background behavior

### Phase 9 — Settings & Security
- profile
- privacy
- devices
- sessions
- blocking
- notifications
- theme
- storage
- app lock

### Phase 10 — Polish
- animations
- haptics
- golden QA
- accessibility
- RTL
- performance
- offline torture tests
- design-reference comparison
- release build testing

---

## 56. First Agent Assignment

> Bootstrap the Flutter application foundation only. First inspect all design-reference assets. Configure Riverpod, GoRouter, Dio, Drift, secure storage, flavors, lifecycle handling, localization foundation, typed error mapping, centralized design tokens, initial light/dark theme shells, and CI-ready analyze/test commands. Do not build final chat screens yet.

## 57. Second Agent Assignment

> Build the complete reusable design system from the owner-provided references. Implement semantic colors, typography, spacing, radii, buttons, inputs, app bars, avatars, sheets, dialogs, loading, empty/error states, light mode, dark mode, and golden tests. Avoid AI-style gradients, glassmorphism, neon, glow, and excessive cards.

## 58. Third Agent Assignment

> Implement authentication and backend integration: login/register, secure token storage, coordinated refresh, route guards, logout, session-revoked behavior, keyboard/autofill/accessibility, and polished loading/error states.

## 59. Fourth Agent Assignment

> Implement cached-first conversation list UX: premium flat conversation rows, avatars, decrypted local previews, timestamps, unread indicators, drafts, mute/archive, search, new direct chat, local persistence, and exact design-system consistency.

## 60. Fifth Agent Assignment

> Implement the complete chat UI and local-first messaging model: performant history list, bubbles, grouping, timestamps, date separators, composer, optimistic sending, statuses, failed retry, scroll anchoring, pagination, drafts, reply, edit, delete, context actions, swipe-to-reply, keyboard behavior, and light/dark visual polish.

## 61. Sixth Agent Assignment

> Integrate WebSocket realtime using one central manager. Support typed events, auth, heartbeat, backoff, reconnect, sync, message ack/new/edit/delete, delivered/read receipts, typing, presence, and session revocation. Reconcile every event through the local database and make duplicate/out-of-order events idempotent.

## 62. Seventh Agent Assignment

> Integrate a vetted Flutter-compatible E2EE protocol. Generate device identity locally, store private keys securely, upload/fetch public bundles, claim prekeys, establish sessions, encrypt outgoing content, decrypt incoming content, support multiple devices, version envelopes, handle key changes, and implement verification UI. Never invent cryptography.

## 63. Eighth Agent Assignment

> Implement encrypted media using backend-issued Cloudflare R2 presigned URLs. Encrypt before upload, show local preview/progress/retry, confirm attachment, transport attachment key/metadata through E2EE, download ciphertext, verify/decrypt locally, and implement refined image/video/file/voice UI.

## 64. Ninth Agent Assignment

> Implement FCM/APNs notifications, token registration, privacy-safe notification payload handling, foreground/background behavior, and safe conversation deep linking. Push must only trigger sync; it must not become authoritative message data.

## 65. Final Polish Assignment

> Compare every screen against design-reference assets and fix spacing, typography, density, colors, icon consistency, animation, keyboard behavior, RTL, text scaling, accessibility, offline behavior, reconnect behavior, long-history scrolling, media performance, memory usage, golden tests, integration tests, and release builds. Remove any visual effect that makes the product look generically AI-generated.

---

## 66. Final Principle

The app is successful when:
- it feels instantly understandable
- it looks intentionally designed by an experienced mobile product team
- it is visually calm and familiar
- it is fast on normal devices
- messages appear instantly
- retries never create duplicate bubbles
- reconnect is nearly invisible
- offline sending survives navigation/restart
- long histories scroll smoothly
- keyboard behavior feels native
- media feels integrated
- private keys remain private
- plaintext does not leak through logs/storage
- light and dark modes are equally polished
- reference screenshots are respected
- accessibility is not sacrificed for aesthetics

**Build for privacy, trust, familiarity, speed, reliability, and polish—not visual gimmicks.**
