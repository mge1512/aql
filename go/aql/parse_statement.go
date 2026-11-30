// generated from spec: libaql.spec.md sha256:5b571ff4c9f706301edc911e62c936badb3abde9c910bb1babf4abb79a93d638

package aql

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// The operations of the nodes that the actions of grammar.y build.
const (
	opSelect      = iota + 1 // kids: items, from, tail; tok: SELECT or -1; flag: DISTINCT
	opList                   // kids: the members
	opStar                   // tok: STAR, or -1 for the implied *
	opQStar                  // tok: QSTAR
	opItem                   // kids: operand, label or nil
	opLabelWord              // tok: WORD
	opLabelText              // tok: TEXT
	opCall                   // tok: WORD; kids: argument
	opArgStar                // tok: STAR
	opArgNumber              // tok: NUMBER
	opWord                   // tok: WORD; flag: DISTINCT inside a call
	opFrom                   // kids: source, and for a join: source, left, right
	opSource                 // tok: WORD of the entity; kids: alias
	opTail                   // kids: where, group, having, order, limit (each can be nil)
	opLimit                  // tok: NUMBER
	opKey                    // kids: sort item; flag: DESC
	opQuotedLabel            // tok: TEXT
	opOr                     // kids: the members
	opAnd                    // kids: the members
	opNot                    // kids: the member
	opParen                  // kids: the condition in parentheses
	opCompare                // tok: EQ or CMP; kids: operand, value
	opIsNull                 // kids: operand; flag: NOT
	opInList                 // kids: operand, values
	opInQuery                // kids: operand, select
	opContains               // tok: CONTAINS; kids: operand, value
	opLike                   // tok: LIKE; kids: operand, value
	opBetween                // tok: BETWEEN; kids: operand, low, high
	opMatch                  // tok: MATCH; kids: operand, value
	opNotKeyword             // tok: NOT
	opValue                  // tok: TEXT, NUMBER, TRUE, FALSE or NULL
	opDescribe               // kids: entity
	opInsert                 // tok: WORD of the entity; kids: columns, values, VALUES mark
	opMark                   // tok: a token that a check needs
	opUpdate                 // tok: WORD of the entity; kids: assignments, condition
	opAssign                 // tok: WORD; kids: value
	opDelete                 // tok: WORD of the entity; kids: condition
)

// node is what an action of the grammar builds. It keeps the indices of
// tokens in the token list and reads no token.
type node struct {
	op   int
	tok  int
	flag bool
	kids []*node
}

// parseState is the %extra_argument of the parser: the result of a parse.
type parseState struct {
	refused  bool
	accepted bool
	root     *node
}

func leaf(op, tok int) *node { return &node{op: op, tok: tok} }

func listOf(first *node) *node { return &node{op: opList, tok: -1, kids: []*node{first}} }

func appendKid(list, kid *node) *node {
	list.kids = append(list.kids, kid)
	return list
}

func prependKid(first, list *node) *node {
	return &node{op: opList, tok: -1, kids: append([]*node{first}, list.kids...)}
}

// impliedItems is the item list of a statement without SELECT and without
// an item: *.
func impliedItems() *node { return listOf(leaf(opStar, -1)) }

// joinCondition joins two conditions by AND or OR. Conditions joined by
// the same operator are the members of one node; a condition in
// parentheses stays one member.
func joinCondition(op int, left, right *node) *node {
	if left.op == op {
		return appendKid(left, right)
	}
	return &node{op: op, tok: -1, kids: []*node{left, right}}
}

func negateIf(not, n *node) *node {
	if not == nil {
		return n
	}
	return &node{op: opNot, tok: -1, kids: []*node{n}}
}

// runParser gives the tokens to a new parser. It returns the index of the
// first token that the parser refuses, len(tokens) for END, or -1 when the
// tokens are a statement of the grammar.
func runParser(tokens []token) (int, *node) {
	st := &parseState{}
	p := aqlParseAlloc()
	defer aqlParseFinalize(p)
	for i, t := range tokens {
		aqlParse(p, t.kind, i, st)
		if st.refused {
			return i, nil
		}
	}
	aqlParse(p, tokEND, len(tokens), st)
	if st.refused || !st.accepted {
		return len(tokens), nil
	}
	return -1, st.root
}

// canComeNext says whether a token of the kind can follow the tokens. The
// kind tokEND is the end of the input. The parser accepts the tokens
// themselves.
func canComeNext(tokens []token, kind int) bool {
	st := &parseState{}
	p := aqlParseAlloc()
	defer aqlParseFinalize(p)
	for i, t := range tokens {
		aqlParse(p, t.kind, i, st)
	}
	aqlParse(p, kind, len(tokens), st)
	if kind == tokEND {
		return st.accepted && !st.refused
	}
	return !st.refused
}

// checkText makes the two checks of step 1 of parse-statement. They keep
// no copy of the text.
func checkText(text string) *AqlError {
	// Step 1a: valid text.
	if !utf8.ValidString(text) {
		pos := 1
		for i := 0; i < len(text); {
			r, w := utf8.DecodeRuneInString(text[i:])
			if r == utf8.RuneError && w == 1 {
				break
			}
			pos++
			i += w
		}
		return errS21(pos)
	}
	// Step 1b: length.
	if n := utf8.RuneCountInString(text); n > MaxStatementLength {
		return errL01(n)
	}
	return nil
}

func isReadSet(kinds []StatementKind) bool {
	for _, k := range kinds {
		if k == KindSelect || k == KindDescribe {
			return true
		}
	}
	return false
}

func isReadKind(k StatementKind) bool { return k == KindSelect || k == KindDescribe }

// ParseStatement reads the text of one statement (BEHAVIOR
// parse-statement). allowedKinds is ReadSet() or WriteSet(). It returns
// the Statement and a nil error, or no Statement and an *AqlError of the
// kind syntax whose message says what to write instead.
func ParseStatement(text string, allowedKinds []StatementKind, guide Guide) (Statement, error) {
	// Step 1: the text as a whole.
	if err := checkText(text); err != nil {
		return nil, err
	}
	mc := &msgContext{text: text, guide: guide}
	readSet := isReadSet(allowedKinds)
	// Step 2: strict reading.
	st, err := readTokens(text, false, readSet, mc)
	if err == nil {
		return st, nil
	}
	// Step 3: second reading.
	if innerApostrophe(text) >= 0 {
		if st2, err2 := readTokens(text, true, readSet, mc); err2 == nil {
			return st2, nil
		}
	}
	return nil, err
}

// readTokens runs tokenize and reads its tokens with steps 4 to 9.
func readTokens(text string, lenient, readSet bool, mc *msgContext) (Statement, *AqlError) {
	tokens, err := tokenize(text, lenient, mc)
	if err != nil {
		return nil, err
	}
	// Step 4: nesting.
	open := 0
	for _, t := range tokens {
		if t.kind == tokLPAREN {
			open++
			if open > MaxNesting {
				return nil, mc.errL03(t.pos)
			}
		} else if t.kind == tokRPAREN {
			open--
		}
	}
	// Step 5: the kind from the first token.
	kind, ok := kindOf(tokens)
	if !ok {
		if readSet {
			return nil, mc.errS04()
		}
		return nil, mc.errW02()
	}
	// Step 6: the kind must be allowed.
	if readSet && !isReadKind(kind) {
		return nil, errS07()
	}
	if !readSet && isReadKind(kind) {
		return nil, errW01()
	}
	// Step 7: function names.
	if kind == KindSelect {
		for i := 0; i+1 < len(tokens); i++ {
			if tokens[i].kind == tokWORD && tokens[i+1].kind == tokLPAREN {
				if _, ok := functionOf(tokens[i].text); !ok {
					return nil, mc.errS12(tokens[i].text)
				}
			}
		}
	}
	// Step 8: the grammar.
	failed, root := runParser(tokens)
	if failed >= 0 {
		return nil, classifyFailure(tokens, kind, mc)
	}
	// Step 9: the forms, then the Statement.
	if err := checkForms(tokens, root, kind, mc); err != nil {
		return nil, err
	}
	b := builder{tokens: tokens}
	return b.statement(root), nil
}

// kindOf is step 5 of parse-statement.
func kindOf(tokens []token) (StatementKind, bool) {
	if len(tokens) == 0 {
		return "", false
	}
	switch tokens[0].kind {
	case tokSELECT, tokFROM, tokSTAR:
		return KindSelect, true
	case tokWORD:
		if len(tokens) > 1 && tokens[1].kind == tokLPAREN {
			return KindSelect, true
		}
	case tokDESCRIBE:
		return KindDescribe, true
	case tokINSERT:
		return KindInsert, true
	case tokUPDATE:
		return KindUpdate, true
	case tokDELETE:
		return KindDelete, true
	}
	return "", false
}

// functionOf reads the WORD of a call without regard to the case of the
// letters a to z.
func functionOf(word string) (AggregateFunction, bool) {
	switch upperAZ(word) {
	case "COUNT":
		return FuncCount, true
	case "SUM":
		return FuncSum, true
	case "AVG":
		return FuncAvg, true
	case "MIN":
		return FuncMin, true
	case "MAX":
		return FuncMax, true
	}
	return "", false
}

// builder builds the Statement from the nodes of the grammar by the
// reading rules. It takes every position from a token.
type builder struct{ tokens []token }

func (b *builder) word(n *node) Word {
	t := b.tokens[n.tok]
	return Word{Name: t.text, Position: t.pos}
}

func (b *builder) wordPtr(n *node) *Word {
	w := b.word(n)
	return &w
}

func (b *builder) statement(n *node) Statement {
	switch n.op {
	case opSelect:
		return b.read(n)
	case opDescribe:
		d := DescribeStatement{}
		if len(n.kids) > 0 {
			d.Entity = b.wordPtr(n.kids[0])
		}
		return d
	case opInsert:
		s := InsertStatement{Entity: b.word(n)}
		for _, c := range n.kids[0].kids {
			s.Columns = append(s.Columns, b.word(c))
		}
		for _, v := range n.kids[1].kids {
			s.Values = append(s.Values, b.value(v))
		}
		return s
	case opUpdate:
		s := UpdateStatement{Entity: b.word(n)}
		for _, a := range n.kids[0].kids {
			s.Assignments = append(s.Assignments, b.assignment(a))
		}
		s.Guards = b.guards(n.kids[1])
		return s
	default: // opDelete
		return DeleteStatement{Entity: b.word(n), Guards: b.guards(n.kids[0])}
	}
}

func (b *builder) assignment(n *node) Assignment {
	return Assignment{Field: b.word(n), Value: b.value(n.kids[0])}
}

// guards gives one guard for each comparison of the condition, in their
// order. check-forms has made sure that each has the form WORD = value.
func (b *builder) guards(n *node) []Assignment {
	if n.op == opAnd {
		var out []Assignment
		for _, k := range n.kids {
			out = append(out, b.guards(k)...)
		}
		return out
	}
	return []Assignment{{Field: b.word(n.kids[0]), Value: b.value(n.kids[1])}}
}

func (b *builder) read(n *node) ReadStatement {
	r := ReadStatement{Distinct: n.flag}
	for _, it := range n.kids[0].kids {
		r.Items = append(r.Items, b.item(it))
	}
	from := n.kids[1]
	r.Source = b.source(from.kids[0])
	if len(from.kids) == 4 {
		r.Join = &Join{Source: b.source(from.kids[1]), Left: b.word(from.kids[2]), Right: b.word(from.kids[3])}
	}
	tail := n.kids[2]
	if w := tail.kids[0]; w != nil {
		r.Where = b.condition(w)
	}
	if g := tail.kids[1]; g != nil {
		for _, k := range g.kids {
			r.GroupBy = append(r.GroupBy, b.word(k))
		}
	}
	if h := tail.kids[2]; h != nil {
		r.Having = b.condition(h)
	}
	if o := tail.kids[3]; o != nil {
		for _, k := range o.kids {
			r.OrderBy = append(r.OrderBy, OrderKey{Key: b.sortKey(k.kids[0]), Descending: k.flag})
		}
	}
	if l := tail.kids[4]; l != nil {
		// check-forms has made sure that the run is a whole number of at
		// most 9 digits.
		v, _ := strconv.ParseUint(b.tokens[l.tok].text, 10, 32)
		limit := uint32(v)
		r.Limit = &limit
	}
	return r
}

func (b *builder) item(n *node) SelectItem {
	switch n.op {
	case opStar:
		return Star{}
	case opQStar:
		t := b.tokens[n.tok]
		return QualifiedStar{Qualifier: Word{Name: strings.TrimSuffix(t.text, ".*"), Position: t.pos}}
	default: // opItem
		it := OperandItem{Operand: b.operand(n.kids[0])}
		if l := n.kids[1]; l != nil {
			label := b.tokens[l.tok].text
			if l.op == opLabelText {
				label = b.tokens[l.tok].value
			}
			it.Label = &label
		}
		return it
	}
}

func (b *builder) source(n *node) Source {
	s := Source{Entity: b.word(n)}
	if len(n.kids) > 0 {
		s.Alias = b.wordPtr(n.kids[0])
	}
	return s
}

func (b *builder) operand(n *node) Operand {
	if n.op == opCall {
		return b.aggregate(n)
	}
	return b.word(n)
}

func (b *builder) aggregate(n *node) Aggregate {
	t := b.tokens[n.tok]
	f, _ := functionOf(t.text)
	a := Aggregate{Function: f, Position: t.pos}
	if arg := n.kids[0]; arg.op == opWord {
		a.Argument = b.wordPtr(arg)
		a.Distinct = arg.flag
	}
	return a
}

func (b *builder) sortKey(n *node) SortKey {
	switch n.op {
	case opCall:
		return b.aggregate(n)
	case opQuotedLabel:
		t := b.tokens[n.tok]
		return QuotedLabel{Label: Text(t.value), Position: t.pos}
	default:
		return b.word(n)
	}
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
	default:
		return Null{}
	}
}

func (b *builder) isNull(n *node) bool { return b.tokens[n.tok].kind == tokNULL }

func (b *builder) condition(n *node) Condition {
	switch n.op {
	case opAnd:
		a := AllOf{}
		for _, k := range n.kids {
			a.Members = append(a.Members, b.condition(k))
		}
		return a
	case opOr:
		a := AnyOf{}
		for _, k := range n.kids {
			a.Members = append(a.Members, b.condition(k))
		}
		return a
	case opNot:
		return Negation{Member: b.condition(n.kids[0])}
	case opParen:
		return b.condition(n.kids[0])
	case opCompare:
		o := b.operand(n.kids[0])
		t := b.tokens[n.tok]
		op := OpEq
		if t.kind == tokCMP {
			op = Operator(t.text)
		}
		if b.isNull(n.kids[1]) {
			// = NULL is IS NULL, and != NULL is IS NOT NULL.
			return NullTest{Operand: o, Negated: op == OpNe}
		}
		return Comparison{Operand: o, Operator: op, Value: b.value(n.kids[1])}
	case opIsNull:
		return NullTest{Operand: b.operand(n.kids[0]), Negated: n.flag}
	case opInList:
		l := InList{Operand: b.operand(n.kids[0])}
		for _, v := range n.kids[1].kids {
			l.Values = append(l.Values, b.value(v))
		}
		return l
	case opInQuery:
		q := n.kids[1]
		return InQuery{Operand: b.operand(n.kids[0]), Query: b.read(q), Position: b.tokens[q.tok].pos}
	case opContains:
		return Comparison{Operand: b.operand(n.kids[0]), Operator: OpContains, Value: b.value(n.kids[1])}
	case opLike:
		return Comparison{Operand: b.operand(n.kids[0]), Operator: OpLike, Value: b.value(n.kids[1])}
	case opMatch:
		return Comparison{Operand: b.operand(n.kids[0]), Operator: OpMatch, Value: b.value(n.kids[1])}
	default: // opBetween
		o := n.kids[0]
		return AllOf{Members: []Condition{
			Comparison{Operand: b.operand(o), Operator: OpGe, Value: b.value(n.kids[1])},
			Comparison{Operand: b.operand(o), Operator: OpLe, Value: b.value(n.kids[2])},
		}}
	}
}
