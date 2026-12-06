package nats

import (
	"context"
	"time"

	enrichmentlifecyclev1 "github.com/create2-labs/cafe-contracts/discovery/enrichmentlifecycle/v1"
	"github.com/nats-io/nats.go/jetstream"
)

const (
	durableDiscoveryEnrichmentLifecycle = "discovery-enrichment-lifecycle"
	enrichmentLifecycleAckWait          = 2 * time.Minute
	enrichmentLifecycleMaxDeliver       = -1
	enrichmentLifecycleMaxAckPending    = 64
)

// enrichmentLifecycleConsumerConfig is the durable explicit consumer of the
// enrichment lifecycle stream (design §6.17 rule 1).
func enrichmentLifecycleConsumerConfig() jetstream.ConsumerConfig {
	return jetstream.ConsumerConfig{
		Durable:       durableDiscoveryEnrichmentLifecycle,
		AckPolicy:     jetstream.AckExplicitPolicy,
		AckWait:       enrichmentLifecycleAckWait,
		MaxDeliver:    enrichmentLifecycleMaxDeliver,
		MaxAckPending: enrichmentLifecycleMaxAckPending,
		DeliverPolicy: jetstream.DeliverAllPolicy,
		FilterSubjects: []string{
			enrichmentlifecyclev1.SubjectEnrichmentStarted,
			enrichmentlifecyclev1.SubjectEnrichmentCompleted,
			enrichmentlifecyclev1.SubjectEnrichmentFailed,
		},
	}
}

// ConsumeEnrichmentLifecycle binds discovery-enrichment-lifecycle on ENRICHMENT_LIFECYCLE.
// The consumer stays alive until ctx is cancelled.
func (nc *natsConnection) ConsumeEnrichmentLifecycle(ctx context.Context, handler func(msg jetstream.Msg)) error {
	return nc.consumeLifecycle(ctx, enrichmentlifecyclev1.StreamEnrichmentLifecycle, enrichmentLifecycleConsumerConfig(), "enrichment lifecycle", handler)
}
