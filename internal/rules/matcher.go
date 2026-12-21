package rules

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

type MatchMode string

const (
	MatchContains MatchMode = "contains"
	MatchExact    MatchMode = "exact"
	MatchRegex    MatchMode = "regex"
	MatchAny      MatchMode = "any"
)

// Rule defines when a comment triggers an automated DM / public comment reply.
type Rule struct {
	ID              int64     `json:"id"`
	IGAccountID     int64     `json:"ig_account_id"`
	Name            string    `json:"name"`
	PostID          string    `json:"post_id,omitempty"` // empty = match any post/reel
	MatchMode       MatchMode `json:"match_mode"`
	Keywords        []string  `json:"keywords"`
	DMMessage       string    `json:"dm_message"`
	PublicReplyText string    `json:"public_reply_text,omitempty"`
	LinkURL         string    `json:"link_url,omitempty"`
	TrackedSlug     string    `json:"tracked_slug,omitempty"`
	DelaySeconds    int       `json:"delay_seconds"`
	CooldownHours   int       `json:"cooldown_hours"`
	Priority        int       `json:"priority"`
	Enabled         bool      `json:"enabled"`
}

// ValidateRule checks rule integrity and compiles regex patterns eagerly so bad rules fail fast.
func ValidateRule(r Rule) error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("rule name is required")
	}
	if strings.TrimSpace(r.DMMessage) == "" {
		return errors.New("dm_message is required")
	}
	if r.DelaySeconds < 0 {
		return errors.New("delay_seconds cannot be negative")
	}
	if r.CooldownHours < 0 {
		return errors.New("cooldown_hours cannot be negative")
	}
	switch r.MatchMode {
	case MatchContains, MatchExact, MatchRegex, MatchAny:
	default:
		return fmt.Errorf("invalid match_mode %q (expected contains, exact, regex, or any)", r.MatchMode)
	}
	if r.MatchMode != MatchAny && len(r.Keywords) == 0 {
		return errors.New("at least one keyword is required unless match_mode is 'any'")
	}
	if r.MatchMode == MatchRegex {
		for _, pattern := range r.Keywords {
			if _, err := regexp.Compile("(?i)" + pattern); err != nil {
				return fmt.Errorf("invalid regex pattern %q: %w", pattern, err)
			}
		}
	}
	return nil
}

// Match checks whether commentText on postID triggers rule r.
func Match(r Rule, postID, commentText string) bool {
	if !r.Enabled {
		return false
	}
	if r.PostID != "" && r.PostID != postID {
		return false
	}

	cleaned := strings.TrimSpace(strings.ToLower(commentText))
	if cleaned == "" {
		return false
	}

	switch r.MatchMode {
	case MatchAny:
		return true

	case MatchExact:
		for _, kw := range r.Keywords {
			k := strings.TrimSpace(strings.ToLower(kw))
			if k != "" && cleaned == k {
				return true
			}
		}
		return false

	case MatchRegex:
		for _, pattern := range r.Keywords {
			if strings.TrimSpace(pattern) == "" {
				continue
			}
			re, err := regexp.Compile("(?i)" + pattern)
			if err != nil {
				continue
			}
			if re.MatchString(commentText) {
				return true
			}
		}
		return false

	default: // MatchContains
		for _, kw := range r.Keywords {
			k := strings.TrimSpace(strings.ToLower(kw))
			if k != "" && strings.Contains(cleaned, k) {
				return true
			}
		}
		return false
	}
}

// FindBestMatch returns the highest-priority enabled rule that matches.
// Post-specific rules naturally beat wildcard rules when priorities tie.
func FindBestMatch(candidates []Rule, postID, commentText string) (Rule, bool) {
	var best Rule
	found := false

	for _, r := range candidates {
		if !Match(r, postID, commentText) {
			continue
		}
		if !found || isBetter(r, best) {
			best = r
			found = true
		}
	}
	return best, found
}

func isBetter(a, b Rule) bool {
	if a.Priority != b.Priority {
		return a.Priority > b.Priority
	}
	aSpecific := a.PostID != ""
	bSpecific := b.PostID != ""
	if aSpecific != bSpecific {
		return aSpecific
	}
	return a.ID < b.ID
}

// RenderTemplate substitutes {{username}}, {{comment}}, and {{link}} placeholders cleanly.
func RenderTemplate(tmpl, username, comment, link string) string {
	out := tmpl
	if username == "" {
		username = "there"
	}
	out = strings.ReplaceAll(out, "{{username}}", username)
	out = strings.ReplaceAll(out, "{{comment}}", strings.TrimSpace(comment))
	out = strings.ReplaceAll(out, "{{link}}", link)
	return strings.TrimSpace(out)
}
