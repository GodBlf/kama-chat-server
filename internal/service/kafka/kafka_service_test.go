package kafka

import (
	"kama-chat-server/internal/config"
	"net"
	"testing"

	"github.com/segmentio/kafka-go"
	"github.com/stretchr/testify/assert"
)

func setupKafkaConfigForTest(t *testing.T, mutate func(c *config.KafkaConfig)) {
	t.Helper()

	cfg := config.GetConfig()
	backup := cfg.KafkaConfig
	t.Cleanup(func() {
		cfg.KafkaConfig = backup
	})

	mutate(&cfg.KafkaConfig)
}

func TestKafkaService_NewKafkaService_PanicWhenDialFail(t *testing.T) {
	setupKafkaConfigForTest(t, func(c *config.KafkaConfig) {
		c.HostPort = "127.0.0.1:1"
		c.ChatTopic = "chat_message_test"
		c.Timeout = 1
	})

	assert.Panics(t, func() {
		_ = NewKafkaService()
	})
}

func TestKafkaService_CreateTopic_CreateTopicsErrorNoPanic(t *testing.T) {
	setupKafkaConfigForTest(t, func(c *config.KafkaConfig) {
		c.ChatTopic = "chat_message_test"
		c.Partition = 1
	})

	clientConn, serverConn := net.Pipe()
	_ = serverConn.Close()
	t.Cleanup(func() {
		_ = clientConn.Close()
	})

	service := &KafkaService{
		KafkaConn: kafka.NewConn(clientConn, "", 0),
	}

	assert.NotPanics(t, func() {
		service.CreateTopic()
	})
}

func TestKafkaService_KafkaClose_CloseWriterReaderNoPanic(t *testing.T) {
	service := &KafkaService{
		ChatWriter: &kafka.Writer{
			Addr:  kafka.TCP("127.0.0.1:9092"),
			Topic: "chat_message_test",
		},
		ChatReader: kafka.NewReader(kafka.ReaderConfig{
			Brokers: []string{"127.0.0.1:9092"},
			Topic:   "chat_message_test",
			GroupID: "chat_test",
		}),
	}

	assert.NotPanics(t, func() {
		service.KafkaClose()
	})
}
