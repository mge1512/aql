# TRANSLATION_REPORT — libaql, Go binding

Spec-SHA256: 646f63f396b127558567d5d1585201feb780a75f3637006b248a919068fa5e65
Spec-SHA256 (host): 646f63f396b127558567d5d1585201feb780a75f3637006b248a919068fa5e65
LLM-Name: claude-opus-5-5
Mode: translator
Date: 2026-11-28
Spec Version: 0.7.0 (Spec-Schema 0.4.0, Deployment: library)

Included-Specs: (none — the specification has no `Includes:` directive, so the merged hash equals the host hash)

| Path | SHA256 |
|------|--------|

## Translation Inputs (provenance)

- Spec-SHA256 (merged): 646f63f396b127558567d5d1585201feb780a75f3637006b248a919068fa5e65
- Spec-SHA256 (host): `specification/libaql.spec.md` 646f63f396b127558567d5d1585201feb780a75f3637006b248a919068fa5e65 (hashed only; the file was not opened, see SKILL.md section 4)
- Decisions-Hints-SHA256: `specification/libaql.go.hints.md` 007f36ae8d4ca741f0c845c9ccd19f33ce5d9fb2e811666111a4b38a3bb7c318
- Milestones-Hints-SHA256: none (the bundles have no MILESTONE section; the full specification was translated)
- Template-SHA256: `pcd-translate/templates/library.template.md` (Version 0.1.0) 3a70fd013352700230b61731021c40369e3a4da45953fd95ef2fd7028f4ce0b7
- Prompt-SHA256: `pcd-translate/prompts/prompt.md` 7b54336daad95c91506b06ac419232067052a8ba893ee1ffa8d9486fc297607f
- Mode-SHA256: `pcd-translate/modes/translator.md` b61beef3f426e16dcc13dfbc5e448bda73b8cd4d943f320eac58bd455f1976ba
- Library-Hints-SHA256: `.pcd/hints/library.go.lemongrass.hints.md` e8931fb55149f9bf534a95be3b909ce4d66a48784d5822b946aa1cca45455dd8
- Library-Hints-SHA256: `.pcd/hints/library.go.re2c.hints.md` 065ff7adf8ae99f096c2437f4ed9eb7ea9795322564e7c965f5c68cb9d239d80
- Style-Hints-SHA256: none
- Role-SHA256: `specification/ROLE.md` e7839aedd9096d8059dd7854cfe94a01bd492cfbce204a445d37f8306c8930cf
- Upgrade-Brief-SHA256: none (no `UPGRADE.md`; this is a full regeneration into a clean worktree, and the earlier translation was not read)
- Directive-SHA256: none
- Bundle-SHA256: `spec.d/preamble.md` 0994ff326ba537e384f4955731a3a0a131951082aff51283292ce97fe58fa89a
- Bundle-SHA256: `spec.d/tokenize.md` 762f43dc8df1ec232a8834e6864ab6f37249f2a43e843d8e5b4826dc7e3fd715
- Bundle-SHA256: `spec.d/parse-statement.md` 39dd6dbef9c32185e27ee52f0fed9d0599500d5e9f29004de77246a683e13723
- Bundle-SHA256: `spec.d/classify-failure.md` 91436ef993b7384c651cf039409796d4475f9fbcbf351611e0f900c139fa25e4
- Bundle-SHA256: `spec.d/check-forms.md` ff75fbfe2f2a9c4315db379be1467b80dbc4dba3ceb261b5e02ca497711cdca8
- Bundle-SHA256: `spec.d/syntax-messages.md` 2b41ae0f5898efd3cf4a30527de7a161fac56e1f6803fd7e4ac45c25ec15dbed
- Slicer-Spec: spec:c200af55518fdfe36de34be5a2dfdcc822a16e31410c131bbd8390a6d7897c0f (from `pcd-slice version`)
- Preamble-Line: source-sha256=646f63f396b127558567d5d1585201feb780a75f3637006b248a919068fa5e65 hints-sha256=007f36ae8d4ca741f0c845c9ccd19f33ce5d9fb2e811666111a4b38a3bb7c318
- Manifest-SHA256: `spec.d/MANIFEST.tsv` fb1d273d7914a0543aa89d3a55026f7c0f6407b31e3a336272d5701c4cbbca6b
- Skill-SHA256: pcd-translate/SKILL.md 27b6947e8c205dba713156978a09d346d3b8d44013cb0ed02e5e291b81c2fd9e
- Skill-Manifest-SHA256: 71026a4e6a4154d27a2319176dd619b70d655ac92e85e25682768786c21378cf
- Toolchain: pcd-slice 0.1.1 cli (`check` was run at the start and again at the end of the session; both runs were clean)
- Toolchain: pcd-lint 0.4.0 cli (`scripts/check-tools.sh` confirmed that it is present and acceptable; it was not run in this session)
- Build-Tools: lemongrass 0.1.1, re2c 4.6, go 1.27.4 (GOTOOLCHAIN=local; go.mod declares `go 1.24`)
- Guard-Override: none

## Tests-First-Compliance

yes. All seven files in `independent_tests/claude-opus-5-5/` were written
before any implementation source. Before `types.go`, the first
implementation file, was written, the structural guard checked the tree:
7 test files and 0 implementation `.go` files.

## Continuity-Check

not applicable — no test-author input. This is a single-LLM run.

## Resolution

- Template: `library.template.md` v0.1.0. Template-For = library. The
  checks of BEHAVIOR resolve passed: no forbidden key is set, and no
  curl install is used.
- Target language: Go. The language comes from the decisions hints
  (`Language: Go`), because the template has no default language. No
  preset layer overrides it.
- Module identity: `github.com/mge1512/aql/go/aql`, package `aql`. The
  source is the language hints file (source 2). The spec META has no
  `Module:` field (source 1), and no earlier manifest was used (source 3,
  because this is a clean regeneration). The identity is the same in
  `go.mod`, `README.md`, `libaql.spec` (`goipath`) and `debian/control`
  (`XS-Go-Import-Path`).
- Delivery mode: filesystem. The files are written into
  `go/aql/` of the repository. Nothing is committed: the branch is
  `main`, and the deletions of the earlier translation are still
  unstaged in the worktree. The maintainer commits.
- Resume logic: not used. This was a fresh run.
- MILESTONE: none in the bundles. The full specification was translated.

## Deliverables and file mapping

| Deliverable | Files |
|---|---|
| source | `types.go` (public types), `tokenize.go`, `parse_statement.go`, `classify_failure.go`, `check_forms.go`, `syntax_messages.go` (one file per BEHAVIOR); `go.mod`; `VERSION` |
| front end (hints §2) | `tokens.re` (definitions block, byte for byte), `lexer.re` → `lexer.go` (re2c), `grammar.y` → `grammar.go` (lemongrass), `check-spec.sh` (hints §8 as it stands) |
| build | `Makefile`: the lines of hints §3, plus `SPEC_SHA256`, `VERSION`, `doc` and `dist` |
| api-docs | Go doc comments; `make doc` runs `go doc -all .` |
| docs | `README.md` |
| license | `LICENSE` (SPDX MIT and the authoritative URLs, not the full text) |
| RPM | `libaql.spec` (`# pcd-spec-sha256:` comment) → package `golang-github-mge1512-aql-devel` |
| DEB | `debian/control` (`X-PCD-Spec-SHA256:`), `debian/changelog`, `debian/rules`, `debian/copyright` (DEP-5) → package `golang-github-mge1512-aql-dev` |
| tests | `independent_tests/claude-opus-5-5/*_test.go` |
| report | `TRANSLATION_REPORT.md` (this file) |

No other file was written. In particular there is no `go.sum`, no
`vendor/` directory, no `.gitignore` and no `go:generate` line. The
spec DELIVERABLES section has no COMPONENT entries (it is not in the
bundles).

## How the specification was applied

**STEPS order.**

- **parse-statement** follows steps 1a, 1b, 2, 3, then 4 to 9 in this
  order, inside `ParseStatement` and `readTokens`.
  - 1a is `utf8.ValidString`. The position comes from a walk with
    `utf8.DecodeRuneInString`.
  - 1b is `utf8.RuneCountInString`. No `[]rune` copy of the text is made
    before both checks pass.
  - Steps 4 to 7 look at the tokens before the parser runs.
  - Step 8 stops at the first refused token.
  - Step 9 runs check-forms before the Statement is built.
  - The second reading runs only when the strict reading failed and the
    text has an apostrophe between a letter or digit and a letter. If the
    second reading also fails, the result is the strict error.
- **tokenize** follows steps 1 to 4 in `tokenize()`.
  - re2c decides the row. The Go code acts only on the row it gets back.
  - Positions add `utf8.RuneCountInString(run)` after each run.
  - L02 is checked after each new token.
- **classify-failure**
  - Step 1: O is the token at which `%syntax_error` ran, or END.
  - Step 3: every "can come next" question is a trial with a new parser
    (`canComeNext`).
  - Step 4: the rows are tested in table order, in one `switch` per
    table.
- **check-forms**: all findings are collected. The result is the finding
  with the lowest token index, and on a tie the lowest row number.
- **syntax-messages**: the placeholders are expanded in one pass.
  - The MaxEcho cut and the rule that replaces the following period are
    applied on the output stream.
  - Capital letters change only a to z.
  - Each hint starts with a space.

**MECHANISM annotations.**

- parse-statement step 8: lemongrass builds the parser from `grammar.y`
  and reports no conflict (exit 0, 94 rules).
- classify-failure step 3: the answer always comes from a trial with the
  generated parser. No table of the parser is read by hand.

**INTERFACES / test doubles.** There is one interface, `Aql`, with the
method `ParseStatement`. The specification declares no test double, so
none was made.

**TYPE-BINDINGS / GENERATED-FILE-BINDINGS.** The template has neither
section. The logical types were mapped as follows:

- Sum types are Go interfaces with marker methods: `Statement`, `Value`,
  `Operand`, `SelectItem`, `Condition` and `SortKey`.
- "X or none" is a pointer (`*Word`, `*string`, `*Join`, `*uint32`) or a
  nil interface (`Where`, `Having`).
- Lists are slices, and an absent list is a nil slice.
- `Number` is a string type that keeps the run as written.
- `u32` is `uint32`.
- `set of StatementKind` is `[]StatementKind`, as the hints say.
- `Token` and `TokenKind` are internal (`token`, the parser token
  numbers), because no method of the interface exposes them.

**Constraint fields.** Every BEHAVIOR is `Constraint: required`, so
nothing is supported-only or forbidden.

**TOOLCHAIN-CONSTRAINTS.**

- The parser is generated by lemongrass and the tokenizer by re2c, and
  each needs only the standard library. There is no hand-written scanner
  or parser, and no `regexp`.
- `check-spec.sh`, the spec-parity check, runs in every `make build`.
  - In this session it was also run against a copy with one changed rule.
    It found the difference: the copy failed with exit 1.
- `check-generated` compares `grammar.go` and `lexer.go` byte for byte
  with fresh tool output, and it passed.

## Public API Surface

Module `github.com/mge1512/aql/go/aql`, package `aql`:

```
const MaxStatementLength = 65536
const MaxTokens = 1000
const MaxNesting = 16
const MaxPatternLength = 200
const MaxEcho = 40
const ExcerptLength = 24

func ParseStatement(text string, allowedKinds []StatementKind, guide Guide) (Statement, *AqlError)
func ReadSet() []StatementKind
func WriteSet() []StatementKind

type StatementKind string
const KindSelect, KindDescribe, KindInsert, KindUpdate, KindDelete StatementKind  // "select" "describe" "insert" "update" "delete"
type Guide struct { Entities []string; Example string }
type ErrorKind string
const ErrorSyntax ErrorKind = "syntax"
type AqlError struct { Kind ErrorKind; Message string }
func (e *AqlError) Error() string

type Word string
type Value interface{ /* Text | Number | Boolean | Null */ }
type Text string
type Number string
type Boolean bool
type Null struct{}
type AggregateFunction string
const FuncCount, FuncSum, FuncAvg, FuncMin, FuncMax AggregateFunction  // "count" "sum" "avg" "min" "max"
type Aggregate struct { Function AggregateFunction; Argument *Word; Distinct bool }
type Operand interface{ /* Word | Aggregate */ }
type SelectItem interface{ /* Star | QualifiedStar | OperandItem */ }
type Star struct{}
type QualifiedStar struct { Qualifier Word }
type OperandItem struct { Operand Operand; Label *string }
type Operator string
const OpEq, OpNe, OpLt, OpLe, OpGt, OpGe, OpContains, OpLike, OpMatch Operator  // "=" "!=" "<" "<=" ">" ">=" "contains" "like" "match"
type Condition interface{ /* Comparison | NullTest | InList | InQuery | AllOf | AnyOf | Negation */ }
type Comparison struct { Operand Operand; Operator Operator; Value Value }
type NullTest struct { Operand Operand; Negated bool }
type InList struct { Operand Operand; Values []Value }
type InQuery struct { Operand Operand; Query ReadStatement }
type AllOf struct { Members []Condition }
type AnyOf struct { Members []Condition }
type Negation struct { Member Condition }
type Source struct { Entity Word; Alias *Word }
type Join struct { Source Source; Left Word; Right Word }
type QuotedLabel struct { Label Text }
type SortKey interface{ /* Word | Aggregate | QuotedLabel */ }
type OrderKey struct { Key SortKey; Descending bool }
type Statement interface{ /* ReadStatement | DescribeStatement | InsertStatement | UpdateStatement | DeleteStatement */ }
type ReadStatement struct { Items []SelectItem; Distinct bool; Source Source; Join *Join; Where Condition; GroupBy []Word; Having Condition; OrderBy []OrderKey; Limit *uint32 }
type DescribeStatement struct { Entity *Word }
type Assignment struct { Field Word; Value Value }
type InsertStatement struct { Entity Word; Columns []Word; Values []Value }
type UpdateStatement struct { Entity Word; Assignments []Assignment; Guards []Assignment }
type DeleteStatement struct { Entity Word; Guards []Assignment }
```

The marker methods (`isValue`, `isStatement`, and so on) are not
exported. A continuity note: this run did not read the earlier
translation from Version 0.6.0, so no comparison with its surface was
made. A reviewer who diffs the two surfaces must treat every difference
as an interface change.

## Specification ambiguities encountered

Each item names its bundle and the text that was ambiguous. Each one is
input for the pcd-spec change mode.

1. **parse-statement, step 3 / syntax-messages, `<apostrophe hint>`:
   "a letter or digit and a letter, in the classes of tokenize".**
   - Outside the tokenizer, the Go code checks these classes with
     `unicode.L` from the Go standard library. The re2c tokenizer uses the
     tables of re2c 4.6 (Unicode 17.0.0).
   - For a letter that is new in Unicode 17 and missing from the tables of
     the Go toolchain, the lenient row could fit while step 3 never
     starts the second reading.
   - Proposed hints text: "The check of step 3 and the apostrophe hint use
     the Unicode tables of Go; their Unicode version may differ from the
     one of re2c." Another option is to name a third re2c function for
     this check.
2. **syntax-messages, `<where>`: "without white space at their two
   ends".** The bundle does not define the white space for this rule. I
   used the class `space` of tokenize. Proposed spec text: "white space as
   the class space of tokenize".
3. **syntax-messages, step 2: "When a period of the message stands
   directly after such a placeholder".**
   - In R18 and in X13, `<field>` ends the `<what>` or `<problem>` text.
     The period that follows is then part of the surrounding message
     (`<expected>.`), not of the row text.
   - I applied the rule to the final message text, so the three periods
     also take the place of that period.
   - Proposed spec text: "…directly after such a placeholder in the
     final message, also across `<expected>` and `<problem>`…".
4. **parse-statement, steps 5a and 7: "A WORD that is directly followed
   by LPAREN".** I read this as the next token, so white space between the
   two tokens is allowed (`COUNT (*)`). The bundle could also mean the
   next character. Proposed spec text: "…followed by an LPAREN as the next
   token".
5. **classify-failure, R29 and X19 (every other case).** I found no read
   statement that reaches R29: every failing place I tried matched a row
   from R16 to R28. So R29 has no test, but X19 has one. This is an
   observation, not a defect.
6. **Absent values.** "label: string or none" is a separate case from an
   empty label (`AS ''`). Pointers are used for that reason. The spec
   could say that an empty text after AS is a label.
7. **PUBLIC-API-SURFACE (template) and Go naming.** The interface lists
   only `ParseStatement`. The exported names of the TYPES are a choice of
   this translation (`Kind*`, `Op*`, `Func*`, `ErrorSyntax`). A later
   translation at the same Version must keep them.

## Rules that could not be implemented exactly as written

- **Spec hash in every artifact.** Two files cannot carry the head
  comment:
  - `tokens.re`: the hints say to copy it byte for byte, and
    `check-spec.sh` compares it with `cmp`.
  - `check-spec.sh`: the hints say to write it "as it stands".
  The prompt's hash invariant and the hints conflict here, and the hints
  were followed. Proposed hints text: "tokens.re and check-spec.sh carry
  no head comment; the hash is carried by lexer.re, which includes
  tokens.re."
- **The generated files.** `lexer.go` and `grammar.go` have the hash
  comment, because lexer.re and grammar.y carry it. The comment is not on
  the first line: the first line is the tool's "Code generated" line.
- **DEB layout.** The hints put `debian/` in `go/aql/`, and its `rules`
  work from the top of the dist tarball. `dpkg-buildpackage` expects
  `debian/` at the root of the source tree, so the packager must copy
  `go/aql/debian/` to the root of the unpacked tarball. Proposed hints
  text that states this step, or a `dist` target that adds `debian/` at
  the top.
- **Package names and install path.** The template and the hints do not
  name them. I chose these:
  - RPM `golang-github-mge1512-aql-devel`; DEB
    `golang-github-mge1512-aql-dev`.
  - Install path `/usr/share/gocode/src/<import path>`.
  The maintainer should confirm them against the conventions of the
  build service.

## Compile gate

`make build && make test` from a clean checkout passed. The checkout was
the `make dist` tarball, unpacked in a scratch directory and removed
afterwards.

- `check-tools`: lemongrass 0.1.1 and re2c 4.6 matched the pins.
- `check-generated`: `grammar.go` and `lexer.go` are byte-identical to
  fresh tool output.
- `check-spec`: "the token table and the grammar are those of the
  specification".
- `go build ./...` and `go test ./...` passed.
- `go vet ./...` is clean.
- `gofmt -l` lists only the two generated files, which hints say are
  never formatted.
- No EXAMPLE has a byte-exact golden file. The messages are compared as
  whole strings, so every message comparison is byte-exact.

## Test results — translator suite

`go test -count=1 -v ./independent_tests/...`: 62 top-level tests passed,
with 117 subtests. 0 failed and 0 were skipped. No test uses a live
service, the filesystem or the network.

| File | Tests (all PASS) |
|---|---|
| tokenize_test.go | TestTextsWithQuotesInside, TestKeywordsInSmallLetters, TestNumbersAndADateWithoutQuotes, TestStatementAboveTheTokenLimit, TestTokenLimitBoundary, TestTextThatIsNotClosed, TestDoubleQuotedTextThatIsNotClosed, TestCharacterWithoutARow, TestCharacterWithoutARowAfterWideCharacters, TestNumberFollowedByLetters, TestDateFollowedByLetters, TestKeywordOnlyWithLettersAToZ, TestWhiteSpaceAndEscapes, TestNumberKeepsEveryDigit, TestLettersAndSpacesOfOtherScripts, TestLineBreakInsideText |
| parse_statement_test.go | TestReadStatementWithEveryClause, TestSelectIsImplied, TestJoinOfTwoEntities, TestSubqueryAfterIn, TestMatchCondition, TestBetweenAndNullAreRewritten, TestNotBeforeInAndBeforeACondition, TestParenthesesKeepTheirGroup, TestAggregatesWithDistinctAndLabel, TestWriteStatements, TestDescribeStatements, TestSecondReadingTakesTheApostrophe, TestStrictReadingIsKept, TestStatementAtTheTokenLimit, TestStatementAboveTheLengthLimit, TestLengthLimitBoundary, TestTextThatIsNotValid, TestTextThatIsNotValidComesFirst, TestStatementWithoutAKind, TestWriteStatementWithTheReadSet, TestReadStatementWithTheWriteSet, TestUnknownFunction, TestSecondReadingFailsToo, TestNestingAboveTheLimit, TestNestingLimitBoundary, TestGroupByAndInListWithNull, TestLabels, TestKindFromAWordWithParenthesis |
| classify_failure_test.go | TestClassifyFailureReadTable (35 subtests), TestClassifyFailureDescribeTable (4), TestClassifyFailureWriteTable (23) |
| check_forms_test.go | TestCheckFormsRead (23 subtests), TestCheckFormsBoundaries, TestCheckFormsWrite (18 subtests), TestWriteGuards |
| syntax_messages_test.go | TestSyntaxMessagesRead (12 subtests), TestSyntaxMessagesWrite (2), TestMessagesFollowTheGuide, TestNoMessageRepeatsMoreThanMaxEcho |
| invariants_test.go | TestStatementOrErrorForEveryText (4000 generated texts × 2 sets, determinism), TestConcurrentCallsAgree, TestTextAfterACompleteStatement, TestExamplesOfMessagesAreAccepted, TestFailingTokenDoesNotDependOnLaterTokens, TestReadSetAndWriteSet, TestLimits |

Mutation check: I disabled the period-replacing cut rule for a moment.
Two subtests then failed (`long_function_name_is_cut` and
`field_is_cut_before_a_period`), so the suite catches that change. The
change was reverted, and the suite passes again.

## Test results — test-author suite

not applicable — no test-author input.

## Test Refinements

Each edit was made before the first test run, while the fixtures were
checked by hand against the bundles, except the last two rows.

| Test | Result before | Action | Rationale |
|---|---|---|---|
| TestTokenLimitBoundary | not run | test edited | I miscounted the tokens of the fixture. With 496 values the statement has exactly MaxTokens tokens (tokenize step 4); the fixture with `;` has 1001 tokens |
| TestWhiteSpaceAndEscapes | not run | test edited | `a=1AND` is the row bad_num (tokenize, rows table and step 3c), not a NUMBER followed by AND; the accepted fixture now has a space |
| TestClassifyFailureReadTable/R18, R29 | not run | test edited | The position of `p.b` was miscounted (48, not 46). The planned R29 fixture actually matches R28 (WORD can come next, classify-failure read table), so it was renamed R28_after_the_equals_of_on |
| TestClassifyFailureWriteTable/X08_update, X17, X19 | not run | test edited | The excerpt is cut at ExcerptLength = 24 characters (syntax-messages `<where>`). `INSERT INTO tickets ()` matches X17, not X19; a new X19 fixture uses `IS` followed by a text |
| TestTextAfterACompleteStatement | not run | test edited | The tail ` x` is a valid alias or DESCRIBE entity (grammar: `source ::= WORD WORD`, `describe ::= DESCRIBE WORD`), so it was removed from the tails |
| invariants_test.go, parse_statement_test.go | passed | test edited | `gofmt -w` only: comment alignment. A doc comment with `''` was reworded, because gofmt turned it into a typographic quote. No assertion changed |
| all others | passed | none | — |

## Per-EXAMPLE confidence

Every EXAMPLE has a named test that passes without a live service, and
Tests-First-Compliance is yes. The prompt's own definitions conflict on
this case. "High" says "and, if present, the test-author suite", so High
does not need a test-author suite. "Medium" lists "test-author tests are
absent". This run had no test-author, so I used the more conservative
reading, **Medium**, for all EXAMPLES.

| EXAMPLE | Confidence | Verification method | Unverified claims |
|---|---|---|---|
| texts_with_quotes_inside | Medium | TestTextsWithQuotesInside | none |
| keywords_in_small_letters | Medium | TestKeywordsInSmallLetters | none |
| numbers_and_a_date_without_quotes | Medium | TestNumbersAndADateWithoutQuotes | none |
| statement_above_the_token_limit | Medium | TestStatementAboveTheTokenLimit | none |
| text_that_is_not_closed | Medium | TestTextThatIsNotClosed | none |
| character_without_a_row | Medium | TestCharacterWithoutARow | none |
| number_followed_by_letters | Medium | TestNumberFollowedByLetters | none |
| read_statement_with_every_clause | Medium | TestReadStatementWithEveryClause | none |
| select_is_implied | Medium | TestSelectIsImplied | none |
| join_of_two_entities | Medium | TestJoinOfTwoEntities | none |
| subquery_after_in | Medium | TestSubqueryAfterIn | none |
| match_condition | Medium | TestMatchCondition | none |
| between_and_null_are_rewritten | Medium | TestBetweenAndNullAreRewritten | none |
| not_before_in_and_before_a_condition | Medium | TestNotBeforeInAndBeforeACondition | none |
| parentheses_keep_their_group | Medium | TestParenthesesKeepTheirGroup | none |
| aggregates_with_distinct_and_label | Medium | TestAggregatesWithDistinctAndLabel | none |
| write_statements | Medium | TestWriteStatements | none |
| describe_statements | Medium | TestDescribeStatements | none |
| second_reading_takes_the_apostrophe | Medium | TestSecondReadingTakesTheApostrophe | none |
| strict_reading_is_kept | Medium | TestStrictReadingIsKept | "no second reading is made" is shown only through the result, because the reading order is not visible from outside |
| statement_at_the_token_limit | Medium | TestStatementAtTheTokenLimit | none |
| statement_above_the_length_limit | Medium | TestStatementAboveTheLengthLimit | none |
| text_that_is_not_valid | Medium | TestTextThatIsNotValid | none |
| statement_without_a_kind | Medium | TestStatementWithoutAKind | none |
| write_statement_with_the_read_set | Medium | TestWriteStatementWithTheReadSet | none |
| read_statement_with_the_write_set | Medium | TestReadStatementWithTheWriteSet | none |
| unknown_function | Medium | TestUnknownFunction | none |
| second_reading_fails_too | Medium | TestSecondReadingFailsToo | none |
| nesting_above_the_limit | Medium | TestNestingAboveTheLimit | none |
| from_is_missing | Medium | TestClassifyFailureReadTable/from_is_missing | none |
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
| like_pattern_above_the_limit | Medium | TestCheckFormsRead/like_pattern_above_the_limit | none |
| aggregate_in_where | Medium | TestCheckFormsRead/aggregate_in_where | none |
| subquery_inside_a_subquery | Medium | TestCheckFormsRead/subquery_inside_a_subquery | none |
| subquery_with_two_items | Medium | TestCheckFormsRead/subquery_with_two_items | none |
| star_inside_sum | Medium | TestCheckFormsRead/star_inside_sum | none |
| limit_that_is_not_whole | Medium | TestCheckFormsRead/limit_that_is_not_whole | none |
| number_is_read_as_written | Medium | TestCheckFormsRead/number_is_read_as_written | none |
| count_of_a_number_is_read_as_written | Medium | TestCheckFormsRead/count_of_a_number_is_read_as_written | none |
| null_after_an_ordering_operator | Medium | TestCheckFormsRead/null_after_an_ordering_operator | none |
| null_as_a_written_value | Medium | TestCheckFormsWrite/null_as_a_written_value | none |
| columns_and_values_differ | Medium | TestCheckFormsWrite/columns_and_values_differ | none |
| or_in_the_where_of_a_write_statement | Medium | TestCheckFormsWrite/or_in_the_where_of_a_write_statement | none |
| other_comparison_in_a_guard | Medium | TestCheckFormsWrite/other_comparison_in_a_guard | none |
| long_word_is_cut | Medium | TestSyntaxMessagesRead/long_word_is_cut | none |
| long_function_name_is_cut | Medium | TestSyntaxMessagesRead/long_function_name_is_cut | none |
| function_name_with_another_letter | Medium | TestSyntaxMessagesRead/function_name_with_another_letter | none |
| apostrophe_hint_in_a_message | Medium | TestSyntaxMessagesWrite/apostrophe_hint_in_a_message | none |

Some INVARIANTS are tagged `[implementation]`. Each is verified by the
build, not by a Go test:

- No conflict in the grammar: the lemongrass exit status, which the
  `generate` and `check-generated` targets use.
- The patterns and rules match the specification: `check-spec`.
- There is no hand-written scanner or parser: code review. There is no
  `regexp` import, and the only callers of `lexStrict`, `lexLenient` and
  `aqlParse` are `tokenize` and `runParser`/`canComeNext`.
- "Step 1 keeps no copy": code review. The two checks call only
  `utf8.ValidString` and `utf8.RuneCountInString`, and the S21 and L01
  messages are built without the statement text.

The POSTCONDITION "no method reads or writes a file, makes a network call
or reads an environment variable" is verified by code review. The package
imports only `strconv`, `strings`, `unicode` and `unicode/utf8`, and the
generated files import nothing.

## Closing guard

At the end of the session `pcd-slice check` was run again on the same
specification and hints. The result was "clean", exit 0, so the sources
did not move during the session and no artifact is suspect.
