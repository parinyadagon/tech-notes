package articlequeue

import "testing"

func TestDashboardConsumerDurablesUseReplaySafeVersionedNames(t *testing.T) {
	if progressDashboardDurable != "article-progress-dashboard-v2" {
		t.Fatalf("unexpected progress durable: %s", progressDashboardDurable)
	}
	if doneDashboardDurable != "article-done-dashboard-v2" {
		t.Fatalf("unexpected done durable: %s", doneDashboardDurable)
	}
	if got := len(replaySafeConsumerOptions(progressDashboardDurable)); got != 3 {
		t.Fatalf("expected durable, manual ack, and deliver all options, got %d", got)
	}
}
