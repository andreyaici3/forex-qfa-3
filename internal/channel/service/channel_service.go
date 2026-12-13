package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/andreyaici3/forex-qfa-3/internal/channel/model"
	"github.com/andreyaici3/forex-qfa-3/internal/channel/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrChannelNotFound = errors.New("channel not found")

	ErrSlugAlreadyExists       = errors.New("channel slug already exists")
	ErrTelegramIDAlreadyExists = errors.New("channel telegram id already exists")

	ErrNameRequired      = errors.New("name is required")
	ErrNameTooLong       = errors.New("name must not exceed 100 characters")
	ErrSlugRequired      = errors.New("slug is required")
	ErrSlugTooLong       = errors.New("slug must not exceed 120 characters")
	ErrSlugInvalid       = errors.New("slug may only contain lowercase letters, numbers and hyphens")
	ErrTelegramIDTooLong = errors.New("telegram_id must not exceed 100 characters")
)

const (
	uniqueViolationCode = "23505"

	channelSlugConstraint       = "channels_slug_unique"
	channelTelegramIDConstraint = "channels_telegram_id_unique"
)

const (
	defaultPageSize = 20
	maxPageSize     = 100
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

type ChannelService struct {
	channelRepository repository.ChannelRepository
}

func NewChannelService(
	channelRepository repository.ChannelRepository,
) *ChannelService {
	return &ChannelService{
		channelRepository: channelRepository,
	}
}

type CreateChannelInput struct {
	Name        string
	Slug        string
	Description *string
	TelegramID  *string
	IsActive    *bool
}

func (s *ChannelService) Create(
	ctx context.Context,
	userID uuid.UUID,
	input CreateChannelInput,
) (*model.Channel, error) {
	name, slug, description, telegramID, err := normalizeChannelFields(
		input.Name,
		input.Slug,
		input.Description,
		input.TelegramID,
	)
	if err != nil {
		return nil, err
	}

	isActive := true
	if input.IsActive != nil {
		isActive = *input.IsActive
	}

	channel := &model.Channel{
		Name:        name,
		Slug:        slug,
		Description: description,
		TelegramID:  telegramID,
		IsActive:    isActive,
		CreatedBy:   userID,
	}

	if err := s.channelRepository.Create(ctx, channel); err != nil {
		if conflict := channelConflict(err); conflict != nil {
			return nil, conflict
		}

		return nil, fmt.Errorf("create channel: %w", err)
	}

	return channel, nil
}

func (s *ChannelService) List(
	ctx context.Context,
	limit, offset int,
) ([]*model.Channel, error) {
	limit, offset = normalizePagination(limit, offset)

	channels, err := s.channelRepository.FindAll(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list channels: %w", err)
	}

	return channels, nil
}

func (s *ChannelService) Get(
	ctx context.Context,
	id uuid.UUID,
) (*model.Channel, error) {
	channel, err := s.channelRepository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get channel: %w", err)
	}

	if channel == nil {
		return nil, ErrChannelNotFound
	}

	return channel, nil
}

type UpdateChannelInput struct {
	Name        string
	Slug        string
	Description *string
	TelegramID  *string
	IsActive    *bool
}

func (s *ChannelService) Update(
	ctx context.Context,
	id uuid.UUID,
	input UpdateChannelInput,
) (*model.Channel, error) {
	channel, err := s.channelRepository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("find channel: %w", err)
	}

	if channel == nil {
		return nil, ErrChannelNotFound
	}

	name, slug, description, telegramID, err := normalizeChannelFields(
		input.Name,
		input.Slug,
		input.Description,
		input.TelegramID,
	)
	if err != nil {
		return nil, err
	}

	channel.Name = name
	channel.Slug = slug
	channel.Description = description
	channel.TelegramID = telegramID

	if input.IsActive != nil {
		channel.IsActive = *input.IsActive
	}

	if err := s.channelRepository.Update(ctx, channel); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrChannelNotFound
		}

		if conflict := channelConflict(err); conflict != nil {
			return nil, conflict
		}

		return nil, fmt.Errorf("update channel: %w", err)
	}

	return channel, nil
}

func (s *ChannelService) Delete(
	ctx context.Context,
	id uuid.UUID,
) error {
	deleted, err := s.channelRepository.Delete(ctx, id)
	if err != nil {
		return fmt.Errorf("delete channel: %w", err)
	}

	if !deleted {
		return ErrChannelNotFound
	}

	return nil
}

func normalizeChannelFields(
	name, slug string,
	description, telegramID *string,
) (string, string, *string, *string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", "", nil, nil, ErrNameRequired
	}

	if utf8.RuneCountInString(name) > 100 {
		return "", "", nil, nil, ErrNameTooLong
	}

	slug = strings.ToLower(strings.TrimSpace(slug))
	if slug == "" {
		return "", "", nil, nil, ErrSlugRequired
	}

	if utf8.RuneCountInString(slug) > 120 {
		return "", "", nil, nil, ErrSlugTooLong
	}

	if !slugPattern.MatchString(slug) {
		return "", "", nil, nil, ErrSlugInvalid
	}

	description = normalizeOptionalText(description)
	telegramID = normalizeOptionalText(telegramID)

	if telegramID != nil && utf8.RuneCountInString(*telegramID) > 100 {
		return "", "", nil, nil, ErrTelegramIDTooLong
	}

	return name, slug, description, telegramID, nil
}

func normalizeOptionalText(value *string) *string {
	if value == nil {
		return nil
	}

	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}

	return &trimmed
}

func normalizePagination(limit, offset int) (int, int) {
	if limit <= 0 {
		limit = defaultPageSize
	}

	if limit > maxPageSize {
		limit = maxPageSize
	}

	if offset < 0 {
		offset = 0
	}

	return limit, offset
}

func channelConflict(err error) error {
	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) || pgErr.Code != uniqueViolationCode {
		return nil
	}

	switch pgErr.ConstraintName {
	case channelSlugConstraint:
		return ErrSlugAlreadyExists
	case channelTelegramIDConstraint:
		return ErrTelegramIDAlreadyExists
	default:
		return nil
	}
}
