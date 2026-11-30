package rc

import (
	"encoding/json"
	"regexp"
	"strings"

	"github.com/txix-open/isp-kit/errors"
	"github.com/txix-open/isp-kit/rc/schema"
)

var variableRefPattern = regexp.MustCompile(`_Var\((.*?)\)`)

// IsCompositeJSONString reports whether value is a JSON-encoded composite
// value: a non-empty string that, trimmed of surrounding whitespace, starts
// with '{' or '[' and unmarshals to a JSON object or array. JSON scalars
// ("42", "\"text\"") and malformed JSON are not composite.
func IsCompositeJSONString(value string) bool {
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

// collectVariableRefs collects the canonical paths of the config value's
// string leaves that contain _Var(name) references, mapped to the referenced
// names (de-duplicated, in order of first occurrence). When skipComposite is
// true, composite JSON string leaves are ignored.
func collectVariableRefs(data []byte, skipComposite bool) (map[string][]string, error) {
	var root any
	err := json.Unmarshal(data, &root)
	if err != nil {
		return nil, errors.WithMessage(err, "unmarshal config value")
	}

	refs := make(map[string][]string)
	var collect func(node any, path []string)
	collect = func(node any, path []string) {
		switch v := node.(type) {
		case map[string]any:
			for key, child := range v {
				collect(child, append(path, key))
			}
		case []any:
			for _, item := range v {
				collect(item, schema.ArraySegments(path))
			}
		case string:
			if skipComposite && IsCompositeJSONString(v) {
				return
			}
			matches := variableRefPattern.FindAllStringSubmatch(v, -1)
			if len(matches) == 0 {
				return
			}
			seen := make(map[string]struct{}, len(matches))
			names := make([]string, 0, len(matches))
			for _, m := range matches {
				name := m[1]
				if _, dup := seen[name]; dup {
					continue
				}
				seen[name] = struct{}{}
				names = append(names, name)
			}
			canonical := schema.CanonicalPath(path)
			refs[canonical] = append(refs[canonical], names...)
		}
	}
	collect(root, nil)

	return refs, nil
}

func PlaceHolderReader(data []byte) (map[string][]string, error) {
	return collectVariableRefs(data, true)
}

func VariableRefReport(data []byte) (map[string][]string, error) {
	return collectVariableRefs(data, false)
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
