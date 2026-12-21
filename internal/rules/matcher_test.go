package rules

import "testing"

func TestMatchModesAndPriority(t *testing.T) {
	rContains := Rule{ID: 1, MatchMode: MatchContains, Keywords: []string{"guide", "link"}, Enabled: true, Priority: 1}
	rExact := Rule{ID: 2, MatchMode: MatchExact, Keywords: []string{"dm"}, Enabled: true, Priority: 1}
	rPostSpecific := Rule{ID: 3, PostID: "post_42", MatchMode: MatchContains, Keywords: []string{"link"}, Enabled: true, Priority: 1}
	rRegex := Rule{ID: 4, MatchMode: MatchRegex, Keywords: []string{`\b(price|cost)\??$`}, Enabled: true}
	rDisabled := Rule{ID: 5, MatchMode: MatchAny, Enabled: false, Priority: 99}

	if !Match(rContains, "p1", "Send me the GUIDE please") {
		t.Fatal("expected contains match (case-insensitive)")
	}
	if Match(rExact, "p1", "please dm me") {
		t.Fatal("expected exact match to reject extra words")
	}
	if !Match(rExact, "p1", "  DM ") {
		t.Fatal("expected exact match to trim and ignore case")
	}
	if !Match(rRegex, "p1", "What is the price?") {
		t.Fatal("expected regex match")
	}
	if Match(rDisabled, "p1", "anything") {
		t.Fatal("disabled rule must never match")
	}

	best, ok := FindBestMatch([]Rule{rContains, rPostSpecific, rDisabled}, "post_42", "drop the link")
	if !ok || best.ID != 3 {
		t.Fatalf("expected post-specific rule #3 to win, got %+v (ok=%v)", best, ok)
	}
}

func TestRenderTemplate(t *testing.T) {
	out := RenderTemplate("Hey @{{username}}! You said '{{comment}}'. Grab it here: {{link}}", "", " link please ", "https://example.com/r/abc")
	want := "Hey @there! You said 'link please'. Grab it here: https://example.com/r/abc"
	if out != want {
		t.Fatalf("got %q, want %q", out, want)
	}
}

func TestValidateRule(t *testing.T) {
	valid := Rule{Name: "Guide", MatchMode: MatchRegex, Keywords: []string{`\blink\b`}, DMMessage: "Hi!"}
	if err := ValidateRule(valid); err != nil {
		t.Fatalf("expected valid rule, got %v", err)
	}

	badRegex := Rule{Name: "Bad", MatchMode: MatchRegex, Keywords: []string{"[unclosed"}, DMMessage: "Hi!"}
	if err := ValidateRule(badRegex); err == nil {
		t.Fatal("expected invalid regex to fail validation")
	}

	badMode := Rule{Name: "Bad", MatchMode: "fuzzy", Keywords: []string{"a"}, DMMessage: "Hi!"}
	if err := ValidateRule(badMode); err == nil {
		t.Fatal("expected invalid match_mode to fail validation")
	}

	noKw := Rule{Name: "NoKW", MatchMode: MatchContains, DMMessage: "Hi!"}
	if err := ValidateRule(noKw); err == nil {
		t.Fatal("expected empty keywords to fail validation")
	}
}
