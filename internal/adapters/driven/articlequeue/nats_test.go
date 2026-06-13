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

func TestStreamSubjectsIncludeWorkerCancellation(t *testing.T) {
	required := []string{GenerateSubject, CancelSubject, ProgressSubject, DoneSubject}
	existing := []string{DoneSubject, GenerateSubject, ProgressSubject}

	if hasAllSubjects(existing, required) {
		t.Fatal("expected stream subject check to require cancellation subject")
	}
	merged := mergeSubjects(existing, required)
	if !hasAllSubjects(merged, required) {
		t.Fatalf("expected merged subjects to include cancellation subject, got %#v", merged)
	}
}

func TestSuggestionCancellationUsesTransientCoreSubject(t *testing.T) {
	if SuggestCancelSubject != "article.suggest.cancel.*" {
		t.Fatalf("unexpected suggest cancel subject: %s", SuggestCancelSubject)
	}
	required := []string{GenerateSubject, CancelSubject, ProgressSubject, DoneSubject}
	if hasAllSubjects(required, []string{SuggestCancelSubject}) {
		t.Fatal("suggestion cancellation should not be required in the durable article stream")
	}
}
