package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/andreyaici3/forex-qfa-3/internal/metatrader5/model"
	"github.com/andreyaici3/forex-qfa-3/internal/metatrader5/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrAccountNotFound      = errors.New("metatrader account not found")
	ErrAccountAlreadyExists = errors.New("metatrader account already registered")

	ErrNameRequired       = errors.New("name is required")
	ErrNameTooLong        = errors.New("name must not exceed 100 characters")
	ErrLoginRequired      = errors.New("login is required")
	ErrLoginTooLong       = errors.New("login must not exceed 50 characters")
	ErrPasswordRequired   = errors.New("password is required")
	ErrServerRequired     = errors.New("server is required")
	ErrServerTooLong      = errors.New("server must not exceed 150 characters")
	ErrBrokerRequired     = errors.New("broker is required")
	ErrBrokerTooLong      = errors.New("broker must not exceed 100 characters")
	ErrAccountTypeInvalid = errors.New("account type must be either demo or live")
	ErrCurrencyInvalid    = errors.New("currency must be one of USD, IDR, or USC")

	ErrEncryption     = errors.New("cannot encrypt credential")
	ErrLicenseInvalid = errors.New("invalid license expiry")
)

const uniqueViolationCode = "23505"

type SecretCipher interface {
	Encrypt(plaintext string) (string, error)
	Decrypt(encoded string) (string, error)
}

type AccountService struct {
	accountRepository repository.AccountRepository
	cipher            SecretCipher
}

func NewAccountService(
	accountRepository repository.AccountRepository,
	cipher SecretCipher,
) *AccountService {
	return &AccountService{
		accountRepository: accountRepository,
		cipher:            cipher,
	}
}

type CreateAccountInput struct {
	Name        string
	Login       string
	Password    string
	Server      string
	Broker      string
	AccountType model.AccountType
	Currency    model.Currency
}

func (s *AccountService) Create(
	ctx context.Context,
	userID uuid.UUID,
	input CreateAccountInput,
) (*model.Account, error) {
	name := strings.TrimSpace(input.Name)
	login := strings.TrimSpace(input.Login)
	server := strings.TrimSpace(input.Server)
	broker := strings.TrimSpace(input.Broker)

	if name == "" {
		return nil, ErrNameRequired
	}

	if utf8.RuneCountInString(name) > 100 {
		return nil, ErrNameTooLong
	}

	if login == "" {
		return nil, ErrLoginRequired
	}

	if utf8.RuneCountInString(login) > 50 {
		return nil, ErrLoginTooLong
	}

	if input.Password == "" {
		return nil, ErrPasswordRequired
	}

	if server == "" {
		return nil, ErrServerRequired
	}

	if utf8.RuneCountInString(server) > 150 {
		return nil, ErrServerTooLong
	}

	if broker == "" {
		return nil, ErrBrokerRequired
	}

	if utf8.RuneCountInString(broker) > 100 {
		return nil, ErrBrokerTooLong
	}

	if !isValidAccountType(input.AccountType) {
		return nil, ErrAccountTypeInvalid
	}

	currency, err := normalizeCurrency(input.Currency)
	if err != nil {
		return nil, err
	}

	passwordEncrypted, err := s.cipher.Encrypt(input.Password)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrEncryption, err)
	}

	account := &model.Account{
		UserID:            userID,
		Name:              name,
		Login:             login,
		PasswordEncrypted: passwordEncrypted,
		Server:            server,
		Broker:            broker,
		AccountType:       input.AccountType,
		Currency:          currency,
		ExpiresAt:         nil,
	}

	if err := s.accountRepository.Create(ctx, account); err != nil {
		if isDuplicateAccount(err) {
			return nil, ErrAccountAlreadyExists
		}

		return nil, fmt.Errorf("create metatrader account: %w", err)
	}

	enrichAccount(account)

	return account, nil
}

func (s *AccountService) List(
	ctx context.Context,
	userID uuid.UUID,
) ([]*model.Account, error) {
	accounts, err := s.accountRepository.FindAllByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list metatrader accounts: %w", err)
	}

	for _, account := range accounts {
		enrichAccount(account)
	}

	return accounts, nil
}

func (s *AccountService) ListAdmin(
	ctx context.Context,
) ([]*model.Account, error) {
	accounts, err := s.accountRepository.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("list all metatrader accounts: %w", err)
	}

	for _, account := range accounts {
		enrichAccount(account)
	}

	return accounts, nil
}

// OrchestratorAccount returns the account credentials an admin-driven
// orchestrator install needs. Password is decrypted only in memory.
func (s *AccountService) OrchestratorAccount(
	ctx context.Context,
	id uuid.UUID,
) (*model.Account, string, error) {
	account, err := s.accountRepository.FindByIDAnyOwner(ctx, id)
	if err != nil {
		return nil, "", fmt.Errorf("find account: %w", err)
	}
	if account == nil {
		return nil, "", ErrAccountNotFound
	}

	password, err := s.cipher.Decrypt(account.PasswordEncrypted)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %v", ErrEncryption, err)
	}

	return account, password, nil
}

func (s *AccountService) Get(
	ctx context.Context,
	userID uuid.UUID,
	id uuid.UUID,
) (*model.Account, error) {
	account, err := s.accountRepository.FindByID(ctx, userID, id)
	if err != nil {
		return nil, fmt.Errorf("get metatrader account: %w", err)
	}

	if account == nil {
		return nil, ErrAccountNotFound
	}

	enrichAccount(account)

	return account, nil
}

type UpdateAccountInput struct {
	Name     string
	Password string
	Broker   string
	Currency model.Currency
}

func (s *AccountService) Update(
	ctx context.Context,
	userID uuid.UUID,
	id uuid.UUID,
	input UpdateAccountInput,
) (*model.Account, error) {
	account, err := s.accountRepository.FindByID(ctx, userID, id)
	if err != nil {
		return nil, fmt.Errorf("find metatrader account: %w", err)
	}

	if account == nil {
		return nil, ErrAccountNotFound
	}

	name := strings.TrimSpace(input.Name)
	broker := strings.TrimSpace(input.Broker)

	if name == "" {
		return nil, ErrNameRequired
	}

	if utf8.RuneCountInString(name) > 100 {
		return nil, ErrNameTooLong
	}

	if broker == "" {
		return nil, ErrBrokerRequired
	}

	if utf8.RuneCountInString(broker) > 100 {
		return nil, ErrBrokerTooLong
	}

	if input.Password != "" {
		passwordEncrypted, err := s.cipher.Encrypt(input.Password)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrEncryption, err)
		}

		account.PasswordEncrypted = passwordEncrypted
	}

	if strings.TrimSpace(string(input.Currency)) != "" {
		currency, err := normalizeCurrency(input.Currency)
		if err != nil {
			return nil, err
		}

		account.Currency = currency
	}

	account.Name = name
	account.Broker = broker

	if err := s.accountRepository.Update(ctx, account); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrAccountNotFound
		}

		if isDuplicateAccount(err) {
			return nil, ErrAccountAlreadyExists
		}

		return nil, fmt.Errorf("update metatrader account: %w", err)
	}

	enrichAccount(account)

	return account, nil
}

func (s *AccountService) Delete(
	ctx context.Context,
	userID uuid.UUID,
	id uuid.UUID,
) error {
	deleted, err := s.accountRepository.Delete(ctx, userID, id)
	if err != nil {
		return fmt.Errorf("delete metatrader account: %w", err)
	}

	if !deleted {
		return ErrAccountNotFound
	}

	return nil
}

func (s *AccountService) ExtendLicense(ctx context.Context, id uuid.UUID, months int) (*model.Account, error) {
	if months < 1 || months > 120 {
		return nil, fmt.Errorf("%w: months must be between 1 and 120", ErrLicenseInvalid)
	}
	account, err := s.loadAccountAnyOwner(ctx, id)
	if err != nil {
		return nil, err
	}
	base := time.Now().UTC()
	if account.ExpiresAt != nil && account.ExpiresAt.After(base) {
		base = account.ExpiresAt.UTC()
	}
	expires := base.AddDate(0, months, 0)
	account.ExpiresAt = &expires
	return s.saveLicense(ctx, account)
}

func (s *AccountService) ExtendLicenseDays(ctx context.Context, id uuid.UUID, days int) (*model.Account, error) {
	if days < 1 || days > 3650 {
		return nil, fmt.Errorf("%w: days must be between 1 and 3650", ErrLicenseInvalid)
	}
	account, err := s.loadAccountAnyOwner(ctx, id)
	if err != nil {
		return nil, err
	}
	base := time.Now().UTC()
	if account.ExpiresAt != nil && account.ExpiresAt.After(base) {
		base = account.ExpiresAt.UTC()
	}
	expires := base.AddDate(0, 0, days)
	account.ExpiresAt = &expires
	return s.saveLicense(ctx, account)
}

func (s *AccountService) SetLicenseExpiry(ctx context.Context, id uuid.UUID, expires time.Time) (*model.Account, error) {
	if !expires.After(time.Now()) {
		return nil, fmt.Errorf("%w: expires_at must be in the future", ErrLicenseInvalid)
	}
	account, err := s.loadAccountAnyOwner(ctx, id)
	if err != nil {
		return nil, err
	}
	utc := expires.UTC()
	account.ExpiresAt = &utc
	return s.saveLicense(ctx, account)
}

func (s *AccountService) RevokeLicense(ctx context.Context, id uuid.UUID) (*model.Account, error) {
	account, err := s.loadAccountAnyOwner(ctx, id)
	if err != nil {
		return nil, err
	}
	account.ExpiresAt = nil
	return s.saveLicense(ctx, account)
}

func (s *AccountService) loadAccountAnyOwner(ctx context.Context, id uuid.UUID) (*model.Account, error) {
	account, err := s.accountRepository.FindByIDAnyOwner(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("find account: %w", err)
	}
	if account == nil {
		return nil, ErrAccountNotFound
	}
	return account, nil
}

func (s *AccountService) saveLicense(ctx context.Context, account *model.Account) (*model.Account, error) {
	if err := s.accountRepository.Update(ctx, account); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrAccountNotFound
		}
		return nil, fmt.Errorf("save license expiry: %w", err)
	}
	enrichAccount(account)
	return account, nil
}

func enrichAccount(account *model.Account) {
	if account == nil {
		return
	}
	account.IsActive = account.ExpiresAt != nil && account.ExpiresAt.After(time.Now().UTC())
	account.HasMT5Password = account.PasswordEncrypted != ""
}

func isValidAccountType(accountType model.AccountType) bool {
	return accountType == model.AccountTypeDemo ||
		accountType == model.AccountTypeLive
}

func normalizeCurrency(value model.Currency) (model.Currency, error) {
	trimmed := strings.ToUpper(strings.TrimSpace(string(value)))
	if trimmed == "" {
		return model.CurrencyUSD, nil
	}

	switch model.Currency(trimmed) {
	case model.CurrencyUSD, model.CurrencyIDR, model.CurrencyUSC:
		return model.Currency(trimmed), nil
	default:
		return "", ErrCurrencyInvalid
	}
}

func isDuplicateAccount(err error) bool {
	var pgErr *pgconn.PgError

	return errors.As(err, &pgErr) &&
		pgErr.Code == uniqueViolationCode &&
		pgErr.ConstraintName == "metatrader_accounts_server_login_unique"
}
