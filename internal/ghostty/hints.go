package ghostty

import (
	"regexp"
	"sort"
	"strings"
)

// Hints are supplementary facts mined from an Option's Doc text: nothing
// here is authoritative (ghostty itself is), it's best-effort extraction
// for display, validated against the ghostty 1.3.1 doc corpus during
// development (see docs/upstream/ and scripts/assess-config.zsh, the zsh
// prototype this was ported from).
type Hints struct {
	Platform    string   // e.g. "GTK+Linux"; "" if the docs don't restrict it
	Since       string   // e.g. "1.2.0"; "" if not stated
	GenerateCmd string   // e.g. "ghostty +list-fonts"; "" if none mentioned
	Notes       []string // canonical short gotchas, e.g. "requires restarting Ghostty to take effect"
}

var (
	reSince       = regexp.MustCompile(`(?i)Available since:?\s+(\d+\.\d+(?:\.\d+)?)`)
	reGenerateCmd = regexp.MustCompile(`\bghostty \+list-[a-zA-Z-]+`)
	reBulletLine  = regexp.MustCompile(`^\*\s`)
)

// platformTokens are checked in this order so ties (all found) render in a
// stable, sensible order. Ghostty has no Windows build; the plain-English
// plural "windows" (GUI windows, e.g. "applies to new windows") vastly
// outnumbers any OS reference, so "Windows" is deliberately not a token.
var platformTokens = []string{"GTK Wayland", "GTK", "Linux", "macOS"}

var platformTokenRe = func() map[string]*regexp.Regexp {
	m := make(map[string]*regexp.Regexp, len(platformTokens))
	for _, tok := range platformTokens {
		m[tok] = regexp.MustCompile(`\b` + regexp.QuoteMeta(tok) + `\b`)
	}
	return m
}()

// notePatterns map a literal doc phrase to a canonical short note. Order
// matters where phrases could otherwise overlap (the "cannot be reloaded"
// negation is checked independently of "can be reloaded").
var notePatterns = []struct {
	re   *regexp.Regexp
	note string
}{
	{regexp.MustCompile(`(?i)cannot be reloaded at runtime`), "cannot be reloaded at runtime — requires restarting Ghostty"},
	{regexp.MustCompile(`(?i)(?:must (?:fully )?restart|requires restarting) ghostty`), "requires restarting Ghostty to take effect"},
	{regexp.MustCompile(`(?i)\bcan be reloaded at runtime\b`), "can be reloaded at runtime"},
	{regexp.MustCompile(`(?i)only (?:affects?|applies? to) new (?:terminal|window|tab|surface)`), "runtime changes only affect new terminals/windows, not existing ones"},
	{regexp.MustCompile(`(?i)requires? [a-z ]*permissions?\b`), "requires an OS permission grant"},
	{regexp.MustCompile(`(?i)\bonly takes effect if\b`), "conditional — only takes effect under specific conditions, see docs"},
}

// computeHints mines doc for display hints. doc is an Option.Doc value
// (comment lines already stripped of "# ", blank paragraph lines kept as
// "", wrapped at ghostty's original line breaks).
func computeHints(doc string) Hints {
	if doc == "" {
		return Hints{}
	}
	// ghostty wraps doc prose at ~80 cols, and Doc preserves those as
	// literal "\n"s, so a single sentence's words can be split across
	// lines. Regexes/sentence-splitting need that normalized back to
	// single spaces first, or a wrap point mid-pattern silently breaks
	// the match.
	flat := strings.Join(strings.Fields(doc), " ")

	var h Hints
	if m := reSince.FindStringSubmatch(flat); m != nil {
		h.Since = m[1]
	}
	if m := reGenerateCmd.FindString(flat); m != "" {
		h.GenerateCmd = m
	}
	h.Platform = platformOf(doc)
	for _, np := range notePatterns {
		if np.re.MatchString(flat) {
			h.Notes = append(h.Notes, np.note)
		}
	}
	return h
}

// platformOf reports which platforms doc restricts the whole setting to,
// joined with "+" (e.g. "GTK+Linux"), or "" if unrestricted/unclear.
//
// ghostty's docs state this both ways — "only supported on macOS" and
// "GTK only." — so both "only ... TOKEN" and "TOKEN ... only" orderings
// are checked, within the same sentence and (for the forward case) cut
// off before a trailing contrastive clause that names an *unsupported*
// platform by way of explanation (e.g. "...only on macOS, since Linux
// builds are distributed via package managers instead.").
func platformOf(doc string) string {
	prose := stripBulletLines(doc)
	found := map[string]bool{}
	for _, sentence := range splitSentences(prose) {
		lower := strings.ToLower(sentence)
		idx := strings.Index(lower, "only")
		if idx < 0 {
			continue
		}

		fwdEnd := len(sentence)
		for _, cut := range []string{",", " since ", " because ", " as "} {
			if i := strings.Index(sentence[idx:], cut); i >= 0 && idx+i < fwdEnd {
				fwdEnd = idx + i
			}
		}
		fwdClause := sentence[idx:fwdEnd]

		bwdStart := idx - 20
		if bwdStart < 0 {
			bwdStart = 0
		}
		bwdClause := sentence[bwdStart:idx]

		for _, tok := range platformTokens {
			re := platformTokenRe[tok]
			if re.MatchString(fwdClause) || re.MatchString(bwdClause) {
				found[tok] = true
			}
		}
	}
	if len(found) == 0 {
		return ""
	}
	out := make([]string, 0, len(found))
	for _, tok := range platformTokens {
		if found[tok] {
			out = append(out, tok)
		}
	}
	sort.Strings(out) // stable, alphabetical: matches scripts/assess-config output
	return strings.Join(out, "+")
}

// stripBulletLines drops per-value enum bullet lines (e.g. "* `non-native`
// - (macOS only) ...") before platform-restriction sentences are mined, so
// a note about one specific enum value doesn't make the whole setting look
// platform-restricted.
func stripBulletLines(doc string) string {
	lines := strings.Split(doc, "\n")
	kept := lines[:0:0]
	for _, l := range lines {
		if reBulletLine.MatchString(strings.TrimSpace(l)) {
			continue
		}
		kept = append(kept, l)
	}
	return strings.Join(kept, " ")
}

func splitSentences(s string) []string {
	s = strings.Join(strings.Fields(s), " ")
	return strings.Split(s, ". ")
}
