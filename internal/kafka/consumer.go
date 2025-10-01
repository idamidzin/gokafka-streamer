package kafka

import (
	"context"
	"log"
	"time"

	"github.com/idamidzin/gokafka-streamer/internal/handler"
	"github.com/segmentio/kafka-go"
)

type KafkaConsumer struct {
	Reader *kafka.Reader
	Topic  string
}

func NewConsumer(broker, topic, groupID string) *KafkaConsumer {
	return &KafkaConsumer{
		Reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers:  []string{broker},
			Topic:    topic,
			GroupID:  groupID,
			MinBytes: 1,
			MaxBytes: 10e6,
			MaxWait:  10 * time.Millisecond,
		}),
		Topic: topic,
	}
}

func (c *KafkaConsumer) Start() {
	log.Printf("[STARTED CONSUMER] topic: %s (group=%s)", c.Topic, c.Reader.Config().GroupID)
	for {
		m, err := c.Reader.ReadMessage(context.Background())
		if err != nil {
			log.Printf("[ALERT FAILED] read error: %v", err)
			continue
		}
		handler.HandleMessage(c.Topic, string(m.Key), string(m.Value))
	}
}

func (c *KafkaConsumer) Stop() {
	log.Println("🛑 Stopping consumer...")
	c.Reader.Close()
}
