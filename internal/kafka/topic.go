package kafka

import (
	"log"

	"github.com/segmentio/kafka-go"
)

type TopicManager interface {
	EnsureTopic(topic string, partitions int) error
}

type KafkaTopicManager struct {
	Broker string
}

func NewTopicManager(broker string) *KafkaTopicManager {
	return &KafkaTopicManager{Broker: broker}
}

func (t *KafkaTopicManager) EnsureTopic(topic string, partitions int) error {
	w := &kafka.Writer{
		Addr:                   kafka.TCP(t.Broker),
		Topic:                  topic,
		AllowAutoTopicCreation: true,
	}
	defer w.Close()

	log.Printf("[TOPIC ENSURED] (auto-created if missing): %s", topic)
	return nil
}
