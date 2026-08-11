package ghostty

import (
	"sort"
	"strings"
)

// Option describes a single ghostty config directive as reported by
// `ghostty +show-config --default --docs`.
type Option struct {
	Key      string
	Category string
	Default  string   // first default value (display convenience)
	Defaults []string // all default values; len > 1 for repeatable keys
	Doc      string   // full doc text, blank lines preserved as \n\n
	Summary  string   // first sentence/line of Doc, for list views
	Hints    Hints    // best-effort facts mined from Doc; see hints.go
}

// Repeatable reports whether ghostty allows this key to be set multiple
// times (e.g. keybind, font-family, custom-shader).
func (o Option) Repeatable() bool {
	return len(o.Defaults) > 1
}

// Options returns the full set of known config options, sourced live from
// the installed ghostty binary.
func Options() ([]Option, error) {
	out, err := run("+show-config", "--default", "--docs")
	if err != nil {
		return nil, err
	}
	return parseOptions(out), nil
}

func parseOptions(raw string) []Option {
	var order []string
	byKey := make(map[string]*Option)
	var docLines []string
	lastDoc := ""

	flushDoc := func() string {
		doc := strings.TrimSpace(strings.Join(docLines, "\n"))
		docLines = docLines[:0]
		return doc
	}

	for _, line := range strings.Split(raw, "\n") {
		switch {
		case strings.HasPrefix(line, "# "):
			docLines = append(docLines, strings.TrimPrefix(line, "# "))
		case line == "#":
			docLines = append(docLines, "")
		case strings.TrimSpace(line) == "":
			// blank separator; leave any accumulated doc alone, it'll
			// either be flushed by the next key or discarded when a new
			// comment block starts (comment blocks always begin fresh
			// after an option line in ghostty's output).
		default:
			key, value, ok := splitKV(line)
			if !ok {
				continue
			}
			if existing, seen := byKey[key]; seen {
				// repeated key (e.g. keybind, font-family): accumulate
				// defaults, discard any interstitial doc noise.
				existing.Defaults = append(existing.Defaults, value)
				flushDoc()
				continue
			}
			doc := flushDoc()
			if doc == "" {
				doc = lastDoc
			} else {
				lastDoc = doc
			}
			opt := &Option{
				Key:      key,
				Category: CategoryFor(key),
				Default:  value,
				Defaults: []string{value},
				Doc:      doc,
				Summary:  summarize(doc),
				Hints:    computeHints(doc),
			}
			byKey[key] = opt
			order = append(order, key)
		}
	}

	opts := make([]Option, 0, len(order))
	for _, k := range order {
		opts = append(opts, *byKey[k])
	}
	sort.Slice(opts, func(i, j int) bool { return opts[i].Key < opts[j].Key })
	return opts
}

func splitKV(line string) (key, value string, ok bool) {
	idx := strings.Index(line, " = ")
	if idx < 0 {
		return "", "", false
	}
	key = strings.TrimSpace(line[:idx])
	if key == "" || strings.ContainsAny(key, " \t") {
		return "", "", false
	}
	value = strings.TrimSpace(line[idx+3:])
	return key, value, true
}

func summarize(doc string) string {
	if doc == "" {
		return ""
	}
	para := strings.SplitN(doc, "\n\n", 2)[0]
	para = strings.Join(strings.Fields(para), " ")
	if idx := strings.Index(para, ". "); idx > 0 {
		return para[:idx+1]
	}
	return para
}
