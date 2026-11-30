// generated from spec: libaql.spec.md sha256:5b571ff4c9f706301edc911e62c936badb3abde9c910bb1babf4abb79a93d638
// tests by: anthropic-claude-opus-5-5

package aqltest

import (
	"strings"
	"testing"
)

func TestSyntaxMessages(t *testing.T) {
	forty := strings.Repeat("abcdefghij", 4)
	runErrorCases(t, []errorCase{
		// EXAMPLE: long_word_is_cut
		{"long_word_is_cut", false, `SELECT * FROM tickets WHERE status = abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwx`,
			"text goes in single quotes: write 'abcdefghijklmnopqrstuvwxyzabcdefghijklmn...' instead of abcdefghijklmnopqrstuvwxyzabcdefghijklmn..."},
		// Boundary of MaxEcho: a word of 40 characters is not cut.
		{"word_of_forty_characters", false, `SELECT * FROM tickets WHERE status = ` + forty,
			"text goes in single quotes: write '" + forty + "' instead of " + forty},
		// EXAMPLE: long_function_name_is_cut
		{"long_function_name_is_cut", false, `SELECT abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrs(estimate) FROM tickets`,
			"unknown function ABCDEFGHIJKLMNOPQRSTUVWXYZABCDEFGHIJKLMN... Functions: COUNT, SUM, AVG, MIN, MAX. Example: SELECT COUNT(*) FROM tickets"},
		// EXAMPLE: cut_field_before_the_period_of_the_message
		{"cut_field_before_the_period_of_the_message", false, `SELECT t.id FROM tickets t JOIN projects p ON abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrs p.id`,
			"cannot read the statement at position 93 (p.id): expected = after the field abcdefghijklmnopqrstuvwxyzabcdefghijklmn..." + readTail},
		// EXAMPLE: function_name_with_another_letter
		{"function_name_with_another_letter", false, `SELECT zähle(id) FROM tickets`,
			"unknown function ZäHLE. Functions: COUNT, SUM, AVG, MIN, MAX. Example: SELECT COUNT(*) FROM tickets"},
		// EXAMPLE: apostrophe_hint_in_a_message
		{"apostrophe_hint_in_a_message", true, `UPDATE tickets SET name = 'Rider's cup' status = 'open' WHERE id = 'T-17'`,
			"the text that starts with the apostrophe at position 73 is not closed. The text contains an apostrophe (Rider's). Inside text, write an apostrophe twice: Rider''s"},
		// The apostrophe hint is empty when its run has more than MaxEcho characters.
		{"apostrophe_hint_with_a_long_run", false, `SELECT id FROM tickets WHERE name = '` + forty + `'s`,
			"cannot read the statement at position 79 (s): expected the end of the statement, or JOIN, WHERE, GROUP BY, HAVING, ORDER BY, LIMIT in this order." + readTail},
		// The apostrophe hint in S02.
		{"apostrophe_hint_in_s01", false, `SELECT id FROM tickets WHERE note = 'don't' [`,
			"the text that starts with the apostrophe at position 43 is not closed. The text contains an apostrophe (don't). Inside text, write an apostrophe twice: don''t"},
		{"apostrophe_hint_in_s02", false, `SELECT id FROM tickets WHERE a = "don't" [`,
			"unexpected character [ at position 42. Remove it, or put the text in single quotes: 'like this'. The text contains an apostrophe (don't). Inside text, write an apostrophe twice: don''t"},
		// W08 with other numbers.
		{"three_fields_two_values", true, `INSERT INTO tickets (a, b, c) VALUES (1, 2)`,
			"3 fields but 2 values. Write one value for each field: INSERT INTO entity (field, ...) VALUES ('value', ...)"},
	})
}

// A guide with other entities and another example changes the placeholders.
func TestPlaceholdersOfTheGuide(t *testing.T) {
	g := guide
	g.Entities = []string{"features", "releases"}
	g.Example = "SELECT id FROM features"
	_, err := parseWith(`SELECT * FROM`, g)
	expectSyntax(t, err, "cannot read the statement at the end of the statement: expected an entity (features, releases). Form: "+readForm+". Example: SELECT id FROM features")
	_, err = parseWith(`SELECT foo(x) FROM features`, g)
	expectSyntax(t, err, "unknown function FOO. Functions: COUNT, SUM, AVG, MIN, MAX. Example: SELECT COUNT(*) FROM features")
}
