// Command assess-config mines the installed ghostty binary's live config
// docs (the same source internal/ghostty.Options reads) and produces a
// best-effort, per-setting classification: value type, valid/possible
// values when the docs state them unambiguously, platform restrictions
// (macOS/Linux/GTK/...), the ghostty version a setting was introduced in,
// and — for settings whose default is empty — what the docs say that
// empty default actually means.
//
// This is analysis tooling, not something boo consumes at runtime: the
// output is a TOON file meant to be read side-by-side with the doc
// snapshot (see scripts/snapshot-upstream-docs.sh) so each classification
// can be manually checked against its source docs. Heuristics here will
// misfire on some settings — that's expected and is exactly what the
// side-by-side comparison is for.
package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/cobyism/boo/internal/ghostty"
)

type row struct {
	key         string
	category    string
	kind        string
	repeatable  bool
	def         string
	defAmbig    bool // default varies by platform/build or has multiple built-ins
	valid       string
	validAmbig  bool
	generateCmd string // e.g. "ghostty +list-fonts", when the doc names one instead of enumerating values
	platform    string
	since       string
	emptyMeans  string
}

func main() {
	opts, err := ghostty.Options()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	version, err := ghosttyVersion()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	rows := make([]row, 0, len(opts))
	for _, o := range opts {
		rows = append(rows, classify(o))
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].key < rows[j].key })

	outDir := fmt.Sprintf("docs/upstream/%s", version)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	outPath := outDir + "/assessment.toon"
	f, err := os.Create(outPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	defer f.Close()

	w := bufio.NewWriter(f)
	writeTOON(w, version, rows)
	if err := w.Flush(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Println("wrote", outPath)
}

func ghosttyVersion() (string, error) {
	out, err := exec.Command("ghostty", "--version").Output()
	if err != nil {
		return "", err
	}
	fields := strings.Fields(strings.SplitN(string(out), "\n", 2)[0])
	if len(fields) < 2 {
		return "", fmt.Errorf("unexpected `ghostty --version` output: %q", out)
	}
	return fields[1], nil
}

// --- classification -------------------------------------------------------

var (
	reBool     = regexp.MustCompile(`^(?:true|false)$`)
	reInt      = regexp.MustCompile(`^-?\d+$`)
	reFloat    = regexp.MustCompile(`^-?\d*\.\d+$`)
	reHexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	reKV       = regexp.MustCompile(`^[^=:]+[=:]`) // "N=#hex", "wght=400", "title:\"...\",action:\"...\""

	reSince = regexp.MustCompile(`(?i)Available since:?\s+(\d+\.\d+(?:\.\d+)?)`)
	// Ghostty has no Windows build, so "Windows" is deliberately excluded:
	// the plain-English plural "windows" (GUI windows, e.g. "applies to new
	// windows") vastly outnumbers any OS reference and would otherwise be a
	// constant false positive.
	rePlatform   = regexp.MustCompile(`\b(macOS|Linux|GTK Wayland|GTK)\b`)
	reParenOnly  = regexp.MustCompile(`(?i)\([a-z ]+ only\)`) // per-value notes like "(macOS only)" inside enum bullets
	reIntRange   = regexp.MustCompile("(?i)integers? between `?(-?\\d+)`? and `?(-?\\d+)`?")
	reClampFloat = regexp.MustCompile(`(?i)less than (-?\d+(?:\.\d+)?) or greater than (-?\d+(?:\.\d+)?) will be clamped`)
	// Generic "a value between X and Y" phrasing: a range is stated, but
	// unlike reIntRange it doesn't say "integers", so whether fractional
	// values are allowed (e.g. minimum-contrast's "1.1 is a good value"
	// despite bounds of 1 and 21) can't be inferred from the bound digits
	// alone. Reported as an ambiguous range rather than guessed.
	reValueRange = regexp.MustCompile(`(?i)\bvalues? (?:is |are |can be )?between (-?\d+(?:\.\d+)?) and (-?\d+(?:\.\d+)?)`)
	reValidHdr   = regexp.MustCompile(`(?i)^(?:valid|available) values`)
	reBullet     = regexp.MustCompile("^\\*\\s+`([^`]+)`")
	// reGenerateCmd catches docs that point at a `ghostty +list-X`
	// introspection command instead of enumerating values inline (e.g.
	// font-family -> `ghostty +list-fonts`). This is a literal, unambiguous
	// substring — no prose-shape heuristics involved — and is a stronger
	// signal than the bulleted-list mining below: it means the valid set
	// isn't fixed at all, but must be queried from the running binary.
	reGenerateCmd = regexp.MustCompile(`\bghostty \+list-[a-zA-Z-]+`)
)

func classify(o ghostty.Option) row {
	r := row{
		key:        o.Key,
		category:   o.Category,
		repeatable: o.Repeatable(),
		def:        display(o.Default),
	}
	if r.repeatable {
		distinct := map[string]bool{}
		for _, d := range o.Defaults {
			distinct[d] = true
		}
		if len(distinct) > 1 {
			r.defAmbig = true
			r.def = fmt.Sprintf("(%d built-in defaults)", len(o.Defaults))
		}
	}

	lines := strings.Split(o.Doc, "\n")
	prose := stripBulletsAndParens(lines)
	// ghostty wraps doc prose at ~80 cols, so a single sentence's words can
	// be split across raw lines by "\n" rather than " ". Regexes that match
	// across word boundaries (ranges, "Available since", ...) need that
	// normalized back to single spaces first, or a wrap point mid-pattern
	// silently breaks the match.
	flat := strings.Join(strings.Fields(o.Doc), " ")

	r.since = firstMatch(reSince, flat)
	r.platform = platformOf(prose)
	r.generateCmd = reGenerateCmd.FindString(flat)
	var kindHint string
	r.valid, kindHint, r.validAmbig = validValues(flat, lines)
	if r.generateCmd != "" && kindHint == "" {
		kindHint = "enum-dynamic"
	}
	r.kind = kindOf(o, r, kindHint)
	if o.Default == "" && !r.repeatable {
		r.emptyMeans = emptyMeaning(flat)
	}
	return r
}

func kindOf(o ghostty.Option, r row, kindHint string) string {
	switch {
	case r.repeatable && reKV.MatchString(o.Default):
		return "compound"
	case r.repeatable:
		return "repeated-string"
	case kindHint != "":
		return kindHint
	case reBool.MatchString(o.Default):
		return "bool"
	case reHexColor.MatchString(o.Default):
		return "color"
	case reInt.MatchString(o.Default):
		return "int"
	case reFloat.MatchString(o.Default):
		return "float"
	case o.Default == "":
		return "string?" // shape gives no signal; see valid/emptyMeans/doc
	default:
		return "string"
	}
}

// validValues extracts an unambiguous set of valid values or numeric range
// from the doc, when the doc states one explicitly via a "Valid values"
// bulleted list or an "integers between X and Y" / clamped-float phrasing.
// kindHint reports what that constraint implies about the value's type
// ("int", "float", or "enum"), when it could be determined.
func validValues(flat string, lines []string) (valid, kindHint string, ambiguous bool) {
	if m := reIntRange.FindStringSubmatch(flat); m != nil {
		return m[1] + ".." + m[2], "int", false
	}
	if m := reClampFloat.FindStringSubmatch(flat); m != nil {
		return m[1] + ".." + m[2], "float", false
	}
	if m := reValueRange.FindStringSubmatch(flat); m != nil {
		return m[1] + ".." + m[2], "", true
	}

	// Bulleted "Valid values [are]:" list.
	start := -1
	for i, l := range lines {
		if reValidHdr.MatchString(strings.TrimSpace(l)) {
			start = i
			break
		}
	}
	if start < 0 {
		return "", "", false
	}
	var vals []string
	sawNonBullet := false
	for _, l := range lines[start+1:] {
		t := strings.TrimSpace(l)
		if t == "" {
			continue
		}
		if m := reBullet.FindStringSubmatch(t); m != nil {
			vals = append(vals, m[1])
			continue
		}
		if strings.HasPrefix(t, "*") {
			// bullet without a backtick token (e.g. "a nonnegative integer
			// specifying ..." prose) — can't express as an enum value.
			sawNonBullet = true
			continue
		}
		// Continuation/description line for the previous bullet; ignore.
	}
	if len(vals) == 0 {
		return "", "", false
	}
	return strings.Join(vals, "|"), "enum", sawNonBullet
}

// reOnlyClauseEnd marks where an "only supported on X" clause tends to end
// before a trailing explanation that mentions other, unsupported platforms
// by way of contrast (e.g. "...only on macOS, since Linux is distributed
// via package managers instead."). Only platforms named before this cut
// count as restrictions.
var reOnlyClauseEnd = regexp.MustCompile(`(?i),| since | because | as `)

func platformOf(prose string) string {
	found := map[string]bool{}
	for _, sentence := range splitSentences(prose) {
		idx := strings.Index(strings.ToLower(sentence), "only")
		if idx < 0 {
			continue
		}
		clause := sentence[idx:]
		if loc := reOnlyClauseEnd.FindStringIndex(clause); loc != nil {
			clause = clause[:loc[0]]
		}
		for _, m := range rePlatform.FindAllString(clause, -1) {
			found[normalizePlatform(m)] = true
		}
	}
	if len(found) == 0 {
		return ""
	}
	out := make([]string, 0, len(found))
	for p := range found {
		out = append(out, p)
	}
	sort.Strings(out)
	return strings.Join(out, "+")
}

func normalizePlatform(s string) string {
	switch strings.ToLower(s) {
	case "macos":
		return "macOS"
	case "linux":
		return "Linux"
	default:
		return "GTK" // "GTK" or "GTK Wayland"
	}
}

func emptyMeaning(doc string) string {
	sentences := splitSentences(doc)
	for _, s := range sentences {
		if strings.Contains(strings.ToLower(s), "empty") {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

// stripBulletsAndParens removes enum-bullet lines and inline "(X only)"
// per-value annotations before platform-restriction sentences are mined,
// so a bullet like "* `non-native` - (macOS only) ..." doesn't make the
// whole setting look macOS-only.
func stripBulletsAndParens(lines []string) string {
	var kept []string
	for _, l := range lines {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "*") {
			continue
		}
		kept = append(kept, reParenOnly.ReplaceAllString(l, ""))
	}
	return strings.Join(kept, " ")
}

func splitSentences(s string) []string {
	s = strings.Join(strings.Fields(s), " ")
	return strings.Split(s, ". ")
}

func firstMatch(re *regexp.Regexp, s string) string {
	m := re.FindStringSubmatch(s)
	if m == nil {
		return ""
	}
	return m[1]
}

func display(s string) string {
	if s == "" {
		return "(empty)"
	}
	return s
}

// --- TOON output ------------------------------------------------------

func writeTOON(w *bufio.Writer, version string, rows []row) {
	fmt.Fprintf(w, "ghosttyVersion: %s\n", version)
	fmt.Fprintf(w, "settings[%d]{key,category,kind,repeatable,default,defaultAmbiguous,valid,validAmbiguous,generateCmd,platform,since,emptyMeans}:\n", len(rows))
	for _, r := range rows {
		fields := []string{
			r.key,
			r.category,
			r.kind,
			strconv.FormatBool(r.repeatable),
			r.def,
			strconv.FormatBool(r.defAmbig),
			r.valid,
			strconv.FormatBool(r.validAmbig),
			r.generateCmd,
			r.platform,
			r.since,
			r.emptyMeans,
		}
		enc := make([]string, len(fields))
		for i, f := range fields {
			enc[i] = toonField(f)
		}
		fmt.Fprintf(w, "  %s\n", strings.Join(enc, ","))
	}
}

// toonField quotes a value per TOON's rules when required: empty string,
// leading/trailing whitespace, reserved words, number-looking text, or text
// containing the delimiter/quote/colon/bracket/brace/backslash.
func toonField(s string) string {
	needsQuote := s == "" ||
		s != strings.TrimSpace(s) ||
		s == "true" || s == "false" || s == "null" ||
		looksNumeric(s) ||
		strings.HasPrefix(s, "-") || strings.HasPrefix(s, "#") ||
		strings.ContainsAny(s, ",:\"\\[]{}")
	if !needsQuote {
		return s
	}
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

func looksNumeric(s string) bool {
	if _, err := strconv.ParseFloat(s, 64); err == nil {
		return true
	}
	return false
}
