package kafka

import (
	"context"
	"encoding/json"

	"github.com/IBM/sarama"
	"shopflow.local/backend/pkg/logger"
)

// producer wrapper, xd moment
type Producer struct {
	prod sarama.SyncProducer
}

func NewProducer(brokers []string) (*Producer, error) {
	cfg := sarama.NewConfig()
	cfg.Producer.RequiredAcks = sarama.WaitForLocal
	cfg.Producer.Return.Successes = true
	p, err := sarama.NewSyncProducer(brokers, cfg)
	if err != nil {
		return nil, err
	}
	return &Producer{prod: p}, nil
}

func (p *Producer) Send(ctx context.Context, topic string, key string, v interface{}) error {
	bs, _ := json.Marshal(v)
	msg := &sarama.ProducerMessage{
		Topic: topic,
		Key:   sarama.StringEncoder(key),
		Value: sarama.ByteEncoder(bs),
	}
	_, _, err := p.prod.SendMessage(msg)
	if err != nil {
		logger.Error.Printf("kafka send %s: %v", topic, err)
		return err
	}
	return nil
}

func (p *Producer) Close() error {
	return p.prod.Close()
}
