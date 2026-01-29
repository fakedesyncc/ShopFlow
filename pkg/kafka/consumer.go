package kafka

import (
	"context"
	"encoding/json"

	"github.com/IBM/sarama"
	"shopflow.local/backend/pkg/logger"
)

// consumer group handler - just handle msg
type Handler func(ctx context.Context, msg []byte) error

type Consumer struct {
	client sarama.ConsumerGroup
	topics []string
	handler Handler
}

func NewConsumer(brokers []string, group string, topics []string, h Handler) (*Consumer, error) {
	cfg := sarama.NewConfig()
	cfg.Consumer.Group.Rebalance.GroupStrategies = []sarama.BalanceStrategy{sarama.BalanceStrategyRoundRobin}
	client, err := sarama.NewConsumerGroup(brokers, group, cfg)
	if err != nil {
		return nil, err
	}
	return &Consumer{client: client, topics: topics, handler: h}, nil
}

func (c *Consumer) Run(ctx context.Context) error {
	for {
		if err := c.client.Consume(ctx, c.topics, &handlerAdapter{c.handler}); err != nil {
			logger.Error.Printf("consume: %v", err)
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
}

func (c *Consumer) Close() error {
	return c.client.Close()
}

type handlerAdapter struct {
	f Handler
}

func (h *handlerAdapter) Setup(sarama.ConsumerGroupSession) error   { return nil }
func (h *handlerAdapter) Cleanup(sarama.ConsumerGroupSession) error { return nil }

func (h *handlerAdapter) ConsumeClaim(sess sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for msg := range claim.Messages() {
		if err := h.f(sess.Context(), msg.Value); err != nil {
			logger.Error.Printf("handle message: %v", err)
		}
		sess.MarkMessage(msg, "")
	}
	return nil
}

// helper decode
func DecodeJSON(msg []byte, v interface{}) error {
	return json.Unmarshal(msg, v)
}
