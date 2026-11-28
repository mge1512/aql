// generated from spec: libaql.spec.md sha256:08d49efa6399d79816fb44ac8517bc733b4eb671e2db4cdbd33de7bd3f31e000

package aql

import (
	"strconv"
	"unicode/utf8"
)

// BEHAVIOR parse-statement: reads the text of one statement. The parser
// comes from the grammar through lemongrass (grammar.y). Its actions build
// a tree of nodes that keep the indices of tokens; the Statement is built
// from that tree and the tokens after the parse.

// The operations of the nodes of the tree.
const (
	opList = iota
	opRead
	opStar
	opQstar
	opItem
	opWord
	opLabelWord
	opLabelText
	opCall
	opArgStar
	opArgNumber
	opArgWord
	opArgDistinct
	opFrom
	opSource
	opTail
	opWhere
	opLimit
	opKey
	opQuoted
	opOr
	opAnd
	opNot
	opParen
	opCompare
	opIsNull
	opInList
	opInQuery
	opContains
	opLike
	opBetween
	opMatch
	opNotOpt
	opValue
	opDescribe
	opInsert
	opUpdate
	opAssign
	opDelete
)

// node is a node of the tree that the actions of the grammar build. tok
// and tok2 are indices of tokens, or -1. A node reads no token.
//
// opRead: tok = SELECT or -1, flag = DISTINCT, kids = items (nil for the
// implied *), from, tail. opFrom: kids = source and the source of the join;
// tok and tok2 = the two WORDs of ON. opTail: kids = where, group, having,
// order, limit (each can be nil). The kids of a comparison are the operand,
// the NOT before the keyword (or nil) and the values.
type node struct {
	op   int
	tok  int
	tok2 int
	flag bool
	kids []*node
}

// parseState is the %extra_argument of the parser: the result of one parse.
type parseState struct {
	refused  bool
	accepted bool
	root     *node
}

func leaf(op, tok int) *node { return &node{op: op, tok: tok, tok2: -1} }

func appendKid(list, kid *node) *node {
	list.kids = append(list.kids, kid)
	return list
}

func prepend(first, list *node) *node {
	list.kids = append([]*node{first}, list.kids...)
	return list
}

func newRead(selectTok int, distinct bool, items, from, tail *node) *node {
	return &node{op: opRead, tok: selectTok, tok2: -1, flag: distinct, kids: []*node{items, from, tail}}
}

// joinWith joins two conditions with AND or OR. Conditions joined by the
// same operator are members of one node; a condition in parentheses is an
// opParen node and stays one member.
func joinWith(op, tok int, left, right *node) *node {
	if left.op == op {
		return appendKid(left, right)
	}
	return &node{op: op, tok: tok, tok2: -1, kids: []*node{left, right}}
}

// ParseStatement reads the text of one statement. allowedKinds is ReadSet()
// or WriteSet(). It returns the Statement, or an error whose value is an
// *AqlError of the kind syntax whose message says what to write instead;
// exactly one of them is not nil. For a correct statement the error is the
// nil interface. A caller gets the kind and the message with errors.As.
func ParseStatement(text string, allowedKinds []StatementKind, guide Guide) (Statement, error) {
	// Step 1: the text as a whole. The two checks keep no copy of it.
	if !utf8.ValidString(text) { // a
		return nil, syntaxError("", guide, "S21", vals{"<n>": strconv.Itoa(invalidPosition(text))})
	}
	if n := utf8.RuneCountInString(text); n > MaxStatementLength { // b
		return nil, syntaxError("", guide, "L01", vals{"<n>": strconv.Itoa(n)})
	}
	// Step 2: strict reading.
	st, strictErr := readTokens(text, false, allowedKinds, guide)
	if strictErr == nil {
		return st, nil
	}
	// Step 3: second reading.
	if firstInnerApostrophe([]rune(text)) >= 0 {
		if st, err := readTokens(text, true, allowedKinds, guide); err == nil {
			return st, nil
		}
	}
	return nil, strictErr
}

// invalidPosition is the position of the first place of text that is not
// valid UTF-8: the number of characters before it, plus 1.
func invalidPosition(text string) int {
	pos := 1
	for i := 0; i < len(text); {
		r, w := utf8.DecodeRuneInString(text[i:])
		if r == utf8.RuneError && w == 1 {
			return pos
		}
		i += w
		pos++
	}
	return pos
}

func isReadSet(kinds []StatementKind) bool {
	for _, k := range kinds {
		if k == KindSelect || k == KindDescribe {
			return true
		}
	}
	return false
}

// readTokens runs tokenize and reads its tokens with steps 4 to 9.
func readTokens(text string, lenient bool, allowed []StatementKind, guide Guide) (Statement, *AqlError) {
	tokens, err := tokenize(text, lenient, guide)
	if err != nil {
		return nil, err
	}
	readSet := isReadSet(allowed)

	// Step 4: nesting.
	open := 0
	for _, t := range tokens {
		if t.kind == tokLPAREN {
			open++
			if open > MaxNesting {
				return nil, syntaxError(text, guide, "L03", vals{"<n>": strconv.Itoa(t.position)})
			}
		} else if t.kind == tokRPAREN {
			open--
		}
	}

	// Step 5: the kind from the first token.
	var kind StatementKind
	first := 0
	if len(tokens) > 0 {
		first = tokens[0].kind
	}
	switch {
	case first == tokSELECT || first == tokFROM || first == tokSTAR:
		kind = KindSelect
	case first == tokWORD && len(tokens) > 1 && tokens[1].kind == tokLPAREN:
		kind = KindSelect
	case first == tokDESCRIBE:
		kind = KindDescribe
	case first == tokINSERT:
		kind = KindInsert
	case first == tokUPDATE:
		kind = KindUpdate
	case first == tokDELETE:
		kind = KindDelete
	default:
		if readSet {
			return nil, syntaxError(text, guide, "S04", nil)
		}
		return nil, syntaxError(text, guide, "W02", nil)
	}

	// Step 6: the kind must be allowed.
	isRead := kind == KindSelect || kind == KindDescribe
	if !isRead && readSet {
		return nil, syntaxError(text, guide, "S07", nil)
	}
	if isRead && !readSet {
		return nil, syntaxError(text, guide, "W01", nil)
	}

	// Step 7: function names.
	if kind == KindSelect {
		for i := 0; i+1 < len(tokens); i++ {
			if tokens[i].kind == tokWORD && tokens[i+1].kind == tokLPAREN {
				if _, ok := functions[upperAZ(tokens[i].text)]; !ok {
					return nil, syntaxError(text, guide, "S12", vals{"<NAME>": tokens[i].text})
				}
			}
		}
	}

	// Step 8: parse the tokens with the grammar.
	o, root := runParser(tokens)
	if o >= 0 {
		return nil, classifyFailure(text, guide, tokens, kind, o)
	}

	// Step 9: check-forms, then the reading rules.
	if finding := checkForms(text, guide, tokens, kind, root); finding != nil {
		return nil, finding
	}
	b := builder{tokens: tokens}
	return b.statement(root), nil
}

// functions are the aggregate functions by their names in capital letters.
var functions = map[string]AggregateFunction{
	"COUNT": FuncCount, "SUM": FuncSum, "AVG": FuncAvg, "MIN": FuncMin, "MAX": FuncMax,
}

// builder builds the Statement from the tree by the reading rules.
type builder struct {
	tokens []token
}

func (b *builder) word(i int) Word { return Word(b.tokens[i].text) }

func (b *builder) statement(n *node) Statement {
	switch n.op {
	case opRead:
		return b.read(n)
	case opDescribe:
		if n.tok2 < 0 {
			return DescribeStatement{}
		}
		w := b.word(n.tok2)
		return DescribeStatement{Entity: &w}
	case opInsert:
		st := InsertStatement{Entity: b.word(n.tok)}
		for _, c := range n.kids[0].kids {
			st.Columns = append(st.Columns, b.word(c.tok))
		}
		for _, v := range n.kids[1].kids {
			st.Values = append(st.Values, b.value(v))
		}
		return st
	case opUpdate:
		st := UpdateStatement{Entity: b.word(n.tok)}
		for _, a := range n.kids[0].kids {
			st.Assignments = append(st.Assignments, Assignment{Field: b.word(a.tok), Value: b.value(a.kids[0])})
		}
		st.Guards = b.guards(n.kids[1])
		return st
	case opDelete:
		return DeleteStatement{Entity: b.word(n.tok), Guards: b.guards(n.kids[0])}
	}
	return nil
}

// guards are the comparisons of the condition of an UPDATE or a DELETE,
// in their order. check-forms has made sure that each has the form
// WORD = value and that only AND joins them.
func (b *builder) guards(n *node) []Assignment {
	var out []Assignment
	var walk func(*node)
	walk = func(n *node) {
		switch n.op {
		case opAnd:
			for _, k := range n.kids {
				walk(k)
			}
		case opCompare:
			out = append(out, Assignment{Field: b.word(n.kids[0].tok), Value: b.value(n.kids[2])})
		}
	}
	walk(n)
	return out
}

func (b *builder) read(n *node) ReadStatement {
	var r ReadStatement
	r.Distinct = n.flag
	items, from, tail := n.kids[0], n.kids[1], n.kids[2]
	if items == nil {
		r.Items = []SelectItem{Star{}}
	} else {
		for _, it := range items.kids {
			r.Items = append(r.Items, b.item(it))
		}
	}
	r.Source = b.source(from.kids[0])
	if len(from.kids) == 2 {
		r.Join = &Join{Source: b.source(from.kids[1]), Left: b.word(from.tok), Right: b.word(from.tok2)}
	}
	where, group, having, order, limit := tail.kids[0], tail.kids[1], tail.kids[2], tail.kids[3], tail.kids[4]
	if where != nil {
		r.Where = b.condition(where.kids[0])
	}
	if group != nil {
		for _, w := range group.kids {
			r.GroupBy = append(r.GroupBy, b.word(w.tok))
		}
	}
	if having != nil {
		r.Having = b.condition(having)
	}
	if order != nil {
		for _, k := range order.kids {
			r.OrderBy = append(r.OrderBy, OrderKey{Key: b.sortKey(k.kids[0]), Descending: k.flag})
		}
	}
	if limit != nil {
		// check-forms has made sure that the run has at most 9 digits.
		v, _ := strconv.ParseUint(b.tokens[limit.tok].text, 10, 32)
		l := uint32(v)
		r.Limit = &l
	}
	return r
}

func (b *builder) item(n *node) SelectItem {
	switch n.op {
	case opStar:
		return Star{}
	case opQstar:
		t := b.tokens[n.tok].text
		return QualifiedStar{Qualifier: Word(t[:len(t)-2])}
	}
	it := OperandItem{Operand: b.operand(n.kids[0])}
	if l := n.kids[1]; l != nil {
		var s string
		if l.op == opLabelWord {
			s = b.tokens[l.tok].text
		} else {
			s = b.tokens[l.tok].value
		}
		it.Label = &s
	}
	return it
}

func (b *builder) source(n *node) Source {
	s := Source{Entity: b.word(n.tok)}
	if n.tok2 >= 0 {
		a := b.word(n.tok2)
		s.Alias = &a
	}
	return s
}

func (b *builder) operand(n *node) Operand {
	if n.op == opCall {
		return b.aggregate(n)
	}
	return b.word(n.tok)
}

func (b *builder) aggregate(n *node) Aggregate {
	a := Aggregate{Function: functions[upperAZ(b.tokens[n.tok].text)]}
	arg := n.kids[0]
	switch arg.op {
	case opArgWord:
		w := b.word(arg.tok)
		a.Argument = &w
	case opArgDistinct:
		w := b.word(arg.tok)
		a.Argument = &w
		a.Distinct = true
	}
	// COUNT(*) and COUNT(1) have no argument; check-forms refuses every
	// other number and the * of the other functions.
	return a
}

func (b *builder) sortKey(n *node) SortKey {
	switch n.op {
	case opQuoted:
		return QuotedLabel{Label: Text(b.tokens[n.tok].value)}
	case opCall:
		return b.aggregate(n)
	}
	return b.word(n.tok)
}

func (b *builder) value(n *node) Value {
	t := b.tokens[n.tok]
	switch t.kind {
	case tokTEXT:
		return Text(t.value)
	case tokNUMBER:
		return Number(t.value)
	case tokTRUE:
		return Boolean(true)
	case tokFALSE:
		return Boolean(false)
	}
	return Null{}
}

func (b *builder) condition(n *node) Condition {
	switch n.op {
	case opOr:
		c := AnyOf{}
		for _, k := range n.kids {
			c.Members = append(c.Members, b.condition(k))
		}
		return c
	case opAnd:
		c := AllOf{}
		for _, k := range n.kids {
			c.Members = append(c.Members, b.condition(k))
		}
		return c
	case opNot:
		return Negation{Member: b.condition(n.kids[0])}
	case opParen:
		return b.condition(n.kids[0])
	case opIsNull:
		return NullTest{Operand: b.operand(n.kids[0]), Negated: n.kids[1] != nil}
	case opCompare:
		op := Operator(b.tokens[n.tok].text)
		if b.tokens[n.tok].kind == tokEQ {
			op = OpEq
		}
		val := n.kids[2]
		if b.tokens[val.tok].kind == tokNULL {
			// = NULL is IS NULL, and != NULL is IS NOT NULL. check-forms
			// refuses NULL after every other operator.
			return NullTest{Operand: b.operand(n.kids[0]), Negated: op == OpNe}
		}
		return Comparison{Operand: b.operand(n.kids[0]), Operator: op, Value: b.value(val)}
	}
	// The comparisons that can have NOT before their keyword.
	var c Condition
	operand := b.operand(n.kids[0])
	switch n.op {
	case opInList:
		in := InList{Operand: operand}
		for _, v := range n.kids[2].kids {
			in.Values = append(in.Values, b.value(v))
		}
		c = in
	case opInQuery:
		c = InQuery{Operand: operand, Query: b.read(n.kids[2])}
	case opContains:
		c = Comparison{Operand: operand, Operator: OpContains, Value: b.value(n.kids[2])}
	case opLike:
		c = Comparison{Operand: operand, Operator: OpLike, Value: b.value(n.kids[2])}
	case opMatch:
		c = Comparison{Operand: operand, Operator: OpMatch, Value: b.value(n.kids[2])}
	case opBetween:
		c = AllOf{Members: []Condition{
			Comparison{Operand: operand, Operator: OpGe, Value: b.value(n.kids[2])},
			Comparison{Operand: operand, Operator: OpLe, Value: b.value(n.kids[3])},
		}}
	}
	if n.kids[1] != nil {
		return Negation{Member: c}
	}
	return c
}
