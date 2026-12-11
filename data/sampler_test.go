package data

import (
	"testing"

	"github.com/sqshq/sampler/config"
)

func TestSamplerEmptyOutput(t *testing.T) {
	for _, tt := range []struct {
		name               string
		acceptEmptySamples bool
	}{
		{name: "text consumer", acceptEmptySamples: true},
		{name: "default consumer"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			consumer := NewConsumer()
			consumer.AcceptEmptySamples = tt.acceptEmptySamples
			sampler := &Sampler{consumer: consumer, triggersChannel: make(chan *Sample, 3)}
			item := &Item{label: "jobs", sampleScript: `if [ "$running" = yes ]; then printf 2; fi`}

			sampler.variables = []string{"running=yes"}
			sampler.sample(item, config.Options{})
			if len(consumer.SampleChannel) != 1 || len(sampler.triggersChannel) != 1 {
				t.Fatal("non-empty sample must reach both the consumer and triggers")
			}
			if got := <-consumer.SampleChannel; got.Value != "2" {
				t.Fatalf("initial sample = %q, want %q", got.Value, "2")
			}
			<-sampler.triggersChannel

			sampler.variables = []string{"running=no"}
			sampler.sample(item, config.Options{})
			if tt.acceptEmptySamples {
				select {
				case got := <-consumer.SampleChannel:
					if got.Value != "" {
						t.Errorf("sample = %q, want empty", got.Value)
					}
				default:
					t.Error("successful empty output did not reach the text consumer")
				}
			} else if len(consumer.SampleChannel) != 0 {
				t.Error("successful empty output reached a default consumer")
			}
			if len(sampler.triggersChannel) != 0 || len(consumer.AlertChannel) != 0 {
				t.Error("successful empty output must not reach triggers or raise an alert")
			}

			item.sampleScript = "exit 1"
			sampler.sample(item, config.Options{})
			if len(consumer.AlertChannel) != 1 {
				t.Error("failed command did not raise an alert")
			}
			if len(consumer.SampleChannel) != 0 || len(sampler.triggersChannel) != 0 {
				t.Error("failed command must not publish a sample")
			}
		})
	}
}
