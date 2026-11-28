// generated from spec: libaql.spec.md sha256:08d49efa6399d79816fb44ac8517bc733b4eb671e2db4cdbd33de7bd3f31e000
//
// The grammar of parse-statement, as input for lemongrass. The rules are
// the lines of the grammar block of the specification, in their order,
// with labels and actions. Run "make generate" after a change, and commit
// grammar.go.

%name aqlParse
%token_prefix tok
%token_type {int}
%default_type {*node}
%extra_argument {*parseState}
%stack_size 0
%token LEFT RIGHT FULL OUTER OFFSET.
%include {
// generated from spec: libaql.spec.md sha256:08d49efa6399d79816fb44ac8517bc733b4eb671e2db4cdbd33de7bd3f31e000

package aql
}
%syntax_error { yyarg.refused = true }
%parse_accept { yyarg.accepted = true }

statement ::= read(R) end. { yyarg.root = R }
statement ::= describe(D) end. { yyarg.root = D }
statement ::= insert(I) end. { yyarg.root = I }
statement ::= update(U) end. { yyarg.root = U }
statement ::= delete(D) end. { yyarg.root = D }

end(A) ::=. { A = nil }
end(A) ::= SEMI. { A = nil }

read(A) ::= select(S). { A = S }
read(A) ::= from(F) tail(T). { A = newRead(-1, false, nil, F, T) }
read(A) ::= first_item(I) more_items(M) from(F) tail(T). { A = newRead(-1, false, prepend(I, M), F, T) }

select(A) ::= SELECT(S) items(I) from(F) tail(T). { A = newRead(S, false, I, F, T) }
select(A) ::= SELECT(S) DISTINCT items(I) from(F) tail(T). { A = newRead(S, true, I, F, T) }

first_item(A) ::= STAR(S). { A = leaf(opStar, S) }
first_item(A) ::= call(C) label_opt(L). { A = &node{op: opItem, tok: -1, kids: []*node{C, L}} }

more_items(A) ::=. { A = &node{op: opList, tok: -1} }
more_items(A) ::= more_items(L) COMMA item(I). { A = appendKid(L, I) }

items(A) ::= item(I). { A = &node{op: opList, tok: -1, kids: []*node{I}} }
items(A) ::= items(L) COMMA item(I). { A = appendKid(L, I) }

item(A) ::= STAR(S). { A = leaf(opStar, S) }
item(A) ::= QSTAR(Q). { A = leaf(opQstar, Q) }
item(A) ::= WORD(W) label_opt(L). { A = &node{op: opItem, tok: -1, kids: []*node{leaf(opWord, W), L}} }
item(A) ::= call(C) label_opt(L). { A = &node{op: opItem, tok: -1, kids: []*node{C, L}} }

label_opt(A) ::=. { A = nil }
label_opt(A) ::= AS WORD(W). { A = leaf(opLabelWord, W) }
label_opt(A) ::= AS TEXT(T). { A = leaf(opLabelText, T) }

call(A) ::= WORD(W) LPAREN argument(G) RPAREN. { A = &node{op: opCall, tok: W, kids: []*node{G}} }

argument(A) ::= STAR(S). { A = leaf(opArgStar, S) }
argument(A) ::= NUMBER(N). { A = leaf(opArgNumber, N) }
argument(A) ::= WORD(W). { A = leaf(opArgWord, W) }
argument(A) ::= DISTINCT WORD(W). { A = leaf(opArgDistinct, W) }

from(A) ::= FROM source(S). { A = &node{op: opFrom, tok: -1, kids: []*node{S}} }
from(A) ::= FROM source(S) JOIN source(J) ON WORD(L) EQ WORD(R). { A = &node{op: opFrom, tok: L, tok2: R, kids: []*node{S, J}} }
from(A) ::= FROM source(S) INNER JOIN source(J) ON WORD(L) EQ WORD(R). { A = &node{op: opFrom, tok: L, tok2: R, kids: []*node{S, J}} }

source(A) ::= WORD(W). { A = &node{op: opSource, tok: W, tok2: -1} }
source(A) ::= WORD(W) WORD(L). { A = &node{op: opSource, tok: W, tok2: L} }
source(A) ::= WORD(W) AS WORD(L). { A = &node{op: opSource, tok: W, tok2: L} }

tail(A) ::= where_opt(W) group_opt(G) having_opt(H) order_opt(O) limit_opt(L). { A = &node{op: opTail, tok: -1, kids: []*node{W, G, H, O, L}} }

where_opt(A) ::=. { A = nil }
where_opt(A) ::= WHERE(K) condition(C). { A = &node{op: opWhere, tok: K, kids: []*node{C}} }

group_opt(A) ::=. { A = nil }
group_opt(A) ::= GROUP BY words(W). { A = W }

having_opt(A) ::=. { A = nil }
having_opt(A) ::= HAVING condition(C). { A = C }

order_opt(A) ::=. { A = nil }
order_opt(A) ::= ORDER BY keys(K). { A = K }

limit_opt(A) ::=. { A = nil }
limit_opt(A) ::= LIMIT NUMBER(N). { A = leaf(opLimit, N) }

words(A) ::= WORD(W). { A = &node{op: opList, tok: -1, kids: []*node{leaf(opWord, W)}} }
words(A) ::= words(L) COMMA WORD(W). { A = appendKid(L, leaf(opWord, W)) }

keys(A) ::= key(K). { A = &node{op: opList, tok: -1, kids: []*node{K}} }
keys(A) ::= keys(L) COMMA key(K). { A = appendKid(L, K) }

key(A) ::= sort_item(S). { A = &node{op: opKey, tok: -1, kids: []*node{S}} }
key(A) ::= sort_item(S) ASC. { A = &node{op: opKey, tok: -1, kids: []*node{S}} }
key(A) ::= sort_item(S) DESC. { A = &node{op: opKey, tok: -1, flag: true, kids: []*node{S}} }

sort_item(A) ::= WORD(W). { A = leaf(opWord, W) }
sort_item(A) ::= TEXT(T). { A = leaf(opQuoted, T) }
sort_item(A) ::= call(C). { A = C }

condition(A) ::= conjunction(C). { A = C }
condition(A) ::= condition(L) OR(K) conjunction(R). { A = joinWith(opOr, K, L, R) }

conjunction(A) ::= negation(N). { A = N }
conjunction(A) ::= conjunction(L) AND(K) negation(R). { A = joinWith(opAnd, K, L, R) }

negation(A) ::= primary(P). { A = P }
negation(A) ::= NOT(K) negation(N). { A = &node{op: opNot, tok: K, kids: []*node{N}} }

primary(A) ::= comparison(C). { A = C }
primary(A) ::= LPAREN(K) condition(C) RPAREN. { A = &node{op: opParen, tok: K, kids: []*node{C}} }

comparison(A) ::= operand(O) EQ(K) value(V). { A = &node{op: opCompare, tok: K, kids: []*node{O, nil, V}} }
comparison(A) ::= operand(O) CMP(K) value(V). { A = &node{op: opCompare, tok: K, kids: []*node{O, nil, V}} }
comparison(A) ::= operand(O) IS(K) NULL. { A = &node{op: opIsNull, tok: K, kids: []*node{O, nil}} }
comparison(A) ::= operand(O) IS(K) NOT(N) NULL. { A = &node{op: opIsNull, tok: K, kids: []*node{O, leaf(opNotOpt, N)}} }
comparison(A) ::= operand(O) not_opt(N) IN(K) LPAREN values(V) RPAREN. { A = &node{op: opInList, tok: K, kids: []*node{O, N, V}} }
comparison(A) ::= operand(O) not_opt(N) IN(K) LPAREN select(S) RPAREN. { A = &node{op: opInQuery, tok: K, kids: []*node{O, N, S}} }
comparison(A) ::= operand(O) not_opt(N) CONTAINS(K) value(V). { A = &node{op: opContains, tok: K, kids: []*node{O, N, V}} }
comparison(A) ::= operand(O) not_opt(N) LIKE(K) value(V). { A = &node{op: opLike, tok: K, kids: []*node{O, N, V}} }
comparison(A) ::= operand(O) not_opt(N) BETWEEN(K) value(V) AND value(W). { A = &node{op: opBetween, tok: K, kids: []*node{O, N, V, W}} }
comparison(A) ::= operand(O) not_opt(N) MATCH(K) TEXT(T). { A = &node{op: opMatch, tok: K, kids: []*node{O, N, leaf(opValue, T)}} }

not_opt(A) ::=. { A = nil }
not_opt(A) ::= NOT(K). { A = leaf(opNotOpt, K) }

operand(A) ::= WORD(W). { A = leaf(opWord, W) }
operand(A) ::= call(C). { A = C }

values(A) ::= value(V). { A = &node{op: opList, tok: -1, kids: []*node{V}} }
values(A) ::= values(L) COMMA value(V). { A = appendKid(L, V) }

value(A) ::= TEXT(T). { A = leaf(opValue, T) }
value(A) ::= NUMBER(N). { A = leaf(opValue, N) }
value(A) ::= TRUE(T). { A = leaf(opValue, T) }
value(A) ::= FALSE(F). { A = leaf(opValue, F) }
value(A) ::= NULL(N). { A = leaf(opValue, N) }

describe(A) ::= DESCRIBE(D). { A = &node{op: opDescribe, tok: D, tok2: -1} }
describe(A) ::= DESCRIBE(D) WORD(W). { A = &node{op: opDescribe, tok: D, tok2: W} }

insert(A) ::= INSERT INTO WORD(W) LPAREN words(C) RPAREN VALUES(K) LPAREN values(V) RPAREN. { A = &node{op: opInsert, tok: W, tok2: K, kids: []*node{C, V}} }

update(A) ::= UPDATE WORD(W) SET assignments(S) WHERE(K) condition(C). { A = &node{op: opUpdate, tok: W, tok2: K, kids: []*node{S, C}} }

assignments(A) ::= assignment(S). { A = &node{op: opList, tok: -1, kids: []*node{S}} }
assignments(A) ::= assignments(L) COMMA assignment(S). { A = appendKid(L, S) }

assignment(A) ::= WORD(W) EQ value(V). { A = &node{op: opAssign, tok: W, kids: []*node{V}} }

delete(A) ::= DELETE FROM WORD(W) WHERE(K) condition(C). { A = &node{op: opDelete, tok: W, tok2: K, kids: []*node{C}} }
