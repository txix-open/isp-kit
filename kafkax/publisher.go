package kafkax

import (
	"context"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/plugin/kprom"
	"github.com/txix-open/isp-kit/metrics"
	"github.com/txix-open/isp-kit/metrics/kafka_metrics"

	"github.com/txix-open/isp-kit/errors"
	"github.com/txix-open/isp-kit/kafkax/publisher"
	"github.com/txix-open/isp-kit/log"
)

const (
	defaultWriteTimeoutSec       = 10
	defaultDeliveryTimeoutSec    = 25
	defaultMaxMsgSizeMb          = 64
	defaultBatchSizePerPartition = 10
	defaultBatchTimeoutMs        = 500
	defaultDialTimeoutSec        = 5
)

// PublisherConfig holds configuration for a Kafka publisher.
type PublisherConfig struct {
	Addresses                  []string `validate:"required" schema:"Список адресов брокеров для отправки сообщений"`
	Topic                      string   `validate:"required" schema:"Топик для отправки сообщений описывается здесь либо в каждом сообщении"`
	MaxMsgSizeMbPerPartition   int32    `schema:"Максимальный размер сообщений в Мб, по умолчанию 64 Мб"`
	BatchSizePerPartition      int      `schema:"Количество буферизованных сообщений в пакетной отправке, по умолчанию 10"`
	BatchTimeoutPerPartitionMs *int     `schema:"Периодичность записи батчей в кафку в мс, по умолчанию 500 мс"`
	WriteTimeoutSec            *int     `schema:"Таймаут ответа брокера на один produce-запрос, по умолчанию 10 секунд"`
	DeliveryTimeoutSec         *int     `schema:"Максимальное время жизни записи от постановки в очередь до подтверждения, по умолчанию 25 секунд"`
	RequiredAckLevel           int      `schema:"Количество подтверждений реплик разделов для получения ответа на запрос отправки сообщения"`
	Auth                       *Auth    `schema:"Параметры аутентификации"`
	TLS                        *TLS     `schema:"Данные для установки TLS-соединения"`
	DialTimeoutMs              *int     `schema:"Таймаут установки соединения, по умолчанию 5 секунд"`
	MetricPublisherId          *string  `schema:"Идентификатор паблишера в метриках, при отсутствии метрики не отправляются"`
}

// GetRequiredAckLevel returns the required acknowledgment level for message
// production. Returns LeaderAck() for level 1, AllISRAcks() for level -1,
// and NoAck() for all other values.
func (p PublisherConfig) GetRequiredAckLevel() kgo.Acks {
	switch p.RequiredAckLevel {
	case 1:
		return kgo.LeaderAck()
	case -1:
		return kgo.AllISRAcks()
	}

	return kgo.NoAck()
}

// GetWriteTimeout returns the write timeout duration. Returns 10 seconds by
// default if not configured.
func (p PublisherConfig) GetWriteTimeout() time.Duration {
	if p.WriteTimeoutSec == nil {
		return time.Duration(defaultWriteTimeoutSec) * time.Second
	}
	return time.Duration(*p.WriteTimeoutSec) * time.Second
}

// GetDeliveryTimeout returns the delivery timeout duration. Returns 25 seconds
// by default if not configured. Must be bigger than WriteTimeoutSec +
// GetBatchTimeoutPerPartition (linger).
func (p PublisherConfig) GetDeliveryTimeout() time.Duration {
	if p.DeliveryTimeoutSec == nil {
		return time.Duration(defaultDeliveryTimeoutSec) * time.Second
	}
	return time.Duration(*p.DeliveryTimeoutSec) * time.Second
}

// GetMaxMessageSizePerPartition returns the maximum message size per partition
// in bytes. Returns 64MB by default if not configured or set to a non-positive
// value.
func (p PublisherConfig) GetMaxMessageSizePerPartition() int32 {
	if p.MaxMsgSizeMbPerPartition <= 0 {
		return defaultMaxMsgSizeMb
	}
	return p.MaxMsgSizeMbPerPartition
}

// GetBatchSizePerPartition returns the batch size per partition. Returns 10
// by default if not configured or set to a non-positive value.
func (p PublisherConfig) GetBatchSizePerPartition() int {
	if p.BatchSizePerPartition <= 0 {
		return defaultBatchSizePerPartition
	}
	return p.BatchSizePerPartition
}

// GetBatchTimeoutPerPartition returns the batch timeout duration per partition.
// Returns 500ms by default if not configured.
func (p PublisherConfig) GetBatchTimeoutPerPartition() time.Duration {
	if p.BatchTimeoutPerPartitionMs == nil {
		return time.Duration(defaultBatchTimeoutMs) * time.Millisecond
	}
	return time.Duration(*p.BatchTimeoutPerPartitionMs) * time.Millisecond
}

// GetDialTimeout returns the dial timeout duration. Returns 5 seconds by
// default if not configured.
func (p PublisherConfig) GetDialTimeout() time.Duration {
	if p.DialTimeoutMs == nil {
		return time.Duration(defaultDialTimeoutSec) * time.Second
	}
	return time.Duration(*p.DialTimeoutMs) * time.Millisecond
}

// DefaultPublisher creates a new publisher with default configuration, including
// built-in metrics and request ID middlewares. Additional middlewares can be
// provided via restMiddlewares.
func (p PublisherConfig) DefaultPublisher(
	logCtx context.Context,
	logger log.Logger,
	restMiddlewares ...publisher.Middleware,
) *publisher.Publisher {
	authMechanism := AuthTypePlain
	if p.Auth != nil && p.Auth.Mechanism != nil {
		authMechanism = *p.Auth.Mechanism
	}

	saslMechanism, err := setupSASLMechanism(authMechanism, p.Auth)
	if err != nil {
		logger.Error(logCtx, errors.WithMessage(err, "failed to setup sasl mechanism"))
	}

	tls, err := setupTLS(p.TLS)
	if err != nil {
		logger.Error(logCtx, errors.WithMessage(err, "failed to setup tls"))
	}

	opts := []kgo.Opt{
		kgo.SeedBrokers(p.Addresses...),
		kgo.ProduceRequestTimeout(p.GetWriteTimeout()),
		kgo.RecordDeliveryTimeout(p.GetDeliveryTimeout()),
		kgo.DisableIdempotentWrite(),
		kgo.RequiredAcks(p.GetRequiredAckLevel()),
		kgo.ProducerBatchMaxBytes(p.GetMaxMessageSizePerPartition() * bytesInMb),
		kgo.MaxBufferedRecords(p.GetBatchSizePerPartition()),
		kgo.ProducerLinger(p.GetBatchTimeoutPerPartition()),
		kgo.DialTimeout(p.GetDialTimeout()),
		kgo.DialTLSConfig(tls),
		kgo.WithLogger(NewLogger(logCtx, "kafka publisher", kgo.LogLevelError, logger)),
	}

	if saslMechanism != nil {
		opts = append(opts, kgo.SASL(saslMechanism))
	}

	middlewares := []publisher.Middleware{
		PublisherMetrics(kafka_metrics.NewPublisherStorage(metrics.DefaultRegistry)),
		PublisherRequestId(),
	}
	middlewares = append(middlewares, restMiddlewares...)

	if p.MetricPublisherId != nil {
		defaultRegistry := metrics.DefaultRegistry
		labels := prometheus.Labels{
			"publisher_id": *p.MetricPublisherId,
		}
		publisherMetrics := kprom.NewMetrics(
			"kafka_publisher",
			kprom.Registry(defaultRegistry),
			kprom.WithStaticLabel(labels),
		)
		opts = append(opts, kgo.WithHooks(publisherMetrics))
	}

	client, err := kgo.NewClient(opts...)
	if err != nil {
		logger.Error(logCtx, errors.WithMessage(err, "create kafka client"))
	}

	err = client.Ping(logCtx)
	if err != nil {
		logger.Error(logCtx, errors.WithMessage(err, "ping kafka client"))
	}

	pub := publisher.New(
		client,
		p.Topic,
		publisher.WithMiddlewares(middlewares...),
	)

	return pub
}
