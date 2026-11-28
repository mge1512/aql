// generated from spec: libaql.spec.md sha256:646f63f396b127558567d5d1585201feb780a75f3637006b248a919068fa5e65
// tests by: claude-opus-5-5

package aqltest

import (
	"strings"
	"testing"

	aql "github.com/mge1512/aql/go/aql"
)

// EXAMPLE: texts_with_quotes_inside
func TestTextsWithQuotesInside(t *testing.T) {
	st := expectShown(t, aql.ReadSet(),
		`SELECT id FROM tickets WHERE name = 'Rider''s cup' AND note = "say \"hi\""`,
		`SELECT id FROM tickets WHERE AllOf[name = 'Rider's cup', note = 'say "hi"']`)
	where := st.(aql.ReadStatement).Where.(aql.AllOf)
	if len(where.Members) != 2 {
		t.Fatalf("AllOf has %d members, want 2", len(where.Members))
	}
	for i, want := range []aql.Text{"Rider's cup", `say "hi"`} {
		c, ok := where.Members[i].(aql.Comparison)
		if !ok {
			t.Fatalf("member %d is %T, want Comparison", i, where.Members[i])
		}
		if got, ok := c.Value.(aql.Text); !ok || got != want {
			t.Errorf("member %d value = %#v, want Text %q", i, c.Value, want)
		}
	}
}

// EXAMPLE: keywords_in_small_letters
func TestKeywordsInSmallLetters(t *testing.T) {
	st := expectShown(t, aql.ReadSet(),
		`select t.* from tickets t inner join projects p on t.project = p.id where p.name <> "Apollo" order by t.name;`,
		`SELECT t.* FROM tickets t JOIN projects p ON t.project = p.id WHERE p.name != 'Apollo' ORDER BY t.name`)
	r := st.(aql.ReadStatement)
	if len(r.Items) != 1 {
		t.Fatalf("items = %d, want 1", len(r.Items))
	}
	if q, ok := r.Items[0].(aql.QualifiedStar); !ok || q.Qualifier != "t" {
		t.Errorf("item = %#v, want QualifiedStar{t}", r.Items[0])
	}
	if c := r.Where.(aql.Comparison); c.Operator != aql.OpNe {
		t.Errorf("operator = %q, want !=", c.Operator)
	}
	if r.OrderBy[0].Descending {
		t.Errorf("order key is descending")
	}
}

// EXAMPLE: numbers_and_a_date_without_quotes
func TestNumbersAndADateWithoutQuotes(t *testing.T) {
	st := expectShown(t, aql.ReadSet(),
		`SELECT COUNT(1) FROM tickets WHERE estimate > -2.5 AND due >= 2026-11-26`,
		`SELECT count(*) FROM tickets WHERE AllOf[estimate > -2.5, due >= '2026-11-26']`)
	r := st.(aql.ReadStatement)
	agg := r.Items[0].(aql.OperandItem).Operand.(aql.Aggregate)
	if agg.Function != aql.FuncCount || agg.Argument != nil || agg.Distinct {
		t.Errorf("item = %#v, want COUNT(*)", agg)
	}
	members := r.Where.(aql.AllOf).Members
	if n, ok := members[0].(aql.Comparison).Value.(aql.Number); !ok || n != "-2.5" {
		t.Errorf("first value = %#v, want Number -2.5", members[0].(aql.Comparison).Value)
	}
	if d, ok := members[1].(aql.Comparison).Value.(aql.Text); !ok || d != "2026-11-26" {
		t.Errorf("second value = %#v, want Text 2026-11-26", members[1].(aql.Comparison).Value)
	}
}

// EXAMPLE: statement_above_the_token_limit
func TestStatementAboveTheTokenLimit(t *testing.T) {
	text := "SELECT id FROM tickets WHERE name IN (" + strings.Repeat("'a', ", 600) + "'z')"
	expectError(t, aql.ReadSet(), text,
		"the statement has more than 1000 words, values and signs. Send a shorter statement, for example with fewer values in a list.")
}

// Boundary of MaxTokens: 1000 tokens are read, 1001 are refused.
func TestTokenLimitBoundary(t *testing.T) {
	// SELECT id FROM tickets WHERE name IN ( ... ) has 8 tokens before the
	// list and one after it; a list of k values has 2k-1 tokens. With
	// k = 496 the statement has 8 + 991 + 1 = 1000 tokens.
	at := "SELECT id FROM tickets WHERE name IN (" + strings.Repeat("'a', ", 495) + "'z')"
	st := accept(t, aql.ReadSet(), at)
	in := st.(aql.ReadStatement).Where.(aql.InList)
	if len(in.Values) != 496 {
		t.Errorf("values = %d, want 496", len(in.Values))
	}
	expectError(t, aql.ReadSet(), at+";",
		"the statement has more than 1000 words, values and signs. Send a shorter statement, for example with fewer values in a list.")
}

// EXAMPLE: text_that_is_not_closed
func TestTextThatIsNotClosed(t *testing.T) {
	expectError(t, aql.ReadSet(), `SELECT id FROM tickets WHERE name = 'open`,
		"the text that starts with the apostrophe at position 37 is not closed. Text goes in single quotes: 'like this'.")
}

// S01 for a text in double quotes has the other text hint.
func TestDoubleQuotedTextThatIsNotClosed(t *testing.T) {
	expectError(t, aql.ReadSet(), `SELECT id FROM tickets WHERE name = "open`,
		"the text that starts with the double quote at position 37 is not closed. Use single quotes for text: 'like this'.")
}

// EXAMPLE: character_without_a_row
func TestCharacterWithoutARow(t *testing.T) {
	expectError(t, aql.ReadSet(), `SELECT [name] FROM tickets`,
		"unexpected character [ at position 8. Remove it, or put the text in single quotes: 'like this'.")
}

// S02 counts characters, not bytes, for the position.
func TestCharacterWithoutARowAfterWideCharacters(t *testing.T) {
	expectError(t, aql.ReadSet(), `SELECT größe FROM tickets WHERE a = 1 # x`,
		"unexpected character # at position 39. Remove it, or put the text in single quotes: 'like this'.")
}

// EXAMPLE: number_followed_by_letters
func TestNumberFollowedByLetters(t *testing.T) {
	expectError(t, aql.ReadSet(), `SELECT id FROM tickets WHERE estimate > 12abc`,
		"text goes in single quotes: write '12abc' instead of 12abc")
}

// The row bad_date: a date that goes on with other characters.
func TestDateFollowedByLetters(t *testing.T) {
	expectError(t, aql.ReadSet(), `SELECT id FROM tickets WHERE due > 2026-11-26x`,
		"text goes in single quotes: write '2026-11-26x' instead of 2026-11-26x")
}

// A keyword is found with the letters A to Z only. With U+017F in place of
// the s, the word is no keyword, so the statement has no kind.
func TestKeywordOnlyWithLettersAToZ(t *testing.T) {
	expectError(t, aql.ReadSet(), "\u017felect id from tickets",
		"a statement starts with SELECT or DESCRIBE."+readTail)
}

// White space is needed only where two runs would be one run; a line break
// and a tab are white space; a backslash escape gives a line break.
func TestWhiteSpaceAndEscapes(t *testing.T) {
	expectShown(t, aql.ReadSet(), "SELECT id FROM tickets WHERE a=1 AND\tb>='x\\ny'\n",
		"SELECT id FROM tickets WHERE AllOf[a = 1, b >= 'x\ny']")
	// The text 1AND is a bad number, not 1 followed by AND.
	expectError(t, aql.ReadSet(), "SELECT id FROM tickets WHERE a=1AND b = 2",
		"text goes in single quotes: write '1AND' instead of 1AND")
	expectShown(t, aql.ReadSet(), "SELECT id FROM tickets WHERE a='x'AND b='\\t\\q'",
		"SELECT id FROM tickets WHERE AllOf[a = 'x', b = '\tq']")
}

// A NUMBER keeps every digit that the statement writes.
func TestNumberKeepsEveryDigit(t *testing.T) {
	st := accept(t, aql.ReadSet(), "SELECT id FROM tickets WHERE a = 00012.50000000000000000001")
	v := st.(aql.ReadStatement).Where.(aql.Comparison).Value
	if n, ok := v.(aql.Number); !ok || n != "00012.50000000000000000001" {
		t.Errorf("value = %#v, want the Number as written", v)
	}
}

// A letter of any script starts a word; the space class has U+0085 and the
// Unicode category Z.
func TestLettersAndSpacesOfOtherScripts(t *testing.T) {
	expectShown(t, aql.ReadSet(), "SELECT имя\u0085FROM\u00a0tickets\u2003WHERE 名前 = 'x'",
		"SELECT имя FROM tickets WHERE 名前 = 'x'")
}

// The runs of the tokens and of the white space are the text: a line break
// inside a text is part of its content.
func TestLineBreakInsideText(t *testing.T) {
	st := accept(t, aql.ReadSet(), "SELECT id FROM tickets WHERE note = 'a\nb'")
	if v := st.(aql.ReadStatement).Where.(aql.Comparison).Value; v != aql.Text("a\nb") {
		t.Errorf("value = %#v, want Text \"a\\nb\"", v)
	}
}
