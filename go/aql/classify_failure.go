// generated from spec: libaql.spec.md sha256:08d49efa6399d79816fb44ac8517bc733b4eb671e2db4cdbd33de7bd3f31e000

package aql

// BEHAVIOR classify-failure: the error for tokens that are not a statement
// of the grammar. Which kinds can come next is always a trial with the
// generated parser; no other code decides what the grammar allows.

// runParser gives the tokens to a new parser. It returns the index of the
// first token that the parser refuses, len(tokens) when the parser refuses
// the end of the input, or -1 when the tokens are a statement.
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
	aqlParse(p, 0, len(tokens), st)
	if st.refused || !st.accepted {
		return len(tokens), nil
	}
	return -1, st.root
}

// canComeNext says whether the kind can follow the tokens. The kind 0 is
// END. The parser accepts the tokens themselves.
func canComeNext(tokens []token, kind int) bool {
	st := &parseState{}
	p := aqlParseAlloc()
	defer aqlParseFinalize(p)
	for i, t := range tokens {
		aqlParse(p, t.kind, i, st)
	}
	aqlParse(p, kind, len(tokens), st)
	if kind == 0 {
		return st.accepted && !st.refused
	}
	return !st.refused
}

// failure holds what the rows of the tables look at.
type failure struct {
	statement string
	guide     Guide
	tokens    []token
	kind      StatementKind
	o         int // index of the failing token O; len(tokens) for END
	next      map[int]bool
}

// kindAt is the kind of the token at index i, END (0) after the last token
// and -1 before the first one.
func (f *failure) kindAt(i int) int {
	switch {
	case i < 0:
		return -1
	case i >= len(f.tokens):
		return 0
	}
	return f.tokens[i].kind
}

func (f *failure) textAt(i int) string {
	if i < 0 || i >= len(f.tokens) {
		return ""
	}
	return f.tokens[i].text
}

// O, P and P2 (steps 1 and 2).
func (f *failure) O() int  { return f.kindAt(f.o) }
func (f *failure) P() int  { return f.kindAt(f.o - 1) }
func (f *failure) P2() int { return f.kindAt(f.o - 2) }

// can is "K can come next" (step 3). The answers are kept for one failure.
func (f *failure) can(kind int) bool {
	if v, ok := f.next[kind]; ok {
		return v
	}
	v := canComeNext(f.tokens[:f.o], kind)
	f.next[kind] = v
	return v
}

// before says whether a token of the kind stands before O.
func (f *failure) before(kind int) bool {
	for _, t := range f.tokens[:f.o] {
		if t.kind == kind {
			return true
		}
	}
	return false
}

func (f *failure) where() string { return where(f.statement, f.tokens, f.o) }

func (f *failure) err(id string, v vals) *AqlError {
	return syntaxError(f.statement, f.guide, id, v)
}

// s03 is the message S03 with the text <what>, or without it when what is
// empty.
func (f *failure) s03(what string, v vals) *AqlError {
	if v == nil {
		v = vals{}
	}
	v["<where>"] = f.where()
	if what != "" {
		v["<what>"] = what
	}
	return f.err("S03", v)
}

// w03 is the message W03 with the text <problem>.
func (f *failure) w03(problem string, v vals) *AqlError {
	if v == nil {
		v = vals{}
	}
	v["<where>"] = f.where()
	v["<problem>"] = problem
	return f.err("W03", v)
}

// classifyFailure is the error for tokens that the parser refuses at the
// token with the index o (len(tokens) for END).
func classifyFailure(statement string, guide Guide, tokens []token, kind StatementKind, o int) *AqlError {
	f := &failure{statement: statement, guide: guide, tokens: tokens, kind: kind, o: o, next: map[int]bool{}}
	// Step 4: the table of the kind.
	switch kind {
	case KindSelect:
		return f.readTable()
	case KindDescribe:
		return f.describeTable()
	default:
		return f.writeTable()
	}
}

func (f *failure) readTable() *AqlError {
	O, P, P2 := f.O(), f.P(), f.P2()
	switch {
	case O == tokOFFSET || (P2 == tokLIMIT && P == tokNUMBER && (O == tokCOMMA || O == tokNUMBER)): // R01
		return f.err("S10", nil)
	case (O == tokLEFT || O == tokRIGHT || O == tokFULL || O == tokOUTER) && f.can(0): // R02
		return f.err("S08", vals{"<KEYWORD>": f.textAt(f.o)})
	case (O == tokJOIN || O == tokINNER) && f.before(tokJOIN): // R03
		return f.err("S09", nil)
	case (O == tokSELECT && P == tokLPAREN) || (O == tokLPAREN && f.kindAt(f.o+1) == tokSELECT && f.o+1 < len(f.tokens)): // R04
		return f.err("S11", nil)
	case O == tokWORD && f.can(tokTEXT) && !f.can(tokWORD): // R05
		return f.err("S13", vals{"<word>": f.textAt(f.o)})
	case P == tokFROM || P == tokJOIN: // R06
		return f.s03("an entity (<entity list>)", nil)
	case P == tokDISTINCT: // R07
		return f.s03("a field after DISTINCT", nil)
	case P == tokSELECT: // R08
		return f.s03("a field, * or COUNT(*) after SELECT", nil)
	case P == tokAS: // R09
		return f.s03("a name after AS", nil)
	case P == tokGROUP: // R10
		return f.s03("BY after GROUP", nil)
	case P == tokORDER: // R11
		return f.s03("BY after ORDER", nil)
	case P == tokLIMIT: // R12
		return f.s03("a whole number after LIMIT", nil)
	case P == tokINNER: // R13
		return f.s03("JOIN after INNER", nil)
	case P == tokIS || (P == tokNOT && P2 == tokIS): // R14
		return f.s03("NULL after IS", nil)
	case P == tokIN: // R15
		return f.s03("'(' after IN", nil)
	case f.can(tokAND) && !f.can(tokOR): // R16
		return f.s03("AND in BETWEEN", nil)
	case f.can(tokON): // R17
		return f.s03("ON and the join condition, in the form: ON a.field = b.field", nil)
	case f.can(tokEQ) && !f.can(tokCMP): // R18
		return f.s03("= after the field <field>", vals{"<field>": f.textAt(f.o - 1)})
	case f.can(tokFROM): // R19
		return f.s03("FROM and an entity", nil)
	case f.can(tokCONTAINS) && P == tokWORD: // R20
		return f.s03("a comparison after the field <field> (=, !=, <, >, CONTAINS, LIKE, IN, IS NULL)", vals{"<field>": f.textAt(f.o - 1)})
	case f.can(tokCONTAINS): // R21
		return f.s03("a comparison (=, !=, <, >, CONTAINS, LIKE, IN, IS NULL)", nil)
	case f.can(tokTEXT) && !f.can(tokWORD): // R22
		return f.s03("a value in single quotes", nil)
	case f.can(tokSTAR) && P == tokLPAREN && P2 == tokWORD && upperAZ(f.textAt(f.o-2)) == "COUNT": // R23
		return f.s03("a field or * inside COUNT( )", nil)
	case f.can(tokSTAR) && P == tokLPAREN: // R24
		return f.s03("a field inside <FUNCTION>( )", vals{"<FUNCTION>": f.textAt(f.o - 2)})
	case f.can(tokSTAR): // R25
		return f.s03("a field, * or COUNT(*)", nil)
	case f.can(tokRPAREN): // R26
		return f.s03("')'", nil)
	case f.can(0): // R27
		return f.s03("the end of the statement, or JOIN, WHERE, GROUP BY, HAVING, ORDER BY, LIMIT in this order", nil)
	case f.can(tokWORD): // R28
		return f.s03("a field name", nil)
	default: // R29
		return f.s03("", nil)
	}
}

func (f *failure) describeTable() *AqlError {
	if len(f.tokens) > 1 && f.tokens[1].kind == tokWORD && f.o > 1 { // D01
		return f.err("S14", vals{"<entity>": f.tokens[1].text})
	}
	return f.err("S17", nil) // D02
}

func (f *failure) writeTable() *AqlError {
	O, P, P2 := f.O(), f.P(), f.P2()
	k := f.kind
	switch {
	case O == tokWORD && f.can(tokTEXT) && !f.can(tokWORD): // X01
		return f.err("S13", vals{"<word>": f.textAt(f.o)})
	case (O == 0 || O == tokSEMI) && f.can(tokWHERE): // X02
		keyword := "UPDATE"
		if k == KindDelete {
			keyword = "DELETE"
		}
		return f.err("W04", vals{"<KEYWORD>": keyword})
	case k == KindUpdate && f.can(tokWHERE): // X03
		return f.err("W10", nil)
	case k == KindDelete && f.can(tokWHERE): // X04
		return f.w03("expected WHERE after the entity.", nil)
	case k == KindInsert && O == tokCOMMA && f.can(0): // X05
		return f.err("W07", nil)
	case P == tokINSERT: // X06
		return f.w03("expected INTO after INSERT.", nil)
	case P == tokDELETE: // X07
		return f.w03("expected FROM after DELETE.", nil)
	case P == tokINTO || P == tokUPDATE || (P == tokFROM && P2 == tokDELETE): // X08
		return f.w03("expected an entity at <where>.", nil)
	case f.can(tokSET): // X09
		return f.w03("expected SET after the entity.", nil)
	case k == KindInsert && f.can(tokLPAREN) && P == tokVALUES: // X10
		return f.w03("expected ( after VALUES.", nil)
	case k == KindInsert && f.can(tokLPAREN): // X11
		return f.w03("expected ( and the field names after the entity.", nil)
	case f.can(tokVALUES): // X12
		return f.w03("expected VALUES at <where>.", nil)
	case f.can(tokEQ) && P == tokWORD: // X13
		return f.w03("expected = after the field <field>.", vals{"<field>": f.textAt(f.o - 1)})
	case f.can(tokTEXT): // X14
		return f.w03("expected a value in single quotes at <where>.", nil)
	case k == KindInsert && f.can(tokRPAREN) && f.before(tokVALUES): // X15
		return f.w03("expected ) after the values at <where>.", nil)
	case k == KindInsert && f.can(tokRPAREN): // X16
		return f.w03("expected ) after the field names at <where>.", nil)
	case f.can(tokWORD): // X17
		return f.w03("expected a field name at <where>.", nil)
	case f.can(0): // X18
		return f.w03("unexpected text at <where>. One statement, one record.", nil)
	default: // X19
		return f.w03("cannot read the statement at <where>.", nil)
	}
}
