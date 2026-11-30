// generated from spec: libaql.spec.md sha256:5b571ff4c9f706301edc911e62c936badb3abde9c910bb1babf4abb79a93d638
// tests by: anthropic-claude-opus-5-5

package aqltest

import (
	"strings"
	"testing"

	"github.com/mge1512/aql/go/aql"
)

// EXAMPLE: texts_with_quotes_inside
func TestTextsWithQuotesInside(t *testing.T) {
	st := mustParse(t, false, `SELECT id FROM tickets WHERE name = 'Rider''s cup' AND note = "say \"hi\""`)
	expectStatement(t, st, aql.ReadStatement{
		Items:  items(item(w("id"))),
		Source: src("tickets"),
		Where: allOf(
			cmp(w("name"), aql.OpEq, aql.Text("Rider's cup")),
			cmp(w("note"), aql.OpEq, aql.Text(`say "hi"`)),
		),
	})
}

// EXAMPLE: keywords_in_small_letters
func TestKeywordsInSmallLetters(t *testing.T) {
	st := mustParse(t, false, `select t.* from tickets t inner join projects p on t.project = p.id where p.name <> "Apollo" order by t.name;`)
	expectStatement(t, st, aql.ReadStatement{
		Items:   items(aql.QualifiedStar{Qualifier: w("t")}),
		Source:  srcAs("tickets", "t"),
		Join:    &aql.Join{Source: srcAs("projects", "p"), Left: w("t.project"), Right: w("p.id")},
		Where:   cmp(w("p.name"), aql.OpNe, aql.Text("Apollo")),
		OrderBy: []aql.OrderKey{{Key: w("t.name")}},
	})
}

// EXAMPLE: numbers_and_a_date_without_quotes
func TestNumbersAndADateWithoutQuotes(t *testing.T) {
	st := mustParse(t, false, `SELECT COUNT(1) FROM tickets WHERE estimate > -2.5 AND due >= 2026-11-26`)
	expectStatement(t, st, aql.ReadStatement{
		Items:  items(item(countStar())),
		Source: src("tickets"),
		Where: allOf(
			cmp(w("estimate"), aql.OpGt, aql.Number("-2.5")),
			cmp(w("due"), aql.OpGe, aql.Text("2026-11-26")),
		),
	})
}

// A Number keeps every digit that the statement writes.
func TestNumberKeepsEveryDigit(t *testing.T) {
	st := mustParse(t, false, `SELECT id FROM tickets WHERE estimate = 12345678901234567890.000100`)
	expectStatement(t, st, aql.ReadStatement{
		Items:  items(item(w("id"))),
		Source: src("tickets"),
		Where:  cmp(w("estimate"), aql.OpEq, aql.Number("12345678901234567890.000100")),
	})
}

// Rules for tokens: backslash escapes and a line break inside a text.
func TestTextEscapes(t *testing.T) {
	st := mustParse(t, false, "SELECT id FROM tickets WHERE name = 'a\\nb\\tc\\qd\\'e\nf'")
	expectStatement(t, st, aql.ReadStatement{
		Items:  items(item(w("id"))),
		Source: src("tickets"),
		Where:  cmp(w("name"), aql.OpEq, aql.Text("a\nb\tc"+"qd'e\nf")),
	})
}

// White space is needed only where two runs would be one run.
func TestNoWhiteSpaceBetweenSigns(t *testing.T) {
	st := mustParse(t, false, `SELECT id,name FROM tickets WHERE priority>=2 AND name='x'`)
	expectStatement(t, st, aql.ReadStatement{
		Items:  items(item(w("id")), item(w("name"))),
		Source: src("tickets"),
		Where: allOf(
			cmp(w("priority"), aql.OpGe, aql.Number("2")),
			cmp(w("name"), aql.OpEq, aql.Text("x")),
		),
	})
}

// EXAMPLE: statement_above_the_token_limit
func TestStatementAboveTheTokenLimit(t *testing.T) {
	text := "SELECT id FROM tickets WHERE name IN (" + strings.Repeat("'a', ", 600) + "'z')"
	_, err := aql.ParseStatement(text, aql.ReadSet(), guide)
	expectSyntax(t, err, "the statement has more than 1000 words, values and signs. Send a shorter statement, for example with fewer values in a list.")
}

func TestTokenizeErrors(t *testing.T) {
	runErrorCases(t, []errorCase{
		// EXAMPLE: text_that_is_not_closed
		{"text_that_is_not_closed", false, `SELECT id FROM tickets WHERE name = 'open`,
			"the text that starts with the apostrophe at position 37 is not closed. Text goes in single quotes: 'like this'."},
		// The text hint of S01 for a double quote.
		{"double_quote_not_closed", false, `SELECT id FROM tickets WHERE name = "open`,
			"the text that starts with the double quote at position 37 is not closed. Use single quotes for text: 'like this'."},
		// EXAMPLE: character_without_a_row
		{"character_without_a_row", false, `SELECT [name] FROM tickets`,
			"unexpected character [ at position 8. Remove it, or put the text in single quotes: 'like this'."},
		// EXAMPLE: number_followed_by_letters
		{"number_followed_by_letters", false, `SELECT id FROM tickets WHERE estimate > 12abc`,
			"text goes in single quotes: write '12abc' instead of 12abc"},
		// row bad_date
		{"date_followed_by_letters", false, `SELECT id FROM tickets WHERE due > 2026-11-26x`,
			"text goes in single quotes: write '2026-11-26x' instead of 2026-11-26x"},
	})
}

// Positions count characters, not bytes.
func TestPositionsCountCharacters(t *testing.T) {
	_, err := aql.ParseStatement(`SELECT id FROM tickets WHERE name = 'ä' AND x = [`, aql.ReadSet(), guide)
	expectSyntax(t, err, "unexpected character [ at position 49. Remove it, or put the text in single quotes: 'like this'.")
}
