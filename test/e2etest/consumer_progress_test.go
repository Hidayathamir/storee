package e2etest

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/Hidayathamir/storee/pkg/constant/consumergroup"
	"github.com/Hidayathamir/storee/pkg/constant/topic"
	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kgo"
)

// consumedTopics lists the topic of every group. Each group also has a retry group with a retry topic.
var consumedTopics = map[string]string{
	consumergroup.EmailVerificationSend:    topic.EmailVerification.Primary,
	consumergroup.OrderStatusSend:          topic.OrderStatus.Primary,
	consumergroup.ProductChangedSyncSearch: topic.ProductChanged.Primary,
}

// kafkaAdmin is shared, because every cleanup asks it and a new connection costs time.
var kafkaAdmin = sync.OnceValues(func() (*kadm.Client, error) {
	// The reason the published port is used is because the containers advertise kafka:29092, which only resolves inside Compose.
	return kadm.NewOptClient(kgo.SeedBrokers("127.0.0.1:39093"))
})

func consumerLags() (kadm.DescribedGroupLags, error) {
	admin, err := kafkaAdmin()
	if err != nil {
		return nil, err
	}
	groups := make([]string, 0, 2*len(consumedTopics))
	for group := range consumedTopics {
		groups = append(groups, group, group+".retry")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return admin.Lag(ctx, groups...)
}

// consumerBacklog names a group that still has work or is not ready, or returns "".
func consumerBacklog() string {
	lags, err := consumerLags()
	if err != nil {
		return "cannot read disposable Kafka offsets: " + err.Error()
	}
	for group, name := range consumedTopics {
		for _, suffix := range []string{"", ".retry"} {
			if blocked := groupBacklog(lags[group+suffix], name+suffix); blocked != "" {
				return group + suffix + ": " + blocked
			}
		}
	}
	return ""
}

func groupBacklog(group kadm.DescribedGroupLag, name string) string {
	if err := group.Error(); err != nil {
		return err.Error()
	}
	if len(group.Lag[name]) == 0 {
		return "reads no partition of " + name
	}
	for partition, lag := range group.Lag[name] {
		if lag.Err != nil {
			return lag.Err.Error()
		}
		if lag.Lag != 0 {
			return fmt.Sprintf("%d messages left in partition %d", lag.Lag, partition)
		}
	}
	return ""
}
