// generated from spec: libaql.spec.md sha256:646f63f396b127558567d5d1585201feb780a75f3637006b248a919068fa5e65

// This file is the input of re2c. It has the two tokenizers of tokenize:
// lexStrict for the strict reading and lexLenient for the second reading.
// Each has one rule for each row of the token table, in the order of the
// table. Run "make generate" after a change, and commit lexer.go.

package aql

/*!include:re2c "unicode_categories.re" */

// The rows of the token table, and the three outcomes after the rows.
const (
	rowNone = iota // no row fits
	rowEnd         // no character is left
	rowSpaces
	rowText1
	rowText2
	rowDate
	rowNumber
	rowQstar
	rowWord
	rowCompare
	rowEquals
	rowLparen
	rowRparen
	rowComma
	rowSemi
	rowStar
	rowOpen1
	rowOpen2
	rowBadDate
	rowBadNum
)

func peek(s string, cur, lim int) byte {
	if cur < lim {
		return s[cur]
	}
	return 0
}

// lexStrict finds the row for the place start of s, with the patterns of
// the strict reading. It returns the row and the place after the run.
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

	spaces           { return rowSpaces, cur }
	text_1           { return rowText1, cur }
	text_2           { return rowText2, cur }
	date             { return rowDate, cur }
	number           { return rowNumber, cur }
	qstar            { return rowQstar, cur }
	word             { return rowWord, cur }
	compare          { return rowCompare, cur }
	equals           { return rowEquals, cur }
	lparen           { return rowLparen, cur }
	rparen           { return rowRparen, cur }
	comma            { return rowComma, cur }
	semi             { return rowSemi, cur }
	star             { return rowStar, cur }
	open_1           { return rowOpen1, cur }
	open_2           { return rowOpen2, cur }
	bad_date         { return rowBadDate, cur }
	bad_num          { return rowBadNum, cur }
	$                { return rowEnd, cur }
	any              { return rowNone, cur }
	*                { return rowNone, cur }
	*/
}

// lexLenient is lexStrict with the lenient patterns of the rows text_1 and
// open_1.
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

	spaces           { return rowSpaces, cur }
	text_1_lenient   { return rowText1, cur }
	text_2           { return rowText2, cur }
	date             { return rowDate, cur }
	number           { return rowNumber, cur }
	qstar            { return rowQstar, cur }
	word             { return rowWord, cur }
	compare          { return rowCompare, cur }
	equals           { return rowEquals, cur }
	lparen           { return rowLparen, cur }
	rparen           { return rowRparen, cur }
	comma            { return rowComma, cur }
	semi             { return rowSemi, cur }
	star             { return rowStar, cur }
	open_1_lenient   { return rowOpen1, cur }
	open_2           { return rowOpen2, cur }
	bad_date         { return rowBadDate, cur }
	bad_num          { return rowBadNum, cur }
	$                { return rowEnd, cur }
	any              { return rowNone, cur }
	*                { return rowNone, cur }
	*/
}
