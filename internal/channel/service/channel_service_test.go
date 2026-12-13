package service

import (
	"context"
	"errors"
	"testing"

	"github.com/andreyaici3/forex-qfa-3/internal/channel/model"
	"github.com/google/uuid"
)

type mockChannelRepository struct {
	channels  map[uuid.UUID]*model.Channel
	createErr error
	updateErr error
	deleteErr error
}

func newMockChannelRepository() *mockChannelRepository {
	return &mockChannelRepository{
		channels: make(map[uuid.UUID]*model.Channel),
	}
}

func (r *mockChannelRepository) Create(
	ctx context.Context,
	channel *model.Channel,
) error {
	if r.createErr != nil {
		return r.createErr
	}

	channel.ID = uuid.New()
	r.channels[channel.ID] = channel

	return nil
}

func (r *mockChannelRepository) FindByID(
	ctx context.Context,
	id uuid.UUID,
) (*model.Channel, error) {
	return r.channels[id], nil
}

func (r *mockChannelRepository) FindAll(
	ctx context.Context,
	limit, offset int,
) ([]*model.Channel, error) {
	result := make([]*model.Channel, 0)

	for _, channel := range r.channels {
		result = append(result, channel)
	}

	return result, nil
}

func (r *mockChannelRepository) Update(
	ctx context.Context,
	channel *model.Channel,
) error {
	if r.updateErr != nil {
		return r.updateErr
	}

	r.channels[channel.ID] = channel

	return nil
}

func (r *mockChannelRepository) Delete(
	ctx context.Context,
	id uuid.UUID,
) (bool, error) {
	if r.deleteErr != nil {
		return false, r.deleteErr
	}

	if _, exists := r.channels[id]; !exists {
		return false, nil
	}

	delete(r.channels, id)

	return true, nil
}

func validCreateChannelInput() CreateChannelInput {
	description := "Signals for majors"
	telegramID := "@forex_qfa"

	return CreateChannelInput{
		Name:        "Forex Signals",
		Slug:        "forex-signals",
		Description: &description,
		TelegramID:  &telegramID,
	}
}

func newTestChannelService(repo *mockChannelRepository) *ChannelService {
	return NewChannelService(repo)
}

func TestCreateChannelSuccess(t *testing.T) {
	svc := newTestChannelService(newMockChannelRepository())
	userID := uuid.New()

	channel, err := svc.Create(context.Background(), userID, validCreateChannelInput())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if channel.CreatedBy != userID {
		t.Fatalf("expected creator %s, got %s", userID, channel.CreatedBy)
	}

	if !channel.IsActive {
		t.Fatal("channel must be active by default")
	}

	if channel.ID == uuid.Nil {
		t.Fatal("expected repository to assign an ID")
	}
}

func TestCreateChannelDefaultsAndNormalization(t *testing.T) {
	svc := newTestChannelService(newMockChannelRepository())

	blank := "   "
	channel, err := svc.Create(context.Background(), uuid.New(), CreateChannelInput{
		Name:        "  Padded Name  ",
		Slug:        "  FOREX-Signals  ",
		Description: &blank,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if channel.Name != "Padded Name" {
		t.Fatalf("expected trimmed name, got %q", channel.Name)
	}

	if channel.Slug != "forex-signals" {
		t.Fatalf("expected lowercase slug, got %q", channel.Slug)
	}

	if channel.Description != nil {
		t.Fatal("blank description must be stored as null")
	}
}

func TestCreateChannelValidationErrors(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*CreateChannelInput)
		want   error
	}{
		{name: "missing name", mutate: func(in *CreateChannelInput) { in.Name = "  " }, want: ErrNameRequired},
		{name: "name too long", mutate: func(in *CreateChannelInput) { in.Name = string(make([]rune, 101)) }, want: ErrNameTooLong},
		{name: "missing slug", mutate: func(in *CreateChannelInput) { in.Slug = "" }, want: ErrSlugRequired},
		{name: "invalid slug", mutate: func(in *CreateChannelInput) { in.Slug = "Not A Slug!" }, want: ErrSlugInvalid},
		{name: "telegram id too long", mutate: func(in *CreateChannelInput) {
			long := string(make([]rune, 101))
			in.TelegramID = &long
		}, want: ErrTelegramIDTooLong},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			svc := newTestChannelService(newMockChannelRepository())
			input := validCreateChannelInput()
			test.mutate(&input)

			_, err := svc.Create(context.Background(), uuid.New(), input)
			if !errors.Is(err, test.want) {
				t.Fatalf("expected %v, got %v", test.want, err)
			}
		})
	}
}

func TestGetChannelNotFound(t *testing.T) {
	svc := newTestChannelService(newMockChannelRepository())

	_, err := svc.Get(context.Background(), uuid.New())
	if !errors.Is(err, ErrChannelNotFound) {
		t.Fatalf("expected ErrChannelNotFound, got %v", err)
	}
}

func TestUpdateChannel(t *testing.T) {
	repo := newMockChannelRepository()
	svc := newTestChannelService(repo)

	channel, err := svc.Create(context.Background(), uuid.New(), validCreateChannelInput())
	if err != nil {
		t.Fatalf("create channel: %v", err)
	}

	inactive := false

	updated, err := svc.Update(context.Background(), channel.ID, UpdateChannelInput{
		Name:     "Renamed Channel",
		Slug:     "renamed-channel",
		IsActive: &inactive,
	})
	if err != nil {
		t.Fatalf("update channel: %v", err)
	}

	if updated.Name != "Renamed Channel" || updated.Slug != "renamed-channel" {
		t.Fatalf("fields not updated: %+v", updated)
	}

	if updated.IsActive {
		t.Fatal("expected channel to be inactive")
	}

	if updated.Description != nil || updated.TelegramID != nil {
		t.Fatal("omitted optional fields must be cleared")
	}
}

func TestUpdateChannelNotFound(t *testing.T) {
	svc := newTestChannelService(newMockChannelRepository())

	_, err := svc.Update(context.Background(), uuid.New(), UpdateChannelInput{
		Name: "X",
		Slug: "x",
	})
	if !errors.Is(err, ErrChannelNotFound) {
		t.Fatalf("expected ErrChannelNotFound, got %v", err)
	}
}

func TestDeleteChannel(t *testing.T) {
	repo := newMockChannelRepository()
	svc := newTestChannelService(repo)

	channel, err := svc.Create(context.Background(), uuid.New(), validCreateChannelInput())
	if err != nil {
		t.Fatalf("create channel: %v", err)
	}

	if err := svc.Delete(context.Background(), channel.ID); err != nil {
		t.Fatalf("delete channel: %v", err)
	}

	if err := svc.Delete(context.Background(), channel.ID); !errors.Is(err, ErrChannelNotFound) {
		t.Fatalf("expected ErrChannelNotFound, got %v", err)
	}
}

func TestListChannelNormalizesPagination(t *testing.T) {
	repo := newMockChannelRepository()
	svc := newTestChannelService(repo)

	channels, err := svc.List(context.Background(), -1, -5)
	if err != nil {
		t.Fatalf("list channels: %v", err)
	}

	if channels == nil {
		t.Fatal("expected non-nil slice")
	}
}
