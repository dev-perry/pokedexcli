package main

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    " hello world ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "based on my assessments george you are an idiot",
			expected: []string{"based", "on", "my", "assessments", "george", "you", "are", "an", "idiot"},
		},
		{
			input:    "Sure but at what cost",
			expected: []string{"Sure", "but", "at", "what", "cost"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]

			if word != expectedWord {
				t.Errorf("expected: %v, got: %v", expectedWord, word)
				return
			}
		}
	}
}
