// generated from spec: libaql.spec.md sha256:08d49efa6399d79816fb44ac8517bc733b4eb671e2db4cdbd33de7bd3f31e000
// tests by: claude-opus-5-5

package aqltest

import (
	"errors"
	"strings"
	"testing"

	aql "github.com/mge1512/aql/go/aql"
)

// EXAMPLE: read_statement_with_every_clause
func TestReadStatementWithEveryClause(t *testing.T) {
	st := expectShown(t, aql.ReadSet(),
		`SELECT DISTINCT status, COUNT(*) AS n FROM tickets WHERE priority >= 2 GROUP BY status HAVING COUNT(*) > 5 ORDER BY n DESC, status LIMIT 10`,
		`SELECT DISTINCT status, count(*) AS n FROM tickets WHERE priority >= 2 GROUP BY status HAVING count(*) > 5 ORDER BY n DESC, status LIMIT 10`)
	r := st.(aql.ReadStatement)
	if it := r.Items[0].(aql.OperandItem); it.Label != nil {
		t.Errorf("item status has the label %q, want none", *it.Label)
	}
	if r.Source.Alias != nil || r.Join != nil {
		t.Errorf("source = %#v, join = %#v; want no alias and no join", r.Source, r.Join)
	}
	if r.Limit == nil || *r.Limit != 10 {
		t.Errorf("limit = %v, want 10", r.Limit)
	}
	if _, ok := r.OrderBy[0].Key.(aql.Word); !ok {
		t.Errorf("first order key is %T, want Word", r.OrderBy[0].Key)
	}
}

// EXAMPLE: select_is_implied
func TestSelectIsImplied(t *testing.T) {
	st := expectShown(t, aql.ReadSet(), `FROM tickets WHERE status = 'open'`,
		`SELECT * FROM tickets WHERE status = 'open'`)
	if _, ok := st.(aql.ReadStatement).Items[0].(aql.Star); !ok {
		t.Errorf("item is %T, want Star", st.(aql.ReadStatement).Items[0])
	}
	expectShown(t, aql.ReadSet(), `COUNT(*) FROM tickets`, `SELECT count(*) FROM tickets`)
	expectShown(t, aql.ReadSet(), `* FROM tickets LIMIT 3`, `SELECT * FROM tickets LIMIT 3`)
	expectShown(t, aql.ReadSet(), `COUNT(*) AS n, status FROM tickets GROUP BY status`,
		`SELECT count(*) AS n, status FROM tickets GROUP BY status`)
}

// EXAMPLE: join_of_two_entities
func TestJoinOfTwoEntities(t *testing.T) {
	expectShown(t, aql.ReadSet(),
		`SELECT t.name, p.name AS project FROM tickets t JOIN projects p ON t.project = p.id WHERE p.status = 'active'`,
		`SELECT t.name, p.name AS project FROM tickets t JOIN projects p ON t.project = p.id WHERE p.status = 'active'`)
	// AS before an alias, and INNER JOIN, give the same statement.
	expectShown(t, aql.ReadSet(),
		`SELECT t.name FROM tickets AS t INNER JOIN projects AS p ON p.id = t.project`,
		`SELECT t.name FROM tickets t JOIN projects p ON p.id = t.project`)
}

// EXAMPLE: subquery_after_in
func TestSubqueryAfterIn(t *testing.T) {
	st := expectShown(t, aql.ReadSet(),
		`SELECT name FROM tickets WHERE project IN (SELECT id FROM projects WHERE owner = 'kim')`,
		`SELECT name FROM tickets WHERE project IN (SELECT id FROM projects WHERE owner = 'kim')`)
	if _, ok := st.(aql.ReadStatement).Where.(aql.InQuery); !ok {
		t.Errorf("where is %T, want InQuery", st.(aql.ReadStatement).Where)
	}
}

// EXAMPLE: match_condition
func TestMatchCondition(t *testing.T) {
	expectShown(t, aql.ReadSet(),
		`SELECT id FROM tickets WHERE body MATCH 'budget review' AND status != 'closed'`,
		`SELECT id FROM tickets WHERE AllOf[body match 'budget review', status != 'closed']`)
}

// EXAMPLE: between_and_null_are_rewritten
func TestBetweenAndNullAreRewritten(t *testing.T) {
	st := expectShown(t, aql.ReadSet(),
		`SELECT id FROM tickets WHERE due BETWEEN 2026-01-01 AND 2026-03-31 AND owner = NULL`,
		`SELECT id FROM tickets WHERE AllOf[AllOf[due >= '2026-01-01', due <= '2026-03-31'], owner IS NULL]`)
	nt := st.(aql.ReadStatement).Where.(aql.AllOf).Members[1].(aql.NullTest)
	if nt.Negated {
		t.Errorf("NullTest is negated")
	}
	expectShown(t, aql.ReadSet(), `SELECT id FROM tickets WHERE owner != NULL OR owner <> null`,
		`SELECT id FROM tickets WHERE AnyOf[owner IS NOT NULL, owner IS NOT NULL]`)
	expectShown(t, aql.ReadSet(), `SELECT id FROM tickets WHERE owner IS NULL AND name IS NOT NULL`,
		`SELECT id FROM tickets WHERE AllOf[owner IS NULL, name IS NOT NULL]`)
}

// EXAMPLE: not_before_in_and_before_a_condition
func TestNotBeforeInAndBeforeACondition(t *testing.T) {
	expectShown(t, aql.ReadSet(),
		`SELECT id FROM tickets WHERE status NOT IN ('closed', 'done') AND NOT (priority = 1 OR priority = 2)`,
		`SELECT id FROM tickets WHERE AllOf[NOT{status IN ('closed', 'done')}, NOT{AnyOf[priority = 1, priority = 2]}]`)
	expectShown(t, aql.ReadSet(),
		`SELECT id FROM tickets WHERE a NOT CONTAINS 'x' AND b NOT LIKE 'y%' AND c NOT MATCH 'z' AND d NOT BETWEEN 1 AND 2`,
		`SELECT id FROM tickets WHERE AllOf[NOT{a contains 'x'}, NOT{b like 'y%'}, NOT{c match 'z'}, NOT{AllOf[d >= 1, d <= 2]}]`)
}

// EXAMPLE: parentheses_keep_their_group
func TestParenthesesKeepTheirGroup(t *testing.T) {
	expectShown(t, aql.ReadSet(),
		`SELECT id FROM tickets WHERE (status = 'open' OR status = 'new') OR priority = 1`,
		`SELECT id FROM tickets WHERE AnyOf[AnyOf[status = 'open', status = 'new'], priority = 1]`)
	// Without parentheses OR joins all three into one AnyOf, and AND binds
	// stronger than OR.
	expectShown(t, aql.ReadSet(),
		`SELECT id FROM tickets WHERE a = 1 OR b = 2 AND c = 3 OR d = 4`,
		`SELECT id FROM tickets WHERE AnyOf[a = 1, AllOf[b = 2, c = 3], d = 4]`)
	expectShown(t, aql.ReadSet(),
		`SELECT id FROM tickets WHERE a = 1 AND (b = 2 AND c = 3)`,
		`SELECT id FROM tickets WHERE AllOf[a = 1, AllOf[b = 2, c = 3]]`)
	expectShown(t, aql.ReadSet(), `SELECT id FROM tickets WHERE ((a = 1))`,
		`SELECT id FROM tickets WHERE a = 1`)
}

// EXAMPLE: aggregates_with_distinct_and_label
func TestAggregatesWithDistinctAndLabel(t *testing.T) {
	st := expectShown(t, aql.ReadSet(),
		`SELECT COUNT(DISTINCT owner) AS owners, MAX(priority) FROM tickets`,
		`SELECT count(DISTINCT owner) AS owners, max(priority) FROM tickets`)
	items := st.(aql.ReadStatement).Items
	a := items[0].(aql.OperandItem).Operand.(aql.Aggregate)
	if a.Function != aql.FuncCount || a.Argument == nil || *a.Argument != "owner" || !a.Distinct {
		t.Errorf("A = %#v", a)
	}
	b := items[1].(aql.OperandItem)
	if b.Label != nil {
		t.Errorf("B has a label")
	}
	if agg := b.Operand.(aql.Aggregate); agg.Function != aql.FuncMax || agg.Distinct {
		t.Errorf("B = %#v", agg)
	}
	expectShown(t, aql.ReadSet(), `SELECT sum(a), Avg(b), mIN(c) AS 'the min' FROM tickets ORDER BY 'the min' ASC, sum(a) DESC`,
		`SELECT sum(a), avg(b), min(c) AS the min FROM tickets ORDER BY 'the min', sum(a) DESC`)
}

// EXAMPLE: call_with_white_space_before_the_parenthesis
func TestCallWithWhiteSpaceBeforeTheParenthesis(t *testing.T) {
	st := expectShown(t, aql.ReadSet(), `SELECT COUNT (*) FROM tickets`,
		`SELECT count(*) FROM tickets`)
	r := st.(aql.ReadStatement)
	if len(r.Items) != 1 {
		t.Fatalf("items = %d, want 1", len(r.Items))
	}
	it := r.Items[0].(aql.OperandItem)
	a, ok := it.Operand.(aql.Aggregate)
	if !ok || a.Function != aql.FuncCount || a.Argument != nil || a.Distinct || it.Label != nil {
		t.Errorf("item = %#v, want COUNT(*) without a label", it)
	}
	if r.Source.Entity != "tickets" || r.Source.Alias != nil {
		t.Errorf("source = %#v, want tickets", r.Source)
	}
}

// EXAMPLE: empty_label
func TestEmptyLabel(t *testing.T) {
	st := expectShown(t, aql.ReadSet(), `SELECT name AS '' FROM tickets`,
		`SELECT name AS  FROM tickets`)
	r := st.(aql.ReadStatement)
	it := r.Items[0].(aql.OperandItem)
	if w, ok := it.Operand.(aql.Word); !ok || w != "name" {
		t.Errorf("operand = %#v, want the Word name", it.Operand)
	}
	if it.Label == nil {
		t.Fatal("the label is none, want the empty text")
	}
	if *it.Label != "" {
		t.Errorf("label = %q, want the empty text", *it.Label)
	}
	if r.Source.Entity != "tickets" {
		t.Errorf("source = %#v, want tickets", r.Source)
	}
}

// EXAMPLE: write_statements
func TestWriteStatements(t *testing.T) {
	st := expectShown(t, aql.WriteSet(),
		`INSERT INTO tickets (project, name, priority) VALUES ('P-1', 'Export to CSV', 2)`,
		`INSERT tickets (project, name, priority) VALUES ('P-1', 'Export to CSV', 2)`)
	vals := st.(aql.InsertStatement).Values
	if _, ok := vals[2].(aql.Number); !ok {
		t.Errorf("third value is %T, want Number", vals[2])
	}
	expectShown(t, aql.WriteSet(),
		`UPDATE tickets SET status = 'closed', owner = 'kim' WHERE id = 'T-17' AND status = 'open'`,
		`UPDATE tickets SET status = 'closed', owner = 'kim' GUARDS id = 'T-17', status = 'open'`)
	expectShown(t, aql.WriteSet(), `DELETE FROM tickets WHERE id = 'T-17';`,
		`DELETE tickets GUARDS id = 'T-17'`)
	expectShown(t, aql.WriteSet(), `update tickets set done = TRUE, open = false where id = 'T-1'`,
		`UPDATE tickets SET done = TRUE, open = FALSE GUARDS id = 'T-1'`)
}

// EXAMPLE: describe_statements
func TestDescribeStatements(t *testing.T) {
	expectShown(t, aql.ReadSet(), `DESCRIBE`, `DESCRIBE`)
	expectShown(t, aql.ReadSet(), `describe Tickets;`, `DESCRIBE Tickets`)
}

// EXAMPLE: second_reading_takes_the_apostrophe
func TestSecondReadingTakesTheApostrophe(t *testing.T) {
	st := expectShown(t, aql.ReadSet(), `SELECT id FROM tickets WHERE name = 'Rider's cup'`,
		`SELECT id FROM tickets WHERE name = 'Rider's cup'`)
	c := st.(aql.ReadStatement).Where.(aql.Comparison)
	if c.Operator != aql.OpEq || c.Value != aql.Text("Rider's cup") {
		t.Errorf("comparison = %#v", c)
	}
}

// EXAMPLE: strict_reading_is_kept
func TestStrictReadingIsKept(t *testing.T) {
	expectShown(t, aql.ReadSet(), `SELECT id FROM tickets WHERE code = 'A'OR code = 'B'`,
		`SELECT id FROM tickets WHERE AnyOf[code = 'A', code = 'B']`)
}

// EXAMPLE: statement_at_the_token_limit
func TestStatementAtTheTokenLimit(t *testing.T) {
	text := "SELECT id FROM tickets WHERE " + strings.Repeat("NOT ", 992) + "id = 1"
	st := accept(t, aql.ReadSet(), text)
	r := st.(aql.ReadStatement)
	if got := show(aql.ReadStatement{Items: r.Items, Source: r.Source}); got != "SELECT id FROM tickets" {
		t.Errorf("statement = %s", got)
	}
	c := r.Where
	for i := 0; i < 992; i++ {
		n, ok := c.(aql.Negation)
		if !ok {
			t.Fatalf("level %d is %T, want Negation", i, c)
		}
		c = n.Member
	}
	if got := showCondition(c); got != "id = 1" {
		t.Errorf("member of the last Negation = %s, want id = 1", got)
	}
}

// EXAMPLE: statement_above_the_length_limit
func TestStatementAboveTheLengthLimit(t *testing.T) {
	text := "SELECT id FROM tickets WHERE name = '" + strings.Repeat("x", 70000) + "'"
	if n := len([]rune(text)); n != 70038 {
		t.Fatalf("fixture has %d characters", n)
	}
	expectError(t, aql.ReadSet(), text,
		"the statement has 70038 characters, and a statement has at most 65536. Send a shorter statement.")
}

// Boundary of MaxStatementLength, counted in characters.
func TestLengthLimitBoundary(t *testing.T) {
	head := "SELECT id FROM tickets WHERE name = '" // 37 characters
	at := head + strings.Repeat("ä", 65536-38) + "'"
	accept(t, aql.ReadSet(), at)
	over := head + strings.Repeat("ä", 65536-37) + "'"
	expectError(t, aql.ReadSet(), over,
		"the statement has 65537 characters, and a statement has at most 65536. Send a shorter statement.")
}

// EXAMPLE: text_that_is_not_valid
func TestTextThatIsNotValid(t *testing.T) {
	expectError(t, aql.ReadSet(), "SELECT id FROM tickets WHERE name = '\xff'",
		"the statement is not valid Unicode text at position 38. Send the statement as plain text in UTF-8.")
}

// S21 comes before every other check, the length check included; a
// surrogate code point is not valid either; positions count characters.
func TestTextThatIsNotValidComesFirst(t *testing.T) {
	expectError(t, aql.ReadSet(), strings.Repeat("x", 70000)+"\xff",
		"the statement is not valid Unicode text at position 70001. Send the statement as plain text in UTF-8.")
	expectError(t, aql.WriteSet(), "SELECT 'ä' \xed\xa0\x80",
		"the statement is not valid Unicode text at position 12. Send the statement as plain text in UTF-8.")
	expectError(t, aql.ReadSet(), "\xc3",
		"the statement is not valid Unicode text at position 1. Send the statement as plain text in UTF-8.")
}

// EXAMPLE: statement_without_a_kind
func TestStatementWithoutAKind(t *testing.T) {
	expectError(t, aql.ReadSet(), `tickets`,
		"a statement starts with SELECT or DESCRIBE."+readTail)
	expectError(t, aql.ReadSet(), ``,
		"a statement starts with SELECT or DESCRIBE."+readTail)
	expectError(t, aql.WriteSet(), `MERGE tickets`,
		"a statement starts with INSERT, UPDATE or DELETE."+writeTail)
	expectError(t, aql.WriteSet(), `   `,
		"a statement starts with INSERT, UPDATE or DELETE."+writeTail)
}

// EXAMPLE: write_statement_with_the_read_set
func TestWriteStatementWithTheReadSet(t *testing.T) {
	expectError(t, aql.ReadSet(), `UPDATE tickets SET status = 'closed' WHERE id = 'T-17'`,
		"query only reads. Use the execute tool for INSERT, UPDATE and DELETE.")
	expectError(t, aql.ReadSet(), `insert into`,
		"query only reads. Use the execute tool for INSERT, UPDATE and DELETE.")
}

// EXAMPLE: read_statement_with_the_write_set
func TestReadStatementWithTheWriteSet(t *testing.T) {
	expectError(t, aql.WriteSet(), `SELECT * FROM tickets`,
		"execute only changes data. Use the query tool for SELECT and DESCRIBE.")
	expectError(t, aql.WriteSet(), `DESCRIBE`,
		"execute only changes data. Use the query tool for SELECT and DESCRIBE.")
	expectError(t, aql.WriteSet(), `count(*) from tickets`,
		"execute only changes data. Use the query tool for SELECT and DESCRIBE.")
}

// EXAMPLE: unknown_function
func TestUnknownFunction(t *testing.T) {
	expectError(t, aql.ReadSet(), `SELECT id FROM tickets WHERE COALESCE(owner, 'x') = 'x'`,
		"unknown function COALESCE. Functions: COUNT, SUM, AVG, MIN, MAX. Example: SELECT COUNT(*) FROM tickets")
}

// EXAMPLE: unknown_function_after_white_space
func TestUnknownFunctionAfterWhiteSpace(t *testing.T) {
	expectError(t, aql.ReadSet(), `SELECT COALESCE (owner, 'x') FROM tickets`,
		"unknown function COALESCE. Functions: COUNT, SUM, AVG, MIN, MAX. Example: SELECT COUNT(*) FROM tickets")
}

// The second result of ParseStatement is the nil interface for a correct
// statement, also when a function with the result error passes it on.
func TestCorrectStatementGivesTheNilInterface(t *testing.T) {
	passOn := func(text string, kinds []aql.StatementKind) error {
		_, err := aql.ParseStatement(text, kinds, fixture)
		return err
	}
	for _, c := range []struct {
		kinds []aql.StatementKind
		text  string
	}{
		{aql.ReadSet(), fixture.Example},
		{aql.ReadSet(), `DESCRIBE`},
		{aql.WriteSet(), `INSERT INTO tickets (name) VALUES ('x')`},
		{aql.WriteSet(), `UPDATE tickets SET name = 'x' WHERE id = 'T-1'`},
		{aql.WriteSet(), `DELETE FROM tickets WHERE id = 'T-1'`},
	} {
		if err := passOn(c.text, c.kinds); err != nil {
			t.Errorf("%q: the second result is %#v, want the nil interface", c.text, err)
		}
	}
	// For a statement that cannot be read it is an *AqlError.
	err := passOn(`tickets`, aql.ReadSet())
	var ae *aql.AqlError
	if !errors.As(err, &ae) || ae == nil || ae.Kind != aql.ErrorSyntax {
		t.Errorf("second result %#v, want an *AqlError of the kind syntax", err)
	}
}

// EXAMPLE: second_reading_fails_too
func TestSecondReadingFailsToo(t *testing.T) {
	expectError(t, aql.ReadSet(), `SELECT id FROM tickets WHERE name = 'Rider's`,
		"cannot read the statement at position 44 (s): expected the end of the statement, or JOIN, WHERE, GROUP BY, HAVING, ORDER BY, LIMIT in this order. The text contains an apostrophe (Rider's). Inside text, write an apostrophe twice: Rider''s"+readTail)
}

// EXAMPLE: nesting_above_the_limit
func TestNestingAboveTheLimit(t *testing.T) {
	expectError(t, aql.ReadSet(), `SELECT id FROM tickets WHERE (((((((((((((((((a = 1)))))))))))))))))`,
		"the parentheses at position 46 are nested more than 16 levels deep. Write the statement with fewer parentheses.")
}

// Boundary of MaxNesting: 16 open parentheses are read.
func TestNestingLimitBoundary(t *testing.T) {
	text := "SELECT id FROM tickets WHERE " + strings.Repeat("(", 16) + "a = 1" + strings.Repeat(")", 16)
	expectShown(t, aql.ReadSet(), text, "SELECT id FROM tickets WHERE a = 1")
	// The count is at each token: parentheses that close first do not count.
	text = "SELECT id FROM tickets WHERE " + strings.Repeat("(a = 1) AND ", 20) + "a = 1"
	accept(t, aql.ReadSet(), text)
}

// GROUP BY keeps its words in order, IN keeps NULL as a value, and every
// WORD is as the statement writes it.
func TestGroupByAndInListWithNull(t *testing.T) {
	st := expectShown(t, aql.ReadSet(), `SELECT Status, Owner FROM Tickets WHERE x IN ('a', NULL, 3, TRUE) GROUP BY Status, Owner`,
		`SELECT Status, Owner FROM Tickets WHERE x IN ('a', NULL, 3, TRUE) GROUP BY Status, Owner`)
	vals := st.(aql.ReadStatement).Where.(aql.InList).Values
	if _, ok := vals[1].(aql.Null); !ok {
		t.Errorf("second value is %T, want Null", vals[1])
	}
}

// A label in single quotes is the content of the text, and AS with an empty
// text gives an empty label, which is not the same as no label.
func TestLabels(t *testing.T) {
	st := accept(t, aql.ReadSet(), `SELECT a AS 'it''s', b AS '', c FROM tickets`)
	items := st.(aql.ReadStatement).Items
	want := []*string{ptr("it's"), ptr(""), nil}
	for i, w := range want {
		got := items[i].(aql.OperandItem).Label
		switch {
		case w == nil && got != nil:
			t.Errorf("item %d has the label %q, want none", i, *got)
		case w != nil && (got == nil || *got != *w):
			t.Errorf("item %d label = %v, want %q", i, got, *w)
		}
	}
}

func ptr(s string) *string { return &s }

// Steps 5 and 6: a WORD that is followed by LPAREN gives the kind select.
func TestKindFromAWordWithParenthesis(t *testing.T) {
	expectError(t, aql.ReadSet(), `foo(x) FROM tickets`,
		"unknown function FOO. Functions: COUNT, SUM, AVG, MIN, MAX. Example: SELECT COUNT(*) FROM tickets")
}
