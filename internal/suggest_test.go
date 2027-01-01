package internal

import (
	"strings"
	"testing"
)

func TestSuggestFunction(t *testing.T) {
	tests := []struct{ in, want string }{
		{"tolower", "lower"},
		{"to_upper", "upper"},
		{"lenght", "length"}, //nolint:misspell // intentional typo
		{"len", "length"},
		{"startswith", "starts_with"},
		{"substring", "substr"},
		{"contains", "contains_substr"},
		{"string", "to_string"},
		{"xyz", ""},
		{"now", ""}, // one edit from pow, but too short to be a likely typo
		{"f", ""},
	}
	for _, tc := range tests {
		if got := suggestFunction(tc.in); got != tc.want {
			t.Errorf("suggestFunction(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestUnknownFunction_Suggestion(t *testing.T) {
	for query, want := range map[string]string{
		`select toLower(title) from *`: `syntax error: unknown function "tolower"; did you mean "lower"?`,
		`select xyz(title) from *`:     `syntax error: unknown function "xyz"`,
	} {
		_, err := ParseProgram(strings.NewReader(query))
		if err == nil || !strings.HasSuffix(err.Error(), want) {
			t.Errorf("ParseProgram(%q) error = %v, want suffix %q", query, err, want)
		}
	}
}
