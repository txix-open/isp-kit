package schema

import (
	"encoding/json"
	"sort"

	"github.com/txix-open/isp-kit/errors"
)

func UIExposedPaths(data []byte) ([]string, error) { return keywordReader(data, UIExposedKeyword) }
func SensitivePaths(data []byte) ([]string, error) { return keywordReader(data, SensitiveKeyword) }

// keywordReader returns the sorted dot paths of the schema's fields marked
// with the keyword. Array elements are rendered as the canonical ".0"
// segment ("oauth.clients.0.loginEndpoint"), so the result matches the
// normalized leaf paths of rc.PlaceHolderReader and the gojsonschema field
// paths of schema validation errors.
func keywordReader(data []byte, keyword string) ([]string, error) {
	var root any
	err := json.Unmarshal(data, &root)
	if err != nil {
		return nil, errors.WithMessage(err, "unmarshal schema")
	}

	paths := make([]string, 0)
	collectTagged(root, "", &paths, keyword)
	sort.Strings(paths)

	return paths, nil
}

func collectTagged(node any, path string, paths *[]string, keyword string) {
	obj, ok := node.(map[string]any)
	if !ok {
		return
	}

	if _, marked := obj[keyword]; marked {
		p := path
		if _, isArray := obj["items"]; isArray {
			p = joinPath(path, "0")
		}
		*paths = append(*paths, p)
		return
	}

	if props, ok := obj["properties"].(map[string]any); ok {
		for name, child := range props {
			collectTagged(child, joinPath(path, name), paths, keyword)
		}
	}

	// Array elements are rendered as the canonical ".0" segment.
	switch items := obj["items"].(type) {
	case map[string]any:
		collectTagged(items, joinPath(path, "0"), paths, keyword)
	case []any:
		for _, item := range items {
			collectTagged(item, joinPath(path, "0"), paths, keyword)
		}
	}
}

func joinPath(path, name string) string {
	if path == "" {
		return name
	}
	return path + "." + name
}
