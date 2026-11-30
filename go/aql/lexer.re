// generated from spec: libaql.spec.md sha256:5b571ff4c9f706301edc911e62c936badb3abde9c910bb1babf4abb79a93d638

package aql

/*!include:re2c "unicode_categories.re" */

// peek gives the byte at cur, or 0 at the end of the text.
func peek(s string, cur, lim int) byte {
	if cur < lim {
		return s[cur]
	}
	return 0
}

// lexStrict finds the row of the token table for the place start, with the
// patterns of the strict reading. It returns the kind of the row and the
// place after the run.
func lexStrict(s string, start int) (int, int) {
	lim := len(s)
	cur := start
	mar := start
	_ = mar
	/*!re2c
	re2c:define:YYCTYPE = byte;
	re2c:define:YYPEEK = "peek(s, cur, lim)";
	re2c:define:YYSKIP = "cur += 1";
	re2c:define:YYBACKUP = "mar = cur";
	re2c:define:YYRESTORE = "cur = mar";
	re2c:define:YYLESSTHAN = "lim <= cur";
	re2c:yyfill:enable = 0;
	re2c:eof = 0;
	!include "tokens.re";

	spaces           { return rowSkip, cur }
	text_1           { return rowTEXT, cur }
	text_2           { return rowTEXT, cur }
	date             { return rowTEXT, cur }
	number           { return rowNUMBER, cur }
	qstar            { return rowQSTAR, cur }
	word             { return rowWORD, cur }
	compare          { return rowCMP, cur }
	equals           { return rowEQ, cur }
	lparen           { return rowLPAREN, cur }
	rparen           { return rowRPAREN, cur }
	comma            { return rowCOMMA, cur }
	semi             { return rowSEMI, cur }
	star             { return rowSTAR, cur }
	open_1           { return rowOpen, cur }
	open_2           { return rowOpen, cur }
	bad_date         { return rowBad, cur }
	bad_num          { return rowBad, cur }
	$                { return rowEnd, cur }
	any              { return rowNone, cur }
	*                { return rowNone, cur }
	*/
}

// lexLenient is lexStrict with the lenient patterns of the rows text_1 and
// open_1, for the second reading.
func lexLenient(s string, start int) (int, int) {
	lim := len(s)
	cur := start
	mar := start
	_ = mar
	/*!re2c
	re2c:define:YYCTYPE = byte;
	re2c:define:YYPEEK = "peek(s, cur, lim)";
	re2c:define:YYSKIP = "cur += 1";
	re2c:define:YYBACKUP = "mar = cur";
	re2c:define:YYRESTORE = "cur = mar";
	re2c:define:YYLESSTHAN = "lim <= cur";
	re2c:yyfill:enable = 0;
	re2c:eof = 0;

	spaces           { return rowSkip, cur }
	text_1_lenient   { return rowTEXT, cur }
	text_2           { return rowTEXT, cur }
	date             { return rowTEXT, cur }
	number           { return rowNUMBER, cur }
	qstar            { return rowQSTAR, cur }
	word             { return rowWORD, cur }
	compare          { return rowCMP, cur }
	equals           { return rowEQ, cur }
	lparen           { return rowLPAREN, cur }
	rparen           { return rowRPAREN, cur }
	comma            { return rowCOMMA, cur }
	semi             { return rowSEMI, cur }
	star             { return rowSTAR, cur }
	open_1_lenient   { return rowOpen, cur }
	open_2           { return rowOpen, cur }
	bad_date         { return rowBad, cur }
	bad_num          { return rowBad, cur }
	$                { return rowEnd, cur }
	any              { return rowNone, cur }
	*                { return rowNone, cur }
	*/
}

// charClass gives the class of tokenize for the character at start:
// letter, digit, space or another character. It returns the class and the
// place after the character. It is no tokenizer: the messages and the
// condition of the second reading use it, so that they have the classes of
// the token table and not those of the Go library.
func charClass(s string, start int) (int, int) {
	lim := len(s)
	cur := start
	mar := start
	_ = mar
	/*!re2c
	re2c:define:YYCTYPE = byte;
	re2c:define:YYPEEK = "peek(s, cur, lim)";
	re2c:define:YYSKIP = "cur += 1";
	re2c:define:YYBACKUP = "mar = cur";
	re2c:define:YYRESTORE = "cur = mar";
	re2c:define:YYLESSTHAN = "lim <= cur";
	re2c:yyfill:enable = 0;
	re2c:eof = 0;

	letter           { return classLetter, cur }
	digit            { return classDigit, cur }
	space            { return classSpace, cur }
	$                { return classEnd, cur }
	any              { return classOther, cur }
	*                { return classOther, cur }
	*/
}
