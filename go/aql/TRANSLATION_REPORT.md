# TRANSLATION_REPORT: libaql, Go binding

Spec-SHA256: 5b571ff4c9f706301edc911e62c936badb3abde9c910bb1babf4abb79a93d638
Spec-SHA256 (host): 5b571ff4c9f706301edc911e62c936badb3abde9c910bb1babf4abb79a93d638
LLM-Name: anthropic-claude-opus-5-5
Mode: translator
Date: 2026-11-30

Included-Specs: none. The specification declares no `Includes:`, so the
merged hash equals the host hash.

| Path | SHA256 |
|------|--------|
| (none) | (none) |

## Translation Inputs (provenance)

- Spec-SHA256 (merged): 5b571ff4c9f706301edc911e62c936badb3abde9c910bb1babf4abb79a93d638
- Spec-SHA256 (host): 5b571ff4c9f706301edc911e62c936badb3abde9c910bb1babf4abb79a93d638
- Decisions-Hints-SHA256: specification/libaql.go.hints.md 52d7584e8f008180a9344a8df7f3e4ab1a606ee5296334c2cb1ce32e74885a30
- Milestones-Hints-SHA256: none
- Template-SHA256: pcd-translate/templates/library.template.md 3a70fd013352700230b61731021c40369e3a4da45953fd95ef2fd7028f4ce0b7 (Version 0.1.0)
- Prompt-SHA256: pcd-translate/prompts/prompt.md 7b54336daad95c91506b06ac419232067052a8ba893ee1ffa8d9486fc297607f
- Mode-SHA256: pcd-translate/modes/translator.md b61beef3f426e16dcc13dfbc5e448bda73b8cd4d943f320eac58bd455f1976ba
- Library-Hints-SHA256: .pcd/hints/library.go.lemongrass.hints.md e8931fb55149f9bf534a95be3b909ce4d66a48784d5822b946aa1cca45455dd8
- Library-Hints-SHA256: .pcd/hints/library.go.re2c.hints.md 065ff7adf8ae99f096c2437f4ed9eb7ea9795322564e7c965f5c68cb9d239d80
- Style-Hints-SHA256: none
- Role-SHA256: specification/ROLE.md a973eb3093a0944ed63569b8693d38c00d55941d87cf35c72449e7b33fb917dc
- Upgrade-Brief-SHA256: none (no UPGRADE.md; full regeneration into an emptied go/aql/)
- Directive-SHA256: none
- Bundles read: spec.d/preamble.md and the bundles tokenize, parse-statement, classify-failure, check-forms, syntax-messages, refuse-at and refuse-without-id. The specification file itself was not opened.
- Bundle preamble line: source-sha256=5b571ff4c9f706301edc911e62c936badb3abde9c910bb1babf4abb79a93d638 hints-sha256=52d7584e8f008180a9344a8df7f3e4ab1a606ee5296334c2cb1ce32e74885a30 (pcd-slice 0.1.1)
- Manifest-SHA256: specification/spec.d/MANIFEST.tsv 22ab1f6275f3e22f9e9033d6665a4ddbbb4df00684aa51e14b3f865cc1de691a
- pcd-slice version spec hash: spec:c200af55518fdfe36de34be5a2dfdcc822a16e31410c131bbd8390a6d7897c0f
- Skill-SHA256: pcd-translate/SKILL.md 27b6947e8c205dba713156978a09d346d3b8d44013cb0ed02e5e291b81c2fd9e
- Skill-Manifest-SHA256: 71026a4e6a4154d27a2319176dd619b70d655ac92e85e25682768786c21378cf
- Toolchain: pcd-slice 0.1.1 cli (check run at the start and at the end, both clean)
- Toolchain: pcd-lint 0.4.0 cli (verified by check-tools.sh, not run in this session)
- Toolchain: lemongrass 0.1.1, re2c 4.6, Go 1.27.4 linux/amd64 (the build tools of the hints)
- Guard-Override: none

## Summary

- Tests-First-Compliance: yes. The eight files of
  `independent_tests/anthropic-claude-opus-5-5/` were written before any
  implementation file, `go.mod` included. After they were written, the
  structural guard was checked (8 files present). Two expected messages were
  corrected before any implementation existed: the fixtures of
  `apostrophe_hint_with_a_long_run` and `apostrophe_hint_in_s02` were
  counted again by hand, and `TestKeywordWithAnotherLetter` got an exact
  message instead of a bare error check. These changes came before the first
  run, so they are not refinements.
- Continuity-Check: not applicable. There is no test-author input.
- Target language: Go. The template declares no default language. The
  decisions hints file (`Language: Go`) resolves it, and no preset overrides
  it.
- Module identity: `github.com/mge1512/aql/go/aql`, package `aql`. The
  source is the language hints file (source 2), `specification/libaql.go.hints.md`
  section 1. The spec META has no `Module:` field. The identity is the same
  in `go.mod`, README.md, `libaql.spec` (`goipath`) and `debian/rules`.
- Delivery mode: filesystem. The files are in `/tmp/readwrite/aql/go/aql/`,
  not committed. The work tree shows the earlier translation as deleted. That
  was the state at the start of the session. Its files were not read, so this
  is a full regeneration.
- Compile gate: `make build && make test` passes in the tree. It also passed
  inside `rpmbuild` (`%build` and `%check`) from the `make dist` tarball. The
  run checks the tool versions, `check-generated` (the generated files are
  byte-identical to a fresh tool run) and `check-spec` ("the token table and
  the grammar are those of the specification"). lemongrass reported no
  conflict (exit status 0).
- Test results, translator suite: 140 of 140 pass (58 test functions and 82
  subtests). None fail and none are skipped.
- Test results, test-author suite: none present.

## Active MILESTONE

The bundles have no MILESTONE section, so the full specification was
translated. Every BEHAVIOR is `Constraint: required`. No BEHAVIOR is
`supported` or `forbidden`, and none is "not yet scheduled".

## Deliverables

| Deliverable | Files |
|---|---|
| source (template) | `types.go` (the types of the public interface), and one file for each BEHAVIOR: `tokenize.go`, `parse_statement.go`, `classify_failure.go`, `check_forms.go`, `syntax_messages.go`, `refuse_at.go`, `refuse_without_id.go`; `go.mod` |
| front end (hints section 2) | `tokens.re` (byte copy of the definitions block), `lexer.re`, `lexer.go` (re2c), `grammar.y`, `grammar.go` (lemongrass), `check-spec.sh` (copied as it stands) |
| build | `Makefile` (the lines of hints section 3, plus `dist`, `doc`, `SPEC_SHA256`) |
| version | `VERSION` (0.8.0) |
| api-docs | Go doc comments; `make doc` runs `go doc -all .` |
| docs | `README.md` |
| license | `LICENSE` (SPDX MIT and the URL; no license text) |
| RPM | `libaql.spec`. It builds the noarch package `golang-github-mge1512-aql-go-aql-devel`; test-built with rpmbuild |
| DEB | `debian/control`, `debian/changelog`, `debian/rules`, `debian/copyright` (DEP-5). Not test-built: dpkg-buildpackage and dh are not installed on this host |
| tests | `independent_tests/anthropic-claude-opus-5-5/*_test.go` (8 files) |
| report | this file |

The spec hash is in every source file and in `go.mod`, `lexer.re` (re2c
copies it into `lexer.go`), the `%include` block of `grammar.y` (lemongrass
copies it into `grammar.go`), `Makefile` (`SPEC_SHA256`), `libaql.spec`
(`# pcd-spec-sha256:`), `debian/control` (`X-PCD-Spec-SHA256:`),
`debian/rules`, `debian/copyright` (`Comment:`), `debian/changelog`,
`README.md` and `LICENSE`. Three files have no hash comment: `tokens.re`
and `check-spec.sh`, as hints section 2 requires, and `VERSION`, which holds
one value that the Makefile reads.

## How the STEPS were applied

- parse-statement: `ParseStatement` follows the steps in order. Step 1
  (`checkText`) uses `utf8.ValidString` and `utf8.RuneCountInString` and
  keeps no copy. Step 2 is the strict reading, and step 3 is the second
  reading, made only when `innerApostrophe` finds the apostrophe. The
  second reading returns the error of step 2 when it fails. `readTokens`
  does steps 4 to 9: nesting, kind, allowed kind, function names, the
  generated parser, then check-forms and the builder. MECHANISM: the
  parser is the lemongrass parser of `grammar.y` (`%stack_size 0`, and the
  token value is the token index).
- tokenize: the Go loop calls `lexStrict` or `lexLenient` (re2c) at each
  place. It acts by the row kind (skip, open, bad, token) and checks
  MaxTokens after each token. The values of the tokens come from their runs,
  as the rules for tokens say.
- classify-failure: step 1 runs a new parser and stops at the first refused
  token. Step 3 is a trial with a new parser (`canComeNext`), as the
  MECHANISM requires. Step 4 is the read, describe and write table. The
  rows are in table order, one `case` for each row.
- check-forms: collects the findings C01 to C13 from the parse nodes (C12
  and C13 from the tokens after the first WHERE). It takes the finding
  with the first token, and on a tie the first row.
- syntax-messages: a message is a list of parts. Placeholders that repeat a
  word of the statement are marked, and `render` applies step 2 (the cut at
  MaxEcho, and three periods in place of a period that follows). Capital
  letters change the letters a to z only.
- refuse-at: step 1 is `checkText`. Then step 2 (place), and step 3 (S03)
  or step 4 (W03). A kind outside the five is taken as select.
- refuse-without-id: returns W05.

INTERFACES test doubles: none. The specification declares
`test-double: none`. TYPE-BINDINGS and GENERATED-FILE-BINDINGS: the
template has neither section. The Go types are those of hints section 12.

## Public API Surface

Module `github.com/mge1512/aql/go/aql`, package `aql`. These are the
exported names. They are the list of hints section 12, with nothing added
and nothing missing:

    const ErrorSyntax ErrorKind = "syntax"
    const ExcerptLength = 24
    const FuncAvg AggregateFunction = "avg"
    const FuncCount AggregateFunction = "count"
    const FuncMax AggregateFunction = "max"
    const FuncMin AggregateFunction = "min"
    const FuncSum AggregateFunction = "sum"
    const KindDelete StatementKind = "delete"
    const KindDescribe StatementKind = "describe"
    const KindInsert StatementKind = "insert"
    const KindSelect StatementKind = "select"
    const KindUpdate StatementKind = "update"
    const MaxEcho = 40
    const MaxNesting = 16
    const MaxPatternLength = 200
    const MaxStatementLength = 65536
    const MaxTokens = 1000
    const OpContains Operator = "contains"
    const OpEq Operator = "="
    const OpGe Operator = ">="
    const OpGt Operator = ">"
    const OpLe Operator = "<="
    const OpLike Operator = "like"
    const OpLt Operator = "<"
    const OpMatch Operator = "match"
    const OpNe Operator = "!="
    func (e *AqlError) Error() string
    func ParseStatement(text string, allowedKinds []StatementKind, guide Guide) (Statement, error)
    func ReadSet() []StatementKind
    func RefuseAt(text string, kind StatementKind, position uint32, what string, guide Guide) *AqlError
    func RefuseWithoutID() *AqlError
    func WriteSet() []StatementKind
    type Aggregate struct { Function AggregateFunction Argument *Word Distinct bool Position uint32 }
    type AggregateFunction string
    type AllOf struct{ Members []Condition }
    type AnyOf struct{ Members []Condition }
    type AqlError struct { Kind ErrorKind Message string }
    type Assignment struct { Field Word Value Value }
    type Boolean bool
    type Comparison struct { Operand Operand Operator Operator Value Value }
    type Condition interface{ isCondition() }
    type DeleteStatement struct { Entity Word Guards []Assignment }
    type DescribeStatement struct{ Entity *Word }
    type ErrorKind string
    type Guide struct { Entities []string Example string }
    type InList struct { Operand Operand Values []Value }
    type InQuery struct { Operand Operand Query ReadStatement Position uint32 }
    type InsertStatement struct { Entity Word Columns []Word Values []Value }
    type Join struct { Source Source Left Word Right Word }
    type Negation struct{ Member Condition }
    type Null struct{}
    type NullTest struct { Operand Operand Negated bool }
    type Number string
    type Operand interface{ isOperand() }
    type OperandItem struct { Operand Operand Label *string }
    type Operator string
    type OrderKey struct { Key SortKey Descending bool }
    type QualifiedStar struct{ Qualifier Word }
    type QuotedLabel struct { Label Text Position uint32 }
    type ReadStatement struct { Items []SelectItem Distinct bool Source Source Join *Join Where Condition GroupBy []Word Having Condition OrderBy []OrderKey Limit *uint32 }
    type SelectItem interface{ isSelectItem() }
    type SortKey interface{ isSortKey() }
    type Source struct { Entity Word Alias *Word }
    type Star struct{}
    type Statement interface{ isStatement() }
    type StatementKind string
    type Text string
    type UpdateStatement struct { Entity Word Assignments []Assignment Guards []Assignment }
    type Value interface{ isValue() }
    type Word struct { Name string Position uint32 }

The interfaces `Value`, `Operand`, `SelectItem`, `Condition`, `SortKey` and
`Statement` are closed. Each has one unexported method.

Exported by the generated parser `grammar.go` and outside of the interface
(29 names): YYERRORSYMBOL YYFALLBACK YYNOCODE YYNRULE YYNRULE_WITH_ACTION YYNSTATE YYNTOKEN YYSTACKDEPTH YYWILDCARD YY_ACCEPT_ACTION YY_ACTTAB_COUNT YY_ERROR_ACTION YY_MAX_DSTRCTR YY_MAX_REDUCE YY_MAX_SHIFT YY_MAX_SHIFTREDUCE YY_MIN_DSTRCTR YY_MIN_REDUCE YY_MIN_SHIFTREDUCE YY_NO_ACTION YY_REDUCE_COUNT YY_REDUCE_MAX YY_REDUCE_MIN YY_SHIFT_COUNT YY_SHIFT_MAX YY_SHIFT_MIN YYACTIONTYPE YYCODETYPE YYMINORTYPE 

## Specification ambiguities

1. ROLE.md (input, not the specification): `llm-name: anthropic/claude-opus-5-5`
   has a slash. The prompt asks for a lowercase, hyphen-separated name. I
   read it as `anthropic-claude-opus-5-5`, so the test directory is
   `independent_tests/anthropic-claude-opus-5-5/`. Proposed text for ROLE.md:
   `llm-name: anthropic-claude-opus-5-5` (or `claude-opus-5-5`).
2. Bundle parse-statement, step 3, and bundle syntax-messages,
   `<apostrophe hint>` and the sentence "White space in `<where>` and in
   `<apostrophe hint>` is the class `space` of tokenize". Bundle refuse-at,
   step 2c, uses the same class. The hints name no means to classify one
   character. Go's `unicode` tables can have another Unicode version than
   re2c 4.6 (Unicode 17.0.0). So that the classes are exactly those of the
   token table, `lexer.re` has a third re2c block, `charClass`, after the
   two tokenizers. It has the rules letter, digit, space, `$`, any and `*`,
   and it decides no token. `check-spec.sh` reads only blocks 1 and 2. Hints
   section 2 calls `lexer.re` "The two tokenizers". Proposed hints text for
   section 4: "Code that needs the class of one character (letter, digit,
   space) gets it from a third re2c block after the two tokenizers, which
   check-spec.sh does not read."
3. Bundle classify-failure, write table, X02: "`<KEYWORD>` of W04 is UPDATE or
   DELETE, by the kind" does not say what an insert gets. X02 cannot be
   reached with insert (WHERE cannot come next). The implementation writes
   the kind in capital letters. Proposed spec text: "X02 applies to update
   and delete only".
4. Bundle classify-failure, R24: `<FUNCTION>` is the text of P2, and the
   row does not require that P2 exists or is a WORD. In the read kind a
   STAR can follow an LPAREN only in a call, so P2 is always the WORD of
   the call. The implementation uses the empty text when P2 is missing.
5. Bundle syntax-messages, step 2: the period rule "looks at the complete
   message". The implementation drops the period when it is the next
   character after the cut placeholder, past empty parts such as an empty
   `<apostrophe hint>`. The examples agree.
6. Prompt (not the specification): the confidence definitions contradict
   each other. "High" requires the test-author suite to pass only "if
   present", but "Medium" includes the case "test-author tests are absent".
   This report takes the more conservative reading: Medium.
7. Prompt and hints: the prompt says that every artifact embeds the spec
   hash, and hints section 2 forbids a head comment in `tokens.re` and
   `check-spec.sh`. The hints were followed. Proposed prompt text: "except
   files that a hints file declares byte copies".

## Rules that could not be implemented exactly as written

- The template's `<n>.spec` is `libaql.spec`, but the package it builds is
  named by the Go convention of the build service:
  `golang-github-mge1512-aql-go-aql-devel`. The main package `libaql` has no
  files and is not built. The DEB source package is
  `golang-github-mge1512-aql-go-aql` and the binary package is
  `golang-github-mge1512-aql-go-aql-dev`, installed under
  `/usr/share/gocode/src`. The hints name no package. Proposed hints text for
  section 10: the RPM and DEB package names.
- Makefile: the `clean` recipe of hints section 3 has one more line,
  `rm -rf $(DISTDIR)`, because `make dist` writes into `dist/` and a clean run
  must leave no residue. The hints say the Makefile "also has what the
  library template asks for beyond them".
- The build used Go 1.27.4. The hints were verified with Go 1.24.7. `go.mod`
  keeps `go 1.24`. The packaging sets `GOTOOLCHAIN=local` and `GOPROXY=off`,
  so that no toolchain or module is downloaded.

## Test Refinements

| Test | Result before | Action | Rationale |
|---|---|---|---|
| TestTextAfterACompleteStatement | failed | test edited | The test appended ` x` to `SELECT id FROM tickets` and to `DESCRIBE`. The grammar of parse-statement reads these as complete statements (`source ::= WORD WORD.`, `describe ::= DESCRIBE WORD.`), so the fixture was not "text that follows a complete statement" (INVARIANT 3). The suffix is now ` 'x'`. The other suffixes did not change. |
| all other tests | passed | none | n/a |

## Test results, translator suite

`go test -count=1 -v ./independent_tests/...`, with no live service:

- `TestCheckForms`: pass
- `TestCheckForms/like_pattern_above_the_limit`: pass
- `TestCheckForms/aggregate_in_where`: pass
- `TestCheckForms/aggregate_in_where_of_a_subquery`: pass
- `TestCheckForms/subquery_inside_a_subquery`: pass
- `TestCheckForms/subquery_with_two_items`: pass
- `TestCheckForms/subquery_with_star`: pass
- `TestCheckForms/star_inside_sum`: pass
- `TestCheckForms/number_inside_avg`: pass
- `TestCheckForms/limit_that_is_not_whole`: pass
- `TestCheckForms/number_is_read_as_written`: pass
- `TestCheckForms/limit_with_ten_digits`: pass
- `TestCheckForms/limit_minus_zero`: pass
- `TestCheckForms/count_of_a_number_is_read_as_written`: pass
- `TestCheckForms/null_after_an_ordering_operator`: pass
- `TestCheckForms/null_in_between`: pass
- `TestCheckForms/null_as_a_written_value`: pass
- `TestCheckForms/null_in_values`: pass
- `TestCheckForms/columns_and_values_differ`: pass
- `TestCheckForms/or_in_the_where_of_a_write_statement`: pass
- `TestCheckForms/parenthesis_in_the_where_of_a_delete`: pass
- `TestCheckForms/other_comparison_in_a_guard`: pass
- `TestCheckForms/null_in_a_guard`: pass
- `TestCheckForms/in_before_parenthesis_in_a_guard`: pass
- `TestLikePatternAtTheLimit`: pass
- `TestFormsThatAreAccepted`: pass
- `TestClassifyFailureReadTable`: pass
- `TestClassifyFailureReadTable/from_is_missing`: pass
- `TestClassifyFailureReadTable/entity_is_missing`: pass
- `TestClassifyFailureReadTable/text_without_quotes`: pass
- `TestClassifyFailureReadTable/is_without_null`: pass
- `TestClassifyFailureReadTable/left_join_is_refused`: pass
- `TestClassifyFailureReadTable/full_join_in_small_letters`: pass
- `TestClassifyFailureReadTable/second_join_is_refused`: pass
- `TestClassifyFailureReadTable/offset_is_refused`: pass
- `TestClassifyFailureReadTable/limit_with_two_numbers`: pass
- `TestClassifyFailureReadTable/subquery_as_a_value`: pass
- `TestClassifyFailureReadTable/clauses_in_another_order`: pass
- `TestClassifyFailureReadTable/field_without_a_comparison`: pass
- `TestClassifyFailureReadTable/between_without_and`: pass
- `TestClassifyFailureReadTable/join_without_on`: pass
- `TestClassifyFailureReadTable/parenthesis_that_is_not_closed`: pass
- `TestClassifyFailureReadTable/count_without_an_argument`: pass
- `TestClassifyFailureReadTable/sum_without_an_argument`: pass
- `TestClassifyFailureReadTable/second_statement_after_the_first`: pass
- `TestClassifyFailureReadTable/nothing_after_select`: pass
- `TestClassifyFailureReadTable/limit_without_a_number`: pass
- `TestClassifyFailureReadTable/in_without_parenthesis`: pass
- `TestClassifyFailureDescribeTable`: pass
- `TestClassifyFailureDescribeTable/describe_with_more_text`: pass
- `TestClassifyFailureDescribeTable/describe_with_a_text`: pass
- `TestClassifyFailureWriteTable`: pass
- `TestClassifyFailureWriteTable/insert_without_into`: pass
- `TestClassifyFailureWriteTable/insert_without_field_names`: pass
- `TestClassifyFailureWriteTable/insert_with_two_rows`: pass
- `TestClassifyFailureWriteTable/update_without_where`: pass
- `TestClassifyFailureWriteTable/delete_without_where`: pass
- `TestClassifyFailureWriteTable/update_with_an_expression`: pass
- `TestClassifyFailureWriteTable/delete_with_an_alias`: pass
- `TestClassifyFailureWriteTable/text_after_a_write_statement`: pass
- `TestClassifyFailureWriteTable/value_without_quotes_in_insert`: pass
- `TestClassifyFailureWriteTable/delete_without_from`: pass
- `TestClassifyFailureWriteTable/update_without_entity`: pass
- `TestClassifyFailureWriteTable/update_without_set`: pass
- `TestReadSetAndWriteSet`: pass
- `TestEveryTextGetsAStatementOrAnError`: pass
- `TestTextAfterACompleteStatement`: pass
- `TestExamplesOfTheMessagesAreAccepted`: pass
- `TestMessagesRepeatLittleOfTheStatement`: pass
- `TestExcerptLength`: pass
- `TestReadStatementWithEveryClause`: pass
- `TestSelectIsImplied`: pass
- `TestJoinOfTwoEntities`: pass
- `TestSubqueryAfterIn`: pass
- `TestMatchCondition`: pass
- `TestBetweenAndNullAreRewritten`: pass
- `TestNotNullForms`: pass
- `TestNotBeforeInAndBeforeACondition`: pass
- `TestParenthesesKeepTheirGroup`: pass
- `TestAndBindsStrongerThanOr`: pass
- `TestAggregatesWithDistinctAndLabel`: pass
- `TestCallWithWhiteSpaceBeforeTheParenthesis`: pass
- `TestEmptyLabel`: pass
- `TestWriteStatements`: pass
- `TestDescribeStatements`: pass
- `TestPositionsOfNames`: pass
- `TestBetweenKeepsThePosition`: pass
- `TestSecondReadingTakesTheApostrophe`: pass
- `TestStrictReadingIsKept`: pass
- `TestStatementAtTheTokenLimit`: pass
- `TestStatementAboveTheLengthLimit`: pass
- `TestStatementAtTheLengthLimit`: pass
- `TestTextThatIsNotValid`: pass
- `TestValidTextComesFirst`: pass
- `TestNestingAtTheLimit`: pass
- `TestParseStatementErrors`: pass
- `TestParseStatementErrors/statement_without_a_kind`: pass
- `TestParseStatementErrors/write_statement_without_a_kind`: pass
- `TestParseStatementErrors/empty_statement`: pass
- `TestParseStatementErrors/write_statement_with_the_read_set`: pass
- `TestParseStatementErrors/read_statement_with_the_write_set`: pass
- `TestParseStatementErrors/unknown_function`: pass
- `TestParseStatementErrors/unknown_function_after_white_space`: pass
- `TestParseStatementErrors/second_reading_fails_too`: pass
- `TestParseStatementErrors/nesting_above_the_limit`: pass
- `TestFunctionNamesWithoutCase`: pass
- `TestKeywordWithAnotherLetter`: pass
- `TestRefuseAKeyOfOrderBy`: pass
- `TestRefuseAtTheEndOfTheStatement`: pass
- `TestRefuseAGuardOfAWriteStatement`: pass
- `TestRefuseAtChecksTheTextFirst`: pass
- `TestRefuseAtOtherKinds`: pass
- `TestRefuseAtKeepsTheWhat`: pass
- `TestRefuseAWriteWithoutTheID`: pass
- `TestSyntaxMessages`: pass
- `TestSyntaxMessages/long_word_is_cut`: pass
- `TestSyntaxMessages/word_of_forty_characters`: pass
- `TestSyntaxMessages/long_function_name_is_cut`: pass
- `TestSyntaxMessages/cut_field_before_the_period_of_the_message`: pass
- `TestSyntaxMessages/function_name_with_another_letter`: pass
- `TestSyntaxMessages/apostrophe_hint_in_a_message`: pass
- `TestSyntaxMessages/apostrophe_hint_with_a_long_run`: pass
- `TestSyntaxMessages/apostrophe_hint_in_s01`: pass
- `TestSyntaxMessages/apostrophe_hint_in_s02`: pass
- `TestSyntaxMessages/three_fields_two_values`: pass
- `TestPlaceholdersOfTheGuide`: pass
- `TestTextsWithQuotesInside`: pass
- `TestKeywordsInSmallLetters`: pass
- `TestNumbersAndADateWithoutQuotes`: pass
- `TestNumberKeepsEveryDigit`: pass
- `TestTextEscapes`: pass
- `TestNoWhiteSpaceBetweenSigns`: pass
- `TestStatementAboveTheTokenLimit`: pass
- `TestTokenizeErrors`: pass
- `TestTokenizeErrors/text_that_is_not_closed`: pass
- `TestTokenizeErrors/double_quote_not_closed`: pass
- `TestTokenizeErrors/character_without_a_row`: pass
- `TestTokenizeErrors/number_followed_by_letters`: pass
- `TestTokenizeErrors/date_followed_by_letters`: pass
- `TestPositionsCountCharacters`: pass

## Per-example confidence

Every test runs without a live service. The confidence is Medium for every
EXAMPLE, only because there is no test-author suite (see ambiguity 6).

| EXAMPLE | Confidence | Verification method | Unverified claims |
|---|---|---|---|
| texts_with_quotes_inside | Medium | TestTextsWithQuotesInside | none |
| keywords_in_small_letters | Medium | TestKeywordsInSmallLetters | none |
| numbers_and_a_date_without_quotes | Medium | TestNumbersAndADateWithoutQuotes | none |
| statement_above_the_token_limit | Medium | TestStatementAboveTheTokenLimit | that tokenize, not a later step, counts the tokens (internal) |
| text_that_is_not_closed | Medium | TestTokenizeErrors/text_that_is_not_closed | the row open_1 (internal) |
| character_without_a_row | Medium | TestTokenizeErrors/character_without_a_row | none |
| number_followed_by_letters | Medium | TestTokenizeErrors/number_followed_by_letters | none |
| read_statement_with_every_clause | Medium | TestReadStatementWithEveryClause | none |
| select_is_implied | Medium | TestSelectIsImplied | none |
| join_of_two_entities | Medium | TestJoinOfTwoEntities | none |
| subquery_after_in | Medium | TestSubqueryAfterIn | none |
| match_condition | Medium | TestMatchCondition | none |
| between_and_null_are_rewritten | Medium | TestBetweenAndNullAreRewritten | none |
| not_before_in_and_before_a_condition | Medium | TestNotBeforeInAndBeforeACondition | none |
| parentheses_keep_their_group | Medium | TestParenthesesKeepTheirGroup | none |
| aggregates_with_distinct_and_label | Medium | TestAggregatesWithDistinctAndLabel | none |
| call_with_white_space_before_the_parenthesis | Medium | TestCallWithWhiteSpaceBeforeTheParenthesis | none |
| empty_label | Medium | TestEmptyLabel | none |
| write_statements | Medium | TestWriteStatements | none |
| describe_statements | Medium | TestDescribeStatements | none |
| positions_of_names | Medium | TestPositionsOfNames | none |
| second_reading_takes_the_apostrophe | Medium | TestSecondReadingTakesTheApostrophe | none |
| strict_reading_is_kept | Medium | TestStrictReadingIsKept | "no second reading is made" cannot be seen through the interface; the result is the same either way |
| statement_at_the_token_limit | Medium | TestStatementAtTheTokenLimit | none |
| statement_above_the_length_limit | Medium | TestStatementAboveTheLengthLimit | none |
| text_that_is_not_valid | Medium | TestTextThatIsNotValid | none |
| statement_without_a_kind | Medium | TestParseStatementErrors/statement_without_a_kind | none |
| write_statement_with_the_read_set | Medium | TestParseStatementErrors/write_statement_with_the_read_set | none |
| read_statement_with_the_write_set | Medium | TestParseStatementErrors/read_statement_with_the_write_set | none |
| unknown_function | Medium | TestParseStatementErrors/unknown_function | none |
| unknown_function_after_white_space | Medium | TestParseStatementErrors/unknown_function_after_white_space | none |
| second_reading_fails_too | Medium | TestParseStatementErrors/second_reading_fails_too | none |
| nesting_above_the_limit | Medium | TestParseStatementErrors/nesting_above_the_limit | none |
| from_is_missing | Medium | TestClassifyFailureReadTable/from_is_missing | the row R19 (internal) |
| entity_is_missing | Medium | TestClassifyFailureReadTable/entity_is_missing | none |
| text_without_quotes | Medium | TestClassifyFailureReadTable/text_without_quotes | none |
| is_without_null | Medium | TestClassifyFailureReadTable/is_without_null | none |
| left_join_is_refused | Medium | TestClassifyFailureReadTable/left_join_is_refused | none |
| second_join_is_refused | Medium | TestClassifyFailureReadTable/second_join_is_refused | none |
| offset_is_refused | Medium | TestClassifyFailureReadTable/offset_is_refused | none |
| limit_with_two_numbers | Medium | TestClassifyFailureReadTable/limit_with_two_numbers | none |
| subquery_as_a_value | Medium | TestClassifyFailureReadTable/subquery_as_a_value | none |
| clauses_in_another_order | Medium | TestClassifyFailureReadTable/clauses_in_another_order | none |
| field_without_a_comparison | Medium | TestClassifyFailureReadTable/field_without_a_comparison | none |
| between_without_and | Medium | TestClassifyFailureReadTable/between_without_and | none |
| join_without_on | Medium | TestClassifyFailureReadTable/join_without_on | none |
| parenthesis_that_is_not_closed | Medium | TestClassifyFailureReadTable/parenthesis_that_is_not_closed | none |
| count_without_an_argument | Medium | TestClassifyFailureReadTable/count_without_an_argument | none |
| second_statement_after_the_first | Medium | TestClassifyFailureReadTable/second_statement_after_the_first | none |
| describe_with_more_text | Medium | TestClassifyFailureDescribeTable/describe_with_more_text | none |
| describe_with_a_text | Medium | TestClassifyFailureDescribeTable/describe_with_a_text | none |
| insert_without_into | Medium | TestClassifyFailureWriteTable/insert_without_into | none |
| insert_without_field_names | Medium | TestClassifyFailureWriteTable/insert_without_field_names | none |
| insert_with_two_rows | Medium | TestClassifyFailureWriteTable/insert_with_two_rows | none |
| update_without_where | Medium | TestClassifyFailureWriteTable/update_without_where | none |
| update_with_an_expression | Medium | TestClassifyFailureWriteTable/update_with_an_expression | none |
| delete_with_an_alias | Medium | TestClassifyFailureWriteTable/delete_with_an_alias | none |
| text_after_a_write_statement | Medium | TestClassifyFailureWriteTable/text_after_a_write_statement | none |
| value_without_quotes_in_insert | Medium | TestClassifyFailureWriteTable/value_without_quotes_in_insert | none |
| like_pattern_above_the_limit | Medium | TestCheckForms/like_pattern_above_the_limit | none |
| aggregate_in_where | Medium | TestCheckForms/aggregate_in_where | none |
| subquery_inside_a_subquery | Medium | TestCheckForms/subquery_inside_a_subquery | none |
| subquery_with_two_items | Medium | TestCheckForms/subquery_with_two_items | none |
| star_inside_sum | Medium | TestCheckForms/star_inside_sum | none |
| limit_that_is_not_whole | Medium | TestCheckForms/limit_that_is_not_whole | none |
| number_is_read_as_written | Medium | TestCheckForms/number_is_read_as_written | none |
| count_of_a_number_is_read_as_written | Medium | TestCheckForms/count_of_a_number_is_read_as_written | none |
| null_after_an_ordering_operator | Medium | TestCheckForms/null_after_an_ordering_operator | none |
| null_as_a_written_value | Medium | TestCheckForms/null_as_a_written_value | none |
| columns_and_values_differ | Medium | TestCheckForms/columns_and_values_differ | none |
| or_in_the_where_of_a_write_statement | Medium | TestCheckForms/or_in_the_where_of_a_write_statement | none |
| other_comparison_in_a_guard | Medium | TestCheckForms/other_comparison_in_a_guard | none |
| long_word_is_cut | Medium | TestSyntaxMessages/long_word_is_cut | none |
| long_function_name_is_cut | Medium | TestSyntaxMessages/long_function_name_is_cut | none |
| cut_field_before_the_period_of_the_message | Medium | TestSyntaxMessages/cut_field_before_the_period_of_the_message | none |
| function_name_with_another_letter | Medium | TestSyntaxMessages/function_name_with_another_letter | none |
| apostrophe_hint_in_a_message | Medium | TestSyntaxMessages/apostrophe_hint_in_a_message | none |
| refuse_a_key_of_order_by | Medium | TestRefuseAKeyOfOrderBy | none |
| refuse_at_the_end_of_the_statement | Medium | TestRefuseAtTheEndOfTheStatement | none |
| refuse_a_guard_of_a_write_statement | Medium | TestRefuseAGuardOfAWriteStatement | none |
| refuse_at_checks_the_text_first | Medium | TestRefuseAtChecksTheTextFirst | none |
| refuse_a_write_without_the_id | Medium | TestRefuseAWriteWithoutTheID | none |

INVARIANTS: the observable invariants are covered by
TestEveryTextGetsAStatementOrAnError, TestTextAfterACompleteStatement,
TestExamplesOfTheMessagesAreAccepted, TestMessagesRepeatLittleOfTheStatement,
TestExcerptLength, TestValidTextComesFirst, TestRefuseAtChecksTheTextFirst,
and, for the positions, by the check in every `mustParse`. The
[implementation] invariants are checked by the build, not by tests: the
lemongrass exit status (no conflict), `check-spec.sh` (patterns and rules),
and `check-generated`. "The failing token and the kinds that can come next
follow from the grammar alone" has no test of its own. It follows from the
code: `runParser` and `canComeNext` are the only sources of these answers.
A 60-second fuzz run outside the source tree (1.7 million inputs, removed
afterwards) found no panic, and no text that got both a statement and an
error, or neither.

## Closing guard

`pcd-slice check` at the end of the session: clean. The specification
and hints hashes are unchanged, so the sources did not move during the
session.
