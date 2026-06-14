package mongodb

import (
	"fmt"
	"net/url"
)

type Option func(*MongoOption)

// BuildURI возвращает строку подключения к MongoDB.
func URI(uri string) Option {
	return func(mo *MongoOption) {
		mo.uri = uri
	}
}

// BuildURI формирует строку подключения к MongoDB из отдельных полей (Username, Password, Host, Port, DB).
func BuildURI(username, password, host, port, db string) Option {
	return func(mo *MongoOption) {
		mo.uri = fmt.Sprintf(
			"mongodb://%s:%s@%s:%s/%s",
			url.QueryEscape(username), url.QueryEscape(password),
			host, port,
			db,
		)
	}
}

func TimeoutMS(ms int) Option {
	return func(mo *MongoOption) {
		mo.timeoutMS = ms
	}
}

func ConnectTimeoutMS(ms int) Option {
	return func(mo *MongoOption) {
		mo.connectTimeoutMS = ms
	}
}

func MaxPoolSize(size uint64) Option {
	return func(mo *MongoOption) {
		mo.maxPoolSize = size
	}
}

func ReplicaSet(name string) Option {
	return func(mo *MongoOption) {
		mo.replicaSet = name
	}
}

func MaxIdleTimeMS(ms int) Option {
	return func(mo *MongoOption) {
		mo.maxIdleTimeMS = ms
	}
}

func MinPoolSize(size uint64) Option {
	return func(mo *MongoOption) {
		mo.minPoolSize = size
	}
}

func ServerSelectionTimeoutMS(ms int) Option {
	return func(mo *MongoOption) {
		mo.serverSelectionTimeoutMS = ms
	}
}

func HeartbeatFrequencyMS(ms int) Option {
	return func(mo *MongoOption) {
		mo.heartbeatFrequencyMS = ms
	}
}

func TLS(status bool) Option {
	return func(mo *MongoOption) {
		mo.tls = status
	}
}

func W(level string) Option {
	return func(mo *MongoOption) {
		mo.w = level
	}
}

func DirectConnection(status bool) Option {
	return func(mo *MongoOption) {
		mo.directConnection = status
	}
}

func ConnectAttempts(attempt int) Option {
	return func(mo *MongoOption) {
		mo.connectAttempts = attempt
	}
}
