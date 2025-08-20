package main

import (
	"bytes"
	"strings"
	"testing"
)

func runInput(input string) string {
	in := strings.NewReader(input)
	var out bytes.Buffer
	RunRepl(in, &out)
	return out.String()
}

func TestRepl(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "Valid SELECT",
			input:    "SELECT\n",
			expected: []string{"db >"},
		},
		{
			name:     "Valid INSERT and SELECT",
			input:    "INSERT 1 user email\nSELECT\n",
			expected: []string{"db >", "1 user email"},
		},
		{
			name:     "Syntax error (too few args)",
			input:    "INSERT 1 user\n",
			expected: []string{"Syntax error"},
		},
		{
			name:     "Non-numeric ID",
			input:    "INSERT abc user email\n",
			expected: []string{"Syntax error"},
		},
		{
			name:     "Negative ID",
			input:    "INSERT -1 user email\n",
			expected: []string{"ID must be a positive integer."},
		},
		{
			name:     "Unrecognized keyword",
			input:    "UPDATE 1 user email\n",
			expected: []string{"Unrecognized keyword"},
		},
		{
			name:     "Unrecognized meta command",
			input:    ".badcmd\n",
			expected: []string{"Unrecognized input"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output := runInput(tt.input)
			for _, exp := range tt.expected {
				if !strings.Contains(output, exp) {
					t.Errorf("expected %q in output, got: %s", exp, output)
				}
			}
		})
	}
}
