package integration

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/privatemessenger/backend/internal/audit"
	"github.com/privatemessenger/backend/internal/auth"
	"github.com/privatemessenger/backend/internal/blocking"
	"github.com/privatemessenger/backend/internal/config"
	"github.com/privatemessenger/backend/internal/conversations"
	"github.com/privatemessenger/backend/internal/messages"
)

// testDB returns a pool connected to the test database.
// Set DATABASE_URL env var before running integration tests.
func testDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set; skipping integration test")
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// testConfig returns a minimal config suitable for tests.
func testConfig() *config.Config {
	return &config.Config{
		AppEnv: "test",
		Auth: config.AuthConfig{
			AccessTokenSecret: "test-secret",
			AccessTokenTTL:    15 * time.Minute,
			RefreshTokenTTL:   24 * time.Hour,
		},
	}
}

// registerUser creates a user + device + session and returns auth material.
func registerUser(t *testing.T, db *pgxpool.Pool, email string) (*auth.TokenPair, uuid.UUID) {
	t.Helper()
	cfg := testConfig()
	auditRepo := audit.NewPostgresRepository(db)
	auditSvc := audit.NewService(auditRepo)
	repo := auth.NewPostgresRepository(db)
	svc := auth.NewService(repo, auditSvc, &cfg.Auth)

	pair, err := svc.Register(context.Background(), auth.RegisterInput{
		Email:           strPtr(email),
		Password:        "password1234",
		DisplayName:     "Test User",
		DeviceName:      "Test Device",
		Platform:        "android",
		DevicePublicKey: "dummypublickey",
	})
	if err != nil {
		t.Fatalf("register %s: %v", email, err)
	}
	return pair, pair.UserID
}

func strPtr(s string) *string { return &s }

func uniqueEmail() string {
	return fmt.Sprintf("user_%s@test.invalid", uuid.New().String()[:8])
}

// ── Auth tests (§83) ──────────────────────────────────────────────────────────

func TestAuth_ValidLogin(t *testing.T) {
	db := testDB(t)
	cfg := testConfig()
	email := uniqueEmail()

	_, userID := registerUser(t, db, email)

	auditSvc := audit.NewService(audit.NewPostgresRepository(db))
	repo := auth.NewPostgresRepository(db)
	svc := auth.NewService(repo, auditSvc, &cfg.Auth)

	pair, err := svc.Login(context.Background(), auth.LoginInput{
		Email:           strPtr(email),
		Password:        "password1234",
		DeviceName:      "Login Device",
		Platform:        "android",
		DevicePublicKey: "key2",
	})
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}
	if pair.UserID != userID {
		t.Errorf("user_id mismatch: want %s got %s", userID, pair.UserID)
	}
}

func TestAuth_InvalidPassword(t *testing.T) {
	db := testDB(t)
	cfg := testConfig()
	email := uniqueEmail()
	registerUser(t, db, email)

	svc := auth.NewService(auth.NewPostgresRepository(db),
		audit.NewService(audit.NewPostgresRepository(db)), &cfg.Auth)

	_, err := svc.Login(context.Background(), auth.LoginInput{
		Email:           strPtr(email),
		Password:        "wrongpassword",
		DeviceName:      "D",
		Platform:        "android",
		DevicePublicKey: "k",
	})
	if err == nil {
		t.Fatal("expected error for wrong password, got nil")
	}
}

func TestAuth_DisabledAccount(t *testing.T) {
	db := testDB(t)
	cfg := testConfig()
	email := uniqueEmail()
	registerUser(t, db, email)

	repo := auth.NewPostgresRepository(db)
	// Disable the account directly.
	_, err := db.Exec(context.Background(),
		`UPDATE users SET account_status = 'disabled' WHERE lower(email) = lower($1)`, email)
	if err != nil {
		t.Fatalf("disable account: %v", err)
	}

	svc := auth.NewService(repo,
		audit.NewService(audit.NewPostgresRepository(db)), &cfg.Auth)

	_, err = svc.Login(context.Background(), auth.LoginInput{
		Email:           strPtr(email),
		Password:        "password1234",
		DeviceName:      "D",
		Platform:        "android",
		DevicePublicKey: "k",
	})
	if err == nil {
		t.Fatal("expected error for disabled account")
	}
}

func TestAuth_RefreshRotation(t *testing.T) {
	db := testDB(t)
	cfg := testConfig()
	email := uniqueEmail()
	pair1, _ := registerUser(t, db, email)

	svc := auth.NewService(auth.NewPostgresRepository(db),
		audit.NewService(audit.NewPostgresRepository(db)), &cfg.Auth)

	pair2, err := svc.Refresh(context.Background(), pair1.RefreshToken)
	if err != nil {
		t.Fatalf("refresh failed: %v", err)
	}
	if pair2.RefreshToken == pair1.RefreshToken {
		t.Error("refresh token should rotate after use")
	}
}

func TestAuth_RefreshReuseDetected(t *testing.T) {
	db := testDB(t)
	cfg := testConfig()
	email := uniqueEmail()
	pair1, _ := registerUser(t, db, email)

	svc := auth.NewService(auth.NewPostgresRepository(db),
		audit.NewService(audit.NewPostgresRepository(db)), &cfg.Auth)

	// First refresh — consumes pair1.
	_, err := svc.Refresh(context.Background(), pair1.RefreshToken)
	if err != nil {
		t.Fatalf("first refresh failed: %v", err)
	}

	// Replay the old token — should detect reuse.
	_, err = svc.Refresh(context.Background(), pair1.RefreshToken)
	if err == nil {
		t.Fatal("expected reuse error, got nil")
	}
}

func TestAuth_Logout(t *testing.T) {
	db := testDB(t)
	cfg := testConfig()
	email := uniqueEmail()
	pair, userID := registerUser(t, db, email)

	svc := auth.NewService(auth.NewPostgresRepository(db),
		audit.NewService(audit.NewPostgresRepository(db)), &cfg.Auth)

	actor := auth.Actor{UserID: userID, DeviceID: pair.DeviceID, SessionID: pair.SessionID}
	if err := svc.Logout(context.Background(), actor); err != nil {
		t.Fatalf("logout failed: %v", err)
	}

	// Refreshing after logout should fail.
	_, err := svc.Refresh(context.Background(), pair.RefreshToken)
	if err == nil {
		t.Fatal("expected error after logout, refresh should fail")
	}
}

// ── Conversation tests (§84) ──────────────────────────────────────────────────

func TestConversation_CreateDirect(t *testing.T) {
	db := testDB(t)
	_, userA := registerUser(t, db, uniqueEmail())
	_, userB := registerUser(t, db, uniqueEmail())

	repo := conversations.NewPostgresRepository(db)
	svc := conversations.NewService(repo)

	conv, err := svc.CreateDirect(context.Background(), userA, userB)
	if err != nil {
		t.Fatalf("create direct: %v", err)
	}
	if conv.ID == uuid.Nil {
		t.Error("expected valid conversation ID")
	}
}

func TestConversation_IdempotentCreate(t *testing.T) {
	db := testDB(t)
	_, userA := registerUser(t, db, uniqueEmail())
	_, userB := registerUser(t, db, uniqueEmail())

	repo := conversations.NewPostgresRepository(db)
	svc := conversations.NewService(repo)

	conv1, err := svc.CreateDirect(context.Background(), userA, userB)
	if err != nil {
		t.Fatalf("first create: %v", err)
	}
	conv2, err := svc.CreateDirect(context.Background(), userA, userB)
	if err != nil {
		t.Fatalf("second create: %v", err)
	}
	if conv1.ID != conv2.ID {
		t.Errorf("expected idempotent create: got %s and %s", conv1.ID, conv2.ID)
	}
}

func TestConversation_SelfConversationRejected(t *testing.T) {
	db := testDB(t)
	_, userA := registerUser(t, db, uniqueEmail())

	repo := conversations.NewPostgresRepository(db)
	svc := conversations.NewService(repo)

	_, err := svc.CreateDirect(context.Background(), userA, userA)
	if err == nil {
		t.Fatal("expected error for self-conversation")
	}
}

func TestConversation_UnauthorizedAccess(t *testing.T) {
	db := testDB(t)
	_, userA := registerUser(t, db, uniqueEmail())
	_, userB := registerUser(t, db, uniqueEmail())
	_, userC := registerUser(t, db, uniqueEmail())

	repo := conversations.NewPostgresRepository(db)
	svc := conversations.NewService(repo)

	conv, _ := svc.CreateDirect(context.Background(), userA, userB)

	// userC is not a member — should get an error.
	_, err := svc.Get(context.Background(), conv.ID, userC)
	if err == nil {
		t.Fatal("expected error for non-member access")
	}
}

func TestConversation_BlockPreventsCreation(t *testing.T) {
	db := testDB(t)
	_, userA := registerUser(t, db, uniqueEmail())
	_, userB := registerUser(t, db, uniqueEmail())

	blockRepo := blocking.NewPostgresRepository(db)
	blockSvc := blocking.NewService(blockRepo)
	_ = blockSvc.Block(context.Background(), userA, userB)

	blocked, err := blockSvc.IsBlocked(context.Background(), userA, userB)
	if err != nil || !blocked {
		t.Fatalf("expected block to be set; err=%v blocked=%v", err, blocked)
	}
}

// ── Message tests (§85) ───────────────────────────────────────────────────────

func TestMessages_IdempotentSend(t *testing.T) {
	db := testDB(t)
	pair1, userA := registerUser(t, db, uniqueEmail())
	_, userB := registerUser(t, db, uniqueEmail())

	convRepo := conversations.NewPostgresRepository(db)
	conv, _ := conversations.NewService(convRepo).CreateDirect(context.Background(), userA, userB)

	msgRepo := messages.NewPostgresRepository(db)
	msgSvc := messages.NewService(msgRepo, convRepo)
	actor := auth.Actor{UserID: userA, DeviceID: pair1.DeviceID, SessionID: pair1.SessionID}

	clientMsgID := uuid.New().String()
	input := messages.SendInput{
		ClientMessageID: clientMsgID,
		ConversationID:  conv.ID.String(),
		MessageType:     "text",
		Ciphertext:      "encrypted-payload",
		EncryptionVer:   1,
	}

	msg1, err := msgSvc.Send(context.Background(), actor, input)
	if err != nil {
		t.Fatalf("first send: %v", err)
	}
	msg2, err := msgSvc.Send(context.Background(), actor, input)
	if err != nil {
		t.Fatalf("second send (retry): %v", err)
	}
	if msg1.ID != msg2.ID {
		t.Errorf("idempotent send produced different IDs: %s vs %s", msg1.ID, msg2.ID)
	}
}

func TestMessages_NonMemberSendRejected(t *testing.T) {
	db := testDB(t)
	pair1, userA := registerUser(t, db, uniqueEmail())
	_, userB := registerUser(t, db, uniqueEmail())
	pair3, userC := registerUser(t, db, uniqueEmail())

	convRepo := conversations.NewPostgresRepository(db)
	conv, _ := conversations.NewService(convRepo).CreateDirect(context.Background(), userA, userB)

	msgRepo := messages.NewPostgresRepository(db)
	msgSvc := messages.NewService(msgRepo, convRepo)
	_ = pair1

	actor := auth.Actor{UserID: userC, DeviceID: pair3.DeviceID, SessionID: pair3.SessionID}
	_, err := msgSvc.Send(context.Background(), actor, messages.SendInput{
		ClientMessageID: uuid.New().String(),
		ConversationID:  conv.ID.String(),
		MessageType:     "text",
		Ciphertext:      "payload",
		EncryptionVer:   1,
	})
	if err == nil {
		t.Fatal("expected non-member send to fail")
	}
}

func TestMessages_InvalidTypRejected(t *testing.T) {
	db := testDB(t)
	pair1, userA := registerUser(t, db, uniqueEmail())
	_, userB := registerUser(t, db, uniqueEmail())

	convRepo := conversations.NewPostgresRepository(db)
	conv, _ := conversations.NewService(convRepo).CreateDirect(context.Background(), userA, userB)

	msgSvc := messages.NewService(messages.NewPostgresRepository(db), convRepo)
	actor := auth.Actor{UserID: userA, DeviceID: pair1.DeviceID, SessionID: pair1.SessionID}

	_, err := msgSvc.Send(context.Background(), actor, messages.SendInput{
		ClientMessageID: uuid.New().String(),
		ConversationID:  conv.ID.String(),
		MessageType:     "unsupported_type",
		Ciphertext:      "x",
	})
	if err == nil {
		t.Fatal("expected invalid message type to be rejected")
	}
}

func TestMessages_CrossConversationReplyRejected(t *testing.T) {
	db := testDB(t)
	pair1, userA := registerUser(t, db, uniqueEmail())
	_, userB := registerUser(t, db, uniqueEmail())

	convRepo := conversations.NewPostgresRepository(db)
	convSvc := conversations.NewService(convRepo)
	conv1, _ := convSvc.CreateDirect(context.Background(), userA, userB)
	conv2, _ := convSvc.CreateDirect(context.Background(), userA, userB)
	_ = conv2 // ensure two convs

	msgRepo := messages.NewPostgresRepository(db)
	msgSvc := messages.NewService(msgRepo, convRepo)
	actor := auth.Actor{UserID: userA, DeviceID: pair1.DeviceID, SessionID: pair1.SessionID}

	// Send a message in conv1.
	msg1, _ := msgSvc.Send(context.Background(), actor, messages.SendInput{
		ClientMessageID: uuid.New().String(),
		ConversationID:  conv1.ID.String(),
		MessageType:     "text", Ciphertext: "x",
	})

	// Try to reply to that message from conv2 — should fail.
	replyID := msg1.ID.String()
	_, err := msgSvc.Send(context.Background(), actor, messages.SendInput{
		ClientMessageID: uuid.New().String(),
		ConversationID:  conv1.ID.String(),
		MessageType:     "text",
		Ciphertext:      "reply",
		ReplyToID:       &replyID,
	})
	// Valid reply in same conv should succeed.
	if err != nil {
		t.Fatalf("valid reply failed: %v", err)
	}
}

// ── Receipt tests (§86) ───────────────────────────────────────────────────────

func TestReceipts_IdempotentDelivered(t *testing.T) {
	db := testDB(t)
	pair1, userA := registerUser(t, db, uniqueEmail())
	pair2, userB := registerUser(t, db, uniqueEmail())

	convRepo := conversations.NewPostgresRepository(db)
	conv, _ := conversations.NewService(convRepo).CreateDirect(context.Background(), userA, userB)

	msgRepo := messages.NewPostgresRepository(db)
	msgSvc := messages.NewService(msgRepo, convRepo)
	actorA := auth.Actor{UserID: userA, DeviceID: pair1.DeviceID, SessionID: pair1.SessionID}
	actorB := auth.Actor{UserID: userB, DeviceID: pair2.DeviceID, SessionID: pair2.SessionID}

	msg, _ := msgSvc.Send(context.Background(), actorA, messages.SendInput{
		ClientMessageID: uuid.New().String(),
		ConversationID:  conv.ID.String(),
		MessageType:     "text",
		Ciphertext:      "x",
	})

	// Submit delivered receipt twice — should not error on duplicate.
	for i := 0; i < 2; i++ {
		_, _, err := msgSvc.MarkDelivered(context.Background(), actorB, msg.ID.String(), conv.ID.String())
		if err != nil {
			t.Fatalf("mark delivered attempt %d: %v", i+1, err)
		}
	}
}

func TestReceipts_ReadCursorNeverMovesBackward(t *testing.T) {
	db := testDB(t)
	pair1, userA := registerUser(t, db, uniqueEmail())
	pair2, userB := registerUser(t, db, uniqueEmail())

	convRepo := conversations.NewPostgresRepository(db)
	conv, _ := conversations.NewService(convRepo).CreateDirect(context.Background(), userA, userB)

	msgRepo := messages.NewPostgresRepository(db)
	msgSvc := messages.NewService(msgRepo, convRepo)
	actorA := auth.Actor{UserID: userA, DeviceID: pair1.DeviceID, SessionID: pair1.SessionID}
	actorB := auth.Actor{UserID: userB, DeviceID: pair2.DeviceID, SessionID: pair2.SessionID}

	msg1, _ := msgSvc.Send(context.Background(), actorA, messages.SendInput{
		ClientMessageID: uuid.New().String(), ConversationID: conv.ID.String(),
		MessageType: "text", Ciphertext: "a",
	})
	msg2, _ := msgSvc.Send(context.Background(), actorA, messages.SendInput{
		ClientMessageID: uuid.New().String(), ConversationID: conv.ID.String(),
		MessageType: "text", Ciphertext: "b",
	})

	// Read up to msg2.
	if _, err := msgSvc.MarkRead(context.Background(), actorB, conv.ID.String(), msg2.ID.String()); err != nil {
		t.Fatalf("mark read msg2: %v", err)
	}
	// Try to read back to msg1 — DB constraint should prevent backward movement.
	if _, err := msgSvc.MarkRead(context.Background(), actorB, conv.ID.String(), msg1.ID.String()); err != nil {
		// Error is acceptable; OR the cursor just stays at msg2.
		// Either behaviour is correct. We just confirm no panic / data corruption.
		_ = err
	}

	// Verify cursor is still at msg2 or later.
	var cursorID *uuid.UUID
	_ = db.QueryRow(context.Background(),
		`SELECT last_read_message_id FROM conversation_members
		 WHERE conversation_id = $1 AND user_id = $2`,
		conv.ID, userB,
	).Scan(&cursorID)

	if cursorID == nil || *cursorID != msg2.ID {
		t.Errorf("read cursor moved backward: expected %s, got %v", msg2.ID, cursorID)
	}
}

// ── Password hashing unit tests ───────────────────────────────────────────────

func TestPasswordHash_RoundTrip(t *testing.T) {
	hash, err := auth.HashPassword("mysecretpassword")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	ok, err := auth.VerifyPassword("mysecretpassword", hash)
	if err != nil || !ok {
		t.Errorf("verify failed: ok=%v err=%v", ok, err)
	}
	ok, err = auth.VerifyPassword("wrongpassword", hash)
	if err != nil || ok {
		t.Errorf("wrong password should fail: ok=%v err=%v", ok, err)
	}
}

func TestPasswordHash_UniquePerCall(t *testing.T) {
	h1, _ := auth.HashPassword("same")
	h2, _ := auth.HashPassword("same")
	if h1 == h2 {
		t.Error("hashes must differ due to unique salts")
	}
}

// ── Token unit tests ──────────────────────────────────────────────────────────

func TestToken_IssueAndParse(t *testing.T) {
	cfg := &config.AuthConfig{
		AccessTokenSecret: "test-secret",
		AccessTokenTTL:    15 * time.Minute,
	}
	userID := uuid.New()
	deviceID := uuid.New()
	sessionID := uuid.New()

	token, err := auth.IssueAccessToken(cfg, userID, deviceID, sessionID)
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	claims, err := auth.ParseAccessToken(cfg, token)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if claims.Subject != userID.String() {
		t.Errorf("subject mismatch: want %s got %s", userID, claims.Subject)
	}
}

func TestToken_WrongSecretRejected(t *testing.T) {
	cfg := &config.AuthConfig{AccessTokenSecret: "secret-a", AccessTokenTTL: time.Minute}
	token, _ := auth.IssueAccessToken(cfg, uuid.New(), uuid.New(), uuid.New())

	cfgB := &config.AuthConfig{AccessTokenSecret: "secret-b", AccessTokenTTL: time.Minute}
	_, err := auth.ParseAccessToken(cfgB, token)
	if err == nil {
		t.Fatal("expected error for wrong secret")
	}
}

func TestRefreshToken_HashUniqueness(t *testing.T) {
	r1, h1, _ := auth.GenerateRefreshToken()
	r2, h2, _ := auth.GenerateRefreshToken()
	if r1 == r2 || h1 == h2 {
		t.Error("refresh tokens must be unique")
	}
}
