package evaluation

import "testing"

func evaluateParityCondition(value interface{}, op string, values ...string) bool {
	flag := &Flag{
		Key:      "parity",
		Variants: map[string]*Variant{"on": {Key: "on"}},
		Segments: []*Segment{{
			Conditions: [][]*Condition{{{
				Selector: []string{"context", "user", "user_properties", "property"},
				Op:       op, Values: values,
			}}},
			Variant: "on",
		}},
	}
	context := map[string]interface{}{"user": map[string]interface{}{
		"user_properties": map[string]interface{}{"property": value},
	}}
	_, ok := engine.Evaluate(context, []*Flag{flag})["parity"]
	return ok
}

func TestRegexRequiresWholePropertyMatch(t *testing.T) {
	for _, tc := range []struct {
		name, filter, value, op string
		want                    bool
	}{
		{"substring match", "foo", "prefix-foo-suffix", OpRegexMatch, false},
		{"substring inverse", "foo", "prefix-foo-suffix", OpRegexDoesNotMatch, true},
		{"whole match", "foo", "foo", OpRegexMatch, true},
		{"whole inverse", "foo", "foo", OpRegexDoesNotMatch, false},
		{"invalid pattern match", "a)|(b", "abc", OpRegexMatch, false},
		{"invalid pattern inverse", "a)|(b", "abc", OpRegexDoesNotMatch, true},
		{"unterminated quote match", `\Qabc`, "abc", OpRegexMatch, true},
		{"unterminated quote inverse", `\Qabc`, "abc", OpRegexDoesNotMatch, false},
		{"alternation prefers whole match", "a|ab", "ab", OpRegexMatch, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := evaluateParityCondition(tc.value, tc.op, tc.filter); got != tc.want {
				t.Fatalf("match = %t, want %t", got, tc.want)
			}
		})
	}
}

func TestVersionBuildMetadataAndInvalidFallback(t *testing.T) {
	for _, tc := range []struct {
		name, value, op, filter string
		want                    bool
	}{
		{"metadata greater", "1.2.3+build", OpVersionGreaterThan, "1.2.2", true},
		{"metadata less false", "1.2.3+build", OpVersionLessThan, "1.2.2", false},
		{"metadata equality", "1.2.3+build", OpVersionLessThanEquals, "1.2.3", true},
		{"filter metadata", "1.2.2", OpVersionLessThan, "1.2.3+build", true},
		{"metadata ignores build", "1.2.3+new", OpVersionGreaterThan, "1.2.3+old", false},
		{"invalid less", "alpha", OpVersionLessThan, "beta", true},
		{"invalid greater", "beta", OpVersionGreaterThan, "alpha", true},
		{"invalid less false", "beta", OpVersionLessThan, "alpha", false},
		{"invalid filter fallback", "1.2.3", OpVersionLessThan, "zebra", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := evaluateParityCondition(tc.value, tc.op, tc.filter); got != tc.want {
				t.Fatalf("match = %t, want %t", got, tc.want)
			}
		})
	}
}

func TestJSONArrayStringCoercesNonStringElements(t *testing.T) {
	for _, tc := range []struct {
		name, value, op, filter string
		want                    bool
	}{
		{"number any", `[1,2]`, OpSetContainsAny, "1", true},
		{"number inverse", `[1,2]`, OpSetDoesNotContainAny, "1", false},
		{"boolean", `[true,false]`, OpSetContainsAny, "true", true},
		{"mixed", `[1,"two",true]`, OpSetContains, "two", true},
		{"malformed trailing JSON", `[1] trailing`, OpSetContainsAny, "1", false},
		{"null dropped", `[null,"a"]`, OpSetIs, "a", true},
		{"null not coerced", `[null]`, OpSetContainsAny, "null", false},
		{"decimal", `[1.0]`, OpSetContainsAny, "1.0", true},
		{"padded decimal", `[1.50]`, OpSetContainsAny, "1.5", true},
		{"exponent", `[1e2]`, OpSetContainsAny, "100.0", true},
		{"large double", `[12345678.5]`, OpSetContainsAny, "1.23456785E7", true},
		{"small double", `[0.0001]`, OpSetContainsAny, "1.0E-4", true},
		{"beyond long range", `[12345678901234567890]`, OpSetContainsAny, "1.2345678901234567E19", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := evaluateParityCondition(tc.value, tc.op, tc.filter); got != tc.want {
				t.Fatalf("match = %t, want %t", got, tc.want)
			}
		})
	}
}
