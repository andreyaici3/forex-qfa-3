package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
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

	ErrEncryption = errors.New("cannot encrypt credential")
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

	return accounts, nil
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
