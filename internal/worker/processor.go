package worker

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"math"
	"math/rand/v2"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/plantops/plantops/db/generated"
	"github.com/plantops/plantops/internal/platform/resilience"
)

type Processor struct {
	queries    *generated.Queries
	logger     *slog.Logger
	webhookURL string
	httpClient *http.Client
	cb         *resilience.CircuitBreaker
	pollEvery  time.Duration
	batchSize  int32
}

func NewProcessor(q *generated.Queries, logger *slog.Logger, webhookURL string) *Processor {
	return &Processor{
		queries:    q,
		logger:     logger,
		webhookURL: webhookURL,
		httpClient: &http.Client{Timeout: 5 * time.Second},
		cb:         resilience.NewCircuitBreaker(5, 30*time.Second),
		pollEvery:  2 * time.Second,
		batchSize:  20,
	}
}

func (p *Processor) Run(ctx context.Context) error {
	p.logger.Info("outbox worker started",
		slog.Duration("poll_interval", p.pollEvery),
		slog.Bool("webhook_enabled", p.webhookURL != ""),
	)

	ticker := time.NewTicker(p.pollEvery)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			p.logger.Info("outbox worker shutting down")
			return nil
		case <-ticker.C:
			if err := p.ProcessBatch(ctx); err != nil {
				p.logger.Error("failed processing outbox batch", slog.String("error", err.Error()))
			}
		}
	}
}

func (p *Processor) ProcessBatch(ctx context.Context) error {
	events, err := p.queries.ClaimPendingOutboxEvents(ctx, p.batchSize)
	if err != nil {
		return fmt.Errorf("claiming outbox events: %w", err)
	}

	for _, ev := range events {
		if err := p.deliver(ctx, ev); err != nil {
			nextAttempt := time.Now().Add(CalculateBackoff(int(ev.Attempts)))
			_ = p.queries.MarkOutboxEventRetry(ctx, generated.MarkOutboxEventRetryParams{
				ID:            ev.ID,
				NextAttemptAt: pgtype.Timestamptz{Time: nextAttempt, Valid: true},
				LastError:     err.Error(),
			})
			p.logger.Warn("outbox delivery failed, scheduled retry or DLQ",
				slog.String("event_id", uuid.UUID(ev.ID.Bytes).String()),
				slog.String("event_type", ev.EventType),
				slog.Int("attempt", int(ev.Attempts)+1),
				slog.Int("max_attempts", int(ev.MaxAttempts)),
				slog.String("error", err.Error()),
			)
			continue
		}

		if err := p.queries.MarkOutboxEventCompleted(ctx, ev.ID); err != nil {
			p.logger.Error("failed marking outbox event completed",
				slog.String("event_id", uuid.UUID(ev.ID.Bytes).String()),
				slog.String("error", err.Error()),
			)
		}
	}

	return nil
}

func (p *Processor) deliver(ctx context.Context, ev generated.OutboxEvent) error {
	eventID := uuid.UUID(ev.ID.Bytes).String()
	if p.webhookURL == "" {
		p.logger.Info("outbox event processed (no WEBHOOK_URL configured)",
			slog.String("event_id", eventID),
			slog.String("event_type", ev.EventType),
			slog.String("aggregate_type", ev.AggregateType),
		)
		return nil
	}

	return p.cb.Execute(func() error {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.webhookURL, bytes.NewReader(ev.Payload))
		if err != nil {
			return fmt.Errorf("creating webhook request: %w", err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-PlantOps-Event-ID", eventID)
		req.Header.Set("X-PlantOps-Event-Type", ev.EventType)

		resp, err := p.httpClient.Do(req)
		if err != nil {
			return fmt.Errorf("sending webhook: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode >= 300 {
			return fmt.Errorf("webhook returned non-2xx status: %d", resp.StatusCode)
		}
		return nil
	})
}

// CalculateBackoff computes exponential backoff with up to 25% jitter (capped at 15 minutes).
func CalculateBackoff(attempts int) time.Duration {
	base := 5 * time.Second
	mult := math.Pow(2, float64(attempts))
	delay := time.Duration(float64(base) * mult)
	if delay > 15*time.Minute {
		delay = 15 * time.Minute
	}
	jitter := time.Duration(rand.Float64() * 0.25 * float64(delay))
	return delay + jitter
}
