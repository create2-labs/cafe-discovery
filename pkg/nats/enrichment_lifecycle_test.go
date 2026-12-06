package nats

import (
	"testing"
	"time"

	enrichmentlifecyclev1 "github.com/create2-labs/cafe-contracts/discovery/enrichmentlifecycle/v1"
	"github.com/nats-io/nats.go/jetstream"
)

func TestEnrichmentLifecycleConsumerConfig(t *testing.T) {
	cfg := enrichmentLifecycleConsumerConfig()
	if cfg.Durable != "discovery-enrichment-lifecycle" ||
		cfg.AckPolicy != jetstream.AckExplicitPolicy ||
		cfg.AckWait != 2*time.Minute ||
		cfg.MaxDeliver != -1 ||
		cfg.MaxAckPending != 64 ||
		cfg.DeliverPolicy != jetstream.DeliverAllPolicy {
		t.Fatalf("%+v", cfg)
	}
	want := []string{
		enrichmentlifecyclev1.SubjectEnrichmentStarted,
		enrichmentlifecyclev1.SubjectEnrichmentCompleted,
		enrichmentlifecyclev1.SubjectEnrichmentFailed,
	}
	if len(cfg.FilterSubjects) != len(want) {
		t.Fatalf("subjects %v", cfg.FilterSubjects)
	}
	for i := range want {
		if cfg.FilterSubjects[i] != want[i] {
			t.Fatalf("subjects %v", cfg.FilterSubjects)
		}
	}
}

func TestConsumeEnrichmentLifecycleNilConn(t *testing.T) {
	err := (&natsConnection{}).ConsumeEnrichmentLifecycle(t.Context(), nil)
	if err == nil {
		t.Fatal("nil connection must return an error")
	}
}
