// generated from spec: libaql.spec.md sha256:5b571ff4c9f706301edc911e62c936badb3abde9c910bb1babf4abb79a93d638

package aql

// failure is the input of the tables of classify-failure.
type failure struct {
	tokens []token
	o      int // index of the failing token O; len(tokens) is END
	kind   StatementKind
	mc     *msgContext
}

// kindAt is the kind of the token at index i, or -1 when there is none.
// The index len(tokens) is END only for O.
func (f *failure) kindAt(i int) int {
	if i < 0 || i >= len(f.tokens) {
		return -1
	}
	return f.tokens[i].kind
}

func (f *failure) textAt(i int) string {
	if i < 0 || i >= len(f.tokens) {
		return ""
	}
	return f.tokens[i].text
}

// oKind is the kind of O; tokEND when O is END.
func (f *failure) oKind() int {
	if f.o == len(f.tokens) {
		return tokEND
	}
	return f.tokens[f.o].kind
}

func (f *failure) p() int  { return f.kindAt(f.o - 1) }
func (f *failure) p2() int { return f.kindAt(f.o - 2) }

// can is step 3: the kind can come next after the tokens before O.
func (f *failure) can(kind int) bool { return canComeNext(f.tokens[:f.o], kind) }

// before says whether a token of the kind stands before O.
func (f *failure) before(kind int) bool {
	for _, t := range f.tokens[:f.o] {
		if t.kind == kind {
			return true
		}
	}
	return false
}

func (f *failure) where() place {
	if f.o == len(f.tokens) {
		return endPlace
	}
	return tokenPlace(f.tokens[f.o])
}

func (f *failure) whereText() string { return f.mc.where(f.where()) }

// classifyFailure gives the error for tokens that are not a statement of
// the grammar (BEHAVIOR classify-failure).
func classifyFailure(tokens []token, kind StatementKind, mc *msgContext) *AqlError {
	// Step 1: the failing token O.
	o, _ := runParser(tokens)
	if o < 0 {
		o = len(tokens)
	}
	// Step 2 and 3 are the methods of failure.
	f := &failure{tokens: tokens, o: o, kind: kind, mc: mc}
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

func (f *failure) s03(what ...part) *AqlError { return f.mc.errS03(f.where(), what...) }

func (f *failure) readTable() *AqlError {
	o, p, p2 := f.oKind(), f.p(), f.p2()
	switch {
	case o == tokOFFSET || (p2 == tokLIMIT && p == tokNUMBER && (o == tokCOMMA || o == tokNUMBER)): // R01
		return errS10()
	case (o == tokLEFT || o == tokRIGHT || o == tokFULL || o == tokOUTER) && f.can(tokEND): // R02
		return errS08(f.textAt(f.o))
	case (o == tokJOIN || o == tokINNER) && f.before(tokJOIN): // R03
		return errS09()
	case (o == tokSELECT && p == tokLPAREN) || (o == tokLPAREN && f.kindAt(f.o+1) == tokSELECT): // R04
		return errS11()
	case o == tokWORD && f.can(tokTEXT) && !f.can(tokWORD): // R05
		return f.mc.errS13(f.textAt(f.o))
	case p == tokFROM || p == tokJOIN: // R06
		return f.s03(lit("an entity (" + f.mc.entityList() + ")"))
	case p == tokDISTINCT: // R07
		return f.s03(lit("a field after DISTINCT"))
	case p == tokSELECT: // R08
		return f.s03(lit("a field, * or COUNT(*) after SELECT"))
	case p == tokAS: // R09
		return f.s03(lit("a name after AS"))
	case p == tokGROUP: // R10
		return f.s03(lit("BY after GROUP"))
	case p == tokORDER: // R11
		return f.s03(lit("BY after ORDER"))
	case p == tokLIMIT: // R12
		return f.s03(lit("a whole number after LIMIT"))
	case p == tokINNER: // R13
		return f.s03(lit("JOIN after INNER"))
	case p == tokIS || (p == tokNOT && p2 == tokIS): // R14
		return f.s03(lit("NULL after IS"))
	case p == tokIN: // R15
		return f.s03(lit("'(' after IN"))
	case f.can(tokAND) && !f.can(tokOR): // R16
		return f.s03(lit("AND in BETWEEN"))
	case f.can(tokON): // R17
		return f.s03(lit("ON and the join condition, in the form: ON a.field = b.field"))
	case f.can(tokEQ) && !f.can(tokCMP): // R18
		return f.s03(lit("= after the field "), echo(f.textAt(f.o-1)))
	case f.can(tokFROM): // R19
		return f.s03(lit("FROM and an entity"))
	case f.can(tokCONTAINS) && p == tokWORD: // R20
		return f.s03(lit("a comparison after the field "), echo(f.textAt(f.o-1)),
			lit(" (=, !=, <, >, CONTAINS, LIKE, IN, IS NULL)"))
	case f.can(tokCONTAINS): // R21
		return f.s03(lit("a comparison (=, !=, <, >, CONTAINS, LIKE, IN, IS NULL)"))
	case f.can(tokTEXT) && !f.can(tokWORD): // R22
		return f.s03(lit("a value in single quotes"))
	case f.can(tokSTAR) && p == tokLPAREN && p2 == tokWORD && upperAZ(f.textAt(f.o-2)) == "COUNT": // R23
		return f.s03(lit("a field or * inside COUNT( )"))
	case f.can(tokSTAR) && p == tokLPAREN: // R24
		return f.s03(lit("a field inside "), echo(upperAZ(f.textAt(f.o-2))), lit("( )"))
	case f.can(tokSTAR): // R25
		return f.s03(lit("a field, * or COUNT(*)"))
	case f.can(tokRPAREN): // R26
		return f.s03(lit("')'"))
	case f.can(tokEND): // R27
		return f.s03(lit("the end of the statement, or JOIN, WHERE, GROUP BY, HAVING, ORDER BY, LIMIT in this order"))
	case f.can(tokWORD): // R28
		return f.s03(lit("a field name"))
	default: // R29
		return f.s03()
	}
}

func (f *failure) describeTable() *AqlError {
	if f.kindAt(1) == tokWORD && f.o > 1 { // D01
		return f.mc.errS14(f.textAt(1))
	}
	return f.mc.errS17() // D02
}

func (f *failure) writeTable() *AqlError {
	o, p, p2 := f.oKind(), f.p(), f.p2()
	w := f.whereText()
	switch {
	case o == tokWORD && f.can(tokTEXT) && !f.can(tokWORD): // X01
		return f.mc.errS13(f.textAt(f.o))
	case (o == tokEND || o == tokSEMI) && f.can(tokWHERE): // X02
		return f.mc.errW04(upperAZ(string(f.kind)))
	case f.kind == KindUpdate && f.can(tokWHERE): // X03
		return errW10()
	case f.kind == KindDelete && f.can(tokWHERE): // X04
		return f.mc.errW03(lit("expected WHERE after the entity."))
	case f.kind == KindInsert && o == tokCOMMA && f.can(tokEND): // X05
		return errW07()
	case p == tokINSERT: // X06
		return f.mc.errW03(lit("expected INTO after INSERT."))
	case p == tokDELETE: // X07
		return f.mc.errW03(lit("expected FROM after DELETE."))
	case p == tokINTO || p == tokUPDATE || (p == tokFROM && p2 == tokDELETE): // X08
		return f.mc.errW03(lit("expected an entity at " + w + "."))
	case f.can(tokSET): // X09
		return f.mc.errW03(lit("expected SET after the entity."))
	case f.kind == KindInsert && f.can(tokLPAREN) && p == tokVALUES: // X10
		return f.mc.errW03(lit("expected ( after VALUES."))
	case f.kind == KindInsert && f.can(tokLPAREN): // X11
		return f.mc.errW03(lit("expected ( and the field names after the entity."))
	case f.can(tokVALUES): // X12
		return f.mc.errW03(lit("expected VALUES at " + w + "."))
	case f.can(tokEQ) && p == tokWORD: // X13
		return f.mc.errW03(lit("expected = after the field "), echo(f.textAt(f.o-1)), lit("."))
	case f.can(tokTEXT): // X14
		return f.mc.errW03(lit("expected a value in single quotes at " + w + "."))
	case f.kind == KindInsert && f.can(tokRPAREN) && f.before(tokVALUES): // X15
		return f.mc.errW03(lit("expected ) after the values at " + w + "."))
	case f.kind == KindInsert && f.can(tokRPAREN): // X16
		return f.mc.errW03(lit("expected ) after the field names at " + w + "."))
	case f.can(tokWORD): // X17
		return f.mc.errW03(lit("expected a field name at " + w + "."))
	case f.can(tokEND): // X18
		return f.mc.errW03(lit("unexpected text at " + w + ". One statement, one record."))
	default: // X19
		return f.mc.errW03(lit("cannot read the statement at " + w + "."))
	}
}
