package userinput

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "  hello  world",
			expected: []string{"hello", "world"},
		},
	}
	for ind, c := range cases {
		words := CleanInput(c.input)
		if len(words) != len(cases[ind].expected) {
			t.Errorf("the len is not true")
		}
		for i, word := range words {
			if word != c.expected[i] {
				t.Errorf("the word is fasle")
			}
		}
	}
}
