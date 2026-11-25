package mongodb

import (
	"crypto/tls"
	"net"
	"net/url"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/writeconcern"
)

// Option — функция, применяющая настройки к MongoOption.
type Option func(*MongoOption)

// MongoOption накапливает параметры подключения к MongoDB.
type MongoOption struct {
	uri             string                         // строка подключения к MongoDB (например, "mongodb://user:pass@host:port/db").
	query           url.Values                     // дополнительные параметры подключения, добавляемые в query string URI.
	connectAttempts int                            // количество попыток подключения (значения < 1 приводятся к 1).
	apply           []func(*options.ClientOptions) // сеттеры, применяемые после ApplyURI.
}

// NewMongoOption создаёт экземпляр MongoOption с дефолтными значениями.
func NewMongoOption() *MongoOption {
	return &MongoOption{
		query:           make(url.Values),
		connectAttempts: defaultConnectAttempts,
	}
}

// add добавляет функцию, которая будет применена к ClientOptions после ApplyURI.
func (mo *MongoOption) add(fn func(*options.ClientOptions)) {
	mo.apply = append(mo.apply, fn)
}

// URI задаёт строку подключения к MongoDB (например, "mongodb://user:pass@host:port/db").
// Параметры из URI переопределяют дефолты, но могут быть переопределены явными опциями.
func URI(uri string) Option {
	return func(mo *MongoOption) { mo.uri = uri }
}

// BuildURI формирует строку подключения к MongoDB из отдельных компонентов: username, password, host, port и db.
// Параметры из BuildURI переопределяют дефолты, но могут быть переопределены явными опциями.
func BuildURI(username, password, host, port, db string) Option {
	return func(mo *MongoOption) {
		u := url.URL{
			Scheme: "mongodb",
			User:   url.UserPassword(username, password),
			Host:   net.JoinHostPort(host, port),
			Path:   db,
		}
		mo.uri = u.String()
	}
}

// AuthSource задаёт базу данных для аутентификации (authSource).
// Параметр authSource может быть указан в URI, но явная опция переопределяет его.
func AuthSource(source string) Option {
	return func(mo *MongoOption) { mo.query.Set("authSource", source) }
}

// TimeoutMS задаёт таймаут на все операции с MongoDB, в миллисекундах.
func TimeoutMS(ms int) Option {
	return func(mo *MongoOption) {
		mo.add(func(c *options.ClientOptions) {
			c.SetTimeout(time.Duration(ms) * time.Millisecond)
		})
	}
}

// ConnectTimeoutMS задаёт таймаут на подключение к MongoDB, в миллисекундах.
func ConnectTimeoutMS(ms int) Option {
	return func(mo *MongoOption) {
		mo.add(func(c *options.ClientOptions) {
			c.SetConnectTimeout(time.Duration(ms) * time.Millisecond)
		})
	}
}

// MaxPoolSize - максимальное количество соединений в пуле.
func MaxPoolSize(size uint64) Option {
	return func(mo *MongoOption) {
		mo.add(func(c *options.ClientOptions) { c.SetMaxPoolSize(size) })
	}
}

// MinPoolSize - минимальное количество соединений в пуле.
func MinPoolSize(size uint64) Option {
	return func(mo *MongoOption) {
		mo.add(func(c *options.ClientOptions) { c.SetMinPoolSize(size) })
	}
}

// MaxIdleTimeMS - максимальное время простоя соединения в пуле, в миллисекундах.
func MaxIdleTimeMS(ms int) Option {
	return func(mo *MongoOption) {
		mo.add(func(c *options.ClientOptions) {
			c.SetMaxConnIdleTime(time.Duration(ms) * time.Millisecond)
		})
	}
}

// ReplicaSet - имя набора реплик кластера.
func ReplicaSet(name string) Option {
	return func(mo *MongoOption) {
		mo.add(func(c *options.ClientOptions) { c.SetReplicaSet(name) })
	}
}

// ServerSelectionTimeoutMS - таймаут выбора подходящего сервера, в миллисекундах.
func ServerSelectionTimeoutMS(ms int) Option {
	return func(mo *MongoOption) {
		mo.add(func(c *options.ClientOptions) {
			c.SetServerSelectionTimeout(time.Duration(ms) * time.Millisecond)
		})
	}
}

// HeartbeatFrequencyMS - интервал фоновых проверок серверов, в миллисекундах.
func HeartbeatFrequencyMS(ms int) Option {
	return func(mo *MongoOption) {
		mo.add(func(c *options.ClientOptions) {
			c.SetHeartbeatInterval(time.Duration(ms) * time.Millisecond)
		})
	}
}

// TLS включает или выключает TLS. При включении используется конфигурация
// с минимальной версией TLS 1.2. Переопределяет параметр tls из URI.
func TLS(enable bool) Option {
	return func(mo *MongoOption) {
		mo.add(func(c *options.ClientOptions) {
			if enable {
				c.SetTLSConfig(&tls.Config{MinVersion: tls.VersionTLS12})
				return
			}
			c.SetTLSConfig(nil)
		})
	}
}

// WriteConcern задаёт уровень гарантии записи (например, "majority", "1").
func WriteConcern(level string) Option {
	return func(mo *MongoOption) {
		mo.add(func(c *options.ClientOptions) {
			c.SetWriteConcern(writeconcern.Custom(level))
		})
	}
}

// DirectConnection включает или выключает прямое подключение к одному серверу MongoDB.
func DirectConnection(enable bool) Option {
	return func(mo *MongoOption) {
		mo.add(func(c *options.ClientOptions) { c.SetDirect(enable) })
	}
}

// ConnectAttempts задаёт количество попыток подключения к MongoDB.
// Значения < 1 приводятся к 1. Параметр ConnectAttempts не может быть задан в URI.
func ConnectAttempts(attempt int) Option {
	return func(mo *MongoOption) { mo.connectAttempts = attempt }
}
