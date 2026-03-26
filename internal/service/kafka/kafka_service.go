package kafka

import (
	"kama-chat-server/internal/config"
	"kama-chat-server/pkg/zlog"
	"time"

	"github.com/segmentio/kafka-go"
)

type KafkaServiceInterface interface {
	CreateTopic()
	KafkaClose()
	GetChatReader() *kafka.Reader
	GetChatWriter() *kafka.Writer
	GetKafkaConn() *kafka.Conn
}
type KafkaService struct {
	ChatWriter *kafka.Writer
	ChatReader *kafka.Reader
	KafkaConn  *kafka.Conn
}

func (k *KafkaService) GetChatReader() *kafka.Reader {
	return k.ChatReader
}

func (k *KafkaService) GetChatWriter() *kafka.Writer {
	return k.ChatWriter
}
func (k *KafkaService) GetKafkaConn() *kafka.Conn {
	return k.KafkaConn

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
	dial, err := kafka.Dial("tcp", kafkaConfig.HostPort)
	if err != nil {
		zlog.Error(err.Error())
		panic(err)
	}

	return &KafkaService{
		ChatWriter: ChatWriter,
		ChatReader: ChatReader,
		KafkaConn:  dial,
	}
}

func (k *KafkaService) CreateTopic() {
	kafkaConfig := config.GetConfig().KafkaConfig
	chatTopic := kafkaConfig.ChatTopic
	topicConfigs := []kafka.TopicConfig{
		{
			Topic:             chatTopic,
			NumPartitions:     kafkaConfig.Partition,
			ReplicationFactor: 1,
		},
	}
	err := k.KafkaConn.CreateTopics(topicConfigs...)
	if err != nil {
		zlog.Error(err.Error())
	}
}

func (k *KafkaService) KafkaClose() {
	err := k.ChatWriter.Close()
	if err != nil {
		zlog.Error(err.Error())
	}
	err = k.ChatReader.Close()
	if err != nil {
		zlog.Error(err.Error())
	}
}
