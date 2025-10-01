package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/idamidzin/gokafka-streamer/internal/config"
	"github.com/idamidzin/gokafka-streamer/internal/kafka"
)

func main() {
	// flag untuk pilih mode
	mode := flag.String("mode", "consumer", "Mode: consumer | producer")
	key := flag.String("key", "user1", "Message key (for producer mode)")
	value := flag.String("value", "Hello with .env config!", "Message value (for producer mode)")
	flag.Parse()

	cfg := config.LoadConfig()

	// Ensure topic exists
	topicManager := kafka.NewTopicManager(cfg.Broker)
	if err := topicManager.EnsureTopic(cfg.Topic, 1); err != nil {
		log.Fatalf("❌ Failed to ensure topic: %v", err)
	}

	switch *mode {
	case "producer":
		producer := kafka.NewProducer(cfg.Broker)
		if err := producer.Produce(cfg.Topic, *key, *value); err != nil {
			log.Fatalf("[FAILED PUBLISH MESSAGE] Failed to produce: %v", err)
		}
		log.Printf("[SUCCESS PUBLISH MESSAGE] topic:%s key:%s value:%s", cfg.Topic, *key, *value)

	case "consumer":
		consumer := kafka.NewConsumer(cfg.Broker, cfg.Topic, cfg.GroupID)
		go consumer.Start()

		// Graceful shutdown
		sigs := make(chan os.Signal, 1)
		signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
		<-sigs

		consumer.Stop()
		log.Println("✅ Shutdown complete")

	default:
		log.Fatalf("❌ Unknown mode: %s", *mode)
	}
}
