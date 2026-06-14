package mongodb

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/rs/zerolog"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/writeconcern"
)

const (
	defaultMaxPoolSize      = 20
	defaultConnectTimeoutMS = 5000
	defaultConnectAttempts  = 3
)

// MongoOption структура параметров, которые можно задать при подключении по URL + дополнительно можно указать количество попыток подключения.
type MongoOption struct {
	uri                      string // Указывает uri для mongo.
	timeoutMS                int    // Указывает количество миллисекунд, в течение которых может выполняться одна операция на стороне клиента, прежде чем будет возвращена ошибка о превышении времени ожидания.
	connectTimeoutMS         int    // Указывает время в миллисекундах, в течение которого будет предприниматься попытка подключения до истечения срока ожидания.
	maxPoolSize              uint64 // Указывает максимальное количество подключений, которое может быть в пуле подключений в определенный момент времени.
	replicaSet               string // Указывает имя набора реплик для кластера. Все узлы в наборе реплик должны иметь одинаковое имя набора реплик, иначе клиент не будет считать их частью набора.
	maxIdleTimeMS            int    // Указывает максимальное время, в течение которого соединение может оставаться неактивным в пуле соединений, прежде чем оно будет удалено и закрыто.
	minPoolSize              uint64 // Указывает минимальное количество соединений, которые драйвер поддерживает в одном пуле соединений.
	serverSelectionTimeoutMS int    // Указывает количество миллисекунд, в течение которых необходимо ждать, чтобы найти доступный сервер, подходящий для выполнения операции.
	heartbeatFrequencyMS     int    // Указывает количество миллисекунд, в течение которых следует ожидать между периодическими проверками фонового сервера
	tls                      bool   // Указывает, следует ли устанавливать соединение по протоколу Transport Layer Security (TLS) с экземпляром.
	w                        string // Указывает уровень защиты при записи.
	directConnection         bool   // Указывает, следует ли принудительно отправлять все операции на хост, указанный в URI подключения.

	connectAttempts int // Указывает количество попыток подключения.
}

// Mongo структура для базы данных mongodb.
type Mongo struct {
	client *mongo.Client
}

// New функция подключения к mongodb серверу.
func New(log *zerolog.Logger, opts ...Option) (*Mongo, error) {
	mg := &MongoOption{
		uri:                      "",
		timeoutMS:                0,
		connectTimeoutMS:         defaultConnectTimeoutMS,
		maxPoolSize:              defaultMaxPoolSize,
		replicaSet:               "",
		maxIdleTimeMS:            0,
		minPoolSize:              0,
		serverSelectionTimeoutMS: 30000,
		heartbeatFrequencyMS:     10000,
		tls:                      false,
		w:                        "",
		directConnection:         false,

		connectAttempts: defaultConnectAttempts,
	}

	for _, option := range opts {
		option(mg)
	}

	if mg.uri == "" {
		return nil, errors.New("mongodb URI is required")
	}

	clientOpts := options.Client().
		ApplyURI(mg.uri).
		SetTimeout(time.Duration(mg.timeoutMS) * time.Millisecond).
		SetConnectTimeout(time.Duration(mg.connectTimeoutMS) * time.Millisecond).
		SetMaxPoolSize(mg.maxPoolSize).
		SetReplicaSet(mg.replicaSet).
		SetMaxConnIdleTime(time.Duration(mg.maxIdleTimeMS) * time.Millisecond).
		SetMinPoolSize(mg.minPoolSize).
		SetServerSelectionTimeout(time.Duration(mg.serverSelectionTimeoutMS) * time.Millisecond).
		SetHeartbeatInterval(time.Duration(mg.heartbeatFrequencyMS) * time.Millisecond).
		SetDirect(mg.directConnection)

	if mg.w != "" {
		clientOpts = clientOpts.SetWriteConcern(writeconcern.Custom(mg.w))
	}

	log.Info().Msg("Connecting to MongoDB with URI...")
	var err error
	for ; mg.connectAttempts > 0; mg.connectAttempts-- {
		var client *mongo.Client
		client, err = mongo.Connect(clientOpts)

		if err == nil {
			pingCtx, pingCancel := context.WithTimeout(context.Background(), 2*time.Second)
			err = client.Ping(pingCtx, nil)
			pingCancel()
			if err == nil {
				log.Info().Msg("Successfully connected to MongoDB")
				return &Mongo{client: client}, nil
			}
			if err := client.Disconnect(context.Background()); err != nil {
				log.Error().Msg("Failed to disconnect from MongoDB")
			}
		}

		log.Info().Msg(fmt.Sprintf("MongoDB is trying to connect, attempts left: %d", mg.connectAttempts))
		time.Sleep(time.Duration(mg.connectTimeoutMS) * time.Millisecond)
	}

	return nil, fmt.Errorf("failed to create connect MongoDB: %w", err)
}

// Client возвращает *mongo.Client со структуры Mongo.
func (m *Mongo) Client() *mongo.Client { return m.client }

// Disconnect
func (m *Mongo) Disconnect(ctx context.Context) error {
	if m.client != nil {
		return m.client.Disconnect(ctx)
	}
	return nil
}
