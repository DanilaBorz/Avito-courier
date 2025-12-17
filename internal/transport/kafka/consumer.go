package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/IBM/sarama"
	"go.uber.org/zap"

	"service-courier/internal/service"
)

//go:generate mockery --name=OrderEventsUsecase --dir=../../service --output=./mocks --outpkg=mocks --filename=MockOrderEventsUsecase.go --structname=MockOrderEventsUsecase
//go:generate mockery --name=ConsumerGroupSession --srcpkg=github.com/IBM/sarama --output=./mocks --outpkg=mocks --filename=MockConsumerGroupSession.go --structname=MockConsumerGroupSession
//go:generate mockery --name=ConsumerGroupClaim --srcpkg=github.com/IBM/sarama --output=./mocks --outpkg=mocks --filename=MockConsumerGroupClaim.go --structname=MockConsumerGroupClaim
//go:generate mockery --name=ConsumerGroup --srcpkg=github.com/IBM/sarama --output=./mocks --outpkg=mocks --filename=MockConsumerGroup.go --structname=MockConsumerGroup

type Config struct {
	Brokers []string
	Topic   string
	GroupID string
}

var newConsumerGroupFunc = sarama.NewConsumerGroup

type Consumer struct {
	cfg     Config
	group   sarama.ConsumerGroup
	usecase service.OrderEventsUsecase
	closed  atomic.Bool
	logger  *zap.Logger
}

func NewConsumer(cfg Config, uc service.OrderEventsUsecase, logger *zap.Logger) (*Consumer, error) {
	scfg := sarama.NewConfig()
	scfg.Version = sarama.V3_3_0_0
	scfg.Consumer.Group.Rebalance.Strategy = sarama.NewBalanceStrategyRoundRobin()
	scfg.Consumer.Offsets.Initial = sarama.OffsetOldest
	scfg.Consumer.Return.Errors = true

	group, err := newConsumerGroupFunc(cfg.Brokers, cfg.GroupID, scfg)
	if err != nil {
		return nil, fmt.Errorf("new consumer group: %w", err)
	}

	return &Consumer{
		cfg:     cfg,
		group:   group,
		usecase: uc,
		logger:  logger,
	}, nil
}

func (c *Consumer) Close() error {
	if c.closed.CompareAndSwap(false, true) {
		return c.group.Close()
	}
	return nil
}

func (c *Consumer) Run(ctx context.Context) error {
	h := &handler{
		uc:     c.usecase,
		logger: c.logger,
	}

	go func() {
		for err := range c.group.Errors() {
			c.logger.Error("sarama internal error", zap.Error(err))
		}
	}()

	for {
		if ctx.Err() != nil {
			return nil
		}

		if err := c.group.Consume(ctx, []string{c.cfg.Topic}, h); err != nil {
			c.logger.Error("consumer loop failed", zap.Error(err))
			time.Sleep(300 * time.Millisecond)
		}
	}
}

type handler struct {
	uc     service.OrderEventsUsecase
	logger *zap.Logger
}

func (h *handler) Setup(_ sarama.ConsumerGroupSession) error   { return nil }
func (h *handler) Cleanup(_ sarama.ConsumerGroupSession) error { return nil }

func (h *handler) ConsumeClaim(sess sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for msg := range claim.Messages() {
		err := func() error {
			defer func() {
				if r := recover(); r != nil {
					h.logger.Error("consumer panic",
						zap.Any("panic", r),
						zap.String("topic", msg.Topic),
						zap.Int32("partition", msg.Partition),
						zap.Int64("offset", msg.Offset),
					)
					sess.MarkMessage(msg, "panic")
				}
			}()

			var e service.OrderEvent
			if err := json.Unmarshal(msg.Value, &e); err != nil {
				h.logger.Warn("consumer skipped bad json",
					zap.Error(err),
					zap.String("topic", msg.Topic),
					zap.Int64("offset", msg.Offset),
					zap.ByteString("raw_value", msg.Value),
				)
				sess.MarkMessage(msg, "bad json")
				return nil
			}

			if err := h.uc.Handle(sess.Context(), e); err != nil {
				h.logger.Error("handle message failed",
					zap.Error(err),
					zap.String("order_id", e.OrderID),
					zap.Int64("offset", msg.Offset),
				)
				return fmt.Errorf("handle failed: %w", err)
			}

			sess.MarkMessage(msg, "ok")
			return nil
		}()

		if err != nil {
			return err
		}
	}
	return nil
}
