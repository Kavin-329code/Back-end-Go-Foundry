// Must be in the same package ("main") so it can call cleanInput directly.
package main

// Import Go's built-in "testing" framework.
import (
	"testing"
)

// Test function names MUST start with "Test" (capital T) and accept (t *testing.T).
// "t" is the testing controller used to report failures.
func TestCleanInput(t *testing.T) {
	// Define a slice of anonymous structs ("cases") to hold our test inputs
	// and the exact outputs we expect back (table-driven testing).
	cases := []struct {
		input    string
		expected []string
	}{
		{
			// Case 1: Extra spaces at the start, middle, and end
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			// Case 2: Mixed uppercase and lowercase Pokemon names
			input:    "Charmander Bulbasaur PIKACHU",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		},
		{
			// Case 3: Only whitespace should return an empty slice
			input:    "   ",
			expected: []string{},
		},
	}

	// Loop through every test case in the "cases" slice.
	// "_" ignores the index number; "c" holds the current test case struct.
	for _, c := range cases {
		// Run our actual function using the test case's input.
		actual := cleanInput(c.input)

		// First check: Do the actual output and expected output have the same number of words?
		if len(actual) != len(c.expected) {
			// Report a failure with a clear message, then "continue" to the next test case
			// so we don't accidentally cause an index-out-of-range crash below.
			t.Errorf("lengths don't match: '%v' vs '%v'", actual, c.expected)
			continue
		}

		// Second check: Loop through each word index ("i") and compare them one by one.
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]

			// If any single word doesn't match what we expected, fail the test.
			if word != expectedWord {
				t.Errorf("cleanInput(%v) == %v, expected %v", c.input, actual, c.expected)
			}
		}
	}
}
