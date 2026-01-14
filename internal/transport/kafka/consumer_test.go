package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/IBM/sarama"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"service-courier/internal/service"
	"service-courier/internal/transport/kafka/mocks"
)

type nopLogger struct{}

func (n *nopLogger) Debug(msg string, args ...any) {}
func (n *nopLogger) Info(msg string, args ...any)  {}
func (n *nopLogger) Warn(msg string, args ...any)  {}
func (n *nopLogger) Error(msg string, args ...any) {}

func TestHandler_Lifecycle(t *testing.T) {
	h := &handler{}
	assert.NoError(t, h.Setup(nil))
	assert.NoError(t, h.Cleanup(nil))
}

func TestHandler_ConsumeClaim_Success(t *testing.T) {
	uc := mocks.NewMockOrderEventsUsecase(t)
	sess := mocks.NewMockConsumerGroupSession(t)
	claim := mocks.NewMockConsumerGroupClaim(t)

	h := &handler{uc: uc, logger: &nopLogger{}}

	event := service.OrderEvent{OrderID: "1", Status: "created"}
	bytes, _ := json.Marshal(event)
	msg := &sarama.ConsumerMessage{
		Topic:     "orders",
		Partition: 0,
		Offset:    1,
		Value:     bytes,
	}

	msgs := make(chan *sarama.ConsumerMessage, 1)
	msgs <- msg
	close(msgs)

	claim.On("Messages").Return((<-chan *sarama.ConsumerMessage)(msgs))
	sess.On("Context").Return(context.Background())
	uc.On("Handle", mock.Anything, event).Return(nil)
	sess.On("MarkMessage", msg, "ok").Return()

	err := h.ConsumeClaim(sess, claim)
	assert.NoError(t, err)
}

func TestHandler_ConsumeClaim_JsonError(t *testing.T) {
	uc := mocks.NewMockOrderEventsUsecase(t)
	sess := mocks.NewMockConsumerGroupSession(t)
	claim := mocks.NewMockConsumerGroupClaim(t)

	h := &handler{uc: uc, logger: &nopLogger{}}

	msg := &sarama.ConsumerMessage{
		Value: []byte("invalid json"),
	}

	msgs := make(chan *sarama.ConsumerMessage, 1)
	msgs <- msg
	close(msgs)

	claim.On("Messages").Return((<-chan *sarama.ConsumerMessage)(msgs))
	sess.On("MarkMessage", msg, "bad json").Return()

	err := h.ConsumeClaim(sess, claim)
	assert.NoError(t, err)
}

func TestHandler_ConsumeClaim_HandleError(t *testing.T) {
	uc := mocks.NewMockOrderEventsUsecase(t)
	sess := mocks.NewMockConsumerGroupSession(t)
	claim := mocks.NewMockConsumerGroupClaim(t)

	h := &handler{uc: uc, logger: &nopLogger{}}

	event := service.OrderEvent{OrderID: "1"}
	bytes, _ := json.Marshal(event)
	msg := &sarama.ConsumerMessage{Value: bytes}

	msgs := make(chan *sarama.ConsumerMessage, 1)
	msgs <- msg
	close(msgs)

	claim.On("Messages").Return((<-chan *sarama.ConsumerMessage)(msgs))
	sess.On("Context").Return(context.Background())
	uc.On("Handle", mock.Anything, event).Return(errors.New("db error"))

	err := h.ConsumeClaim(sess, claim)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "handle ")
}

func TestHandler_ConsumeClaim_Panic(t *testing.T) {
	uc := mocks.NewMockOrderEventsUsecase(t)
	sess := mocks.NewMockConsumerGroupSession(t)
	claim := mocks.NewMockConsumerGroupClaim(t)

	h := &handler{uc: uc, logger: &nopLogger{}}

	event := service.OrderEvent{OrderID: "panic"}
	bytes, _ := json.Marshal(event)
	msg := &sarama.ConsumerMessage{Value: bytes}

	msgs := make(chan *sarama.ConsumerMessage, 1)
	msgs <- msg
	close(msgs)

	claim.On("Messages").Return((<-chan *sarama.ConsumerMessage)(msgs))
	sess.On("Context").Return(context.Background())

	uc.On("Handle", mock.Anything, event).Run(func(args mock.Arguments) {
		panic("boom")
	}).Return(nil)

	sess.On("MarkMessage", msg, "panic").Return()

	err := h.ConsumeClaim(sess, claim)
	assert.NoError(t, err)
}

func TestConsumer_Close(t *testing.T) {
	mockGroup := mocks.NewMockConsumerGroup(t)

	mockGroup.On("Close").Return(nil).Once()

	c := &Consumer{group: mockGroup}

	err := c.Close()
	assert.NoError(t, err)

	err = c.Close()
	assert.NoError(t, err)
}

func TestConsumer_Run(t *testing.T) {
	errChan := make(chan error)

	mockGroup := mocks.NewMockConsumerGroup(t)

	mockGroup.On("Errors").Return((<-chan error)(errChan))

	mockGroup.On("Consume", mock.Anything, []string{"test-topic"}, mock.Anything).
		Return(nil).
		Run(func(args mock.Arguments) {
		})

	c := &Consumer{
		cfg: Config{
			Topic: "test-topic",
		},
		group:  mockGroup,
		logger: &nopLogger{},
	}

	ctx, cancel := context.WithCancel(context.Background())

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		_ = c.Run(ctx)
	}()

	go func() {
		errChan <- errors.New("kafka internal error")
	}()

	time.Sleep(50 * time.Millisecond)
	cancel()

	wg.Wait()
}

func TestNewConsumer_Success(t *testing.T) {
	origFunc := newConsumerGroupFunc
	defer func() { newConsumerGroupFunc = origFunc }()

	mockGroup := mocks.NewMockConsumerGroup(t)

	newConsumerGroupFunc = func(addrs []string, groupID string, config *sarama.Config) (sarama.ConsumerGroup, error) {
		return mockGroup, nil
	}

	uc := mocks.NewMockOrderEventsUsecase(t)
	cfg := Config{Brokers: []string{"localhost:9092"}, GroupID: "g1", Topic: "t1"}

	c, err := NewConsumer(cfg, uc, &nopLogger{})

	assert.NoError(t, err)
	assert.NotNil(t, c)
	assert.Equal(t, mockGroup, c.group)
}

func TestNewConsumer_Error(t *testing.T) {
	origFunc := newConsumerGroupFunc
	defer func() { newConsumerGroupFunc = origFunc }()

	newConsumerGroupFunc = func(addrs []string, groupID string, config *sarama.Config) (sarama.ConsumerGroup, error) {
		return nil, errors.New("connection refused")
	}

	uc := mocks.NewMockOrderEventsUsecase(t)
	cfg := Config{Brokers: []string{"localhost:9092"}}

	c, err := NewConsumer(cfg, uc, &nopLogger{})

	assert.Error(t, err)
	assert.Nil(t, c)
	assert.Contains(t, err.Error(), "new consumer group")
}

func TestConsumer_Run_ConsumeError(t *testing.T) {
	errChan := make(chan error)

	mockGroup := mocks.NewMockConsumerGroup(t)

	mockGroup.On("Errors").Return((<-chan error)(errChan))

	mockGroup.On("Consume", mock.Anything, []string{"test-topic"}, mock.Anything).
		Return(errors.New("connection lost")).Once()

	mockGroup.On("Consume", mock.Anything, []string{"test-topic"}, mock.Anything).
		Return(nil).Maybe()

	c := &Consumer{
		cfg:    Config{Topic: "test-topic"},
		group:  mockGroup,
		logger: &nopLogger{},
	}

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan struct{})
	go func() {
		_ = c.Run(ctx)
		close(done)
	}()

	time.Sleep(350 * time.Millisecond)

	cancel()

	<-done
}
