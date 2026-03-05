package kafka

import (
	"context"
	"kama-chat-server/internal/config"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewKafkaService_InitFromConfig(t *testing.T) {
	kafkaConfig := config.GetConfig().KafkaConfig

	service := NewKafkaService()
	require.NotNil(t, service)
	require.NotNil(t, service.ChatWriter)
	require.NotNil(t, service.ChatReader)

	t.Cleanup(func() {
		assert.NoError(t, service.ChatWriter.Close())
		assert.NoError(t, service.ChatReader.Close())
	})

	assert.Equal(t, kafkaConfig.ChatTopic, service.ChatWriter.Topic)
	assert.Equal(t, kafka.RequireNone, service.ChatWriter.RequiredAcks)
	assert.Equal(t, kafkaConfig.Timeout*time.Second, service.ChatWriter.WriteTimeout)

	readerConfig := service.ChatReader.Config()
	assert.Equal(t, []string{kafkaConfig.HostPort}, readerConfig.Brokers)
	assert.Equal(t, kafkaConfig.ChatTopic, readerConfig.Topic)
	assert.Equal(t, "chat", readerConfig.GroupID)
	assert.Equal(t, kafka.LastOffset, readerConfig.StartOffset)
}

func TestKafkaAvailable_WithConfiguredBrokerAndTopic(t *testing.T) {
	kafkaConfig := config.GetConfig().KafkaConfig
	dialer := &kafka.Dialer{
		Timeout: kafkaConfig.Timeout * time.Second,
	}

	conn, err := dialer.DialContext(context.Background(), "tcp", kafkaConfig.HostPort)
	require.NoError(t, err, "Kafka broker 不可达，请确认 Kafka 已启动并监听 %s", kafkaConfig.HostPort)
	t.Cleanup(func() {
		assert.NoError(t, conn.Close())
	})

	partitions, err := conn.ReadPartitions(kafkaConfig.ChatTopic)
	require.NoError(t, err, "读取 topic 元数据失败，请确认 topic %q 已创建", kafkaConfig.ChatTopic)
	require.NotEmpty(t, partitions, "topic %q 不存在或没有分区", kafkaConfig.ChatTopic)

	hasTargetPartition := false
	for _, partition := range partitions {
		if partition.Topic == kafkaConfig.ChatTopic && partition.ID == kafkaConfig.Partition {
			hasTargetPartition = true
			break
		}
	}

	assert.Truef(
		t,
		hasTargetPartition,
		"topic %q 未找到期望 partition=%d",
		kafkaConfig.ChatTopic,
		kafkaConfig.Partition,
	)
}
