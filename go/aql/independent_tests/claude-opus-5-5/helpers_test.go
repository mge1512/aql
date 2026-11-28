// generated from spec: libaql.spec.md sha256:08d49efa6399d79816fb44ac8517bc733b4eb671e2db4cdbd33de7bd3f31e000
// tests by: claude-opus-5-5

// Package aqltest is the black-box test suite of libaql. It uses only the
// public interface of the package aql.
package aqltest

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	aql "github.com/mge1512/aql/go/aql"
)

// fixture is the guide of the EXAMPLES: the entities tickets, projects and
// users, in this order, and the example statement.
var fixture = aql.Guide{
	Entities: []string{"tickets", "projects", "users"},
	Example:  "SELECT id, name, status FROM tickets WHERE project = 'P-1'",
}

// readTail is what S03 and S04 write after the apostrophe hint, with the
// fixture guide.
const readTail = " Form: SELECT fields FROM entity [JOIN entity ON a.field = b.field] [WHERE field = 'value' [AND ...]] [GROUP BY field [HAVING COUNT(*) > 1]] [ORDER BY field [DESC]] [LIMIT n]. Example: SELECT id, name, status FROM tickets WHERE project = 'P-1'"

// writeTail is what W02, W03 and W04 write after the apostrophe hint.
const writeTail = " Forms: INSERT INTO entity (field, ...) VALUES ('value', ...) | UPDATE entity SET field = 'value', ... WHERE id = 'id' | DELETE FROM entity WHERE id = 'id'"

func parseRead(text string) (aql.Statement, *aql.AqlError) {
	return parseWith(text, aql.ReadSet(), fixture)
}

func parseWrite(text string) (aql.Statement, *aql.AqlError) {
	return parseWith(text, aql.WriteSet(), fixture)
}

// notAqlError is the kind that parseWith gives a second result that is not
// nil and is no *aql.AqlError, or is an *aql.AqlError that is nil. No error
// of the library has this kind, so every check of the kind fails on it.
const notAqlError aql.ErrorKind = "not-an-AqlError"

// parseWith calls ParseStatement and gives the tests its second result as
// an *aql.AqlError, with errors.As. The nil interface gives nil.
func parseWith(text string, kinds []aql.StatementKind, g aql.Guide) (aql.Statement, *aql.AqlError) {
	st, err := aql.ParseStatement(text, kinds, g)
	if err == nil {
		return st, nil
	}
	var ae *aql.AqlError
	if !errors.As(err, &ae) || ae == nil {
		return st, &aql.AqlError{Kind: notAqlError, Message: fmt.Sprintf("second result %#v is not nil and not an *AqlError", err)}
	}
	return st, ae
}

// accept parses text and fails the test unless the result is a Statement.
func accept(t *testing.T, kinds []aql.StatementKind, text string) aql.Statement {
	t.Helper()
	st, err := parseWith(text, kinds, fixture)
	if err != nil {
		t.Fatalf("ParseStatement(%q): unexpected error %q", text, err.Message)
	}
	if st == nil {
		t.Fatalf("ParseStatement(%q): neither a statement nor an error", text)
	}
	return st
}

// expectShown parses text and compares the rendering of the statement.
func expectShown(t *testing.T, kinds []aql.StatementKind, text, want string) aql.Statement {
	t.Helper()
	st := accept(t, kinds, text)
	if got := show(st); got != want {
		t.Errorf("ParseStatement(%q)\n got: %s\nwant: %s", text, got, want)
	}
	return st
}

// expectError parses text and compares the message of the syntax error.
func expectError(t *testing.T, kinds []aql.StatementKind, text, want string) {
	t.Helper()
	st, err := parseWith(text, kinds, fixture)
	if err == nil {
		t.Fatalf("ParseStatement(%q): expected an error, got the statement %s", text, show(st))
	}
	if st != nil {
		t.Errorf("ParseStatement(%q): a statement and an error together", text)
	}
	if err.Kind != aql.ErrorSyntax {
		t.Errorf("ParseStatement(%q): error kind %q, want syntax", text, err.Kind)
	}
	if err.Message != want {
		t.Errorf("ParseStatement(%q)\n got: %s\nwant: %s", text, err.Message, want)
	}
	if err.Error() != err.Message {
		t.Errorf("Error() = %q, want the message", err.Error())
	}
}

// show renders a statement in a compact notation close to the one of the
// EXAMPLES. A Text is in single quotes, a Number is bare, a Boolean is TRUE
// or FALSE and a Null is NULL. An Aggregate is written with its function in
// small letters, so that it cannot be mistaken for the statement text.
func show(s aql.Statement) string {
	switch v := s.(type) {
	case nil:
		return "<nil>"
	case aql.ReadStatement:
		return showRead(v)
	case aql.DescribeStatement:
		if v.Entity == nil {
			return "DESCRIBE"
		}
		return "DESCRIBE " + string(*v.Entity)
	case aql.InsertStatement:
		cols := make([]string, len(v.Columns))
		for i, c := range v.Columns {
			cols[i] = string(c)
		}
		vals := make([]string, len(v.Values))
		for i, x := range v.Values {
			vals[i] = showValue(x)
		}
		return fmt.Sprintf("INSERT %s (%s) VALUES (%s)", v.Entity, strings.Join(cols, ", "), strings.Join(vals, ", "))
	case aql.UpdateStatement:
		return fmt.Sprintf("UPDATE %s SET %s GUARDS %s", v.Entity, showAssignments(v.Assignments), showAssignments(v.Guards))
	case aql.DeleteStatement:
		return fmt.Sprintf("DELETE %s GUARDS %s", v.Entity, showAssignments(v.Guards))
	default:
		return fmt.Sprintf("<unknown statement %T>", s)
	}
}

func showAssignments(as []aql.Assignment) string {
	parts := make([]string, len(as))
	for i, a := range as {
		parts[i] = fmt.Sprintf("%s = %s", a.Field, showValue(a.Value))
	}
	return strings.Join(parts, ", ")
}

func showRead(r aql.ReadStatement) string {
	var b strings.Builder
	b.WriteString("SELECT ")
	if r.Distinct {
		b.WriteString("DISTINCT ")
	}
	items := make([]string, len(r.Items))
	for i, it := range r.Items {
		items[i] = showItem(it)
	}
	b.WriteString(strings.Join(items, ", "))
	b.WriteString(" FROM ")
	b.WriteString(showSource(r.Source))
	if r.Join != nil {
		fmt.Fprintf(&b, " JOIN %s ON %s = %s", showSource(r.Join.Source), r.Join.Left, r.Join.Right)
	}
	if r.Where != nil {
		b.WriteString(" WHERE " + showCondition(r.Where))
	}
	if len(r.GroupBy) > 0 {
		ws := make([]string, len(r.GroupBy))
		for i, w := range r.GroupBy {
			ws[i] = string(w)
		}
		b.WriteString(" GROUP BY " + strings.Join(ws, ", "))
	}
	if r.Having != nil {
		b.WriteString(" HAVING " + showCondition(r.Having))
	}
	if len(r.OrderBy) > 0 {
		ks := make([]string, len(r.OrderBy))
		for i, k := range r.OrderBy {
			ks[i] = showSortKey(k.Key)
			if k.Descending {
				ks[i] += " DESC"
			}
		}
		b.WriteString(" ORDER BY " + strings.Join(ks, ", "))
	}
	if r.Limit != nil {
		fmt.Fprintf(&b, " LIMIT %d", *r.Limit)
	}
	return b.String()
}

func showSource(s aql.Source) string {
	if s.Alias == nil {
		return string(s.Entity)
	}
	return string(s.Entity) + " " + string(*s.Alias)
}

func showItem(it aql.SelectItem) string {
	switch v := it.(type) {
	case aql.Star:
		return "*"
	case aql.QualifiedStar:
		return string(v.Qualifier) + ".*"
	case aql.OperandItem:
		s := showOperand(v.Operand)
		if v.Label != nil {
			s += " AS " + *v.Label
		}
		return s
	default:
		return fmt.Sprintf("<unknown item %T>", it)
	}
}

func showOperand(o aql.Operand) string {
	switch v := o.(type) {
	case aql.Word:
		return string(v)
	case aql.Aggregate:
		return showAggregate(v)
	default:
		return fmt.Sprintf("<unknown operand %T>", o)
	}
}

func showAggregate(a aql.Aggregate) string {
	arg := "*"
	if a.Argument != nil {
		arg = string(*a.Argument)
	}
	if a.Distinct {
		arg = "DISTINCT " + arg
	}
	return fmt.Sprintf("%s(%s)", a.Function, arg)
}

func showSortKey(k aql.SortKey) string {
	switch v := k.(type) {
	case aql.Word:
		return string(v)
	case aql.Aggregate:
		return showAggregate(v)
	case aql.QuotedLabel:
		return "'" + string(v.Label) + "'"
	default:
		return fmt.Sprintf("<unknown key %T>", k)
	}
}

func showValue(v aql.Value) string {
	switch x := v.(type) {
	case aql.Text:
		return "'" + string(x) + "'"
	case aql.Number:
		return string(x)
	case aql.Boolean:
		if x {
			return "TRUE"
		}
		return "FALSE"
	case aql.Null:
		return "NULL"
	default:
		return fmt.Sprintf("<unknown value %T>", v)
	}
}

func showConditions(cs []aql.Condition) string {
	parts := make([]string, len(cs))
	for i, c := range cs {
		parts[i] = showCondition(c)
	}
	return strings.Join(parts, ", ")
}

func showCondition(c aql.Condition) string {
	switch v := c.(type) {
	case aql.Comparison:
		return fmt.Sprintf("%s %s %s", showOperand(v.Operand), v.Operator, showValue(v.Value))
	case aql.NullTest:
		if v.Negated {
			return showOperand(v.Operand) + " IS NOT NULL"
		}
		return showOperand(v.Operand) + " IS NULL"
	case aql.InList:
		vals := make([]string, len(v.Values))
		for i, x := range v.Values {
			vals[i] = showValue(x)
		}
		return fmt.Sprintf("%s IN (%s)", showOperand(v.Operand), strings.Join(vals, ", "))
	case aql.InQuery:
		return fmt.Sprintf("%s IN (%s)", showOperand(v.Operand), showRead(v.Query))
	case aql.AllOf:
		return "AllOf[" + showConditions(v.Members) + "]"
	case aql.AnyOf:
		return "AnyOf[" + showConditions(v.Members) + "]"
	case aql.Negation:
		return "NOT{" + showCondition(v.Member) + "}"
	default:
		return fmt.Sprintf("<unknown condition %T>", c)
	}
}
