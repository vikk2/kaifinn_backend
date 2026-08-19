// Package hashtag pulls the #tags out of a post's text.
//
// The rule is the clients' rule, kept deliberately identical:
//
//	#(?=[\p{L}\p{M}\p{N}_]*\p{L})(?<tag>[\p{L}\p{M}\p{N}_]+)
//
// as used by PostText.vue on the web and post_card.dart on mobile. If the three
// drift, a word that renders as a tag stops being indexed under it — or the
// other way round, and the feed offers a tag nothing links to.
//
// Go's regexp is RE2 and has no lookahead, so the "must contain at least one
// letter" half is checked in code instead of in the pattern. That keeps "#1"
// and a lone "#_" as plain text while letting Khmer tags through, which is what
// the \p{M} in the class is there for.
package hashtag

import (
	"regexp"
	"strings"
	"unicode"
)

// Matched and discarded BEFORE tags are scanned, exactly as the clients' single
// alternation does by putting the url branch first. Without this the #fragment
// on the end of a link would be indexed as a tag of its own.
var urlPattern = regexp.MustCompile(`https?://[^\s<>"']+`)

var tagPattern = regexp.MustCompile(`#([\p{L}\p{M}\p{N}_]+)`)

// Extract returns the distinct tags in content, lowercased.
//
// Lowercased because the tag is an identity, not a spelling: #Otres and #otres
// are one topic, and storing both would split a topic's count across two rows
// and make the trending list argue with itself. The post's own text is what
// gets rendered, so the author's capitalisation is never lost.
//
// Order is first-appearance, so a caller writing rows keeps something stable.
func Extract(content string) []string {
	stripped := urlPattern.ReplaceAllString(content, " ")

	seen := make(map[string]bool)
	out := []string{}

	for _, m := range tagPattern.FindAllStringSubmatch(stripped, -1) {
		body := m[1]
		if !hasLetter(body) {
			continue
		}
		tag := strings.ToLower(body)
		if seen[tag] {
			continue
		}
		seen[tag] = true
		out = append(out, tag)
	}

	return out
}

func hasLetter(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) {
			return true
		}
	}
	return false
}
