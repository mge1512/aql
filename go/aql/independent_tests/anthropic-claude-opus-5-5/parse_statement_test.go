// generated from spec: libaql.spec.md sha256:5b571ff4c9f706301edc911e62c936badb3abde9c910bb1babf4abb79a93d638
// tests by: anthropic-claude-opus-5-5

package aqltest

import (
	"strings"
	"testing"

	"github.com/mge1512/aql/go/aql"
)

// EXAMPLE: read_statement_with_every_clause
func TestReadStatementWithEveryClause(t *testing.T) {
	st := mustParse(t, false, `SELECT DISTINCT status, COUNT(*) AS n FROM tickets WHERE priority >= 2 GROUP BY status HAVING COUNT(*) > 5 ORDER BY n DESC, status LIMIT 10`)
	expectStatement(t, st, aql.ReadStatement{
		Items:    items(item(w("status")), labelled(countStar(), "n")),
		Distinct: true,
		Source:   src("tickets"),
		Where:    cmp(w("priority"), aql.OpGe, aql.Number("2")),
		GroupBy:  []aql.Word{w("status")},
		Having:   cmp(countStar(), aql.OpGt, aql.Number("5")),
		OrderBy:  []aql.OrderKey{{Key: w("n"), Descending: true}, {Key: w("status")}},
		Limit:    u32p(10),
	})
}

// EXAMPLE: select_is_implied
func TestSelectIsImplied(t *testing.T) {
	st := mustParse(t, false, `FROM tickets WHERE status = 'open'`)
	expectStatement(t, st, aql.ReadStatement{
		Items:  items(aql.Star{}),
		Source: src("tickets"),
		Where:  cmp(w("status"), aql.OpEq, aql.Text("open")),
	})
	st = mustParse(t, false, `COUNT(*) FROM tickets`)
	expectStatement(t, st, aql.ReadStatement{
		Items:  items(item(countStar())),
		Source: src("tickets"),
	})
}

// EXAMPLE: join_of_two_entities
func TestJoinOfTwoEntities(t *testing.T) {
	st := mustParse(t, false, `SELECT t.name, p.name AS project FROM tickets t JOIN projects p ON t.project = p.id WHERE p.status = 'active'`)
	expectStatement(t, st, aql.ReadStatement{
		Items:  items(item(w("t.name")), labelled(w("p.name"), "project")),
		Source: srcAs("tickets", "t"),
		Join:   &aql.Join{Source: srcAs("projects", "p"), Left: w("t.project"), Right: w("p.id")},
		Where:  cmp(w("p.status"), aql.OpEq, aql.Text("active")),
	})
}

// EXAMPLE: subquery_after_in
func TestSubqueryAfterIn(t *testing.T) {
	st := mustParse(t, false, `SELECT name FROM tickets WHERE project IN (SELECT id FROM projects WHERE owner = 'kim')`)
	expectStatement(t, st, aql.ReadStatement{
		Items:  items(item(w("name"))),
		Source: src("tickets"),
		Where: aql.InQuery{Operand: w("project"), Query: aql.ReadStatement{
			Items:  items(item(w("id"))),
			Source: src("projects"),
			Where:  cmp(w("owner"), aql.OpEq, aql.Text("kim")),
		}},
	})
}

// EXAMPLE: match_condition
func TestMatchCondition(t *testing.T) {
	st := mustParse(t, false, `SELECT id FROM tickets WHERE body MATCH 'budget review' AND status != 'closed'`)
	expectStatement(t, st, aql.ReadStatement{
		Items:  items(item(w("id"))),
		Source: src("tickets"),
		Where: allOf(
			cmp(w("body"), aql.OpMatch, aql.Text("budget review")),
			cmp(w("status"), aql.OpNe, aql.Text("closed")),
		),
	})
}

// EXAMPLE: between_and_null_are_rewritten
func TestBetweenAndNullAreRewritten(t *testing.T) {
	st := mustParse(t, false, `SELECT id FROM tickets WHERE due BETWEEN 2026-01-01 AND 2026-03-31 AND owner = NULL`)
	expectStatement(t, st, aql.ReadStatement{
		Items:  items(item(w("id"))),
		Source: src("tickets"),
		Where: allOf(
			allOf(
				cmp(w("due"), aql.OpGe, aql.Text("2026-01-01")),
				cmp(w("due"), aql.OpLe, aql.Text("2026-03-31")),
			),
			aql.NullTest{Operand: w("owner")},
		),
	})
}

// Reading rules: != NULL is IS NOT NULL, and IS NOT NULL is negated.
func TestNotNullForms(t *testing.T) {
	for _, text := range []string{
		`SELECT id FROM tickets WHERE owner != NULL`,
		`SELECT id FROM tickets WHERE owner <> NULL`,
		`SELECT id FROM tickets WHERE owner IS NOT NULL`,
	} {
		st := mustParse(t, false, text)
		expectStatement(t, st, aql.ReadStatement{
			Items:  items(item(w("id"))),
			Source: src("tickets"),
			Where:  aql.NullTest{Operand: w("owner"), Negated: true},
		})
	}
}

// EXAMPLE: not_before_in_and_before_a_condition
func TestNotBeforeInAndBeforeACondition(t *testing.T) {
	st := mustParse(t, false, `SELECT id FROM tickets WHERE status NOT IN ('closed', 'done') AND NOT (priority = 1 OR priority = 2)`)
	expectStatement(t, st, aql.ReadStatement{
		Items:  items(item(w("id"))),
		Source: src("tickets"),
		Where: allOf(
			aql.Negation{Member: aql.InList{Operand: w("status"), Values: []aql.Value{aql.Text("closed"), aql.Text("done")}}},
			aql.Negation{Member: anyOf(
				cmp(w("priority"), aql.OpEq, aql.Number("1")),
				cmp(w("priority"), aql.OpEq, aql.Number("2")),
			)},
		),
	})
}

// EXAMPLE: parentheses_keep_their_group
func TestParenthesesKeepTheirGroup(t *testing.T) {
	st := mustParse(t, false, `SELECT id FROM tickets WHERE (status = 'open' OR status = 'new') OR priority = 1`)
	expectStatement(t, st, aql.ReadStatement{
		Items:  items(item(w("id"))),
		Source: src("tickets"),
		Where: anyOf(
			anyOf(
				cmp(w("status"), aql.OpEq, aql.Text("open")),
				cmp(w("status"), aql.OpEq, aql.Text("new")),
			),
			cmp(w("priority"), aql.OpEq, aql.Number("1")),
		),
	})
}

// Reading rules: AND binds stronger than OR, and NULL stays a value of IN.
func TestAndBindsStrongerThanOr(t *testing.T) {
	st := mustParse(t, false, `SELECT id FROM tickets WHERE a = 1 OR b = 2 AND c IN (1, NULL) OR d = TRUE`)
	expectStatement(t, st, aql.ReadStatement{
		Items:  items(item(w("id"))),
		Source: src("tickets"),
		Where: anyOf(
			cmp(w("a"), aql.OpEq, aql.Number("1")),
			allOf(
				cmp(w("b"), aql.OpEq, aql.Number("2")),
				aql.InList{Operand: w("c"), Values: []aql.Value{aql.Number("1"), aql.Null{}}},
			),
			cmp(w("d"), aql.OpEq, aql.Boolean(true)),
		),
	})
}

// EXAMPLE: aggregates_with_distinct_and_label
func TestAggregatesWithDistinctAndLabel(t *testing.T) {
	st := mustParse(t, false, `SELECT COUNT(DISTINCT owner) AS owners, MAX(priority) FROM tickets`)
	expectStatement(t, st, aql.ReadStatement{
		Items: items(
			labelled(aql.Aggregate{Function: aql.FuncCount, Argument: wp("owner"), Distinct: true}, "owners"),
			item(aql.Aggregate{Function: aql.FuncMax, Argument: wp("priority")}),
		),
		Source: src("tickets"),
	})
}

// EXAMPLE: call_with_white_space_before_the_parenthesis
func TestCallWithWhiteSpaceBeforeTheParenthesis(t *testing.T) {
	st := mustParse(t, false, `SELECT COUNT (*) FROM tickets`)
	expectStatement(t, st, aql.ReadStatement{
		Items:  items(item(countStar())),
		Source: src("tickets"),
	})
}

// EXAMPLE: empty_label
func TestEmptyLabel(t *testing.T) {
	st := mustParse(t, false, `SELECT name AS '' FROM tickets`)
	expectStatement(t, st, aql.ReadStatement{
		Items:  items(labelled(w("name"), "")),
		Source: src("tickets"),
	})
	rs := st.(aql.ReadStatement)
	oi := rs.Items[0].(aql.OperandItem)
	if oi.Label == nil {
		t.Errorf("the label of the item is none, want the empty text")
	}
}

// EXAMPLE: write_statements
func TestWriteStatements(t *testing.T) {
	st := mustParse(t, true, `INSERT INTO tickets (project, name, priority) VALUES ('P-1', 'Export to CSV', 2)`)
	expectStatement(t, st, aql.InsertStatement{
		Entity:  w("tickets"),
		Columns: []aql.Word{w("project"), w("name"), w("priority")},
		Values:  []aql.Value{aql.Text("P-1"), aql.Text("Export to CSV"), aql.Number("2")},
	})
	st = mustParse(t, true, `UPDATE tickets SET status = 'closed', owner = 'kim' WHERE id = 'T-17' AND status = 'open'`)
	expectStatement(t, st, aql.UpdateStatement{
		Entity:      w("tickets"),
		Assignments: []aql.Assignment{assign("status", aql.Text("closed")), assign("owner", aql.Text("kim"))},
		Guards:      []aql.Assignment{assign("id", aql.Text("T-17")), assign("status", aql.Text("open"))},
	})
	st = mustParse(t, true, `DELETE FROM tickets WHERE id = 'T-17';`)
	expectStatement(t, st, aql.DeleteStatement{
		Entity: w("tickets"),
		Guards: []aql.Assignment{assign("id", aql.Text("T-17"))},
	})
}

// EXAMPLE: describe_statements
func TestDescribeStatements(t *testing.T) {
	st := mustParse(t, false, `DESCRIBE`)
	expectStatement(t, st, aql.DescribeStatement{})
	st = mustParse(t, false, `describe Tickets;`)
	expectStatement(t, st, aql.DescribeStatement{Entity: wp("Tickets")})
	if d := st.(aql.DescribeStatement); d.Entity == nil || d.Entity.Name != "Tickets" {
		t.Errorf("the word is not as the statement writes it: %#v", d.Entity)
	}
}

// EXAMPLE: positions_of_names
func TestPositionsOfNames(t *testing.T) {
	type pos struct {
		what string
		got  uint32
		want uint32
	}
	check := func(ps []pos) {
		t.Helper()
		for _, p := range ps {
			if p.got != p.want {
				t.Errorf("%s: position %d, want %d", p.what, p.got, p.want)
			}
		}
	}

	st := mustParse(t, false, `SELECT t.name, COUNT(DISTINCT p.id) AS n FROM tickets t JOIN projects p ON t.project = p.id ORDER BY 'n' DESC`)
	rs := st.(aql.ReadStatement)
	agg := rs.Items[1].(aql.OperandItem).Operand.(aql.Aggregate)
	check([]pos{
		{"t.name", rs.Items[0].(aql.OperandItem).Operand.(aql.Word).Position, 8},
		{"COUNT", agg.Position, 16},
		{"p.id argument", agg.Argument.Position, 31},
		{"tickets", rs.Source.Entity.Position, 47},
		{"alias t", rs.Source.Alias.Position, 55},
		{"projects", rs.Join.Source.Entity.Position, 62},
		{"alias p", rs.Join.Source.Alias.Position, 71},
		{"t.project", rs.Join.Left.Position, 76},
		{"p.id", rs.Join.Right.Position, 88},
		{"QuotedLabel n", rs.OrderBy[0].Key.(aql.QuotedLabel).Position, 102},
	})
	if ql := rs.OrderBy[0].Key.(aql.QuotedLabel); ql.Label != aql.Text("n") || !rs.OrderBy[0].Descending {
		t.Errorf("ORDER BY key = %#v, want the QuotedLabel n, descending", rs.OrderBy[0])
	}

	st = mustParse(t, false, `SELECT p.* FROM projects p WHERE id IN (SELECT project FROM tickets WHERE status = 'open')`)
	rs = st.(aql.ReadStatement)
	iq := rs.Where.(aql.InQuery)
	check([]pos{
		{"qualifier p", rs.Items[0].(aql.QualifiedStar).Qualifier.Position, 8},
		{"projects", rs.Source.Entity.Position, 17},
		{"alias p", rs.Source.Alias.Position, 26},
		{"operand id", iq.Operand.(aql.Word).Position, 34},
		{"InQuery", iq.Position, 41},
		{"project", iq.Query.Items[0].(aql.OperandItem).Operand.(aql.Word).Position, 48},
		{"tickets", iq.Query.Source.Entity.Position, 61},
		{"status", iq.Query.Where.(aql.Comparison).Operand.(aql.Word).Position, 75},
	})

	st = mustParse(t, false, `SELECT id FROM tickets WHERE name = 'it's late' ORDER BY id`)
	rs = st.(aql.ReadStatement)
	check([]pos{
		{"id", rs.Items[0].(aql.OperandItem).Operand.(aql.Word).Position, 8},
		{"tickets", rs.Source.Entity.Position, 16},
		{"name", rs.Where.(aql.Comparison).Operand.(aql.Word).Position, 30},
		{"order key id", rs.OrderBy[0].Key.(aql.Word).Position, 58},
	})
	if v := rs.Where.(aql.Comparison).Value; v != aql.Text("it's late") {
		t.Errorf("value = %#v, want the text it's late", v)
	}
}

// Reading rule: the two comparisons of BETWEEN have the same operand and
// the same position.
func TestBetweenKeepsThePosition(t *testing.T) {
	st := mustParse(t, false, `SELECT id FROM tickets WHERE due BETWEEN 1 AND 2`)
	a := st.(aql.ReadStatement).Where.(aql.AllOf)
	p1 := a.Members[0].(aql.Comparison).Operand.(aql.Word).Position
	p2 := a.Members[1].(aql.Comparison).Operand.(aql.Word).Position
	if p1 != 30 || p2 != 30 {
		t.Errorf("positions %d and %d, want 30 and 30", p1, p2)
	}
}

// EXAMPLE: second_reading_takes_the_apostrophe
func TestSecondReadingTakesTheApostrophe(t *testing.T) {
	st := mustParse(t, false, `SELECT id FROM tickets WHERE name = 'Rider's cup'`)
	expectStatement(t, st, aql.ReadStatement{
		Items:  items(item(w("id"))),
		Source: src("tickets"),
		Where:  cmp(w("name"), aql.OpEq, aql.Text("Rider's cup")),
	})
}

// EXAMPLE: strict_reading_is_kept
func TestStrictReadingIsKept(t *testing.T) {
	st := mustParse(t, false, `SELECT id FROM tickets WHERE code = 'A'OR code = 'B'`)
	expectStatement(t, st, aql.ReadStatement{
		Items:  items(item(w("id"))),
		Source: src("tickets"),
		Where: anyOf(
			cmp(w("code"), aql.OpEq, aql.Text("A")),
			cmp(w("code"), aql.OpEq, aql.Text("B")),
		),
	})
}

// EXAMPLE: statement_at_the_token_limit
func TestStatementAtTheTokenLimit(t *testing.T) {
	text := "SELECT id FROM tickets WHERE " + strings.Repeat("NOT ", 992) + "id = 1"
	st := mustParse(t, false, text)
	rs := st.(aql.ReadStatement)
	if len(rs.Items) != 1 || rs.Source.Entity.Name != "tickets" {
		t.Fatalf("items or source wrong: %#v", rs)
	}
	c := rs.Where
	for i := 0; i < 992; i++ {
		n, ok := c.(aql.Negation)
		if !ok {
			t.Fatalf("level %d is %T, want a Negation", i, c)
		}
		c = n.Member
	}
	got, ok := c.(aql.Comparison)
	if !ok || got.Operator != aql.OpEq || got.Value != aql.Number("1") || got.Operand.(aql.Word).Name != "id" {
		t.Errorf("the member of the last Negation is %#v, want id = 1", c)
	}
}

// EXAMPLE: statement_above_the_length_limit
func TestStatementAboveTheLengthLimit(t *testing.T) {
	text := "SELECT id FROM tickets WHERE name = '" + strings.Repeat("x", 70000) + "'"
	_, err := aql.ParseStatement(text, aql.ReadSet(), guide)
	expectSyntax(t, err, "the statement has 70038 characters, and a statement has at most 65536. Send a shorter statement.")
}

// Boundary of MaxStatementLength: 65536 characters are read.
func TestStatementAtTheLengthLimit(t *testing.T) {
	head := "SELECT id FROM tickets WHERE name = '"
	text := head + strings.Repeat("ü", 65536-len([]rune(head))-1) + "'"
	if n := len([]rune(text)); n != 65536 {
		t.Fatalf("fixture has %d characters", n)
	}
	mustParse(t, false, text)
	_, err := aql.ParseStatement(text+" ", aql.ReadSet(), guide)
	expectSyntax(t, err, "the statement has 65537 characters, and a statement has at most 65536. Send a shorter statement.")
}

// EXAMPLE: text_that_is_not_valid
func TestTextThatIsNotValid(t *testing.T) {
	text := "SELECT id FROM tickets WHERE name = '\xff'"
	_, err := aql.ParseStatement(text, aql.ReadSet(), guide)
	expectSyntax(t, err, "the statement is not valid Unicode text at position 38. Send the statement as plain text in UTF-8.")
}

// S21 comes before every other check, the length included.
func TestValidTextComesFirst(t *testing.T) {
	text := strings.Repeat("ä", 70000) + "\xff"
	_, err := aql.ParseStatement(text, aql.ReadSet(), guide)
	expectSyntax(t, err, "the statement is not valid Unicode text at position 70001. Send the statement as plain text in UTF-8.")
}

// Boundary of MaxNesting: 16 open parentheses are read.
func TestNestingAtTheLimit(t *testing.T) {
	text := "SELECT id FROM tickets WHERE " + strings.Repeat("(", 16) + "a = 1" + strings.Repeat(")", 16)
	st := mustParse(t, false, text)
	expectStatement(t, st, aql.ReadStatement{
		Items:  items(item(w("id"))),
		Source: src("tickets"),
		Where:  cmp(w("a"), aql.OpEq, aql.Number("1")),
	})
}

func TestParseStatementErrors(t *testing.T) {
	runErrorCases(t, []errorCase{
		// EXAMPLE: statement_without_a_kind
		{"statement_without_a_kind", false, `tickets`,
			"a statement starts with SELECT or DESCRIBE." + readTail},
		// step 5c with the write set
		{"write_statement_without_a_kind", true, `tickets`,
			"a statement starts with INSERT, UPDATE or DELETE." + writeTail},
		// step 5c: no token
		{"empty_statement", false, `   `,
			"a statement starts with SELECT or DESCRIBE." + readTail},
		// EXAMPLE: write_statement_with_the_read_set
		{"write_statement_with_the_read_set", false, `UPDATE tickets SET status = 'closed' WHERE id = 'T-17'`,
			"query only reads. Use the execute tool for INSERT, UPDATE and DELETE."},
		// EXAMPLE: read_statement_with_the_write_set
		{"read_statement_with_the_write_set", true, `SELECT * FROM tickets`,
			"execute only changes data. Use the query tool for SELECT and DESCRIBE."},
		// EXAMPLE: unknown_function
		{"unknown_function", false, `SELECT id FROM tickets WHERE COALESCE(owner, 'x') = 'x'`,
			"unknown function COALESCE. Functions: COUNT, SUM, AVG, MIN, MAX. Example: SELECT COUNT(*) FROM tickets"},
		// EXAMPLE: unknown_function_after_white_space
		{"unknown_function_after_white_space", false, `SELECT COALESCE (owner, 'x') FROM tickets`,
			"unknown function COALESCE. Functions: COUNT, SUM, AVG, MIN, MAX. Example: SELECT COUNT(*) FROM tickets"},
		// EXAMPLE: second_reading_fails_too
		{"second_reading_fails_too", false, `SELECT id FROM tickets WHERE name = 'Rider's`,
			"cannot read the statement at position 44 (s): expected the end of the statement, or JOIN, WHERE, GROUP BY, HAVING, ORDER BY, LIMIT in this order. The text contains an apostrophe (Rider's). Inside text, write an apostrophe twice: Rider''s" + readTail},
		// EXAMPLE: nesting_above_the_limit
		{"nesting_above_the_limit", false, `SELECT id FROM tickets WHERE (((((((((((((((((a = 1)))))))))))))))))`,
			"the parentheses at position 46 are nested more than 16 levels deep. Write the statement with fewer parentheses."},
	})
}

// Function names are found without regard to case.
func TestFunctionNamesWithoutCase(t *testing.T) {
	st := mustParse(t, false, `SELECT sum(estimate), Avg(estimate), mIn(due) FROM tickets`)
	expectStatement(t, st, aql.ReadStatement{
		Items: items(
			item(aql.Aggregate{Function: aql.FuncSum, Argument: wp("estimate")}),
			item(aql.Aggregate{Function: aql.FuncAvg, Argument: wp("estimate")}),
			item(aql.Aggregate{Function: aql.FuncMin, Argument: wp("due")}),
		),
		Source: src("tickets"),
	})
}

// Keywords: only the letters a to z are read without regard to case. With
// the letter U+017F in place of its s, select is a WORD.
func TestKeywordWithAnotherLetter(t *testing.T) {
	_, err := aql.ParseStatement("ſelect id FROM tickets", aql.ReadSet(), guide)
	expectSyntax(t, err, "a statement starts with SELECT or DESCRIBE."+readTail)
}
