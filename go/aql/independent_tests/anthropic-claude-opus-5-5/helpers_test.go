// generated from spec: libaql.spec.md sha256:5b571ff4c9f706301edc911e62c936badb3abde9c910bb1babf4abb79a93d638
// tests by: anthropic-claude-opus-5-5

// Package aqltest is the black-box test suite of libaql. It uses only the
// exported interface of the package aql.
package aqltest

import (
	"errors"
	"reflect"
	"testing"
	"unicode/utf8"

	"github.com/mge1512/aql/go/aql"
)

// The fixture guide of the EXAMPLES.
var guide = aql.Guide{
	Entities: []string{"tickets", "projects", "users"},
	Example:  "SELECT id, name, status FROM tickets WHERE project = 'P-1'",
}

const readForm = "SELECT fields FROM entity [JOIN entity ON a.field = b.field] [WHERE field = 'value' [AND ...]] [GROUP BY field [HAVING COUNT(*) > 1]] [ORDER BY field [DESC]] [LIMIT n]"

// readTail is the end of the messages S03 and S04 with the fixture guide.
const readTail = " Form: " + readForm + ". Example: SELECT id, name, status FROM tickets WHERE project = 'P-1'"

const writeForms = "INSERT INTO entity (field, ...) VALUES ('value', ...) | UPDATE entity SET field = 'value', ... WHERE id = 'id' | DELETE FROM entity WHERE id = 'id'"

// writeTail is the end of the messages W02, W03 and W04.
const writeTail = " Forms: " + writeForms

// errorCase is an EXAMPLE whose THEN is an error of the kind syntax.
type errorCase struct {
	name    string
	write   bool
	text    string
	message string
}

func kinds(write bool) []aql.StatementKind {
	if write {
		return aql.WriteSet()
	}
	return aql.ReadSet()
}

// parseWith reads a text with the read set and another guide.
func parseWith(text string, g aql.Guide) (aql.Statement, error) {
	return aql.ParseStatement(text, aql.ReadSet(), g)
}

// mustParse reads the text and fails the test when it gets an error.
func mustParse(t *testing.T, write bool, text string) aql.Statement {
	t.Helper()
	st, err := aql.ParseStatement(text, kinds(write), guide)
	if err != nil {
		t.Fatalf("ParseStatement(%q): unexpected error %v", text, err)
	}
	if st == nil {
		t.Fatalf("ParseStatement(%q): no statement and no error", text)
	}
	checkPositions(t, text, st)
	return st
}

// expectSyntax checks that err is an *AqlError of the kind syntax with the
// message.
func expectSyntax(t *testing.T, err error, message string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected an error with the message\n  %q\ngot no error", message)
	}
	var ae *aql.AqlError
	if !errors.As(err, &ae) {
		t.Fatalf("error %T is not an *aql.AqlError", err)
	}
	if ae.Kind != aql.ErrorSyntax {
		t.Errorf("kind = %q, want %q", ae.Kind, aql.ErrorSyntax)
	}
	if ae.Message != message {
		t.Errorf("message mismatch\n got: %q\nwant: %q", ae.Message, message)
	}
}

func runErrorCases(t *testing.T, cases []errorCase) {
	t.Helper()
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			st, err := aql.ParseStatement(c.text, kinds(c.write), guide)
			if st != nil {
				t.Errorf("expected no statement, got %#v", st)
			}
			expectSyntax(t, err, c.message)
		})
	}
}

// expectStatement compares the statement without positions.
func expectStatement(t *testing.T, got, want aql.Statement) {
	t.Helper()
	g := strip(reflect.ValueOf(&got).Elem()).Interface()
	w := strip(reflect.ValueOf(&want).Elem()).Interface()
	if !reflect.DeepEqual(g, w) {
		t.Errorf("statement mismatch\n got: %#v\nwant: %#v", g, w)
	}
}

// strip returns a copy of v without the fields named Position. An empty
// slice becomes nil, so that an empty list and no list compare equal.
func strip(v reflect.Value) reflect.Value {
	switch v.Kind() {
	case reflect.Interface:
		out := reflect.New(v.Type()).Elem()
		if !v.IsNil() {
			out.Set(strip(v.Elem()))
		}
		return out
	case reflect.Ptr:
		if v.IsNil() {
			return v
		}
		p := reflect.New(v.Elem().Type())
		p.Elem().Set(strip(v.Elem()))
		return p
	case reflect.Struct:
		out := reflect.New(v.Type()).Elem()
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).Name == "Position" {
				continue
			}
			out.Field(i).Set(strip(v.Field(i)))
		}
		return out
	case reflect.Slice:
		if v.Len() == 0 {
			return reflect.Zero(v.Type())
		}
		out := reflect.MakeSlice(v.Type(), v.Len(), v.Len())
		for i := 0; i < v.Len(); i++ {
			out.Index(i).Set(strip(v.Index(i)))
		}
		return out
	default:
		return v
	}
}

var wordType = reflect.TypeOf(aql.Word{})

// words collects every Word of a statement, in the order of the fields.
func words(v reflect.Value, out *[]aql.Word) {
	switch v.Kind() {
	case reflect.Interface, reflect.Ptr:
		if !v.IsNil() {
			words(v.Elem(), out)
		}
	case reflect.Struct:
		if v.Type() == wordType {
			*out = append(*out, v.Interface().(aql.Word))
			return
		}
		for i := 0; i < v.NumField(); i++ {
			words(v.Field(i), out)
		}
	case reflect.Slice:
		for i := 0; i < v.Len(); i++ {
			words(v.Index(i), out)
		}
	}
}

// checkPositions is the rule of the INVARIANTS: the text has the name of
// every Word at the position of that Word, counted in characters.
func checkPositions(t *testing.T, text string, st aql.Statement) {
	t.Helper()
	var ws []aql.Word
	words(reflect.ValueOf(&st).Elem(), &ws)
	runes := []rune(text)
	for _, w := range ws {
		n := utf8.RuneCountInString(w.Name)
		p := int(w.Position)
		if p < 1 || p-1+n > len(runes) || string(runes[p-1:p-1+n]) != w.Name {
			t.Errorf("Word %q has the position %d, but the text has no such name there: %q", w.Name, w.Position, text)
		}
	}
}

// Constructors for the expected statements.

func w(name string) aql.Word { return aql.Word{Name: name} }

func wp(name string) *aql.Word { x := w(name); return &x }

func strp(s string) *string { return &s }

func u32p(n uint32) *uint32 { return &n }

func item(o aql.Operand) aql.OperandItem { return aql.OperandItem{Operand: o} }

func labelled(o aql.Operand, label string) aql.OperandItem {
	return aql.OperandItem{Operand: o, Label: strp(label)}
}

func cmp(o aql.Operand, op aql.Operator, v aql.Value) aql.Comparison {
	return aql.Comparison{Operand: o, Operator: op, Value: v}
}

func countStar() aql.Aggregate { return aql.Aggregate{Function: aql.FuncCount} }

func src(entity string) aql.Source { return aql.Source{Entity: w(entity)} }

func srcAs(entity, alias string) aql.Source {
	return aql.Source{Entity: w(entity), Alias: wp(alias)}
}

func items(xs ...aql.SelectItem) []aql.SelectItem { return xs }

func allOf(xs ...aql.Condition) aql.AllOf { return aql.AllOf{Members: xs} }

func anyOf(xs ...aql.Condition) aql.AnyOf { return aql.AnyOf{Members: xs} }

func assign(field string, v aql.Value) aql.Assignment {
	return aql.Assignment{Field: w(field), Value: v}
}
