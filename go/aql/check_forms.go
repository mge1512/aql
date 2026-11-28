// generated from spec: libaql.spec.md sha256:646f63f396b127558567d5d1585201feb780a75f3637006b248a919068fa5e65

package aql

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// BEHAVIOR check-forms: finds the forms that the grammar reads and AQL
// does not have, in a statement that the grammar accepts.

// finding is one finding of the table: the index of the token at which it
// shows, the number of its row, and its error.
type finding struct {
	tok int
	row int
	err func() *AqlError
}

type formChecker struct {
	statement string
	guide     Guide
	tokens    []token
	kind      StatementKind
	findings  []finding
}

func (c *formChecker) add(tok, row int, err func() *AqlError) {
	c.findings = append(c.findings, finding{tok: tok, row: row, err: err})
}

// s03At is the message S03 at the token with the index tok.
func (c *formChecker) s03At(tok int, what string, v vals) func() *AqlError {
	return func() *AqlError {
		if v == nil {
			v = vals{}
		}
		v["<where>"] = where(c.statement, c.tokens, tok)
		v["<what>"] = what
		return syntaxError(c.statement, c.guide, "S03", v)
	}
}

func (c *formChecker) msg(id string, v vals) func() *AqlError {
	return func() *AqlError { return syntaxError(c.statement, c.guide, id, v) }
}

// checkForms returns the error of the first finding, or nil.
func checkForms(statement string, guide Guide, tokens []token, kind StatementKind, root *node) *AqlError {
	c := &formChecker{statement: statement, guide: guide, tokens: tokens, kind: kind}
	// Step 1: collect the findings.
	switch root.op {
	case opRead:
		c.read(root, 0)
	case opInsert:
		c.insert(root)
	case opUpdate:
		for _, a := range root.kids[0].kids {
			c.writtenValue(a.kids[0])
		}
		c.writeWhere(root.tok2)
	case opDelete:
		c.writeWhere(root.tok2)
	}
	// Step 2: no finding.
	if len(c.findings) == 0 {
		return nil
	}
	// Step 3: the first token, then the first row.
	best := c.findings[0]
	for _, f := range c.findings[1:] {
		if f.tok < best.tok || (f.tok == best.tok && f.row < best.row) {
			best = f
		}
	}
	return best.err()
}

// read looks at a read statement; depth is 0 for the statement and 1 or
// more for a subquery.
func (c *formChecker) read(n *node, depth int) {
	items, tail := n.kids[0], n.kids[2]
	if depth > 0 {
		if depth > 1 { // C05
			c.add(n.tok, 5, c.msg("S19", nil))
		}
		// C06: more than one item, or the item * or t.*.
		if len(items.kids) > 1 || items.kids[0].op == opStar || items.kids[0].op == opQstar {
			c.add(n.tok, 6, c.msg("S20", nil))
		}
	}
	if items != nil {
		for _, it := range items.kids {
			if it.op == opItem {
				c.operand(it.kids[0])
			}
		}
	}
	where, having, order, limit := tail.kids[0], tail.kids[2], tail.kids[3], tail.kids[4]
	if where != nil {
		c.condition(where.kids[0], depth, true)
	}
	if having != nil {
		c.condition(having, depth, false)
	}
	if order != nil {
		for _, k := range order.kids {
			if k.kids[0].op == opCall {
				c.call(k.kids[0])
			}
		}
	}
	if limit != nil { // C07
		run := c.tokens[limit.tok].text
		if strings.HasPrefix(run, "-") || strings.Contains(run, ".") || len(strings.TrimPrefix(run, "-")) > 9 {
			c.add(limit.tok, 7, c.s03At(limit.tok, "a whole number after LIMIT", nil))
		}
	}
}

func (c *formChecker) operand(n *node) {
	if n.op == opCall {
		c.call(n)
	}
}

// call looks at the argument of a call (C01 to C03).
func (c *formChecker) call(n *node) {
	name := upperAZ(c.tokens[n.tok].text)
	arg := n.kids[0]
	switch {
	case name != "COUNT" && arg.op == opArgStar: // C01
		c.add(arg.tok, 1, c.s03At(arg.tok, "a field inside <FUNCTION>( )", vals{"<FUNCTION>": name}))
	case name == "COUNT" && arg.op == opArgNumber && c.tokens[arg.tok].text != "1": // C02
		c.add(arg.tok, 2, c.s03At(arg.tok, "a field or * inside COUNT( )", nil))
	case name != "COUNT" && arg.op == opArgNumber: // C03
		c.add(arg.tok, 3, c.s03At(arg.tok, "a field inside <FUNCTION>( )", vals{"<FUNCTION>": name}))
	}
}

// condition looks at a condition. inWhere is true for a WHERE condition.
func (c *formChecker) condition(n *node, depth int, inWhere bool) {
	switch n.op {
	case opOr, opAnd:
		for _, k := range n.kids {
			c.condition(k, depth, inWhere)
		}
		return
	case opNot, opParen:
		c.condition(n.kids[0], depth, inWhere)
		return
	}
	// A comparison. Its operand:
	op := n.kids[0]
	c.operand(op)
	if op.op == opCall && inWhere && c.kind == KindSelect { // C04
		name := upperAZ(c.tokens[op.tok].text)
		c.add(op.tok, 4, c.msg("S18", vals{"<FUNCTION>": name}))
	}
	isNull := func(v *node) bool { return c.tokens[v.tok].kind == tokNULL }
	nullFinding := func(v *node) { // C08
		c.add(v.tok, 8, c.s03At(v.tok, "a value in single quotes", nil))
	}
	switch n.op {
	case opCompare:
		t := c.tokens[n.tok]
		if t.kind == tokCMP && t.text != "!=" && isNull(n.kids[2]) {
			nullFinding(n.kids[2])
		}
	case opContains:
		if isNull(n.kids[2]) {
			nullFinding(n.kids[2])
		}
	case opLike:
		v := n.kids[2]
		if isNull(v) {
			nullFinding(v)
		} else if t := c.tokens[v.tok]; t.kind == tokTEXT { // C09
			if l := utf8.RuneCountInString(t.value); l > MaxPatternLength {
				c.add(v.tok, 9, c.msg("L04", vals{"<n>": strconv.Itoa(l)}))
			}
		}
	case opBetween:
		for _, v := range n.kids[2:4] {
			if isNull(v) {
				nullFinding(v)
			}
		}
	case opInQuery:
		c.read(n.kids[2], depth+1)
	}
}

func (c *formChecker) insert(n *node) {
	cols, values := n.kids[0], n.kids[1]
	for _, v := range values.kids {
		c.writtenValue(v)
	}
	if len(cols.kids) != len(values.kids) { // C11
		c.add(n.tok2, 11, c.msg("W08", vals{
			"<n>": strconv.Itoa(len(cols.kids)), "<m>": strconv.Itoa(len(values.kids)),
		}))
	}
}

// writtenValue: NULL as a value of VALUES or of an assignment (C10).
func (c *formChecker) writtenValue(v *node) {
	if c.tokens[v.tok].kind == tokNULL {
		c.add(v.tok, 10, c.msg("W11", nil))
	}
}

// writeWhere looks at every token after the WHERE of an UPDATE or a DELETE
// (C12 and C13).
func (c *formChecker) writeWhere(whereTok int) {
	for i := whereTok + 1; i < len(c.tokens); i++ {
		switch c.tokens[i].kind {
		case tokOR, tokNOT, tokLPAREN: // C12
			c.add(i, 12, c.msg("W05", nil))
		case tokCMP, tokIS, tokIN, tokCONTAINS, tokLIKE, tokBETWEEN, tokMATCH, tokNULL: // C13
			c.add(i, 13, c.msg("W06", nil))
		}
	}
}
