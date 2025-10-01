# gokafka-streamer

🚀 A lightweight **Golang + Kafka** streaming service for producing and consuming real-time events.  
This project demonstrates how to build scalable, event-driven microservices in Go.

---

## ✨ Features
- ✅ Kafka Producer & Consumer (using [segmentio/kafka-go](https://github.com/segmentio/kafka-go))
- ✅ Batch processing with retry mechanism
- ✅ Dead Letter Queue (DLQ) support
- ✅ Centralized logging
- ✅ Graceful shutdown
- ✅ Docker Compose for local development
- ✅ Ready for monitoring (Prometheus / Grafana)

---

## 🏗 Architecture

```mermaid
flowchart LR
    A[Producer Service] -->|Publish Event| B((Kafka Broker))
    B -->|Consume Event| C[Consumer Service]
    C -->|Process Event| D[Handler/Worker]
    D -->|Failed Event| E[Dead Letter Queue]
