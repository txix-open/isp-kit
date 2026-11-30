package rc

import (
	"encoding/json"
	"regexp"
	"strings"

	"github.com/txix-open/bellows"
	"github.com/txix-open/isp-kit/errors"
)

var (
	variableRefPattern = regexp.MustCompile(`_Var\((.*?)\)`)

	// arrayIndexPattern renders the array segments bellows adds to leaf keys
	// ("clients.[0].name") as the canonical ".0" element segment
	arrayIndexPattern = regexp.MustCompile(`\.\[\d+\]`)
)

// Leaf is a string leaf of a config document: its raw value, the variable
// references it contains (de-duplicated, in order of first occurrence), and
// whether it is a composite JSON string. The Composite flag is consumer
// policy: the secret write policy skips composite leaves on sensitive paths
// (report-only) but counts their refs on ui-exposed paths, and the audit
// reports them.
type Leaf struct {
	Value     string
	Refs      []string
	Composite bool
}

// PlaceHolderReader walks the config document once and returns every string
// leaf keyed by its dot path. Array elements are rendered as the canonical
// ".0" segment ("oauth.clients.0.loginEndpoint"), so all elements of an
// array live under the same path in the same format as the gojsonschema
// field paths of schema validation errors and as the paths returned by
// rc/schema. The order of leaves under one path is not guaranteed.
func PlaceHolderReader(data []byte) (map[string][]Leaf, error) {
	var root any
	err := json.Unmarshal(data, &root)
	if err != nil {
		return nil, errors.WithMessage(err, "unmarshal config value")
	}

	leaves := make(map[string][]Leaf)
	for key, value := range bellows.Flatten(root) {
		value, ok := value.(string)
		if !ok {
			continue
		}
		path := arrayIndexPattern.ReplaceAllString(key, ".0")
		leaves[path] = append(leaves[path], Leaf{
			Value:     value,
			Refs:      variableRefs(value),
			Composite: isCompositeJSONString(value),
		})
	}

	return leaves, nil
}

// variableRefs extracts the _Var(name) references from value, de-duplicated
// in order of first occurrence.
func variableRefs(value string) []string {
	matches := variableRefPattern.FindAllStringSubmatch(value, -1)
	if len(matches) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(matches))
	names := make([]string, 0, len(matches))
	for _, match := range matches {
		name := match[1]
		if _, dup := seen[name]; dup {
			continue
		}
		seen[name] = struct{}{}
		names = append(names, name)
	}
	return names
}

// isCompositeJSONString reports whether value is a JSON-encoded composite
// value: a non-empty string that, trimmed of surrounding whitespace, starts
// with '{' or '[' and unmarshals to a JSON object or array. JSON scalars
// ("42", "\"text\"") and malformed JSON are not composite.
func isCompositeJSONString(value string) bool {
	trimmed := strings.TrimLeft(value, " \t\r\n")
	if len(trimmed) == 0 {
		return false
	}
	if trimmed[0] != '{' && trimmed[0] != '[' {
		return false
	}
	var node any
	err := json.Unmarshal([]byte(trimmed), &node)
	if err != nil {
		return false
	}
	switch node.(type) {
	case map[string]any, []any:
		return true
	default:
		return false
	}
}

// SingleVariableRef reports whether value consists of exactly one _Var(name)
// reference with no surrounding text, and returns the referenced name.
// Mixed values ("prefix _Var(a)"), multiple references and plain strings are
// not single references.
func SingleVariableRef(value string) (string, bool) {
	match := variableRefPattern.FindStringSubmatch(value)
	if match == nil || match[0] != value {
		return "", false
	}
	return match[1], true
}
