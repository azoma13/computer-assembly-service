package postgres

import "time"

type Option func(*Postgres)

func MaxOpenConns(size int) Option {
	return func(p *Postgres) {
		p.maxOpenConns = size
	}
}

func MaxIdleConns(size int) Option {
	return func(p *Postgres) {
		p.maxIdleConns = size
	}
}

func ConnMaxLifetime(dur time.Duration) Option {
	return func(p *Postgres) {
		p.connMaxLifetime = dur
	}
}

func ConnMaxIdleTime(dur time.Duration) Option {
	return func(p *Postgres) {
		p.connMaxIdleTime = dur
	}
}

func ConnAttempts(attempts int) Option {
	return func(p *Postgres) {
		p.connAttempts = attempts
	}
}

func ConnTimeout(timeout time.Duration) Option {
	return func(p *Postgres) {
		p.connTimeout = timeout
	}
}