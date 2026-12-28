package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/andreyaici3/forex-qfa-3/internal/signal/model"
	"github.com/andreyaici3/forex-qfa-3/internal/signal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var (
	ErrInvalidInput            = errors.New("invalid signal payload")
	ErrSignalNotFound          = errors.New("signal not found")
	ErrActiveSignalNotFound    = errors.New("active signal not found")
	ErrSignalDirectionMismatch = errors.New("hit_tp direction does not match the active signal")
)

var (
	unsignedNumberPattern = regexp.MustCompile(`\d+(?:[.,]\d+)?`)
	signedNumberPattern   = regexp.MustCompile(`[+-]?\d+(?:[.,]\d+)?`)
)

type IngestInput struct {
	Symbol     string
	ChatID     string
	Direction  string
	Zone       string
	TakeProfit string
	HitTP      string
	TPIndex    string
	RawPayload json.RawMessage
}

type IngestResult struct {
	Action         string             `json:"action"`
	Signal         *model.Signal      `json:"signal"`
	PreviousSignal *model.Signal      `json:"previous_signal,omitempty"`
	Hit            *model.SignalTPHit `json:"hit,omitempty"`
}

type ExecutionHook interface {
	OnSignalEntry(ctx context.Context, signal *model.Signal, previous *model.Signal, action string) error
	OnSignalTPHit(ctx context.Context, signal *model.Signal, hit *model.SignalTPHit) error
}

type SignalService struct {
	signalRepository repository.SignalRepository
	executionHook    ExecutionHook
}

func NewSignalService(signalRepository repository.SignalRepository) *SignalService {
	return &SignalService{signalRepository: signalRepository}
}

func (s *SignalService) SetExecutionHook(hook ExecutionHook) {
	s.executionHook = hook
}

func (s *SignalService) notifyEntry(ctx context.Context, signal *model.Signal, previous *model.Signal, action string) {
	if s.executionHook == nil || signal == nil {
		return
	}
	if err := s.executionHook.OnSignalEntry(ctx, signal, previous, action); err != nil {
		slog.Default().Warn("signal entry execution hook failed", "signal_id", signal.ID, "error", err)
	}
}

func (s *SignalService) Ingest(
	ctx context.Context,
	input IngestInput,
) (*IngestResult, error) {
	if strings.TrimSpace(input.HitTP) != "" {
		return s.ingestTPHit(ctx, input)
	}

	return s.ingestEntry(ctx, input)
}

func (s *SignalService) ingestEntry(
	ctx context.Context,
	input IngestInput,
) (*IngestResult, error) {
	symbol, chatID, err := normalizeIdentity(input.Symbol, input.ChatID)
	if err != nil {
		return nil, err
	}

	direction, err := normalizeDirection(input.Direction)
	if err != nil {
		return nil, err
	}

	zone := strings.TrimSpace(input.Zone)
	if zone == "" {
		return nil, fmt.Errorf("%w: zone is required", ErrInvalidInput)
	}

	zoneNumbers := parseUnsignedNumbers(zone)
	if len(zoneNumbers) == 0 {
		return nil, fmt.Errorf("%w: zone must contain at least one price", ErrInvalidInput)
	}

	zoneLow, zoneHigh := zoneNumbers[0], zoneNumbers[0]
	for _, value := range zoneNumbers[1:] {
		if value < zoneLow {
			zoneLow = value
		}
		if value > zoneHigh {
			zoneHigh = value
		}
	}

	takeProfit := strings.TrimSpace(input.TakeProfit)
	if takeProfit == "" {
		return nil, fmt.Errorf("%w: take_profit is required", ErrInvalidInput)
	}

	targets := parseUnsignedNumbers(takeProfit)
	if len(targets) == 0 {
		return nil, fmt.Errorf("%w: take_profit must contain at least one target price", ErrInvalidInput)
	}

	rawPayload := normalizeRaw(input.RawPayload)

	active, err := s.signalRepository.FindActive(ctx, chatID, symbol)
	if err != nil {
		return nil, fmt.Errorf("find active signal: %w", err)
	}

	if active != nil && active.Direction == direction {
		active.Zone = zone
		active.ZoneLow = &zoneLow
		active.ZoneHigh = &zoneHigh
		active.TakeProfit = takeProfit
		active.TakeProfitTargets = targets
		active.RawPayload = rawPayload

		if err := s.signalRepository.UpdateEntry(ctx, active); err != nil {
			return nil, fmt.Errorf("update active signal: %w", err)
		}

		s.notifyEntry(ctx, active, nil, "entry_updated")
		return &IngestResult{
			Action: "entry_updated",
			Signal: active,
		}, nil
	}

	now := time.Now().UTC()
	next := &model.Signal{
		ID:                uuid.New(),
		Symbol:            symbol,
		ChatID:            chatID,
		Direction:         direction,
		Zone:              zone,
		ZoneLow:           &zoneLow,
		ZoneHigh:          &zoneHigh,
		TakeProfit:        takeProfit,
		TakeProfitTargets: targets,
		HitTPCount:        0,
		TotalPips:         0,
		Status:            model.StatusActive,
		RawPayload:        rawPayload,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	if active != nil {
		reason := "opposite"
		previous := active
		previous.Status = model.StatusClosed
		previous.CloseReason = &reason
		previous.ClosedBySignalID = &next.ID
		previous.ClosedAt = &now

		if err := s.signalRepository.CloseAndCreate(ctx, previous, next); err != nil {
			return nil, fmt.Errorf("close previous signal and create new entry: %w", err)
		}

		s.notifyEntry(ctx, next, previous, "opposite_closed_and_entry_created")
		return &IngestResult{
			Action:         "opposite_closed_and_entry_created",
			Signal:         next,
			PreviousSignal: previous,
		}, nil
	}

	if err := s.signalRepository.Create(ctx, next); err != nil {
		return nil, fmt.Errorf("create signal entry: %w", err)
	}

	s.notifyEntry(ctx, next, nil, "entry_created")
	return &IngestResult{
		Action: "entry_created",
		Signal: next,
	}, nil
}

func (s *SignalService) ingestTPHit(
	ctx context.Context,
	input IngestInput,
) (*IngestResult, error) {
	symbol, chatID, err := normalizeIdentity(input.Symbol, input.ChatID)
	if err != nil {
		return nil, err
	}

	direction, err := normalizeDirection(input.Direction)
	if err != nil {
		return nil, err
	}

	hitTP := strings.TrimSpace(input.HitTP)
	if hitTP == "" {
		return nil, fmt.Errorf("%w: hit_tp is required", ErrInvalidInput)
	}

	pipsValue, ok := parseSignedNumber(hitTP)
	if !ok {
		return nil, fmt.Errorf("%w: hit_tp must contain a numeric pips value", ErrInvalidInput)
	}

	var tpIndex *int
	if rawIndex := strings.TrimSpace(input.TPIndex); rawIndex != "" {
		parsedIndex, err := strconv.Atoi(rawIndex)
		if err != nil || parsedIndex < 1 {
			return nil, fmt.Errorf("%w: tp_index must be a positive integer", ErrInvalidInput)
		}
		tpIndex = &parsedIndex
	}

	active, err := s.signalRepository.FindActive(ctx, chatID, symbol)
	if err != nil {
		return nil, fmt.Errorf("find active signal: %w", err)
	}
	if active == nil {
		return nil, ErrActiveSignalNotFound
	}

	if active.Direction != direction {
		return nil, fmt.Errorf(
			"%w: active signal is %s, hit_tp is %s",
			ErrSignalDirectionMismatch,
			active.Direction,
			direction,
		)
	}

	hit, duplicate, err := s.signalRepository.RecordTPHit(
		ctx,
		active.ID,
		direction,
		tpIndex,
		hitTP,
		&pipsValue,
		normalizeRaw(input.RawPayload),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrActiveSignalNotFound
		}

		return nil, fmt.Errorf("record TP hit: %w", err)
	}

	updated, err := s.signalRepository.FindByID(ctx, active.ID)
	if err != nil {
		return nil, fmt.Errorf("reload signal after TP hit: %w", err)
	}
	if updated == nil {
		return nil, ErrActiveSignalNotFound
	}

	action := "tp_hit_recorded"
	if duplicate {
		action = "tp_hit_duplicate"
	}
	if !duplicate && s.executionHook != nil {
		if herr := s.executionHook.OnSignalTPHit(ctx, updated, hit); herr != nil {
			slog.Default().Warn("signal tp hit execution hook failed", "signal_id", updated.ID, "error", herr)
		}
	}

	return &IngestResult{
		Action: action,
		Signal: updated,
		Hit:    hit,
	}, nil
}

func (s *SignalService) List(
	ctx context.Context,
	status string,
	symbol string,
	chatID string,
	limit int,
) ([]*model.Signal, error) {
	status = strings.ToLower(strings.TrimSpace(status))
	if status != "" && status != string(model.StatusActive) && status != string(model.StatusClosed) {
		return nil, fmt.Errorf("%w: status must be active or closed", ErrInvalidInput)
	}

	if limit <= 0 {
		limit = 100
	}
	if limit > 500 {
		limit = 500
	}

	return s.signalRepository.List(ctx, repository.ListFilter{
		Status: status,
		Symbol: strings.ToUpper(strings.TrimSpace(symbol)),
		ChatID: strings.TrimSpace(chatID),
		Limit:  limit,
	})
}

func (s *SignalService) Get(
	ctx context.Context,
	id uuid.UUID,
) (*model.Signal, []*model.SignalTPHit, error) {
	signal, err := s.signalRepository.FindByID(ctx, id)
	if err != nil {
		return nil, nil, fmt.Errorf("get signal: %w", err)
	}
	if signal == nil {
		return nil, nil, ErrSignalNotFound
	}

	hits, err := s.signalRepository.ListHits(ctx, id)
	if err != nil {
		return nil, nil, fmt.Errorf("list signal TP hits: %w", err)
	}

	return signal, hits, nil
}

func normalizeIdentity(symbol string, chatID string) (string, string, error) {
	symbol = strings.ToUpper(strings.TrimSpace(symbol))
	if symbol == "" {
		return "", "", fmt.Errorf("%w: symbol is required", ErrInvalidInput)
	}
	if len(symbol) > 50 {
		return "", "", fmt.Errorf("%w: symbol must not exceed 50 characters", ErrInvalidInput)
	}

	chatID = strings.TrimSpace(chatID)
	if chatID == "" {
		return "", "", fmt.Errorf("%w: chat_id is required", ErrInvalidInput)
	}
	if len(chatID) > 100 {
		return "", "", fmt.Errorf("%w: chat_id must not exceed 100 characters", ErrInvalidInput)
	}

	return symbol, chatID, nil
}

func normalizeDirection(raw string) (model.Direction, error) {
	direction := strings.ToLower(strings.TrimSpace(raw))
	switch direction {
	case "buy", "long":
		return model.DirectionBuy, nil
	case "sell", "short":
		return model.DirectionSell, nil
	default:
		return "", fmt.Errorf("%w: direction must be buy/sell/long/short", ErrInvalidInput)
	}
}

func parseUnsignedNumbers(text string) []float64 {
	matches := unsignedNumberPattern.FindAllString(text, -1)
	values := make([]float64, 0, len(matches))

	for _, match := range matches {
		value, err := strconv.ParseFloat(strings.ReplaceAll(match, ",", "."), 64)
		if err != nil {
			continue
		}
		values = append(values, value)
	}

	return values
}

func parseSignedNumber(text string) (float64, bool) {
	match := signedNumberPattern.FindString(text)
	if match == "" {
		return 0, false
	}

	value, err := strconv.ParseFloat(strings.ReplaceAll(match, ",", "."), 64)
	if err != nil {
		return 0, false
	}

	return value, true
}

func normalizeRaw(raw []byte) json.RawMessage {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return json.RawMessage("{}")
	}

	return json.RawMessage(trimmed)
}
