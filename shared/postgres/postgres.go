package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/luna-duclos/instrumentedsql"
	"github.com/luna-duclos/instrumentedsql/opentracing"
	"github.com/rs/zerolog"
)

const (
	instrumentedDriverName = "instrumented-postgres" // имя драйвера instrumentedsql для PostgreSQL
	plainDriverName        = "postgres"              // имя обычного драйвера PostgreSQL (lib/pq)
)

var registerOnce sync.Once // защита от повторной регистрации драйвера instrumentedsql

// New создаёт и возвращает новый экземпляр sqlx.DB, подключённый к PostgreSQL.
// Параметры подключения задаются через DSN и опции PostgresOption.
// Если включено логирование или трассировка, драйвер instrumentedsql регистрируется один раз.
func New(ctx context.Context, log *zerolog.Logger, dsn string, opts ...Option) (*sqlx.DB, error) {
	pg := NewPostgresOption()
	for _, option := range opts {
		option(pg)
	}

	if pg.connAttempts < 1 {
		pg.connAttempts = 1
	}
	if pg.retryBackoff <= 0 {
		pg.retryBackoff = defaultRetryBackoff
	}
	if pg.maxOpenConns > 0 && pg.maxIdleConns > pg.maxOpenConns {
		pg.maxIdleConns = pg.maxOpenConns
	}

	dsn, err := appendDSNParams(dsn, pg.dsnParams)
	if err != nil {
		return nil, err
	}

	db, err := sql.Open(registerDriver(log, pg), dsn)
	if err != nil {
		return nil, fmt.Errorf("postgres: sql.Open: %w", err)
	}

	db.SetMaxOpenConns(pg.maxOpenConns)
	db.SetMaxIdleConns(pg.maxIdleConns)
	db.SetConnMaxLifetime(pg.connMaxLifetime)
	db.SetConnMaxIdleTime(pg.connMaxIdleTime)

	sqlxDB := sqlx.NewDb(db, plainDriverName)
	if pg.nameMapper != nil {
		sqlxDB.MapperFunc(pg.nameMapper)
	}

	var lastErr error
	for attempt := 1; attempt <= pg.connAttempts; attempt++ {
		pingCtx, cancel := context.WithTimeout(ctx, pg.connTimeout)
		if pg.pingQuery != "" {
			_, lastErr = db.ExecContext(pingCtx, pg.pingQuery)
		} else {
			lastErr = db.PingContext(pingCtx)
		}
		cancel()
		if lastErr == nil {
			log.Info().Msg("postgres: successfully connected")
			return sqlxDB, nil
		}

		log.Error().Err(lastErr).
			Int("attempt", attempt).
			Int("attempts_left", pg.connAttempts-attempt).
			Msg("postgres: connect attempt failed")

		if attempt < pg.connAttempts {
			select {
			case <-ctx.Done():
				_ = db.Close()
				return nil, fmt.Errorf("postgres: connect canceled: %w", ctx.Err())
			case <-time.After(pg.retryBackoff):
			}
		}
	}

	_ = db.Close()
	return nil, fmt.Errorf("postgres: failed to connect after %d attempts: %w", pg.connAttempts, lastErr)
}

// registerDriver регистрирует драйвер instrumentedsql для PostgreSQL, если включено логирование или трассировка.
// Возвращает имя драйвера, которое следует использовать в sql.Open.
func registerDriver(log *zerolog.Logger, pg *PostgresOption) string {
	if !pg.sqlLogging && !pg.tracing {
		return plainDriverName
	}

	registerOnce.Do(func() {
		var wrapOpts []instrumentedsql.Opt
		if pg.sqlLogging {
			// TODO: Исключите SQL-аргументы из логов и трассировок по умолчанию.
			wrapOpts = append(wrapOpts, instrumentedsql.WithLogger(instrumentedsql.LoggerFunc(
				func(ctx context.Context, msg string, keyvals ...interface{}) {
					evt := log.Debug()
					for i := 0; i+1 < len(keyvals); i += 2 {
						if key, ok := keyvals[i].(string); ok {
							evt = evt.Interface(key, keyvals[i+1])
						}
					}
					evt.Msg(msg)
				},
			)))
		}
		if pg.tracing {
			wrapOpts = append(wrapOpts, instrumentedsql.WithTracer(opentracing.NewTracer(true)))
		}
		sql.Register(instrumentedDriverName, instrumentedsql.WrapDriver(&pq.Driver{}, wrapOpts...))
	})

	return instrumentedDriverName
}

// appendDSNParams добавляет параметры к DSN PostgreSQL.
// Поддерживаются два формата DSN: URL-формат и key=value формат.
// Для URL-формата параметры добавляются в query string.
// Для key=value формата параметры добавляются через пробел в конце строки.
func appendDSNParams(dsn string, params map[string]string) (string, error) {
	if len(params) == 0 {
		return dsn, nil
	}

	keys := make([]string, 0, len(params))
	for key := range params {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	// URL-формат.
	if u, err := url.Parse(dsn); err == nil && (u.Scheme == "postgres" || u.Scheme == "postgresql") {
		q := u.Query()
		for _, key := range keys {
			q.Set(key, params[key])
		}
		u.RawQuery = q.Encode()
		return u.String(), nil
	}

	// key=value формат.
	pairs := make([]string, 0, len(keys))
	for _, key := range keys {
		pairs = append(pairs, key+"="+quoteDSNValue(params[key]))
	}
	return dsn + " " + strings.Join(pairs, " "), nil
}

// quoteDSNValue экранирует значение по правилам lib/pq для key=value формата.
func quoteDSNValue(value string) string {
	if value != "" && !strings.ContainsAny(value, " \t'\\") {
		return value
	}
	return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(value) + "'"
}
