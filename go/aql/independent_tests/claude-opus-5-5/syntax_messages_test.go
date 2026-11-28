// generated from spec: libaql.spec.md sha256:08d49efa6399d79816fb44ac8517bc733b4eb671e2db4cdbd33de7bd3f31e000
// tests by: claude-opus-5-5

package aqltest

import (
	"strings"
	"testing"

	aql "github.com/mge1512/aql/go/aql"
)

const word50 = "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwx" // 50 characters
const cut40 = "abcdefghijklmnopqrstuvwxyzabcdefghijklmn..."         // its first 40 and three periods

// The EXAMPLES of syntax-messages, and further cases of its rules.
func TestSyntaxMessagesRead(t *testing.T) {
	runErrorCases(t, aql.ReadSet(), []errorCase{
		// EXAMPLE: long_word_is_cut
		{"long_word_is_cut", "SELECT * FROM tickets WHERE status = " + word50,
			"text goes in single quotes: write '" + cut40 + "' instead of " + cut40},
		// EXAMPLE: long_function_name_is_cut
		{"long_function_name_is_cut", `SELECT abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrs(estimate) FROM tickets`,
			"unknown function ABCDEFGHIJKLMNOPQRSTUVWXYZABCDEFGHIJKLMN... Functions: COUNT, SUM, AVG, MIN, MAX. Example: SELECT COUNT(*) FROM tickets"},
		// EXAMPLE: cut_field_before_the_period_of_the_message (R18; the cut
		// field is the last part of <what>, and the three periods take the
		// place of the period of the message)
		{"cut_field_before_the_period_of_the_message", `SELECT t.id FROM tickets t JOIN projects p ON abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrs p.id`,
			"cannot read the statement at position 93 (p.id): expected = after the field abcdefghijklmnopqrstuvwxyzabcdefghijklmn... Form: SELECT fields FROM entity [JOIN entity ON a.field = b.field] [WHERE field = 'value' [AND ...]] [GROUP BY field [HAVING COUNT(*) > 1]] [ORDER BY field [DESC]] [LIMIT n]. Example: SELECT id, name, status FROM tickets WHERE project = 'P-1'"},
		// EXAMPLE: function_name_with_another_letter
		{"function_name_with_another_letter", `SELECT zähle(id) FROM tickets`,
			"unknown function ZäHLE. Functions: COUNT, SUM, AVG, MIN, MAX. Example: SELECT COUNT(*) FROM tickets"},

		// A word of exactly MaxEcho characters is not cut.
		{"word_of_forty_characters", "SELECT * FROM tickets WHERE status = " + word50[:40],
			"text goes in single quotes: write '" + word50[:40] + "' instead of " + word50[:40]},
		// <field> is cut; no period follows it in R20.
		{"field_is_cut", "SELECT * FROM tickets WHERE " + word50 + " 'open'",
			"cannot read the statement at position 80 ('open'): expected a comparison after the field " + cut40 + " (=, !=, <, >, CONTAINS, LIKE, IN, IS NULL)." + readTail},
		// <field> is cut in R18, and the period of the message after <expected>
		// gives its place to the three periods.
		{"field_is_cut_before_a_period", "SELECT * FROM tickets t JOIN projects p ON " + word50 + " p.b",
			"cannot read the statement at position 95 (p.b): expected = after the field " + cut40 + readTail},
		// <entity> is cut in S14, twice.
		{"entity_is_cut", "DESCRIBE " + word50 + " x",
			"DESCRIBE " + cut40 + " lists the fields of " + cut40 + " and takes nothing else. To read records: SELECT id, name, status FROM tickets WHERE project = 'P-1'"},
		// <where> has no white space at its two ends.
		{"excerpt_is_trimmed", `SELECT * FROM tickets ORDER BY name WHERE a = 'bcdefghijkl' x`,
			"cannot read the statement at position 37 (WHERE a = 'bcdefghijkl'): expected the end of the statement, or JOIN, WHERE, GROUP BY, HAVING, ORDER BY, LIMIT in this order." + readTail},
		// The apostrophe hint in S04, S02 and S01.
		{"apostrophe_hint_in_S04", `show it's Rider's`,
			"a statement starts with SELECT or DESCRIBE. The text contains an apostrophe (it's). Inside text, write an apostrophe twice: it''s" + readTail},
		{"apostrophe_hint_in_S02", `SELECT # it's x's`,
			"unexpected character # at position 8. Remove it, or put the text in single quotes: 'like this'. The text contains an apostrophe (it's). Inside text, write an apostrophe twice: it''s"},
		{"apostrophe_hint_strips_signs", `SELECT * FROM tickets WHERE name = ('Rider's')`,
			"the text that starts with the apostrophe at position 45 is not closed. The text contains an apostrophe (Rider's). Inside text, write an apostrophe twice: Rider''s"},
		// A run of more than MaxEcho characters gives no hint.
		{"apostrophe_hint_too_long", "show " + word50[:40] + "'s Rider's",
			"a statement starts with SELECT or DESCRIBE." + readTail},
	})
}

// The EXAMPLES of syntax-messages with the write set.
func TestSyntaxMessagesWrite(t *testing.T) {
	runErrorCases(t, aql.WriteSet(), []errorCase{
		// EXAMPLE: apostrophe_hint_in_a_message
		{"apostrophe_hint_in_a_message", `UPDATE tickets SET name = 'Rider's cup' status = 'open' WHERE id = 'T-17'`,
			"the text that starts with the apostrophe at position 73 is not closed. The text contains an apostrophe (Rider's). Inside text, write an apostrophe twice: Rider''s"},
		{"apostrophe_hint_in_W02", `show it's x's`,
			"a statement starts with INSERT, UPDATE or DELETE. The text contains an apostrophe (it's). Inside text, write an apostrophe twice: it''s" + writeTail},
	})
}

// The guide decides <example>, <entity list> and <first entity>.
func TestMessagesFollowTheGuide(t *testing.T) {
	g := aql.Guide{Entities: []string{"Ideas", "goals"}, Example: "SELECT id FROM Ideas"}
	_, err := parseWith("SELECT * FROM", aql.ReadSet(), g)
	want := "cannot read the statement at the end of the statement: expected an entity (Ideas, goals). Form: SELECT fields FROM entity [JOIN entity ON a.field = b.field] [WHERE field = 'value' [AND ...]] [GROUP BY field [HAVING COUNT(*) > 1]] [ORDER BY field [DESC]] [LIMIT n]. Example: SELECT id FROM Ideas"
	if err == nil || err.Message != want {
		t.Errorf("got %v\nwant %s", err, want)
	}
	_, err = parseWith("SELECT x(y) FROM Ideas", aql.ReadSet(), g)
	want = "unknown function X. Functions: COUNT, SUM, AVG, MIN, MAX. Example: SELECT COUNT(*) FROM Ideas"
	if err == nil || err.Message != want {
		t.Errorf("got %v\nwant %s", err, want)
	}
	_, err = parseWith("DESCRIBE 1", aql.ReadSet(), g)
	want = "DESCRIBE takes the name of one entity: Ideas, goals. DESCRIBE alone lists the entities."
	if err == nil || err.Message != want {
		t.Errorf("got %v\nwant %s", err, want)
	}
}

// No message repeats more than MaxEcho characters of one word.
func TestNoMessageRepeatsMoreThanMaxEcho(t *testing.T) {
	long := strings.Repeat("q", 30) + strings.Repeat("r", 30)
	texts := []string{
		long,
		"SELECT * FROM tickets WHERE a = " + long,
		"SELECT " + long + "(x) FROM tickets",
		"SELECT * FROM tickets WHERE " + long + " 'x'",
		"SELECT * FROM tickets t JOIN projects p ON " + long + " p.b",
		"DESCRIBE " + long + " " + long,
		"SELECT * FROM tickets LIMIT 10" + long,
		"SELECT * FROM tickets WHERE a = 2026-01-01" + long,
		"UPDATE tickets SET " + long + " 'x' WHERE id = 'a'",
		"INSERT INTO tickets (a) VALUES (" + long + ")",
		"SELECT " + long + "'s FROM x's",
	}
	for _, text := range texts {
		for _, kinds := range [][]aql.StatementKind{aql.ReadSet(), aql.WriteSet()} {
			_, err := parseWith(text, kinds, fixture)
			if err == nil {
				t.Errorf("%q: no error", text)
				continue
			}
			if strings.Contains(err.Message, long[:41]) || strings.Contains(strings.ToLower(err.Message), long[:41]) {
				t.Errorf("%q: the message repeats more than 40 characters of a word: %s", text, err.Message)
			}
		}
	}
}
