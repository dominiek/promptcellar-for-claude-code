package capture

import (
	"strings"
	"testing"
	"time"
)

func pendingState(prompt string, redacted []string, reply string) *State {
	return &State{
		SessionID:        "s",
		SessionStartedAt: time.Now().UTC(),
		AuthorEmail:      "dev@example.com",
		AuthorName:       "Dev",
		Pending: &Pending{
			ID:                   "p",
			Prompt:               prompt,
			Redacted:             redacted,
			SubmittedAt:          time.Now().UTC(),
			StopSeen:             true,
			LastAssistantMessage: reply,
		},
	}
}

// The prompt arrives already redacted by the prompt hook; the reply summary is
// redacted here, and the record lists every pattern replaced in either.
func TestBuildRecordRedactsSummaryAndListsPatterns(t *testing.T) {
	dir := t.TempDir()
	s := pendingState("email [redacted] the report", []string{"email-address"}, "Sent it to jane@example.com; call (555) 123-4567 if it bounces.")
	rec := BuildRecord(s, dir, dir, "")

	if rec.Prompt != "email [redacted] the report" {
		t.Errorf("prompt changed: %q", rec.Prompt)
	}
	if rec.Outcome.Summary != "Sent it to [redacted]; call [redacted] if it bounces." {
		t.Errorf("summary not redacted: %q", rec.Outcome.Summary)
	}
	if rec.XPromptcellar == nil || strings.Join(rec.XPromptcellar.Redacted, ",") != "email-address,phone-number" {
		t.Errorf("expected email-address,phone-number once each, got %+v", rec.XPromptcellar)
	}
}

func TestBuildRecordWithNothingRedacted(t *testing.T) {
	dir := t.TempDir()
	rec := BuildRecord(pendingState("fix the build", nil, "Fixed."), dir, dir, "")
	if rec.XPromptcellar != nil {
		t.Errorf("expected no x_promptcellar, got %+v", rec.XPromptcellar)
	}
}

// A summary is cut to length after redaction, so an address across the cut
// can't survive as a fragment.
func TestBuildRecordRedactsBeforeCutting(t *testing.T) {
	dir := t.TempDir()
	reply := strings.Repeat("x ", (summaryMaxChars-10)/2) + "jane.doe@example.com and more"
	rec := BuildRecord(pendingState("p", nil, reply), dir, dir, "")
	if strings.Contains(rec.Outcome.Summary, "jane") || strings.Contains(rec.Outcome.Summary, "@") {
		t.Errorf("address fragment left in summary: %q", rec.Outcome.Summary[len(rec.Outcome.Summary)-30:])
	}
}
