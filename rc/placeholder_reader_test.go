package rc_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/txix-open/isp-kit/rc"
)

// singleLeaf returns the sole leaf at path, failing the test otherwise.
func singleLeaf(t *testing.T, leaves map[string][]rc.Leaf, path string) rc.Leaf {
	t.Helper()
	atPath := leaves[path]
	if len(atPath) != 1 {
		t.Fatalf("path %q has %d leaves, want exactly one: %v", path, len(atPath), atPath)
	}
	return atPath[0]
}

// leafWithValue returns the leaf at path whose raw value matches.
func leafWithValue(t *testing.T, leaves map[string][]rc.Leaf, path, value string) rc.Leaf {
	t.Helper()
	for _, leaf := range leaves[path] {
		if leaf.Value == value {
			return leaf
		}
	}
	t.Fatalf("no leaf with value %q at path %q: %v", value, path, leaves[path])
	return rc.Leaf{}
}

func TestPlaceHolderReader(t *testing.T) {
	t.Parallel()

	data := []byte(`{
		"secrets": "_Var(secret_token)",
		"plain": "no references here",
		"mixed": "prefix/_Var(a) middle _Var(b) _Var(a)",
		"list": ["_Var(c)", "nope"],
		"nested": {"arr": [{"e": "_Var(d)"}, {"e": "x"}]}
	}`)

	leaves, err := rc.PlaceHolderReader(data)
	if err != nil {
		t.Fatalf("PlaceHolderReader: %v", err)
	}

	if got := singleLeaf(t, leaves, "secrets").Refs; !reflect.DeepEqual(got, []string{"secret_token"}) {
		t.Fatalf("secrets.Refs = %v, want [secret_token]", got)
	}

	// Contains (not prefix), de-duplicated, in order of first occurrence.
	if got := singleLeaf(t, leaves, "mixed").Refs; !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Fatalf("mixed.Refs = %v, want [a b]", got)
	}

	// Array elements live under the field's canonical ".0" element path;
	// every element is a leaf.
	if got := leafWithValue(t, leaves, "list.0", "_Var(c)").Refs; !reflect.DeepEqual(got, []string{"c"}) {
		t.Fatalf("list[c].Refs = %v, want [c]", got)
	}
	if got := leafWithValue(t, leaves, "list.0", "nope").Refs; got != nil {
		t.Fatalf("list[nope].Refs = %v, want nil", got)
	}
	if got := leafWithValue(t, leaves, "nested.arr.0.e", "_Var(d)").Refs; !reflect.DeepEqual(got, []string{"d"}) {
		t.Fatalf("nested.arr.e.Refs = %v, want [d]", got)
	}
	if len(leaves["nested.arr.0.e"]) != 2 {
		t.Fatalf("nested.arr.e = %v, want 2 leaves", leaves["nested.arr.0.e"])
	}

	// String leaves without references are reported too.
	if got := singleLeaf(t, leaves, "plain").Refs; got != nil {
		t.Fatalf("plain.Refs = %v, want nil", got)
	}

	// No spurious paths.
	if len(leaves) != 5 {
		t.Fatalf("expected 5 paths, got %d: %v", len(leaves), leaves)
	}
}

func TestPlaceHolderReaderNonStringLeaves(t *testing.T) {
	t.Parallel()

	leaves, err := rc.PlaceHolderReader([]byte(`{"a": 1, "b": null, "c": {"d": []}, "e": "x"}`))
	if err != nil {
		t.Fatalf("PlaceHolderReader: %v", err)
	}
	if len(leaves) != 1 {
		t.Fatalf("leaves = %v, want a single string leaf", leaves)
	}
}

func TestPlaceHolderReaderCompositeStrings(t *testing.T) {
	t.Parallel()

	// Composite values are JSON documents stored as plain strings: they are
	// reported with the Composite flag set, the consumer decides the policy
	// (skip for the sensitive write check, report for the audit).
	compositeObj, err := json.Marshal(map[string]any{"a": "_Var(secret_token)"})
	if err != nil {
		t.Fatalf("marshal composite object: %v", err)
	}
	compositeArr, err := json.Marshal([]any{"_Var(secret_token)"})
	if err != nil {
		t.Fatalf("marshal composite array: %v", err)
	}
	data, err := json.Marshal(map[string]any{
		"composite":     string(compositeObj),
		"compositeList": string(compositeArr),
		"plain":         "_Var(secret_token)",
		"jsonScalar":    "42",
	})
	if err != nil {
		t.Fatalf("marshal test data: %v", err)
	}

	leaves, err := rc.PlaceHolderReader(data)
	if err != nil {
		t.Fatalf("PlaceHolderReader: %v", err)
	}

	for _, path := range []string{"composite", "compositeList", "plain"} {
		leaf := singleLeaf(t, leaves, path)
		if got := leaf.Refs; !reflect.DeepEqual(got, []string{"secret_token"}) {
			t.Fatalf("%s.Refs = %v, want [secret_token]", path, got)
		}
		if isCompositeJSONString(leaf.Value) != (path != "plain") {
			t.Fatalf("%s.Composite = %v, want %v", path, isCompositeJSONString(leaf.Value), path != "plain")
		}
	}

	if leaf := singleLeaf(t, leaves, "jsonScalar"); isCompositeJSONString(leaf.Value) || leaf.Refs != nil {
		t.Fatalf("jsonScalar = %+v, want a plain non-composite leaf", leaf)
	}

	if len(leaves) != 4 {
		t.Fatalf("expected 4 paths, got %d: %v", len(leaves), leaves)
	}
}

func TestSingleVariableRef(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		value string
		name  string
		isRef bool
	}{
		"single ref":        {"_Var(a)", "a", true},
		"ref with space":    {"_Var(a) ", "", false},
		"ref with prefix":   {"x_Var(a)", "", false},
		"two refs":          {"_Var(a) _Var(b)", "", false},
		"two refs adjacent": {"_Var(a)_Var(b)", "", false},
		"no ref":            {"plain value", "", false},
		"empty":             {"", "", false},
		"nested parens":     {"_Var(a(b))", "", false},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			gotName, gotRef := rc.SingleVariableRef(test.value)
			if gotRef != test.isRef || gotName != test.name {
				t.Fatalf("SingleVariableRef(%q) = (%q, %v), want (%q, %v)",
					test.value, gotName, gotRef, test.name, test.isRef)
			}
		})
	}
}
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
