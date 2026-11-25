package postgres

import (
	"strconv"
	"time"
)

const (
	defaultMaxOpenConns    = 20              // максимальное количество открытых соединений в пуле (0 = без лимита)
	defaultMaxIdleConns    = 20              // максимальное количество простаивающих соединений в пуле
	defaultConnMaxLifetime = 5 * time.Minute // максимальное время жизни соединения в пуле
	defaultConnMaxIdleTime = 2 * time.Minute // максимальное время простоя соединения в пуле
	defaultConnAttempts    = 10              // количество попыток подключения
	defaultConnTimeout     = 3 * time.Second // таймаут одной попытки подключения
	defaultRetryBackoff    = 1 * time.Second // интервал между попытками подключения
)

// PostgresOption накапливает параметры подключения и пула.
type PostgresOption struct {
	maxOpenConns    int           // максимальное количество открытых соединений в пуле (0 = без лимита)
	maxIdleConns    int           // максимальное количество простаивающих соединений в пуле
	connMaxLifetime time.Duration // максимальное время жизни соединения в пуле
	connMaxIdleTime time.Duration // максимальное время простоя соединения в пуле
	connAttempts    int           // количество попыток подключения
	connTimeout     time.Duration // таймаут одной попытки подключения
	retryBackoff    time.Duration // интервал между попытками подключения

	dsnParams  map[string]string   // сессионные параметры DSN (sslmode, application_name, ...)
	nameMapper func(string) string // маппинг имён полей структур в колонки
	pingQuery  string              // health-check запрос вместо протокольного ping
	sqlLogging bool                // логирование SQL-запросов (instrumentedsql)
	tracing    bool                // трейсинг SQL-запросов (opentracing)
}

// NewPostgresOption создаёт PostgresOption со значениями по умолчанию.
func NewPostgresOption() *PostgresOption {
	return &PostgresOption{
		maxOpenConns:    defaultMaxOpenConns,
		maxIdleConns:    defaultMaxIdleConns,
		connMaxLifetime: defaultConnMaxLifetime,
		connMaxIdleTime: defaultConnMaxIdleTime,
		connAttempts:    defaultConnAttempts,
		connTimeout:     defaultConnTimeout,
		retryBackoff:    defaultRetryBackoff,
		dsnParams:       make(map[string]string),
		sqlLogging:      true,
		tracing:         true,
	}
}

// Option - функция конфигурирования подключения.
type Option func(*PostgresOption)

// --- Пул соединений ---

// MaxOpenConns - максимальное количество открытых соединений (0 = без лимита).
func MaxOpenConns(size int) Option {
	return func(p *PostgresOption) { p.maxOpenConns = size }
}

// MaxIdleConns - максимальное количество простаивающих соединений в пуле.
// Значения больше MaxOpenConns приводятся к нему в New.
func MaxIdleConns(size int) Option {
	return func(p *PostgresOption) { p.maxIdleConns = size }
}

// ConnMaxLifetime - максимальное время жизни соединения в пуле.
func ConnMaxLifetime(dur time.Duration) Option {
	return func(p *PostgresOption) { p.connMaxLifetime = dur }
}

// ConnMaxIdleTime - максимальное время простоя соединения в пуле.
func ConnMaxIdleTime(dur time.Duration) Option {
	return func(p *PostgresOption) { p.connMaxIdleTime = dur }
}

// --- Повторные попытки ---

// ConnAttempts - количество попыток подключения (значения < 1 приводятся к 1 в New).
func ConnAttempts(attempts int) Option {
	return func(p *PostgresOption) { p.connAttempts = attempts }
}

// ConnTimeout - таймаут одной попытки подключения (ping/health-check).
func ConnTimeout(timeout time.Duration) Option {
	return func(p *PostgresOption) { p.connTimeout = timeout }
}

// RetryBackoff - интервал между попытками подключения
// (ранее для сна ошибочно использовался connTimeout).
func RetryBackoff(d time.Duration) Option {
	return func(p *PostgresOption) { p.retryBackoff = d }
}

// PingQuery - health-check запрос (например, "SELECT 1")
// вместо ping на уровне протокола.
func PingQuery(query string) Option {
	return func(p *PostgresOption) { p.pingQuery = query }
}

// --- Сессионные параметры DSN ---

// dsnParam регистрирует параметр, дописываемый в DSN при подключении.
func dsnParam(key, value string) Option {
	return func(p *PostgresOption) {
		if p.dsnParams == nil {
			p.dsnParams = make(map[string]string)
		}
		p.dsnParams[key] = value
	}
}

// SSLMode - режим защищённости соединения: disable, require, verify-ca, verify-full.
func SSLMode(mode string) Option { return dsnParam("sslmode", mode) }

// ApplicationName - имя приложения, видимое в pg_stat_activity.
func ApplicationName(name string) Option { return dsnParam("application_name", name) }

// StatementTimeout ограничивает время выполнения запросов на стороне сервера.
func StatementTimeout(d time.Duration) Option {
	return dsnParam("statement_timeout", strconv.FormatInt(d.Milliseconds(), 10))
}

// LockTimeout ограничивает время ожидания блокировок на стороне сервера.
func LockTimeout(d time.Duration) Option {
	return dsnParam("lock_timeout", strconv.FormatInt(d.Milliseconds(), 10))
}

// TimeZone - часовая зона сессии (например, "UTC").
func TimeZone(tz string) Option { return dsnParam("timezone", tz) }

// SearchPath - схема поиска (search_path).
func SearchPath(schema string) Option { return dsnParam("search_path", schema) }

// --- sqlx и наблюдаемость ---

// NameMapper задаёт функцию маппинга имён полей структур в имена колонок
// (например, snake_case), избавляя от обязательных тегов `db:"..."`.
func NameMapper(fn func(string) string) Option {
	return func(p *PostgresOption) { p.nameMapper = fn }
}

// SQLLogging включает/выключает логирование SQL-запросов через instrumentedsql.
// Примечание: драйвер регистрируется глобально один раз, поэтому настройка
// фиксируется первым вызовом New, запросившим инструментирование.
func SQLLogging(enable bool) Option {
	return func(p *PostgresOption) { p.sqlLogging = enable }
}

// Tracing включает/выключает трейсинг SQL-запросов через opentracing.
// Примечание: то же ограничение однократной регистрации, что и у SQLLogging.
func Tracing(enable bool) Option {
	return func(p *PostgresOption) { p.tracing = enable }
}
