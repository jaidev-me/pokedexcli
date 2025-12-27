package main

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "Jaidev Singh",
			expected: []string{"jaidev", "singh"},
		},
		{
			input:    "  hello   world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "UPPERCASE",
			expected: []string{"uppercase"},
		},
		{
			input:    "",
			expected: []string{},
		},
	}

	for _, c := range cases {
		actual := clearInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("cleanInput(%q) returned %d words, expected %d", c.input, len(actual), len(c.expected))
		}

		for i, word := range actual {
			if word != c.expected[i] {
				t.Errorf("cleanInput(%q)[%d] = %q, expected %q", c.input, i, word, c.expected[i])
			}
		}
	}
}
