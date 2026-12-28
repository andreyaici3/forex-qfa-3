package service

import (
	"context"
	"errors"
	"testing"

	"github.com/andreyaici3/forex-qfa-3/internal/metatrader5/model"
	"github.com/google/uuid"
)

type mockAccountRepository struct {
	accounts  map[uuid.UUID]*model.Account
	createErr error
	updateErr error
	deleteErr error
}

func newMockAccountRepository() *mockAccountRepository {
	return &mockAccountRepository{
		accounts: make(map[uuid.UUID]*model.Account),
	}
}

func (r *mockAccountRepository) Create(
	ctx context.Context,
	account *model.Account,
) error {
	if r.createErr != nil {
		return r.createErr
	}

	account.ID = uuid.New()
	r.accounts[account.ID] = account

	return nil
}

func (r *mockAccountRepository) FindByID(
	ctx context.Context,
	userID uuid.UUID,
	id uuid.UUID,
) (*model.Account, error) {
	account, exists := r.accounts[id]
	if !exists || account.UserID != userID {
		return nil, nil
	}

	return account, nil
}

func (r *mockAccountRepository) FindByIDAnyOwner(
	ctx context.Context,
	id uuid.UUID,
) (*model.Account, error) {
	account, exists := r.accounts[id]
	if !exists {
		return nil, nil
	}

	return account, nil
}

func (r *mockAccountRepository) FindAllByUserID(
	ctx context.Context,
	userID uuid.UUID,
) ([]*model.Account, error) {
	result := make([]*model.Account, 0)

	for _, account := range r.accounts {
		if account.UserID == userID {
			result = append(result, account)
		}
	}

	return result, nil
}

func (r *mockAccountRepository) FindAll(
	ctx context.Context,
) ([]*model.Account, error) {
	result := make([]*model.Account, 0, len(r.accounts))
	for _, account := range r.accounts {
		result = append(result, account)
	}
	return result, nil
}

func (r *mockAccountRepository) Update(
	ctx context.Context,
	account *model.Account,
) error {
	if r.updateErr != nil {
		return r.updateErr
	}

	r.accounts[account.ID] = account

	return nil
}

func (r *mockAccountRepository) Delete(
	ctx context.Context,
	userID uuid.UUID,
	id uuid.UUID,
) (bool, error) {
	if r.deleteErr != nil {
		return false, r.deleteErr
	}

	account, exists := r.accounts[id]
	if !exists || account.UserID != userID {
		return false, nil
	}

	delete(r.accounts, id)

	return true, nil
}

type fakeCipher struct {
	encryptErr error
	decryptErr error
}

func (c *fakeCipher) Encrypt(plaintext string) (string, error) {
	if c.encryptErr != nil {
		return "", c.encryptErr
	}

	return "enc:" + plaintext, nil
}

func (c *fakeCipher) Decrypt(encoded string) (string, error) {
	if c.decryptErr != nil {
		return "", c.decryptErr
	}

	return encoded, nil
}

func validCreateInput() CreateAccountInput {
	return CreateAccountInput{
		Name:        "My Demo Account",
		Login:       "12345678",
		Password:    "SuperSecretPassword!",
		Server:      "MetaQuotes-Demo",
		Broker:      "MetaQuotes",
		AccountType: model.AccountTypeDemo,
		Currency:    model.CurrencyUSD,
	}
}

func newTestService(repo *mockAccountRepository) *AccountService {
	return NewAccountService(repo, &fakeCipher{})
}

func TestCreateSuccess(t *testing.T) {
	repo := newMockAccountRepository()
	svc := newTestService(repo)
	userID := uuid.New()

	account, err := svc.Create(context.Background(), userID, validCreateInput())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if account.UserID != userID {
		t.Fatalf("expected user %s, got %s", userID, account.UserID)
	}

	if account.PasswordEncrypted != "enc:SuperSecretPassword!" {
		t.Fatalf("password must be encrypted, got %q", account.PasswordEncrypted)
	}

	if account.ID == uuid.Nil {
		t.Fatal("expected repository to assign an ID")
	}
}

func TestCreateValidationErrors(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*CreateAccountInput)
		want   error
	}{
		{name: "missing name", mutate: func(in *CreateAccountInput) { in.Name = "  " }, want: ErrNameRequired},
		{name: "name too long", mutate: func(in *CreateAccountInput) { in.Name = string(make([]rune, 101)) }, want: ErrNameTooLong},
		{name: "missing login", mutate: func(in *CreateAccountInput) { in.Login = "" }, want: ErrLoginRequired},
		{name: "missing password", mutate: func(in *CreateAccountInput) { in.Password = "" }, want: ErrPasswordRequired},
		{name: "missing server", mutate: func(in *CreateAccountInput) { in.Server = "" }, want: ErrServerRequired},
		{name: "missing broker", mutate: func(in *CreateAccountInput) { in.Broker = "" }, want: ErrBrokerRequired},
		{name: "invalid account type", mutate: func(in *CreateAccountInput) { in.AccountType = "real" }, want: ErrAccountTypeInvalid},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			svc := newTestService(newMockAccountRepository())
			input := validCreateInput()
			test.mutate(&input)

			_, err := svc.Create(context.Background(), uuid.New(), input)
			if !errors.Is(err, test.want) {
				t.Fatalf("expected %v, got %v", test.want, err)
			}
		})
	}
}

func TestCreateCurrency(t *testing.T) {
	tests := []struct {
		name     string
		currency model.Currency
		want     model.Currency
		wantErr  error
	}{
		{name: "empty defaults to USD", currency: "", want: model.CurrencyUSD},
		{name: "lowercase idr normalized", currency: "idr", want: model.CurrencyIDR},
		{name: "usc accepted", currency: model.CurrencyUSC, want: model.CurrencyUSC},
		{name: "invalid rejected", currency: "EUR", wantErr: ErrCurrencyInvalid},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			svc := newTestService(newMockAccountRepository())
			input := validCreateInput()
			input.Currency = test.currency

			account, err := svc.Create(context.Background(), uuid.New(), input)
			if test.wantErr != nil {
				if !errors.Is(err, test.wantErr) {
					t.Fatalf("expected %v, got %v", test.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}

			if account.Currency != test.want {
				t.Fatalf("expected currency %q, got %q", test.want, account.Currency)
			}
		})
	}
}

func TestUpdateCurrency(t *testing.T) {
	repo := newMockAccountRepository()
	svc := newTestService(repo)
	userID := uuid.New()

	account, err := svc.Create(context.Background(), userID, validCreateInput())
	if err != nil {
		t.Fatalf("create account: %v", err)
	}

	updated, err := svc.Update(context.Background(), userID, account.ID, UpdateAccountInput{
		Name:     account.Name,
		Broker:   account.Broker,
		Currency: model.CurrencyIDR,
	})
	if err != nil {
		t.Fatalf("update account: %v", err)
	}

	if updated.Currency != model.CurrencyIDR {
		t.Fatalf("expected currency IDR, got %q", updated.Currency)
	}

	unchanged, err := svc.Update(context.Background(), userID, account.ID, UpdateAccountInput{
		Name:   account.Name,
		Broker: account.Broker,
	})
	if err != nil {
		t.Fatalf("update account: %v", err)
	}

	if unchanged.Currency != model.CurrencyIDR {
		t.Fatalf("expected currency to stay IDR, got %q", unchanged.Currency)
	}

	if _, err := svc.Update(context.Background(), userID, account.ID, UpdateAccountInput{
		Name:     account.Name,
		Broker:   account.Broker,
		Currency: "EUR",
	}); !errors.Is(err, ErrCurrencyInvalid) {
		t.Fatalf("expected ErrCurrencyInvalid, got %v", err)
	}
}

func TestCreateEncryptionFailure(t *testing.T) {
	repo := newMockAccountRepository()
	svc := NewAccountService(repo, &fakeCipher{
		encryptErr: errors.New("boom"),
	})

	_, err := svc.Create(context.Background(), uuid.New(), validCreateInput())
	if !errors.Is(err, ErrEncryption) {
		t.Fatalf("expected ErrEncryption, got %v", err)
	}
}

func TestGetNotFound(t *testing.T) {
	svc := newTestService(newMockAccountRepository())

	_, err := svc.Get(context.Background(), uuid.New(), uuid.New())
	if !errors.Is(err, ErrAccountNotFound) {
		t.Fatalf("expected ErrAccountNotFound, got %v", err)
	}
}

func TestGetScopedToUser(t *testing.T) {
	repo := newMockAccountRepository()
	svc := newTestService(repo)

	account, err := svc.Create(context.Background(), uuid.New(), validCreateInput())
	if err != nil {
		t.Fatalf("create account: %v", err)
	}

	_, err = svc.Get(context.Background(), uuid.New(), account.ID)
	if !errors.Is(err, ErrAccountNotFound) {
		t.Fatalf("other user must not see account, got %v", err)
	}
}

func TestListOnlyOwnedAccounts(t *testing.T) {
	repo := newMockAccountRepository()
	svc := newTestService(repo)
	owner := uuid.New()

	for i := 0; i < 2; i++ {
		if _, err := svc.Create(context.Background(), owner, validCreateInput()); err != nil {
			t.Fatalf("create account: %v", err)
		}
	}

	if _, err := svc.Create(context.Background(), uuid.New(), validCreateInput()); err != nil {
		t.Fatalf("create other account: %v", err)
	}

	accounts, err := svc.List(context.Background(), owner)
	if err != nil {
		t.Fatalf("list accounts: %v", err)
	}

	if len(accounts) != 2 {
		t.Fatalf("expected 2 accounts, got %d", len(accounts))
	}
}

func TestUpdateKeepsPasswordWhenBlank(t *testing.T) {
	repo := newMockAccountRepository()
	svc := newTestService(repo)
	userID := uuid.New()

	account, err := svc.Create(context.Background(), userID, validCreateInput())
	if err != nil {
		t.Fatalf("create account: %v", err)
	}

	originalSecret := account.PasswordEncrypted

	updated, err := svc.Update(context.Background(), userID, account.ID, UpdateAccountInput{
		Name:   "Renamed",
		Broker: "New Broker",
	})
	if err != nil {
		t.Fatalf("update account: %v", err)
	}

	if updated.Name != "Renamed" || updated.Broker != "New Broker" {
		t.Fatalf("fields not updated: %+v", updated)
	}

	if updated.PasswordEncrypted != originalSecret {
		t.Fatal("password must not change when omitted")
	}
}

func TestUpdateReplacesPassword(t *testing.T) {
	repo := newMockAccountRepository()
	svc := newTestService(repo)
	userID := uuid.New()

	account, err := svc.Create(context.Background(), userID, validCreateInput())
	if err != nil {
		t.Fatalf("create account: %v", err)
	}

	updated, err := svc.Update(context.Background(), userID, account.ID, UpdateAccountInput{
		Name:     account.Name,
		Password: "AnotherPassword!",
		Broker:   account.Broker,
	})
	if err != nil {
		t.Fatalf("update account: %v", err)
	}

	if updated.PasswordEncrypted != "enc:AnotherPassword!" {
		t.Fatalf("expected new encrypted password, got %q", updated.PasswordEncrypted)
	}
}

func TestUpdateNotFound(t *testing.T) {
	svc := newTestService(newMockAccountRepository())

	_, err := svc.Update(context.Background(), uuid.New(), uuid.New(), UpdateAccountInput{
		Name:   "X",
		Broker: "Y",
	})
	if !errors.Is(err, ErrAccountNotFound) {
		t.Fatalf("expected ErrAccountNotFound, got %v", err)
	}
}

func TestDelete(t *testing.T) {
	repo := newMockAccountRepository()
	svc := newTestService(repo)
	userID := uuid.New()

	account, err := svc.Create(context.Background(), userID, validCreateInput())
	if err != nil {
		t.Fatalf("create account: %v", err)
	}

	if err := svc.Delete(context.Background(), userID, account.ID); err != nil {
		t.Fatalf("delete account: %v", err)
	}

	if err := svc.Delete(context.Background(), userID, account.ID); !errors.Is(err, ErrAccountNotFound) {
		t.Fatalf("expected ErrAccountNotFound, got %v", err)
	}
}
