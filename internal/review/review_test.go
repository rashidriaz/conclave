package review

import "testing"

func TestAssignReviewProviderIsAlwaysTheOtherOne(t *testing.T) {
	got, err := AssignReviewProvider(ProviderClaude)
	if err != nil || got != ProviderCodex {
		t.Fatalf("AssignReviewProvider(claude) = %q, %v; want codex, nil", got, err)
	}

	got, err = AssignReviewProvider(ProviderCodex)
	if err != nil || got != ProviderClaude {
		t.Fatalf("AssignReviewProvider(codex) = %q, %v; want claude, nil", got, err)
	}
}

func TestAssignReviewProviderRejectsUnknownProvider(t *testing.T) {
	if _, err := AssignReviewProvider("gpt"); err == nil {
		t.Fatal("expected an error for an unknown provider, got nil")
	}
}
