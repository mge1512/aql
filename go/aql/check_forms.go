// generated from spec: libaql.spec.md sha256:5b571ff4c9f706301edc911e62c936badb3abde9c910bb1babf4abb79a93d638

package aql

import (
	"strings"
	"unicode/utf8"
)

// finding is one finding of check-forms: the row, the token at which it
// shows, and its error.
type finding struct {
	row int
	tok int
	err func() *AqlError
}

// forms collects the findings of one statement.
type forms struct {
	tokens   []token
	kind     StatementKind
	mc       *msgContext
	findings []finding
}

func (c *forms) add(row, tok int, err func() *AqlError) {
	c.findings = append(c.findings, finding{row: row, tok: tok, err: err})
}

// s03 is the message S03 at a token, with a <what>.
func (c *forms) s03(tok int, what ...part) func() *AqlError {
	return func() *AqlError { return c.mc.errS03(tokenPlace(c.tokens[tok]), what...) }
}

// checkForms looks at a statement that the grammar accepts and finds the
// forms that AQL does not have (BEHAVIOR check-forms). It returns nil when
// there is no finding.
func checkForms(tokens []token, root *node, kind StatementKind, mc *msgContext) *AqlError {
	c := &forms{tokens: tokens, kind: kind, mc: mc}
	// Step 1: collect the findings.
	switch root.op {
	case opSelect:
		c.read(root, 0)
	case opInsert:
		c.insert(root)
	case opUpdate:
		for _, a := range root.kids[0].kids {
			c.writtenValue(a.kids[0])
		}
		c.condition(root.kids[1], 0, false)
		c.guards()
	case opDelete:
		c.condition(root.kids[0], 0, false)
		c.guards()
	}
	// Step 2: no finding.
	if len(c.findings) == 0 {
		return nil
	}
	// Step 3: the finding whose token comes first, then the first row.
	best := c.findings[0]
	for _, f := range c.findings[1:] {
		if f.tok < best.tok || (f.tok == best.tok && f.row < best.row) {
			best = f
		}
	}
	return best.err()
}

// read looks at a read statement. depth is 0 for the statement and 1 or
// more for a subquery.
func (c *forms) read(n *node, depth int) {
	for _, it := range n.kids[0].kids {
		if it.op == opItem {
			c.operand(it.kids[0])
		}
	}
	tail := n.kids[2]
	if w := tail.kids[0]; w != nil {
		c.condition(w, depth, true)
	}
	if h := tail.kids[2]; h != nil {
		c.condition(h, depth, false)
	}
	if o := tail.kids[3]; o != nil {
		for _, k := range o.kids {
			c.operand(k.kids[0])
		}
	}
	if l := tail.kids[4]; l != nil {
		// C07: LIMIT with a run that starts with -, has a period, or has
		// more than 9 digits.
		run := c.tokens[l.tok].text
		if strings.HasPrefix(run, "-") || strings.Contains(run, ".") || len(run) > 9 {
			c.add(7, l.tok, c.s03(l.tok, lit("a whole number after LIMIT")))
		}
	}
}

// operand looks at an operand, an item or a key: the rows C01 to C03.
func (c *forms) operand(n *node) {
	if n == nil || n.op != opCall {
		return
	}
	word := c.tokens[n.tok].text
	f, _ := functionOf(word)
	arg := n.kids[0]
	function := upperAZ(word)
	switch {
	case arg.op == opArgStar && f != FuncCount: // C01
		c.add(1, arg.tok, c.s03(arg.tok, lit("a field inside "), echo(function), lit("( )")))
	case arg.op == opArgNumber && f == FuncCount && c.tokens[arg.tok].text != "1": // C02
		c.add(2, arg.tok, c.s03(arg.tok, lit("a field or * inside COUNT( )")))
	case arg.op == opArgNumber && f != FuncCount: // C03
		c.add(3, arg.tok, c.s03(arg.tok, lit("a field inside "), echo(function), lit("( )")))
	}
}

// condition looks at a condition. inWhere is true for a WHERE condition of
// a read statement or of a subquery.
func (c *forms) condition(n *node, depth int, inWhere bool) {
	switch n.op {
	case opAnd, opOr, opNot, opParen:
		for _, k := range n.kids {
			c.condition(k, depth, inWhere)
		}
		return
	}
	o := n.kids[0]
	c.operand(o)
	if inWhere && c.kind == KindSelect && o.op == opCall { // C04
		function := upperAZ(c.tokens[o.tok].text)
		c.add(4, o.tok, func() *AqlError { return errS18(function) })
	}
	switch n.op {
	case opCompare:
		if t := c.tokens[n.tok]; t.kind == tokCMP && t.text != "!=" {
			c.nullValue(n.kids[1])
		}
	case opContains:
		c.nullValue(n.kids[1])
	case opLike:
		c.nullValue(n.kids[1])
		// C09: the pattern of LIKE.
		if v := n.kids[1]; c.tokens[v.tok].kind == tokTEXT {
			if l := utf8.RuneCountInString(c.tokens[v.tok].value); l > MaxPatternLength {
				c.add(9, v.tok, func() *AqlError { return c.mc.errL04(l) })
			}
		}
	case opBetween:
		c.nullValue(n.kids[1])
		c.nullValue(n.kids[2])
	case opInQuery:
		q := n.kids[1]
		if depth > 0 { // C05
			c.add(5, q.tok, func() *AqlError { return errS19() })
		}
		items := q.kids[0].kids
		if len(items) != 1 || items[0].op == opStar || items[0].op == opQStar { // C06
			c.add(6, q.tok, func() *AqlError { return errS20() })
		}
		c.read(q, depth+1)
	}
}

// nullValue is C08: NULL after a CMP other than !=, after CONTAINS or
// LIKE, or as a value of BETWEEN.
func (c *forms) nullValue(v *node) {
	if c.tokens[v.tok].kind == tokNULL {
		c.add(8, v.tok, c.s03(v.tok, lit("a value in single quotes")))
	}
}

// writtenValue is C10: NULL as a value of VALUES or of an assignment.
func (c *forms) writtenValue(v *node) {
	if c.tokens[v.tok].kind == tokNULL {
		c.add(10, v.tok, func() *AqlError { return errW11() })
	}
}

func (c *forms) insert(n *node) {
	columns, values := n.kids[0].kids, n.kids[1].kids
	for _, v := range values {
		c.writtenValue(v)
	}
	if len(columns) != len(values) { // C11
		k := n.kids[2].tok
		nc, nv := len(columns), len(values)
		c.add(11, k, func() *AqlError { return errW08(nc, nv) })
	}
}

// guards is C12 and C13: the WHERE condition of an UPDATE or a DELETE is
// every token after the WHERE of the statement.
func (c *forms) guards() {
	start := -1
	for i, t := range c.tokens {
		if t.kind == tokWHERE {
			start = i + 1
			break
		}
	}
	if start < 0 {
		return
	}
	for i := start; i < len(c.tokens); i++ {
		switch c.tokens[i].kind {
		case tokOR, tokNOT, tokLPAREN:
			c.add(12, i, func() *AqlError { return errW05() })
		case tokCMP, tokIS, tokIN, tokCONTAINS, tokLIKE, tokBETWEEN, tokMATCH, tokNULL:
			c.add(13, i, func() *AqlError { return errW06() })
		}
	}
}
