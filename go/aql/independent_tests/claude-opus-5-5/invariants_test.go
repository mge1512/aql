// generated from spec: libaql.spec.md sha256:646f63f396b127558567d5d1585201feb780a75f3637006b248a919068fa5e65
// tests by: claude-opus-5-5

package aqltest

import (
	"math/rand"
	"reflect"
	"strings"
	"sync"
	"testing"

	aql "github.com/mge1512/aql/go/aql"
)

// fragments are pieces of statements for the generated corpus.
var fragments = []string{
	"SELECT", "DISTINCT", "FROM", "AS", "JOIN", "INNER", "LEFT", "RIGHT", "FULL",
	"OUTER", "ON", "WHERE", "AND", "OR", "NOT", "IS", "NULL", "IN", "CONTAINS",
	"LIKE", "BETWEEN", "MATCH", "TRUE", "FALSE", "GROUP", "BY", "HAVING",
	"ORDER", "ASC", "DESC", "LIMIT", "OFFSET", "DESCRIBE", "INSERT", "INTO",
	"VALUES", "UPDATE", "SET", "DELETE", "tickets", "t", "p.id", "t.*", "name",
	"COUNT", "sum", "COALESCE", "(", ")", "(", ")", ",", ";", "*", "=", "!=",
	"<>", "<", ">=", "'x'", "'it''s'", `"y"`, "1", "-2.5", "2026-01-01",
	"12abc", "'open", "[", "it's", "\u00e4", "\xff", "\\", "NOT IN", "IS NOT NULL",
}

func corpus(n int) []string {
	r := rand.New(rand.NewSource(20261128))
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		k := r.Intn(14)
		parts := make([]string, k)
		for j := range parts {
			parts[j] = fragments[r.Intn(len(fragments))]
		}
		out = append(out, strings.Join(parts, " "))
	}
	return out
}

// INVARIANT: parse-statement returns a Statement or an AqlError for every
// text, and the kind of every error is syntax. Every method is
// deterministic.
func TestStatementOrErrorForEveryText(t *testing.T) {
	for _, text := range corpus(4000) {
		for _, kinds := range [][]aql.StatementKind{aql.ReadSet(), aql.WriteSet()} {
			st, err := aql.ParseStatement(text, kinds, fixture)
			if (st == nil) == (err == nil) {
				t.Fatalf("%q: statement %v and error %v; want exactly one", text, st, err)
			}
			if err != nil {
				if err.Kind != aql.ErrorSyntax {
					t.Fatalf("%q: error kind %q", text, err.Kind)
				}
				if err.Message == "" {
					t.Fatalf("%q: empty message", text)
				}
			}
			st2, err2 := aql.ParseStatement(text, kinds, fixture)
			if !reflect.DeepEqual(st, st2) || !reflect.DeepEqual(err, err2) {
				t.Fatalf("%q: two calls give different results", text)
			}
		}
	}
}

// POSTCONDITION: every method is deterministic, also when it runs in
// several goroutines at once.
func TestConcurrentCallsAgree(t *testing.T) {
	texts := corpus(300)
	want := make([]string, len(texts))
	for i, text := range texts {
		want[i] = result(text)
	}
	var wg sync.WaitGroup
	errs := make(chan string, 8)
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i, text := range texts {
				if got := result(text); got != want[i] {
					errs <- text
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for text := range errs {
		t.Errorf("%q: a concurrent call gave another result", text)
	}
}

func result(text string) string {
	st, err := aql.ParseStatement(text, aql.ReadSet(), fixture)
	if err != nil {
		return "error: " + err.Message
	}
	return show(st)
}

// INVARIANT: text that follows a complete statement is an error, for every
// statement kind. One semicolon at the end is allowed.
func TestTextAfterACompleteStatement(t *testing.T) {
	cases := []struct {
		kinds []aql.StatementKind
		text  string
	}{
		{aql.ReadSet(), "SELECT * FROM tickets"},
		{aql.ReadSet(), "FROM tickets"},
		{aql.ReadSet(), "COUNT(*) FROM tickets"},
		{aql.ReadSet(), "DESCRIBE"},
		{aql.ReadSet(), "DESCRIBE tickets"},
		{aql.WriteSet(), "INSERT INTO tickets (a) VALUES ('x')"},
		{aql.WriteSet(), "UPDATE tickets SET a = 'x' WHERE id = 'y'"},
		{aql.WriteSet(), "DELETE FROM tickets WHERE id = 'y'"},
	}
	for _, c := range cases {
		accept(t, c.kinds, c.text)
		accept(t, c.kinds, c.text+";")
		accept(t, c.kinds, c.text+" ;  ")
		for _, tail := range []string{";;", "; x", " 'x'", " 1", " )", "; SELECT"} {
			if st, err := aql.ParseStatement(c.text+tail, c.kinds, fixture); err == nil {
				t.Errorf("%q: accepted as %s", c.text+tail, show(st))
			}
		}
	}
}

// INVARIANT: every statement that a message shows as its example is
// accepted by parse-statement.
func TestExamplesOfMessagesAreAccepted(t *testing.T) {
	for _, text := range []string{
		fixture.Example,
		"SELECT COUNT(*) FROM tickets", // S12
		"SELECT field, COUNT(*) FROM entity GROUP BY field HAVING COUNT(*) > 1", // S18
		"SELECT fields FROM entity a JOIN entity b ON a.field = b.field",        // S08
		"SELECT * FROM tickets WHERE field IN (SELECT field FROM entity WHERE a = 1)",
		"SELECT * FROM tickets WHERE name = 'Rider''s'",
		"SELECT * FROM tickets WHERE name = 'like this'",
	} {
		accept(t, aql.ReadSet(), text)
	}
	for _, text := range []string{
		"INSERT INTO entity (field) VALUES ('value')",
		"UPDATE entity SET field = 'value' WHERE id = 'id'",
		"DELETE FROM entity WHERE id = 'id'",
		"UPDATE entity SET field = 'value' WHERE id = 'id' AND field = ''",
	} {
		accept(t, aql.WriteSet(), text)
	}
}

// INVARIANT: the failing token does not depend on the tokens after it.
func TestFailingTokenDoesNotDependOnLaterTokens(t *testing.T) {
	base := "SELECT * FROM tickets ORDER BY name WHERE"
	_, e1 := parseRead(base + " status = 'open'")
	_, e2 := parseRead(base + " x y z")
	if e1 == nil || e2 == nil {
		t.Fatal("expected two errors")
	}
	p1 := e1.Message[:strings.Index(e1.Message, " (")]
	p2 := e2.Message[:strings.Index(e2.Message, " (")]
	if p1 != p2 || !strings.HasSuffix(p1, "position 37") {
		t.Errorf("failing tokens differ: %q and %q", p1, p2)
	}
}

// The two sets.
func TestReadSetAndWriteSet(t *testing.T) {
	has := func(set []aql.StatementKind, k aql.StatementKind) bool {
		for _, x := range set {
			if x == k {
				return true
			}
		}
		return false
	}
	r, w := aql.ReadSet(), aql.WriteSet()
	if len(r) != 2 || !has(r, aql.KindSelect) || !has(r, aql.KindDescribe) {
		t.Errorf("ReadSet() = %v", r)
	}
	if len(w) != 3 || !has(w, aql.KindInsert) || !has(w, aql.KindUpdate) || !has(w, aql.KindDelete) {
		t.Errorf("WriteSet() = %v", w)
	}
}

// The limits of the TYPES are part of the public interface.
func TestLimits(t *testing.T) {
	if aql.MaxStatementLength != 65536 || aql.MaxTokens != 1000 || aql.MaxNesting != 16 ||
		aql.MaxPatternLength != 200 || aql.MaxEcho != 40 || aql.ExcerptLength != 24 {
		t.Errorf("limits differ from the TYPES of the specification")
	}
}
