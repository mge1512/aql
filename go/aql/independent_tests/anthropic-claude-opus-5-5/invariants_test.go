// generated from spec: libaql.spec.md sha256:5b571ff4c9f706301edc911e62c936badb3abde9c910bb1babf4abb79a93d638
// tests by: anthropic-claude-opus-5-5

package aqltest

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/mge1512/aql/go/aql"
)

// Texts for the invariants: correct statements, broken statements and
// pieces of statements.
var invariantTexts = []string{
	``, `;`, `SELECT`, `SELECT *`, `SELECT * FROM`, `SELECT * FROM tickets`,
	`SELECT * FROM tickets;`, `SELECT * FROM tickets;;`, `SELECT * FROM tickets WHERE`,
	`SELECT * FROM tickets WHERE a`, `SELECT * FROM tickets WHERE a =`, `SELECT * FROM tickets WHERE a = 1 AND`,
	`SELECT * FROM tickets WHERE a BETWEEN 1`, `SELECT * FROM tickets WHERE a IN (`, `SELECT * FROM tickets WHERE a IN (SELECT`,
	`SELECT * FROM tickets GROUP`, `SELECT * FROM tickets ORDER`, `SELECT * FROM tickets LIMIT`, `SELECT a AS`,
	`SELECT COUNT(`, `SELECT COUNT(DISTINCT`, `SELECT DISTINCT`, `SELECT * FROM t INNER`, `SELECT * FROM t JOIN p ON`,
	`SELECT * FROM t JOIN p ON a`, `SELECT * FROM t JOIN p ON a =`, `DESCRIBE`, `DESCRIBE x y`, `DESCRIBE ;`,
	`INSERT`, `INSERT INTO`, `INSERT INTO t`, `INSERT INTO t (`, `INSERT INTO t (a`, `INSERT INTO t (a)`,
	`INSERT INTO t (a) VALUES`, `INSERT INTO t (a) VALUES (`, `INSERT INTO t (a) VALUES (1`, `INSERT INTO t (a) VALUES (1)`,
	`UPDATE`, `UPDATE t`, `UPDATE t SET`, `UPDATE t SET a`, `UPDATE t SET a =`, `UPDATE t SET a = 1`, `UPDATE t SET a = 1 WHERE`,
	`UPDATE t SET a = 1 WHERE id = 'x'`, `DELETE`, `DELETE FROM`, `DELETE FROM t`, `DELETE FROM t WHERE`, `DELETE FROM t WHERE id = 'x'`,
	`)`, `(`, `'`, `"`, `\`, `'\`, `*`, `= = =`, `NOT NOT`, `SELECT * FROM tickets WHERE NOT`, `x.y.*`,
	`SELECT ` + strings.Repeat("a, ", 400) + `b FROM tickets`, "SELECT\u00a0id\u2028FROM\ttickets", "SELECT id FROM tickets WHERE a = '\x00'",
	"\x00", "SELECT id FROM tickets WHERE n = 'Rider's cup' AND m = 'it's'", strings.Repeat("(", 40),
	"SELECT id FROM tickets WHERE a IN (SELECT b FROM c WHERE d IN (SELECT e FROM f))",
}

// The read set and the write set.
func TestReadSetAndWriteSet(t *testing.T) {
	if got := aql.ReadSet(); !reflect.DeepEqual(got, []aql.StatementKind{aql.KindSelect, aql.KindDescribe}) {
		t.Errorf("ReadSet() = %v", got)
	}
	if got := aql.WriteSet(); !reflect.DeepEqual(got, []aql.StatementKind{aql.KindInsert, aql.KindUpdate, aql.KindDelete}) {
		t.Errorf("WriteSet() = %v", got)
	}
	if aql.KindSelect != "select" || aql.KindDescribe != "describe" || aql.KindInsert != "insert" ||
		aql.KindUpdate != "update" || aql.KindDelete != "delete" || aql.ErrorSyntax != "syntax" {
		t.Errorf("the values of the constants differ from the interface")
	}
	if aql.MaxStatementLength != 65536 || aql.MaxTokens != 1000 || aql.MaxNesting != 16 ||
		aql.MaxPatternLength != 200 || aql.MaxEcho != 40 || aql.ExcerptLength != 24 {
		t.Errorf("the limits differ from the TYPES")
	}
}

// INVARIANT: parse-statement returns a Statement or an AqlError for every
// text, the kind of every error is syntax, and the method is deterministic.
// For a correct statement the error is the nil interface.
func TestEveryTextGetsAStatementOrAnError(t *testing.T) {
	for _, text := range invariantTexts {
		for _, write := range []bool{false, true} {
			st, err := aql.ParseStatement(text, kinds(write), guide)
			st2, err2 := aql.ParseStatement(text, kinds(write), guide)
			if !reflect.DeepEqual(st, st2) || !reflect.DeepEqual(err, err2) {
				t.Errorf("%q: two calls give two results", text)
			}
			if (st == nil) == (err == nil) {
				t.Errorf("%q: statement %#v and error %v", text, st, err)
				continue
			}
			if err != nil {
				var ae *aql.AqlError
				if !errors.As(err, &ae) || ae == nil {
					t.Errorf("%q: error %T is not an *AqlError", text, err)
					continue
				}
				if ae.Kind != aql.ErrorSyntax || ae.Message == "" {
					t.Errorf("%q: kind %q, message %q", text, ae.Kind, ae.Message)
				}
				if ae.Error() == "" {
					t.Errorf("%q: Error() is empty", text)
				}
			} else {
				checkPositions(t, text, st)
			}
		}
	}
}

// INVARIANT: text that follows a complete statement is an error, for every
// statement kind.
func TestTextAfterACompleteStatement(t *testing.T) {
	for _, c := range []struct {
		write bool
		text  string
	}{
		{false, `SELECT id FROM tickets`},
		{false, `DESCRIBE`},
		{false, `DESCRIBE tickets`},
		{true, `INSERT INTO tickets (name) VALUES ('x')`},
		{true, `UPDATE tickets SET a = 1 WHERE id = 'x'`},
		{true, `DELETE FROM tickets WHERE id = 'x'`},
	} {
		mustParse(t, c.write, c.text)
		mustParse(t, c.write, c.text+";")
		for _, after := range []string{" 'x'", "; x", ";;", " 1", " )"} {
			if _, err := aql.ParseStatement(c.text+after, kinds(c.write), guide); err == nil {
				t.Errorf("%q was accepted", c.text+after)
			}
		}
	}
}

// INVARIANT: every statement that a message shows as its example is
// accepted by parse-statement. The examples of the messages are the
// example of the guide and the fixed statement of S12.
func TestExamplesOfTheMessagesAreAccepted(t *testing.T) {
	mustParse(t, false, guide.Example)
	mustParse(t, false, "SELECT COUNT(*) FROM tickets")
	mustParse(t, false, "SELECT field, COUNT(*) FROM entity GROUP BY field HAVING COUNT(*) > 1")
	mustParse(t, false, "SELECT fields FROM entity a JOIN entity b ON a.field = b.field")
	mustParse(t, true, "INSERT INTO entity (field) VALUES ('value')")
	mustParse(t, true, "UPDATE entity SET field = 'value' WHERE id = 'id'")
	mustParse(t, true, "DELETE FROM entity WHERE id = 'id'")
}

// INVARIANT: no message repeats more than MaxEcho characters of one word,
// and <where> has at most ExcerptLength characters of the statement.
func TestMessagesRepeatLittleOfTheStatement(t *testing.T) {
	long := strings.Repeat("q", 300)
	for _, c := range []struct {
		write bool
		text  string
	}{
		{false, `SELECT * FROM tickets WHERE status = ` + long},
		{false, `SELECT ` + long + `(x) FROM tickets`},
		{false, `SELECT * FROM tickets t JOIN projects p ON ` + long + ` p.id`},
		{false, `SELECT * FROM tickets WHERE ` + long + ` 'x'`},
		{false, `DESCRIBE ` + long + ` x`},
		{true, `INSERT INTO tickets (name) VALUES (` + long + `)`},
		{true, `UPDATE tickets SET ` + long + ` 1 WHERE id = 'x'`},
		{false, `SELECT id FROM tickets WHERE name = 'x' AND ` + long + `'s ` + long},
		{false, `SELECT * FROM ` + long + ` ` + long + ` ` + long},
	} {
		_, err := aql.ParseStatement(c.text, kinds(c.write), guide)
		var ae *aql.AqlError
		if !errors.As(err, &ae) {
			t.Errorf("%q: no AqlError", c.text)
			continue
		}
		if strings.Contains(ae.Message, strings.Repeat("q", 41)) || strings.Contains(ae.Message, strings.Repeat("Q", 41)) {
			t.Errorf("%q: the message repeats more than MaxEcho characters: %q", c.text, ae.Message)
		}
	}
}

// POSTCONDITION of syntax-messages: <where> has at most ExcerptLength
// characters of the statement.
func TestExcerptLength(t *testing.T) {
	text := `SELECT id FROM tickets ORDER BY id WHERE abcdefghijklmnopqrstuvwxyz`
	_, err := aql.ParseStatement(text, aql.ReadSet(), guide)
	expectSyntax(t, err, "cannot read the statement at position 36 (WHERE abcdefghijklmnopqr): expected the end of the statement, or JOIN, WHERE, GROUP BY, HAVING, ORDER BY, LIMIT in this order."+readTail)
}
