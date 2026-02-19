package kafka

import (
	"context"
	"fmt"

	"github.com/IBM/sarama"

	v1alpha1 "github.com/kalyankumarkonduru/polaris/api/v1alpha1"
	"github.com/kalyankumarkonduru/polaris/internal/signals"
)

// Collector queries Kafka consumer group lag.
type Collector struct {
	brokers []string
	config  *sarama.Config
}

// New creates a Kafka signal collector.
func New(brokers []string) *Collector {
	cfg := sarama.NewConfig()
	cfg.Version = sarama.V2_6_0_0
	return &Collector{
		brokers: brokers,
		config:  cfg,
	}
}

var _ signals.SignalCollector = (*Collector)(nil)

func (c *Collector) Type() v1alpha1.SignalType {
	return v1alpha1.SignalTypeQueue
}

func (c *Collector) Collect(ctx context.Context, config v1alpha1.SignalConfig) (float64, error) {
	if config.Topic == "" {
		return 0, fmt.Errorf("kafka signal requires a topic")
	}
	if config.ConsumerGroup == "" {
		return 0, fmt.Errorf("kafka signal requires a consumerGroup")
	}

	client, err := sarama.NewClient(c.brokers, c.config)
	if err != nil {
		return 0, fmt.Errorf("connecting to kafka: %w", err)
	}
	defer client.Close()

	// Get the latest offsets for the topic.
	partitions, err := client.Partitions(config.Topic)
	if err != nil {
		return 0, fmt.Errorf("listing partitions for topic %s: %w", config.Topic, err)
	}

	admin, err := sarama.NewClusterAdminFromClient(client)
	if err != nil {
		return 0, fmt.Errorf("creating cluster admin: %w", err)
	}
	defer admin.Close()

	// Fetch consumer group offsets.
	offsets, err := admin.ListConsumerGroupOffsets(config.ConsumerGroup, map[string][]int32{
		config.Topic: partitions,
	})
	if err != nil {
		return 0, fmt.Errorf("listing consumer group offsets: %w", err)
	}

	var totalLag int64
	for _, partition := range partitions {
		latestOffset, err := client.GetOffset(config.Topic, partition, sarama.OffsetNewest)
		if err != nil {
			return 0, fmt.Errorf("getting latest offset for partition %d: %w", partition, err)
		}

		block := offsets.GetBlock(config.Topic, partition)
		if block == nil {
			totalLag += latestOffset
			continue
		}
		lag := latestOffset - block.Offset
		if lag > 0 {
			totalLag += lag
		}
	}

	return float64(totalLag), nil
}
