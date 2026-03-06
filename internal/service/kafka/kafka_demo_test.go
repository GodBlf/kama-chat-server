package kafka

import (
	"context"
	"fmt"
	"log"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"
)

const (
	topic     = "order-system" // 主题：订单系统
	partition = 0              // 分区：我们手动指定往 0 号分区发
)

func createTopic(topicName string) {
	// 拨号连接到 Kafka
	conn, err := kafka.Dial("tcp", "localhost:9092")
	if err != nil {
		log.Fatal("连接失败:", err)
	}
	defer conn.Close()

	// 检查并创建 Topic
	topicConfig := kafka.TopicConfig{
		Topic:             topicName,
		NumPartitions:     3, // 默认给它 3 个分区
		ReplicationFactor: 1,
	}

	err = conn.CreateTopics(topicConfig)
	if err != nil {
		fmt.Println("Topic 可能已存在或创建失败:", err)
	} else {
		fmt.Println("【系统】Topic 创建成功！")
	}
}
func TestK(t *testing.T) {
	createTopic(topic)
	// 1. 启动消费者 (收件人)
	go consume()

	// 2. 启动生产者 (发货人)
	produce()

	// 防止主进程退出
	select {}
}

// --- 生产者逻辑 ---
func produce() {
	// 初始化连接器
	writer := &kafka.Writer{
		Addr:     kafka.TCP("localhost:9092"),
		Topic:    topic,
		Balancer: &kafka.LeastBytes{}, // 负载均衡策略
	}
	defer writer.Close()

	for i := 0; i < 5; i++ {
		msg := fmt.Sprintf("订单数据 #%d", i)
		err := writer.WriteMessages(context.Background(),
			kafka.Message{
				Key:   []byte(fmt.Sprintf("Key-%d", i)), // Key 决定数据去哪个分区
				Value: []byte(msg),
			},
		)
		if err != nil {
			log.Fatal("发送失败:", err)
		}
		fmt.Printf("【生产者】已发送: %s\n", msg)
		time.Sleep(1 * time.Second)
	}
}

// --- 消费者逻辑 ---
func consume() {
	// 初始化阅读器
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:   []string{"localhost:9092"},
		Topic:     topic,
		Partition: partition,
		MaxBytes:  10e6, // 10MB
	})
	defer reader.Close()

	fmt.Println("【消费者】正在等待消息...")

	for {
		// ReadMessage 会自动提交 Offset（书签），确保下次从新位置读
		m, err := reader.ReadMessage(context.Background())
		if err != nil {
			break
		}
		fmt.Printf("【消费者】收到消息: %s (Offset: %d)\n", string(m.Value), m.Offset)
	}
}
