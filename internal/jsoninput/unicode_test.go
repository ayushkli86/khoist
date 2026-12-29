package jsoninput

import "testing"

func TestValidUnicodeEscapes(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{name: "plain text", input: "plain text", want: true},
		{name: "escaped quote", input: "\"escaped quote: \\\"yes\\\"\"", want: true},
		{name: "BMP character", input: "\"\\u00e6\"", want: true},
		{name: "complete surrogate pair", input: "\"\\ud83d\\ude00\"", want: true},
		{name: "literal surrogate escape text", input: "\"\\\\ud83d\"", want: true},
		{name: "unpaired high surrogate", input: "\"\\ud83d\"", want: false},
		{name: "unpaired low surrogate", input: "\"\\ude00\"", want: false},
		{name: "high surrogate followed by ordinary escape", input: "\"\\ud83d\\n\"", want: false},
		{name: "non-hexadecimal escape", input: "\"\\u12xz\"", want: false},
		{name: "truncated Unicode escape", input: "\"\\u123", want: false},
		{name: "trailing backslash", input: "\"unfinished\\", want: false},
		{
			name:  "high surrogate followed by non-surrogate",
			input: "\"\\ud83d\\u0041\"",
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ValidUnicodeEscapes([]byte(tt.input)); got != tt.want {
				t.Errorf("ValidUnicodeEscapes(%q) = %t, want %t", tt.input, got, tt.want)
			}
		})
	}
}
