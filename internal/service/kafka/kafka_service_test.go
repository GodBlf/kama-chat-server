package kafka

import (
	"fmt"
	"kama-chat-server/internal/config"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestKafka(t *testing.T) {
	getConfig := config.GetConfig()
	fmt.Println(getConfig.KafkaConfig)
	service := NewKafkaService()
	service.CreateTopic()
	partitions, err := service.KafkaConn.ReadPartitions()
	assert.NoError(t, err)
	for _, p := range partitions {
		fmt.Printf("Topic: %s, Partition: %d\n", p.Topic, p.ID)
	}
}
