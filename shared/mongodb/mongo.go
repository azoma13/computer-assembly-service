package mongodb

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/rs/zerolog"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	defaultMaxPoolSize              = 20
	defaultConnectTimeoutMS         = 5000
	defaultServerSelectionTimeoutMS = 30000
	defaultHeartbeatFrequencyMS     = 10000
	defaultConnectAttempts          = 3

	defaultPingTimeout       = 2 * time.Second
	defaultDisconnectTimeout = 5 * time.Second
	defaultRetryBackoff      = 1 * time.Second
	maxRetryBackoff          = 10 * time.Second
)

// Mongo - обёртка над клиентом MongoDB.
type Mongo struct {
	client *mongo.Client
}

// New создаёт и возвращает новый экземпляр Mongo, подключённый к MongoDB.
// Параметры подключения задаются через URI и опции MongoOption.
// Если подключение не удалось, возвращается ошибка.
func New(ctx context.Context, log *zerolog.Logger, opts ...Option) (*Mongo, error) {
	mg := NewMongoOption()
	for _, option := range opts {
		option(mg)
	}

	if mg.uri == "" {
		return nil, errors.New("mongodb: URI is required")
	}
	if mg.connectAttempts < 1 {
		mg.connectAttempts = 1
	}

	uri, err := mergeURIQuery(mg.uri, mg.query)
	if err != nil {
		return nil, err
	}

	// Дефолты выставляются ДО ApplyURI, чтобы URI мог их переопределить.
	clientOpts := options.Client().
		SetConnectTimeout(defaultConnectTimeoutMS * time.Millisecond).
		SetMaxPoolSize(defaultMaxPoolSize).
		SetServerSelectionTimeout(defaultServerSelectionTimeoutMS * time.Millisecond).
		SetHeartbeatInterval(defaultHeartbeatFrequencyMS * time.Millisecond).
		ApplyURI(uri)

	// Явные опции применяются ПОСЛЕ URI и переопределяют его параметры.
	for _, apply := range mg.apply {
		apply(clientOpts)
	}

	log.Info().Msg("Connecting to MongoDB...")

	var lastErr error
	for attempt := 1; attempt <= mg.connectAttempts; attempt++ {
		var client *mongo.Client
		client, lastErr = mongo.Connect(clientOpts)
		if lastErr == nil {
			pingCtx, pingCancel := context.WithTimeout(ctx, defaultPingTimeout)
			lastErr = client.Ping(pingCtx, nil)
			pingCancel()
			if lastErr == nil {
				log.Info().Msg("Successfully connected to MongoDB")
				return &Mongo{client: client}, nil
			}
			// неуспешный клиент обязательно закрываем (иначе текут горутины/соединения)
			disCtx, disCancel := context.WithTimeout(ctx, defaultDisconnectTimeout)
			if disErr := client.Disconnect(disCtx); disErr != nil {
				log.Warn().Err(disErr).Msg("mongodb: failed to disconnect after unsuccessful attempt")
			}
			disCancel()
		}

		log.Warn().Err(lastErr).
			Int("attempt", attempt).
			Int("attempts_left", mg.connectAttempts-attempt).
			Msg("mongodb: connect attempt failed")

		if attempt < mg.connectAttempts {
			select {
			case <-ctx.Done():
				return nil, fmt.Errorf("mongodb: connect canceled: %w", ctx.Err())
			case <-time.After(retryBackoff(attempt)):
			}
		}
	}

	return nil, fmt.Errorf("mongodb: failed to connect after %d attempts: %w", mg.connectAttempts, lastErr)
}

// mergeURIQuery объединяет строку подключения к MongoDB с дополнительными параметрами query.
// Параметры из query переопределяют параметры из URI.
func mergeURIQuery(uri string, query url.Values) (string, error) {
	if len(query) == 0 {
		return uri, nil
	}
	u, err := url.Parse(uri)
	if err != nil {
		return "", fmt.Errorf("mongodb: invalid URI: %w", err)
	}
	q := u.Query()
	for key, values := range query {
		for _, v := range values {
			q.Set(key, v)
		}
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// retryBackoff возвращает задержку перед повторной попыткой подключения к MongoDB.
// Задержка растёт экспоненциально с каждой неудачной попыткой, но не превышает maxRetryBackoff.
func retryBackoff(attempt int) time.Duration {
	d := defaultRetryBackoff
	for i := 1; i < attempt && d < maxRetryBackoff; i++ {
		d *= 2
	}
	if d > maxRetryBackoff {
		d = maxRetryBackoff
	}
	return d
}

// Client возвращает клиент MongoDB.
func (m *Mongo) Client() *mongo.Client { return m.client }

// Database возвращает объект базы данных MongoDB с указанным именем.
func (m *Mongo) Database(name string) *mongo.Database { return m.client.Database(name) }

// Ping проверяет соединение с MongoDB, отправляя ping.
// Возвращает nil, если соединение успешно, либо ошибку в противном случае.
func (m *Mongo) Ping(ctx context.Context) error { return m.client.Ping(ctx, nil) }

// Disconnect закрывает соединение с MongoDB.
// Если клиент уже закрыт или nil, возвращается nil.
func (m *Mongo) Disconnect(ctx context.Context) error {
	if m == nil || m.client == nil {
		return nil
	}
	return m.client.Disconnect(ctx)
}
