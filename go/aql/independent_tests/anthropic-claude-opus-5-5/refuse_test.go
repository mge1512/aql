// generated from spec: libaql.spec.md sha256:5b571ff4c9f706301edc911e62c936badb3abde9c910bb1babf4abb79a93d638
// tests by: anthropic-claude-opus-5-5

package aqltest

import (
	"strings"
	"testing"

	"github.com/mge1512/aql/go/aql"
)

// EXAMPLE: refuse_a_key_of_order_by
func TestRefuseAKeyOfOrderBy(t *testing.T) {
	text := `SELECT status, COUNT(*) FROM tickets GROUP BY status ORDER BY owner DESC`
	st := mustParse(t, false, text)
	if p := st.(aql.ReadStatement).OrderBy[0].Key.(aql.Word).Position; p != 63 {
		t.Fatalf("the Word owner has the position %d, want 63", p)
	}
	err := aql.RefuseAt(text, aql.KindSelect, 63, "a field of GROUP BY, a selected field or an aggregate after ORDER BY", guide)
	expectSyntax(t, err, "cannot read the statement at position 63 (owner DESC): expected a field of GROUP BY, a selected field or an aggregate after ORDER BY."+readTail)
}

// EXAMPLE: refuse_at_the_end_of_the_statement
func TestRefuseAtTheEndOfTheStatement(t *testing.T) {
	text := `SELECT id, name FROM tickets`
	mustParse(t, false, text)
	want := "cannot read the statement at the end of the statement: expected WHERE and a condition." + readTail
	for _, pos := range []uint32{0, 500} {
		expectSyntax(t, aql.RefuseAt(text, aql.KindSelect, pos, "WHERE and a condition", guide), want)
	}
	expectSyntax(t, aql.RefuseAt(text+"   ", aql.KindSelect, 29, "WHERE and a condition", guide), want)
	expectSyntax(t, aql.RefuseAt(text, aql.KindSelect, 0, "", guide),
		"cannot read the statement at the end of the statement."+readTail)
}

// EXAMPLE: refuse_a_guard_of_a_write_statement
func TestRefuseAGuardOfAWriteStatement(t *testing.T) {
	text := `UPDATE tickets SET status = 'done' WHERE id = TRUE`
	st := mustParse(t, true, text)
	if p := st.(aql.UpdateStatement).Guards[0].Field.Position; p != 42 {
		t.Fatalf("the Word id has the position %d, want 42", p)
	}
	expectSyntax(t, aql.RefuseAt(text, aql.KindUpdate, 42, "the id of the record in single quotes", guide),
		"expected the id of the record in single quotes at position 42 (id = TRUE)."+writeTail)
	expectSyntax(t, aql.RefuseAt(text, aql.KindUpdate, 42, "", guide),
		"cannot read the statement at position 42 (id = TRUE)."+writeTail)
}

// EXAMPLE: refuse_at_checks_the_text_first
func TestRefuseAtChecksTheTextFirst(t *testing.T) {
	text := "SELECT id FROM tickets WHERE name = '" + strings.Repeat("x", 70000) + "'"
	err := aql.RefuseAt(text, aql.KindSelect, 8, "a field name", guide)
	msg := "the statement has 70038 characters, and a statement has at most 65536. Send a shorter statement."
	expectSyntax(t, err, msg)
	if strings.Contains(err.Message, "xxx") || strings.Contains(err.Message, "a field name") {
		t.Errorf("the message has a part of the text or of the what: %q", err.Message)
	}
	err = aql.RefuseAt("SELECT id FROM tickets WHERE name = '\xff'", aql.KindSelect, 8, "a field name", guide)
	expectSyntax(t, err, "the statement is not valid Unicode text at position 38. Send the statement as plain text in UTF-8.")
}

// A kind that is none of the five constants is taken as KindSelect, and the
// describe kind gets S03 too.
func TestRefuseAtOtherKinds(t *testing.T) {
	text := `SELECT id FROM tickets`
	want := "cannot read the statement at position 8 (id FROM tickets): expected x." + readTail
	expectSyntax(t, aql.RefuseAt(text, aql.StatementKind("other"), 8, "x", guide), want)
	expectSyntax(t, aql.RefuseAt(text, aql.KindDescribe, 8, "x", guide), want)
	expectSyntax(t, aql.RefuseAt(`DELETE FROM tickets WHERE id = 'x'`, aql.KindDelete, 0, "", guide),
		"cannot read the statement at the end of the statement."+writeTail)
}

// The what of refuse-at is in the message as the server wrote it, without
// a cut.
func TestRefuseAtKeepsTheWhat(t *testing.T) {
	what := strings.Repeat("a long text of the server ", 5)
	err := aql.RefuseAt(`SELECT id FROM tickets`, aql.KindSelect, 0, what, guide)
	expectSyntax(t, err, "cannot read the statement at the end of the statement: expected "+what+"."+readTail)
}

// EXAMPLE: refuse_a_write_without_the_id
func TestRefuseAWriteWithoutTheID(t *testing.T) {
	mustParse(t, true, `UPDATE tickets SET status = 'done' WHERE status = 'open'`)
	err := aql.RefuseWithoutID()
	if err == nil {
		t.Fatal("RefuseWithoutID returned nil")
	}
	w05 := "one statement changes one record: the WHERE must start with id = '...'. Further conditions are joined with AND and have the form field = 'value'. To change several records, find their ids with the query tool and send one statement per record."
	expectSyntax(t, err, w05)
	// The message is the one of row C12 of check-forms.
	_, err2 := aql.ParseStatement(`DELETE FROM tickets WHERE id = 'a' OR id = 'b'`, aql.WriteSet(), guide)
	expectSyntax(t, err2, w05)
}
