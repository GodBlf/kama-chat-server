package test

import (
	"errors"
	"testing"
	"time"

	"kama-chat-server/internal/config"
	kafkasvc "kama-chat-server/internal/service/kafka"
	"kama-chat-server/mocks"

	kafkago "github.com/segmentio/kafka-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func buildKafkaConfig() config.KafkaConfig {
	return config.KafkaConfig{
		HostPort:  "127.0.0.1:9092",
		ChatTopic: "chat-topic",
		Partition: 3,
		Timeout:   2,
	}
}

func TestNewKafkaServiceWithConfig_InitFromConfig(t *testing.T) {
	kafkaConfig := buildKafkaConfig()
	mockConn := mocks.NewKafkaConnInterface(t)

	service := kafkasvc.NewKafkaServiceWithConfig(kafkaConfig, func(network, address string) (kafkasvc.KafkaConnInterface, error) {
		assert.Equal(t, "tcp", network)
		assert.Equal(t, kafkaConfig.HostPort, address)
		return mockConn, nil
	})
	require.NotNil(t, service)
	require.NotNil(t, service.ChatWriter)
	require.NotNil(t, service.ChatReader)
	assert.Same(t, mockConn, service.KafkaConn)
	assert.Equal(t, kafkaConfig, service.KafkaConfig)

	t.Cleanup(func() {
		assert.NoError(t, service.ChatWriter.Close())
		assert.NoError(t, service.ChatReader.Close())
	})

	assert.Equal(t, kafkaConfig.ChatTopic, service.ChatWriter.Topic)
	assert.Equal(t, kafkaConfig.Timeout*time.Second, service.ChatWriter.WriteTimeout)
	assert.Equal(t, kafkago.RequireNone, service.ChatWriter.RequiredAcks)
	assert.False(t, service.ChatWriter.AllowAutoTopicCreation)
	assert.IsType(t, &kafkago.Hash{}, service.ChatWriter.Balancer)

	readerConfig := service.ChatReader.Config()
	assert.Equal(t, []string{kafkaConfig.HostPort}, readerConfig.Brokers)
	assert.Equal(t, kafkaConfig.ChatTopic, readerConfig.Topic)
	assert.Equal(t, kafkaConfig.Timeout*time.Second, readerConfig.CommitInterval)
	assert.Equal(t, "chat", readerConfig.GroupID)
	assert.Equal(t, kafkago.LastOffset, readerConfig.StartOffset)
}

func TestNewKafkaServiceWithConfig_DialErrorPanics(t *testing.T) {
	kafkaConfig := buildKafkaConfig()
	expectedErr := errors.New("dial kafka failed")

	assert.PanicsWithError(t, expectedErr.Error(), func() {
		kafkasvc.NewKafkaServiceWithConfig(kafkaConfig, func(network, address string) (kafkasvc.KafkaConnInterface, error) {
			assert.Equal(t, "tcp", network)
			assert.Equal(t, kafkaConfig.HostPort, address)
			return nil, expectedErr
		})
	})
}

func TestKafkaService_CreateTopic_Success(t *testing.T) {
	kafkaConfig := buildKafkaConfig()
	mockConn := mocks.NewKafkaConnInterface(t)
	service := &kafkasvc.KafkaService{
		KafkaConn:   mockConn,
		KafkaConfig: kafkaConfig,
	}

	mockConn.EXPECT().
		CreateTopics(mock.Anything).
		Run(func(topicConfigs ...kafkago.TopicConfig) {
			require.Len(t, topicConfigs, 1)
			assert.Equal(t, kafkaConfig.ChatTopic, topicConfigs[0].Topic)
			assert.Equal(t, kafkaConfig.Partition, topicConfigs[0].NumPartitions)
			assert.Equal(t, 1, topicConfigs[0].ReplicationFactor)
		}).
		Return(nil).
		Once()

	assert.NotPanics(t, func() {
		service.CreateTopic()
	})
}

func TestKafkaService_CreateTopic_WhenCreateTopicsFails(t *testing.T) {
	kafkaConfig := buildKafkaConfig()
	mockConn := mocks.NewKafkaConnInterface(t)
	service := &kafkasvc.KafkaService{
		KafkaConn:   mockConn,
		KafkaConfig: kafkaConfig,
	}

	mockConn.EXPECT().
		CreateTopics(mock.Anything).
		Return(errors.New("create topic failed")).
		Once()

	assert.NotPanics(t, func() {
		service.CreateTopic()
	})
}

func TestKafkaService_KafkaClose(t *testing.T) {
	kafkaConfig := buildKafkaConfig()
	mockConn := mocks.NewKafkaConnInterface(t)
	service := kafkasvc.NewKafkaServiceWithConfig(kafkaConfig, func(network, address string) (kafkasvc.KafkaConnInterface, error) {
		assert.Equal(t, "tcp", network)
		assert.Equal(t, kafkaConfig.HostPort, address)
		return mockConn, nil
	})

	assert.NotPanics(t, func() {
		service.KafkaClose()
	})
}
