package articlequeue

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
	"go.uber.org/zap"

	"tech-notes/internal/core/domain"
	"tech-notes/internal/core/port"
	"tech-notes/utils/errs"
)

const (
	GenerateSubject      = "article.generate"
	SuggestSubject       = "article.suggest"
	SuggestCancelSubject = "article.suggest.cancel.*"
	CancelSubject        = "article.cancel.*"
	ProgressSubject      = "article.progress.*"
	DoneSubject          = "article.done.*"
	ConfigTestSubject    = "article.config.test"

	progressDashboardDurable = "article-progress-dashboard-v2"
	doneDashboardDurable     = "article-done-dashboard-v2"
)

type NATSConfig struct {
	URL      string
	User     string
	Password string
	Stream   string
}

type NATSQueue struct {
	conn   *nats.Conn
	js     nats.JetStreamContext
	stream string
	log    *zap.Logger
	subs   []*nats.Subscription
}

func (q *NATSQueue) Health(ctx context.Context) error {
	if q.conn == nil || !q.conn.IsConnected() {
		return fmt.Errorf("nats is not connected")
	}
	if _, err := q.js.StreamInfo(q.stream, nats.Context(ctx)); err != nil {
		return fmt.Errorf("article stream health check: %w", err)
	}
	return nil
}

func NewNATSQueue(cfg NATSConfig, log *zap.Logger) (*NATSQueue, error) {
	if strings.TrimSpace(cfg.Stream) == "" {
		cfg.Stream = "ARTICLE"
	}
	if log == nil {
		log = zap.NewNop()
	}
	options := []nats.Option{
		nats.Name("tech-notes-article-generator"),
	}
	if cfg.User != "" || cfg.Password != "" {
		options = append(options, nats.UserInfo(cfg.User, cfg.Password))
	}
	conn, err := nats.Connect(cfg.URL, options...)
	if err != nil {
		return nil, fmt.Errorf("connect nats: %w", err)
	}
	js, err := conn.JetStream()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("create jetstream context: %w", err)
	}
	queue := &NATSQueue{conn: conn, js: js, stream: cfg.Stream, log: log}
	if err := queue.ensureStream(); err != nil {
		conn.Close()
		return nil, err
	}
	return queue, nil
}

func (q *NATSQueue) PublishGenerateArticle(ctx context.Context, command domain.GenerateArticleCommand) error {
	payload, err := json.Marshal(command)
	if err != nil {
		return fmt.Errorf("marshal generate article command: %w", err)
	}
	_, err = q.js.Publish(GenerateSubject, payload, nats.Context(ctx))
	if err != nil {
		return fmt.Errorf("publish generate article command: %w", err)
	}
	q.log.Info("published article generation command", zap.String("job_id", command.JobID), zap.String("subject", GenerateSubject))
	return nil
}

func (q *NATSQueue) PublishCancelArticle(ctx context.Context, command domain.CancelArticleCommand) error {
	payload, err := json.Marshal(command)
	if err != nil {
		return fmt.Errorf("marshal cancel article command: %w", err)
	}
	subject := fmt.Sprintf("article.cancel.%s", command.JobID)
	_, err = q.js.Publish(subject, payload, nats.Context(ctx))
	if err != nil {
		return errs.New(http.StatusServiceUnavailable, "article generator cancellation unavailable", err)
	}
	q.log.Info("published article cancellation command", zap.String("job_id", command.JobID), zap.String("subject", subject))
	return nil
}

func (q *NATSQueue) PublishCancelArticleBriefSuggestions(ctx context.Context, command domain.CancelArticleBriefSuggestionsCommand) error {
	payload, err := json.Marshal(command)
	if err != nil {
		return fmt.Errorf("marshal cancel article brief suggestions command: %w", err)
	}
	subject := fmt.Sprintf("article.suggest.cancel.%s", command.RequestID)
	if err := q.conn.Publish(subject, payload); err != nil {
		return errs.New(http.StatusServiceUnavailable, "article generator suggestion cancellation unavailable", err)
	}
	if err := q.conn.FlushWithContext(ctx); err != nil {
		return errs.New(http.StatusServiceUnavailable, "article generator suggestion cancellation unavailable", err)
	}
	q.log.Info("published article suggestion cancellation command", zap.String("request_id", command.RequestID), zap.String("subject", subject))
	return nil
}

func (q *NATSQueue) SuggestArticleBriefs(ctx context.Context, command domain.SuggestArticleBriefsCommand) (*domain.SuggestArticleBriefsResponse, error) {
	payload, err := json.Marshal(command)
	if err != nil {
		return nil, fmt.Errorf("marshal suggest article briefs command: %w", err)
	}
	msg, err := q.conn.RequestWithContext(ctx, SuggestSubject, payload)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, nats.ErrTimeout) {
			return nil, errs.New(http.StatusGatewayTimeout, "article generator suggestions timed out", err)
		}
		if errors.Is(err, nats.ErrNoResponders) {
			return nil, errs.New(http.StatusServiceUnavailable, "article generator suggestions unavailable", err)
		}
		return nil, errs.New(http.StatusServiceUnavailable, "article generator suggestions unavailable", err)
	}
	var response domain.SuggestArticleBriefsResponse
	if err := json.Unmarshal(msg.Data, &response); err != nil {
		return nil, errs.New(http.StatusBadGateway, "article generator returned invalid suggestions", err)
	}
	q.log.Info("received article brief suggestions", zap.String("subject", SuggestSubject), zap.Int("suggestions", len(response.Suggestions)))
	return &response, nil
}

func (q *NATSQueue) TestAIConfig(ctx context.Context, request domain.AIConfigTestRequest, timeout time.Duration) (*domain.AIConfigTestResult, error) {
	payload, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("marshal AI configuration test request: %w", err)
	}
	testCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	msg, err := q.conn.RequestWithContext(testCtx, ConfigTestSubject, payload)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, nats.ErrTimeout) {
			return nil, errs.New(http.StatusGatewayTimeout, "AI configuration test timed out", err)
		}
		if errors.Is(err, nats.ErrNoResponders) {
			return nil, errs.New(http.StatusServiceUnavailable, "AI configuration tester unavailable", err)
		}
		return nil, errs.New(http.StatusServiceUnavailable, "AI configuration test unavailable", err)
	}
	var result domain.AIConfigTestResult
	if err := json.Unmarshal(msg.Data, &result); err != nil {
		return nil, errs.New(http.StatusBadGateway, "AI configuration tester returned an invalid response", err)
	}
	return &result, nil
}

func (q *NATSQueue) StartConsumers(jobSvc port.ArticleJobService) error {
	q.log.Info("starting article generator consumer",
		zap.String("stream", q.stream),
		zap.String("subject", ProgressSubject),
		zap.String("durable", progressDashboardDurable),
		zap.String("deliver_policy", "all"),
	)
	progressSub, err := q.js.Subscribe(ProgressSubject, q.handleProgress(jobSvc), replaySafeConsumerOptions(progressDashboardDurable)...)
	if err != nil {
		return fmt.Errorf("subscribe article progress: %w", err)
	}
	q.log.Info("starting article generator consumer",
		zap.String("stream", q.stream),
		zap.String("subject", DoneSubject),
		zap.String("durable", doneDashboardDurable),
		zap.String("deliver_policy", "all"),
	)
	doneSub, err := q.js.Subscribe(DoneSubject, q.handleDone(jobSvc), replaySafeConsumerOptions(doneDashboardDurable)...)
	if err != nil {
		_ = progressSub.Unsubscribe()
		return fmt.Errorf("subscribe article done: %w", err)
	}
	q.subs = append(q.subs, progressSub, doneSub)
	return nil
}

func replaySafeConsumerOptions(durable string) []nats.SubOpt {
	return []nats.SubOpt{
		nats.Durable(durable),
		nats.ManualAck(),
		nats.DeliverAll(),
	}
}

func (q *NATSQueue) Close() {
	for _, sub := range q.subs {
		_ = sub.Drain()
	}
	if q.conn != nil {
		q.conn.Drain()
		q.conn.Close()
	}
}

func (q *NATSQueue) ensureStream() error {
	subjects := []string{GenerateSubject, CancelSubject, ProgressSubject, DoneSubject}
	info, err := q.js.StreamInfo(q.stream)
	if err == nil && info != nil {
		if !hasAllSubjects(info.Config.Subjects, subjects) {
			cfg := info.Config
			cfg.Subjects = mergeSubjects(cfg.Subjects, subjects)
			if _, err := q.js.UpdateStream(&cfg); err != nil {
				return fmt.Errorf("update stream %s subjects: %w", q.stream, err)
			}
		}
		return nil
	}
	if err != nil && err != nats.ErrStreamNotFound {
		return fmt.Errorf("find stream %s: %w", q.stream, err)
	}
	_, err = q.js.AddStream(&nats.StreamConfig{
		Name:     q.stream,
		Subjects: subjects,
		Storage:  nats.FileStorage,
	})
	if err != nil {
		return fmt.Errorf("create stream %s: %w", q.stream, err)
	}
	return nil
}

func hasAllSubjects(existing, required []string) bool {
	seen := make(map[string]struct{}, len(existing))
	for _, subject := range existing {
		seen[subject] = struct{}{}
	}
	for _, subject := range required {
		if _, ok := seen[subject]; !ok {
			return false
		}
	}
	return true
}

func mergeSubjects(existing, required []string) []string {
	seen := make(map[string]struct{}, len(existing)+len(required))
	merged := make([]string, 0, len(existing)+len(required))
	for _, subject := range append(existing, required...) {
		if _, ok := seen[subject]; ok {
			continue
		}
		seen[subject] = struct{}{}
		merged = append(merged, subject)
	}
	return merged
}

func (q *NATSQueue) handleProgress(jobSvc port.ArticleJobService) nats.MsgHandler {
	return func(msg *nats.Msg) {
		payload := json.RawMessage(append([]byte(nil), msg.Data...))
		var event domain.ArticleProgressEvent
		if err := json.Unmarshal(payload, &event); err != nil {
			q.recordInvalid(jobSvc, msg.Subject, payload, "", err)
			_ = msg.Ack()
			return
		}
		if err := jobSvc.HandleProgress(context.Background(), msg.Subject, payload, event); err != nil {
			q.log.Warn("failed to handle article progress event", zap.String("job_id", event.JobID), zap.Error(err))
			_ = msg.Nak()
			return
		}
		q.log.Info("handled article progress event", zap.String("job_id", event.JobID), zap.String("subject", msg.Subject), zap.Int("pct", event.Pct))
		_ = msg.Ack()
	}
}

func (q *NATSQueue) handleDone(jobSvc port.ArticleJobService) nats.MsgHandler {
	return func(msg *nats.Msg) {
		payload := json.RawMessage(append([]byte(nil), msg.Data...))
		var event domain.ArticleDoneEvent
		if err := json.Unmarshal(payload, &event); err != nil {
			q.recordInvalid(jobSvc, msg.Subject, payload, "", err)
			_ = msg.Ack()
			return
		}
		if err := jobSvc.HandleDone(context.Background(), msg.Subject, payload, event); err != nil {
			q.log.Warn("failed to handle article done event", zap.String("job_id", event.JobID), zap.Error(err))
			_ = msg.Nak()
			return
		}
		q.log.Info("handled article done event", zap.String("job_id", event.JobID), zap.String("subject", msg.Subject), zap.String("status", event.Status))
		_ = msg.Ack()
	}
}

func (q *NATSQueue) recordInvalid(jobSvc port.ArticleJobService, subject string, payload json.RawMessage, jobID string, err error) {
	if recordErr := jobSvc.RecordInvalidEvent(context.Background(), subject, payload, jobID, err.Error()); recordErr != nil {
		q.log.Warn("failed to record invalid article generator event", zap.String("subject", subject), zap.Error(recordErr))
	}
}
