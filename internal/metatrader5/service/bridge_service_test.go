package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/andreyaici3/forex-qfa-3/internal/metatrader5/model"
	"github.com/andreyaici3/forex-qfa-3/internal/metatrader5/repository"
	"github.com/google/uuid"
)

type mockBridgeRepository struct {
	bridges       map[uuid.UUID]*model.Bridge // keyed by account ID
	createErr     error
	updateErr     error
	deleteErr     error
	hostPortTaken bool
}

func newMockBridgeRepository() *mockBridgeRepository {
	return &mockBridgeRepository{
		bridges: make(map[uuid.UUID]*model.Bridge),
	}
}

func (r *mockBridgeRepository) Create(ctx context.Context, bridge *model.Bridge) error {
	if r.createErr != nil {
		return r.createErr
	}

	if r.hostPortTaken {
		return repository.ErrHostPortTaken
	}

	bridge.ID = uuid.New()
	r.bridges[bridge.AccountID] = bridge

	return nil
}

func (r *mockBridgeRepository) FindByAccountID(
	ctx context.Context,
	accountID uuid.UUID,
) (*model.Bridge, error) {
	bridge, exists := r.bridges[accountID]
	if !exists {
		return nil, nil
	}

	return bridge, nil
}

func (r *mockBridgeRepository) FindByHostPort(
	ctx context.Context,
	host string,
	port int,
	excludeAccountID *uuid.UUID,
) (*model.Bridge, error) {
	for accountID, bridge := range r.bridges {
		if excludeAccountID != nil && accountID == *excludeAccountID {
			continue
		}

		if strings.EqualFold(bridge.Host, host) && bridge.Port == port {
			return bridge, nil
		}
	}

	return nil, nil
}

func (r *mockBridgeRepository) ListAll(ctx context.Context) ([]*model.Bridge, error) {
	result := make([]*model.Bridge, 0, len(r.bridges))
	for _, bridge := range r.bridges {
		result = append(result, bridge)
	}
	return result, nil
}

func (r *mockBridgeRepository) Update(ctx context.Context, bridge *model.Bridge) error {
	if r.updateErr != nil {
		return r.updateErr
	}

	r.bridges[bridge.AccountID] = bridge

	return nil
}

func (r *mockBridgeRepository) Delete(
	ctx context.Context,
	accountID uuid.UUID,
) (bool, error) {
	if r.deleteErr != nil {
		return false, r.deleteErr
	}

	if _, exists := r.bridges[accountID]; !exists {
		return false, nil
	}

	delete(r.bridges, accountID)

	return true, nil
}

// roundTripCipher behaves like a real cipher for tests: Encrypt prefixes and
// Decrypt strips the prefix.
type roundTripCipher struct{}

func (roundTripCipher) Encrypt(plaintext string) (string, error) {
	return "enc:" + plaintext, nil
}

func (roundTripCipher) Decrypt(encoded string) (string, error) {
	return strings.TrimPrefix(encoded, "enc:"), nil
}

// failingCipher always fails to decrypt.
type failingCipher struct{}

func (failingCipher) Encrypt(plaintext string) (string, error) {
	return "enc:" + plaintext, nil
}

func (failingCipher) Decrypt(encoded string) (string, error) {
	return "", errors.New("boom")
}

// accountWithPassword builds a stored account whose password is "enc:<plain>"
// so roundTripCipher can decrypt it.
func accountWithPassword(id uuid.UUID, login, server, password string) *model.Account {
	return &model.Account{
		ID:                id,
		UserID:            uuid.New(),
		Login:             login,
		Server:            server,
		PasswordEncrypted: "enc:" + password,
	}
}

func newTestBridgeService(
	repo *mockBridgeRepository,
	account *model.Account,
	cipher SecretCipher,
) *BridgeService {
	accountRepo := &mockAccountRepository{
		accounts: map[uuid.UUID]*model.Account{},
	}

	if account != nil {
		accountRepo.accounts[account.ID] = account
	}

	return NewBridgeService(repo, accountRepo, cipher)
}

func validBridgeInput() BridgeInput {
	return BridgeInput{
		Host: "172.23.224.1",
		Port: 8020,
	}
}

func bridgeStringPtr(value string) *string {
	return &value
}

func TestCreateBridgeSuccess(t *testing.T) {
	accountID := uuid.New()
	account := accountWithPassword(accountID, "414663150", "Exness-MT5Trial6", "secret")
	repo := newMockBridgeRepository()
	svc := newTestBridgeService(repo, account, &roundTripCipher{})

	input := validBridgeInput()
	input.Path = bridgeStringPtr("bridge")
	input.NotifyTelegramToken = bridgeStringPtr("telegram-token")
	input.NotifyTelegramChatID = bridgeStringPtr("5262104600")

	bridge, secrets, err := svc.Create(context.Background(), accountID, input)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if bridge.ID == uuid.Nil {
		t.Fatal("expected bridge ID to be set")
	}

	if bridge.Host != "172.23.224.1" || bridge.Port != 8020 {
		t.Fatalf("unexpected host/port: %s:%d", bridge.Host, bridge.Port)
	}

	if bridge.Path == nil || *bridge.Path != "/bridge" {
		t.Fatalf("expected normalized path /bridge, got %v", bridge.Path)
	}

	if secrets == nil || len(secrets.APIKey) != 64 {
		t.Fatalf("expected 64-char hex API key, got %v", secrets)
	}

	if bridge.APIKeyEncrypted != "enc:"+secrets.APIKey {
		t.Fatalf("expected encrypted API key, got %q", bridge.APIKeyEncrypted)
	}

	if bridge.NotifyTelegramTokenEncrypted == nil ||
		*bridge.NotifyTelegramTokenEncrypted != "enc:telegram-token" {
		t.Fatalf("expected encrypted telegram token, got %v", bridge.NotifyTelegramTokenEncrypted)
	}
}

func TestCreateBridgeAccountNotFound(t *testing.T) {
	repo := newMockBridgeRepository()
	svc := newTestBridgeService(repo, nil, &roundTripCipher{})

	_, _, err := svc.Create(context.Background(), uuid.New(), validBridgeInput())
	if !errors.Is(err, ErrAccountNotFound) {
		t.Fatalf("expected ErrAccountNotFound, got %v", err)
	}
}

func TestCreateBridgeAlreadyExists(t *testing.T) {
	accountID := uuid.New()
	repo := newMockBridgeRepository()
	repo.bridges[accountID] = &model.Bridge{ID: uuid.New(), AccountID: accountID}

	svc := newTestBridgeService(
		repo,
		accountWithPassword(accountID, "1", "s", "p"),
		&roundTripCipher{},
	)

	_, _, err := svc.Create(context.Background(), accountID, validBridgeInput())
	if !errors.Is(err, ErrBridgeAlreadyExists) {
		t.Fatalf("expected ErrBridgeAlreadyExists, got %v", err)
	}
}

func TestCreateBridgeHostPortTaken(t *testing.T) {
	otherAccountID := uuid.New()
	accountID := uuid.New()

	repo := newMockBridgeRepository()
	repo.bridges[otherAccountID] = &model.Bridge{
		ID:        uuid.New(),
		AccountID: otherAccountID,
		Host:      "host-a",
		Port:      8050,
	}

	svc := newTestBridgeService(
		repo,
		accountWithPassword(accountID, "1", "s", "p"),
		&roundTripCipher{},
	)

	_, _, err := svc.Create(context.Background(), accountID, BridgeInput{Host: "HOST-A", Port: 8050})
	if !errors.Is(err, ErrHostPortTaken) {
		t.Fatalf("expected ErrHostPortTaken (case-insensitive), got %v", err)
	}
}

func TestCreateBridgeHostPortRaceFallback(t *testing.T) {
	accountID := uuid.New()
	repo := newMockBridgeRepository()
	repo.hostPortTaken = true

	svc := newTestBridgeService(
		repo,
		accountWithPassword(accountID, "1", "s", "p"),
		&roundTripCipher{},
	)

	_, _, err := svc.Create(context.Background(), accountID, validBridgeInput())
	if !errors.Is(err, ErrHostPortTaken) {
		t.Fatalf("expected ErrHostPortTaken from unique violation, got %v", err)
	}
}

func TestCreateBridgeValidation(t *testing.T) {
	tests := []struct {
		name  string
		input BridgeInput
		want  error
	}{
		{name: "host required", input: BridgeInput{Port: 8050}, want: ErrHostRequired},
		{name: "host blank", input: BridgeInput{Host: "   ", Port: 8050}, want: ErrHostRequired},
		{
			name:  "host too long",
			input: BridgeInput{Host: strings.Repeat("a", 256), Port: 8050},
			want:  ErrHostTooLong,
		},
		{
			name:  "host with scheme",
			input: BridgeInput{Host: "http://127.0.0.1", Port: 8050},
			want:  ErrHostInvalid,
		},
		{
			name:  "host with space",
			input: BridgeInput{Host: "127.0.0.1 x", Port: 8050},
			want:  ErrHostInvalid,
		},
		{name: "port zero", input: BridgeInput{Host: "h", Port: 0}, want: ErrPortInvalid},
		{name: "port too big", input: BridgeInput{Host: "h", Port: 65536}, want: ErrPortInvalid},
		{
			name: "path too long",
			input: BridgeInput{
				Host: "h",
				Port: 8050,
				Path: bridgeStringPtr(strings.Repeat("p", 256)),
			},
			want: ErrPathTooLong,
		},
		{
			name:  "host trimmed",
			input: BridgeInput{Host: "  host-a  ", Port: 8050},
			want:  nil,
		},
		{
			name:  "blank path becomes nil",
			input: BridgeInput{Host: "h", Port: 8050, Path: bridgeStringPtr("   ")},
			want:  nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			accountID := uuid.New()
			repo := newMockBridgeRepository()
			svc := newTestBridgeService(
				repo,
				accountWithPassword(accountID, "1", "s", "p"),
				&roundTripCipher{},
			)

			bridge, _, err := svc.Create(context.Background(), accountID, test.input)

			if test.want != nil {
				if !errors.Is(err, test.want) {
					t.Fatalf("expected %v, got %v", test.want, err)
				}

				return
			}

			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}

			if bridge.Host != strings.TrimSpace(test.input.Host) {
				t.Fatalf("expected trimmed host, got %q", bridge.Host)
			}
		})
	}
}

func TestUpdateBridgeAllowsOwnHostPort(t *testing.T) {
	accountID := uuid.New()
	repo := newMockBridgeRepository()
	svc := newTestBridgeService(
		repo,
		accountWithPassword(accountID, "1", "s", "p"),
		&roundTripCipher{},
	)

	if _, _, err := svc.Create(context.Background(), accountID, validBridgeInput()); err != nil {
		t.Fatalf("create: %v", err)
	}

	// Same host/port as the bridge's own row must not conflict.
	bridge, err := svc.Update(context.Background(), accountID, BridgeInput{
		Host: "172.23.224.1",
		Port: 8020,
	})
	if err != nil {
		t.Fatalf("expected own host/port to be allowed, got %v", err)
	}

	if bridge.NotifyTelegramChatID != nil {
		t.Fatalf("expected nil chat id, got %v", bridge.NotifyTelegramChatID)
	}
}

func TestUpdateBridgeHostPortTakenByOther(t *testing.T) {
	accountID := uuid.New()
	otherAccountID := uuid.New()

	repo := newMockBridgeRepository()
	repo.bridges[otherAccountID] = &model.Bridge{
		ID:        uuid.New(),
		AccountID: otherAccountID,
		Host:      "host-b",
		Port:      9000,
	}

	svc := newTestBridgeService(
		repo,
		accountWithPassword(accountID, "1", "s", "p"),
		&roundTripCipher{},
	)

	if _, _, err := svc.Create(context.Background(), accountID, validBridgeInput()); err != nil {
		t.Fatalf("create: %v", err)
	}

	_, err := svc.Update(context.Background(), accountID, BridgeInput{Host: "host-b", Port: 9000})
	if !errors.Is(err, ErrHostPortTaken) {
		t.Fatalf("expected ErrHostPortTaken, got %v", err)
	}
}

func TestUpdateBridgeNotFound(t *testing.T) {
	accountID := uuid.New()
	svc := newTestBridgeService(
		newMockBridgeRepository(),
		accountWithPassword(accountID, "1", "s", "p"),
		&roundTripCipher{},
	)

	_, err := svc.Update(context.Background(), accountID, validBridgeInput())
	if !errors.Is(err, ErrBridgeNotFound) {
		t.Fatalf("expected ErrBridgeNotFound, got %v", err)
	}
}

func TestRotateAPIKey(t *testing.T) {
	accountID := uuid.New()
	repo := newMockBridgeRepository()
	svc := newTestBridgeService(
		repo,
		accountWithPassword(accountID, "1", "s", "p"),
		&roundTripCipher{},
	)

	_, first, err := svc.Create(context.Background(), accountID, validBridgeInput())
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	rotated, err := svc.RotateAPIKey(context.Background(), accountID)
	if err != nil {
		t.Fatalf("rotate: %v", err)
	}

	if rotated.APIKey == first.APIKey {
		t.Fatal("expected a different API key after rotation")
	}

	if repo.bridges[accountID].APIKeyEncrypted != "enc:"+rotated.APIKey {
		t.Fatalf("expected stored key to be the rotated one, got %q", repo.bridges[accountID].APIKeyEncrypted)
	}
}

func TestRotateAPIKeyBridgeNotFound(t *testing.T) {
	accountID := uuid.New()
	svc := newTestBridgeService(
		newMockBridgeRepository(),
		accountWithPassword(accountID, "1", "s", "p"),
		&roundTripCipher{},
	)

	_, err := svc.RotateAPIKey(context.Background(), accountID)
	if !errors.Is(err, ErrBridgeNotFound) {
		t.Fatalf("expected ErrBridgeNotFound, got %v", err)
	}
}

func TestDeleteBridge(t *testing.T) {
	accountID := uuid.New()
	repo := newMockBridgeRepository()
	svc := newTestBridgeService(
		repo,
		accountWithPassword(accountID, "1", "s", "p"),
		&roundTripCipher{},
	)

	if _, _, err := svc.Create(context.Background(), accountID, validBridgeInput()); err != nil {
		t.Fatalf("create: %v", err)
	}

	if err := svc.Delete(context.Background(), accountID); err != nil {
		t.Fatalf("delete: %v", err)
	}

	if err := svc.Delete(context.Background(), accountID); !errors.Is(err, ErrBridgeNotFound) {
		t.Fatalf("expected ErrBridgeNotFound on second delete, got %v", err)
	}
}

func TestRenderEnv(t *testing.T) {
	accountID := uuid.New()
	repo := newMockBridgeRepository()
	svc := newTestBridgeService(
		repo,
		accountWithPassword(accountID, "414663150", "Exness-MT5Trial6", "ITClub430724$"),
		&roundTripCipher{},
	)

	input := validBridgeInput()
	input.NotifyTelegramToken = bridgeStringPtr("telegram-token")
	input.NotifyTelegramChatID = bridgeStringPtr("5262104600")
	input.NotifyWebhookURL = bridgeStringPtr("https://contoh.com/hook")

	_, secrets, err := svc.Create(context.Background(), accountID, input)
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	content, err := svc.RenderEnv(context.Background(), accountID)
	if err != nil {
		t.Fatalf("render env: %v", err)
	}

	expected := []string{
		"MT5_HOST=0.0.0.0",
		"MT5_PORT=8020",
		"MT5_MODE=production",
		"MT5_LOGIN=414663150",
		"MT5_PASSWORD=ITClub430724$",
		"MT5_SERVER=Exness-MT5Trial6",
		"MT5_API_KEY=" + secrets.APIKey,
		"MT5_NOTIFY_TELEGRAM_TOKEN=telegram-token",
		"MT5_NOTIFY_TELEGRAM_CHAT_ID=5262104600",
		"MT5_NOTIFY_WEBHOOK_URL=https://contoh.com/hook",
		"MT5_INSTANCE_LOCK_FILE=run/" + accountID.String() + ".lock",
		"MT5_LOG_FILE=logs/" + accountID.String() + ".log",
	}

	for _, line := range expected {
		if !strings.Contains(content, line) {
			t.Fatalf("expected env to contain %q\n---\n%s", line, content)
		}
	}

	if strings.Contains(content, "MT5_MODE=development") {
		t.Fatal("env must never contain MT5_MODE=development")
	}
}

func TestRenderEnvDecryptFailure(t *testing.T) {
	accountID := uuid.New()
	repo := newMockBridgeRepository()
	svc := newTestBridgeService(
		repo,
		accountWithPassword(accountID, "1", "s", "p"),
		&roundTripCipher{},
	)

	if _, _, err := svc.Create(context.Background(), accountID, validBridgeInput()); err != nil {
		t.Fatalf("create: %v", err)
	}

	failing := newTestBridgeService(
		repo,
		accountWithPassword(accountID, "1", "s", "p"),
		&failingCipher{},
	)

	if _, err := failing.RenderEnv(context.Background(), accountID); !errors.Is(err, ErrEncryption) {
		t.Fatalf("expected ErrEncryption, got %v", err)
	}
}

func TestBridgeAddress(t *testing.T) {
	path := "/bridge"

	tests := []struct {
		name   string
		bridge model.Bridge
		want   string
	}{
		{
			name:   "without path",
			bridge: model.Bridge{Host: "127.0.0.1", Port: 8050},
			want:   "127.0.0.1:8050",
		},
		{
			name:   "with path",
			bridge: model.Bridge{Host: "host-a", Port: 8020, Path: &path},
			want:   "host-a:8020/bridge",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := BridgeAddress(&test.bridge); got != test.want {
				t.Fatalf("expected %q, got %q", test.want, got)
			}
		})
	}
}
