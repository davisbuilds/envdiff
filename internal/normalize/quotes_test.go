package normalize

import "testing"

func TestStripMatchedQuotesRemovesOnlyAMatchedOuterPair(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  string
	}{
		{"double", `"hello world"`, "hello world"},
		{"single", `'hello world'`, "hello world"},
		{"empty double", `""`, ""},
		{"mismatched", `"hello'`, `"hello'`},
		{"backticks", "`hello`", "`hello`"},
		{"length one quote", `"`, `"`},
		{"length one letter", "a", "a"},
		{"empty", "", ""},
		{"unquoted", "plain", "plain"},
		{"only outer pair", `"'nested'"`, `'nested'`},
		{"surrounding space kept", ` "x" `, ` "x" `},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := StripMatchedQuotes(test.value); got != test.want {
				t.Fatalf("StripMatchedQuotes(%q) = %q, want %q", test.value, got, test.want)
			}
		})
	}
}
