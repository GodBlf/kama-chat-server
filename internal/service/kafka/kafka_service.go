package kafka

import (
	"kama-chat-server/internal/config"
	"time"

	"github.com/segmentio/kafka-go"
)

type KafkaService struct {
	ChatWriter *kafka.Writer
	ChatReader *kafka.Reader
	KafkaConn  *kafka.Conn
}

func NewKafkaService() *KafkaService {
	//k.CreateTopic()
	kafkaConfig := config.GetConfig().KafkaConfig
	ChatWriter := &kafka.Writer{
		Addr:                   kafka.TCP(kafkaConfig.HostPort),
		Topic:                  kafkaConfig.ChatTopic,
		Balancer:               &kafka.Hash{},
		WriteTimeout:           kafkaConfig.Timeout * time.Second,
		RequiredAcks:           kafka.RequireNone,
		AllowAutoTopicCreation: false,
	}
	ChatReader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        []string{kafkaConfig.HostPort},
		Topic:          kafkaConfig.ChatTopic,
		CommitInterval: kafkaConfig.Timeout * time.Second,
		GroupID:        "chat",
		StartOffset:    kafka.LastOffset,
	})
	return &KafkaService{
		ChatWriter: ChatWriter,
		ChatReader: ChatReader,
	}
}
