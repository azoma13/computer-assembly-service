package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/luna-duclos/instrumentedsql"
	"github.com/luna-duclos/instrumentedsql/opentracing"
	"github.com/rs/zerolog"
)

const (
	defaultMaxOpenConns    = 20
	defaultMaxIdleConns    = 20
	defaultConnMaxLifetime = 5 * time.Minute
	defaultConnMaxIdleTime = 2 * time.Minute
	defaultConnAttempts    = 10
	defaultConnTimeout     = 3 * time.Second
)

type Postgres struct {
	maxOpenConns    int
	maxIdleConns    int
	connMaxLifetime time.Duration
	connMaxIdleTime time.Duration
	connAttempts    int
	connTimeout     time.Duration

	DB *sql.DB
}

func New(log *zerolog.Logger, url string, opts ...Option) (*sqlx.DB, error) {
	pg := &Postgres{
		maxOpenConns:    defaultMaxOpenConns,
		maxIdleConns:    defaultMaxIdleConns,
		connMaxLifetime: defaultConnMaxLifetime,
		connMaxIdleTime: defaultConnMaxIdleTime,
		connAttempts:    defaultConnAttempts,
		connTimeout:     defaultConnTimeout,
	}

	for _, option := range opts {
		option(pg)
	}

	// для логирования драйвер
    sql.Register("instrumented-postgres",
        instrumentedsql.WrapDriver(
            &pq.Driver{},
            instrumentedsql.WithLogger(instrumentedsql.LoggerFunc(func(ctx context.Context, msg string, keyvals ...interface{}) {
                evt := log.Info()
                for i := 0; i+1 < len(keyvals); i += 2 {
                    if key, ok := keyvals[i].(string); ok {
                        evt = evt.Interface(key, keyvals[i+1])
                    }
                }
                evt.Msg(msg)
            })),
            instrumentedsql.WithTracer(opentracing.NewTracer(true)),
        ))

	var err error
	for ; pg.connAttempts > 0; pg.connAttempts-- {
		pg.DB, err = sql.Open("instrumented-postgres", url)
		if err == nil {
			break
		}

		log.Error().Int("attempts_left", pg.connAttempts).Msg("Postgres is trying to connect")
		time.Sleep(pg.connTimeout)
	}

	if err != nil {
		return nil, fmt.Errorf("error sql.Open: %w", err)
	}

	db := sqlx.NewDb(pg.DB, "postgres")

	db.SetMaxOpenConns(pg.maxOpenConns)
	db.SetMaxIdleConns(pg.maxIdleConns)
	db.SetConnMaxLifetime(pg.connMaxLifetime)
	db.SetConnMaxIdleTime(pg.connMaxIdleTime)

	return db, nil
}