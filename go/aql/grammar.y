%include {
// generated from spec: libaql.spec.md sha256:5b571ff4c9f706301edc911e62c936badb3abde9c910bb1babf4abb79a93d638

package aql
}

%name aqlParse
%token_prefix tok
%token_type {int}
%default_type {*node}
%extra_argument {*parseState}
%stack_size 0

%token LEFT RIGHT FULL OUTER OFFSET.

%syntax_error { yyarg.refused = true }
%parse_accept { yyarg.accepted = true }

statement(A) ::= read(B) end. { A = B; yyarg.root = A }
statement(A) ::= describe(B) end. { A = B; yyarg.root = A }
statement(A) ::= insert(B) end. { A = B; yyarg.root = A }
statement(A) ::= update(B) end. { A = B; yyarg.root = A }
statement(A) ::= delete(B) end. { A = B; yyarg.root = A }

end(A) ::=. { A = nil }
end(A) ::= SEMI. { A = nil }

read(A) ::= select(B). { A = B }
read(A) ::= from(F) tail(T). { A = &node{op: opSelect, tok: -1, kids: []*node{impliedItems(), F, T}} }
read(A) ::= first_item(I) more_items(M) from(F) tail(T). { A = &node{op: opSelect, tok: -1, kids: []*node{prependKid(I, M), F, T}} }

select(A) ::= SELECT(S) items(I) from(F) tail(T). { A = &node{op: opSelect, tok: S, kids: []*node{I, F, T}} }
select(A) ::= SELECT(S) DISTINCT items(I) from(F) tail(T). { A = &node{op: opSelect, tok: S, flag: true, kids: []*node{I, F, T}} }

first_item(A) ::= STAR(S). { A = leaf(opStar, S) }
first_item(A) ::= call(C) label_opt(L). { A = &node{op: opItem, tok: -1, kids: []*node{C, L}} }

more_items(A) ::=. { A = &node{op: opList, tok: -1} }
more_items(A) ::= more_items(B) COMMA item(C). { A = appendKid(B, C) }

items(A) ::= item(B). { A = listOf(B) }
items(A) ::= items(B) COMMA item(C). { A = appendKid(B, C) }

item(A) ::= STAR(S). { A = leaf(opStar, S) }
item(A) ::= QSTAR(Q). { A = leaf(opQStar, Q) }
item(A) ::= WORD(W) label_opt(L). { A = &node{op: opItem, tok: -1, kids: []*node{leaf(opWord, W), L}} }
item(A) ::= call(C) label_opt(L). { A = &node{op: opItem, tok: -1, kids: []*node{C, L}} }

label_opt(A) ::=. { A = nil }
label_opt(A) ::= AS WORD(W). { A = leaf(opLabelWord, W) }
label_opt(A) ::= AS TEXT(T). { A = leaf(opLabelText, T) }

call(A) ::= WORD(W) LPAREN argument(B) RPAREN. { A = &node{op: opCall, tok: W, kids: []*node{B}} }

argument(A) ::= STAR(S). { A = leaf(opArgStar, S) }
argument(A) ::= NUMBER(N). { A = leaf(opArgNumber, N) }
argument(A) ::= WORD(W). { A = leaf(opWord, W) }
argument(A) ::= DISTINCT WORD(W). { A = &node{op: opWord, tok: W, flag: true} }

from(A) ::= FROM source(S). { A = &node{op: opFrom, tok: -1, kids: []*node{S}} }
from(A) ::= FROM source(S) JOIN source(J) ON WORD(L) EQ WORD(R). { A = &node{op: opFrom, tok: -1, kids: []*node{S, J, leaf(opWord, L), leaf(opWord, R)}} }
from(A) ::= FROM source(S) INNER JOIN source(J) ON WORD(L) EQ WORD(R). { A = &node{op: opFrom, tok: -1, kids: []*node{S, J, leaf(opWord, L), leaf(opWord, R)}} }

source(A) ::= WORD(W). { A = &node{op: opSource, tok: W} }
source(A) ::= WORD(W) WORD(B). { A = &node{op: opSource, tok: W, kids: []*node{leaf(opWord, B)}} }
source(A) ::= WORD(W) AS WORD(B). { A = &node{op: opSource, tok: W, kids: []*node{leaf(opWord, B)}} }

tail(A) ::= where_opt(W) group_opt(G) having_opt(H) order_opt(O) limit_opt(L). { A = &node{op: opTail, tok: -1, kids: []*node{W, G, H, O, L}} }

where_opt(A) ::=. { A = nil }
where_opt(A) ::= WHERE condition(C). { A = C }

group_opt(A) ::=. { A = nil }
group_opt(A) ::= GROUP BY words(W). { A = W }

having_opt(A) ::=. { A = nil }
having_opt(A) ::= HAVING condition(C). { A = C }

order_opt(A) ::=. { A = nil }
order_opt(A) ::= ORDER BY keys(K). { A = K }

limit_opt(A) ::=. { A = nil }
limit_opt(A) ::= LIMIT NUMBER(N). { A = leaf(opLimit, N) }

words(A) ::= WORD(W). { A = listOf(leaf(opWord, W)) }
words(A) ::= words(B) COMMA WORD(W). { A = appendKid(B, leaf(opWord, W)) }

keys(A) ::= key(B). { A = listOf(B) }
keys(A) ::= keys(B) COMMA key(C). { A = appendKid(B, C) }

key(A) ::= sort_item(S). { A = &node{op: opKey, tok: -1, kids: []*node{S}} }
key(A) ::= sort_item(S) ASC. { A = &node{op: opKey, tok: -1, kids: []*node{S}} }
key(A) ::= sort_item(S) DESC. { A = &node{op: opKey, tok: -1, flag: true, kids: []*node{S}} }

sort_item(A) ::= WORD(W). { A = leaf(opWord, W) }
sort_item(A) ::= TEXT(T). { A = leaf(opQuotedLabel, T) }
sort_item(A) ::= call(C). { A = C }

condition(A) ::= conjunction(B). { A = B }
condition(A) ::= condition(B) OR conjunction(C). { A = joinCondition(opOr, B, C) }

conjunction(A) ::= negation(B). { A = B }
conjunction(A) ::= conjunction(B) AND negation(C). { A = joinCondition(opAnd, B, C) }

negation(A) ::= primary(B). { A = B }
negation(A) ::= NOT negation(B). { A = &node{op: opNot, tok: -1, kids: []*node{B}} }

primary(A) ::= comparison(B). { A = B }
primary(A) ::= LPAREN condition(B) RPAREN. { A = &node{op: opParen, tok: -1, kids: []*node{B}} }

comparison(A) ::= operand(O) EQ(E) value(V). { A = &node{op: opCompare, tok: E, kids: []*node{O, V}} }
comparison(A) ::= operand(O) CMP(E) value(V). { A = &node{op: opCompare, tok: E, kids: []*node{O, V}} }
comparison(A) ::= operand(O) IS NULL. { A = &node{op: opIsNull, tok: -1, kids: []*node{O}} }
comparison(A) ::= operand(O) IS NOT NULL. { A = &node{op: opIsNull, tok: -1, flag: true, kids: []*node{O}} }
comparison(A) ::= operand(O) not_opt(N) IN LPAREN values(V) RPAREN. { A = negateIf(N, &node{op: opInList, tok: -1, kids: []*node{O, V}}) }
comparison(A) ::= operand(O) not_opt(N) IN LPAREN select(Q) RPAREN. { A = negateIf(N, &node{op: opInQuery, tok: -1, kids: []*node{O, Q}}) }
comparison(A) ::= operand(O) not_opt(N) CONTAINS(K) value(V). { A = negateIf(N, &node{op: opContains, tok: K, kids: []*node{O, V}}) }
comparison(A) ::= operand(O) not_opt(N) LIKE(K) value(V). { A = negateIf(N, &node{op: opLike, tok: K, kids: []*node{O, V}}) }
comparison(A) ::= operand(O) not_opt(N) BETWEEN(K) value(L) AND value(H). { A = negateIf(N, &node{op: opBetween, tok: K, kids: []*node{O, L, H}}) }
comparison(A) ::= operand(O) not_opt(N) MATCH(K) TEXT(T). { A = negateIf(N, &node{op: opMatch, tok: K, kids: []*node{O, leaf(opValue, T)}}) }

not_opt(A) ::=. { A = nil }
not_opt(A) ::= NOT(N). { A = leaf(opNotKeyword, N) }

operand(A) ::= WORD(W). { A = leaf(opWord, W) }
operand(A) ::= call(C). { A = C }

values(A) ::= value(B). { A = listOf(B) }
values(A) ::= values(B) COMMA value(C). { A = appendKid(B, C) }

value(A) ::= TEXT(T). { A = leaf(opValue, T) }
value(A) ::= NUMBER(T). { A = leaf(opValue, T) }
value(A) ::= TRUE(T). { A = leaf(opValue, T) }
value(A) ::= FALSE(T). { A = leaf(opValue, T) }
value(A) ::= NULL(T). { A = leaf(opValue, T) }

describe(A) ::= DESCRIBE. { A = &node{op: opDescribe, tok: -1} }
describe(A) ::= DESCRIBE WORD(W). { A = &node{op: opDescribe, tok: -1, kids: []*node{leaf(opWord, W)}} }

insert(A) ::= INSERT INTO WORD(E) LPAREN words(C) RPAREN VALUES(K) LPAREN values(V) RPAREN. { A = &node{op: opInsert, tok: E, kids: []*node{C, V, leaf(opMark, K)}} }

update(A) ::= UPDATE WORD(E) SET assignments(S) WHERE condition(C). { A = &node{op: opUpdate, tok: E, kids: []*node{S, C}} }

assignments(A) ::= assignment(B). { A = listOf(B) }
assignments(A) ::= assignments(B) COMMA assignment(C). { A = appendKid(B, C) }

assignment(A) ::= WORD(W) EQ value(V). { A = &node{op: opAssign, tok: W, kids: []*node{V}} }

delete(A) ::= DELETE FROM WORD(E) WHERE condition(C). { A = &node{op: opDelete, tok: E, kids: []*node{C}} }
