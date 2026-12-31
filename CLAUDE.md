# ltr8-internet-go - the network identifiers

A Go package, `internet`, that reads IP addresses and networks, EUI-48 and EUI-64, host names by
IDNA2008 and Punycode, hosts and ports, mailboxes, URI and IRI references, and URI Templates,
strictly, and holds a read to options and to a length.

`scan.go`, `addr.go`, `punycode.go`, `idna.go`, `hostname.go`, `hostport.go`, `mailbox.go`,
`reference.go` and `template.go` each read one family and answer a reason and an index, with no
allocation on the way. `format.go` holds what every format shares, and `address.go`, `network.go`,
`eui.go`, `hostformat.go`, `hostport.go`, `mailbox.go`, `reference.go` and `template.go` the
formats of addresses, networks, EUIs, host names, hosts, hosts and ports, mailboxes, references and
templates, each made of options and reading and writing one type. `reads.go` holds the reads of
every format, of one pattern: fifteen, and ten of a template, which reads no octets. `errors.go`
holds the refusals and `text.go` the text and JSON forms. `README.md` is the account a consumer
reads.

This repository is the Go port of the ltr8-internet project, one library in several languages,
managed from its hub, `../ltr8-internet`
([ltr8-io/ltr8-internet](https://github.com/ltr8-io/ltr8-internet)). The hub holds the issues for
every port, `conformance/` (the suite), `docs/surface.md`, `docs/differences.md` and
`docs/releasing.md`.

Five rules are the project's:

- **No port is the reference.** Where two ports differ is settled by the RFCs, never by what another
  port answers.
- **The value's type is the host's, where it has one**: `net/netip.Addr` and `net/netip.Prefix`.
  The package defines a type where the host has none that holds the value exactly.
- **A read refuses with a typed error** that carries a stable reason and an index, or the option
  broken.
- **A change starts from an issue at the hub**, which a commit and a pull request name as
  `Refs ltr8-io/ltr8-internet#N`. No issue is opened here, and no pull request is taken from outside
  the project.
- **The `MAJOR.MINOR` is the project's**, the same in every port, and the patch is this port's own.
  No file of the build holds this module's version: a Go module's version is its tag, and the
  owner agrees one first.

## The dependencies

The package depends on ltr8-unicode-units-go (the module `ltr8.io/unicode-units`, `v1.0.1`,
released) for the length of a text in code points, each ill-formed subpart of UTF-8 as one: the
limits of a reference, a template and a mailbox, Punycode's 256 and a label's characters. A limit
of a standard stays in octets and is Go's own `len`: a label's 63, a name's 253 and a local part's
64. It depends also on ltr8-unicode-identifier-go (the module `ltr8.io/unicode-identifier`), for
    Bidi_Class, Joining_Type, Script, Virama, NFKC_Casefold, Default_Ignorable and White_Space. It
    carries no Unicode table of its own and never imports `golang.org/x/text`: the library does, for
    normalization, and this package reaches it only through that library. `go.mod` requires the
    library at `v1.1.0`, released, and no `replace` stands in for it. CI fetches both modules of the
    family as a user's build does, through the proxy and the checksum database.

## Build

**This list is the CI job, in order** (`.github/workflows/ci.yml`).

```bash
./scripts/fetch-references.sh      # the hub's suite and its tools, at the pinned commit
test -z "$(gofmt -l .)"
go mod tidy -diff
go vet ./...
go test ./...
go test -race -run 'TestShared' .
go test -run '^$' -fuzz FuzzRead -fuzztime 30s -fuzzminimizetime 10x .
GOARCH=386 go test ./...           # where an int has 32 bits; it runs on x86 alone
```

CI runs the job on Go 1.26.0, named `Go 1.26`, and on the newest 1.27, named `Go 1.27`.
`GOTOOLCHAIN=go1.26.0 go test ./...` runs another Go than the one installed. The suite is pinned by
its commit in `scripts/fetch-references.sh`, which writes it to the checkout's `PIN`. **A suite that
is not fetched fails the tests**, and is never skipped. The reader's plants run the hub's own tool
on `python3`, or on the Python that `LTR8_HUB_TOOLS_PYTHON` names, of 3.13 or later; a tool that
fails fails the test. `LTR8_HUB_INTERNET` names another checkout of the hub. `LTR8_COST=1 go test
-run 'TestCostReport|TestNoTextIsDearer' -v` searches for the dearest texts. A text that the fuzzing
finds at fault is written to `testdata/fuzz/`, and is committed with the fix.

## A change

All work goes through a pull request: a branch off `main`, and nothing committed to `main`
directly. A pull request of code is assessed by an agent that did not write it. The manager merges
it. Before a pull request, run the CI job on both Gos and count the cases the suite's reader ran and
skipped. A rule that an invariant names is broken in a copy, in a directory named for this port,
and its test is seen to fail. A change to the surface is a change to the hub's `docs/surface.md`.

A commit ends with `Refs ltr8-io/ltr8-internet#N`, then the co-author line. CI is matched to the
head commit: `gh run list --commit "$(git rev-parse HEAD)"`.

## Releasing

A release waits for the owner's word. **A tag `vX.Y.Z` is the release.** No tag is made here before
that word. A Go port is tagged with a minor or major version only when every port of the project is
ready, and with a patch when it is ready itself.

1. **ltr8-unicode-identifier-go is tagged first.** This module requires it, and a version of this
   one is released only after the version of that one it requires: the change before the tag
   requires that version of `ltr8.io/unicode-identifier`, with `go mod tidy`.
2. **The change before the tag** (`release/X.Y.Z`) gives the changelog's section its version and
   day, and takes from the README that nothing is released, with the `go get ltr8.io/internet` line
   in its place. No other file of the build changes. What is wrong in it cannot be mended after the
   tag, the day among it.
3. **CI is green for its merge commit on `main`**, matched by SHA:
   `gh run list --commit "$(git rev-parse HEAD)"`. That commit is the one tagged.
4. **The owner tags it `vX.Y.Z` and pushes the tag**, on the owner's word. A tag is public and
   lasting the moment it is pushed, and is never moved or used again. There is no `release.yml`:
   a workflow on the tag comes too late to refuse it.
5. **After the tag, the proxy is asked once**, which lists the version and brings it to
   pkg.go.dev: `GOPROXY=proxy.golang.org go list -m ltr8.io/internet@vX.Y.Z`.
6. **A bad version is retracted**, never removed: a `retract` in the `go.mod` of a later version.

`docs/port-setup.md` of ltr8-io-standards, under Go, Release, lists the rest.

## Conventions

- Go 1.26.0, and the two dependencies. No `unsafe` but in `guard_test.go` and the shared reader of
  `hubsuite/`, which knows a string by its memory, and no `reflect` outside the tests.
- **A comment says why, never what**, in the present tense. A doc comment of the public surface is
  the one place a comment says what.
- A behaviour is pinned by a test that asserts results exactly, and a message is compared whole.
- No test reads a clock: a rule that a read looks no further than a place is held by a text that
  faults where it is read.
- No literal control, BOM, NEL, LS or PS character in source or tests: an escape.
- Prose wraps at 100 columns, tables and URLs apart.
- The least is public: a function can be added after 1.0.0 and not removed.

## Invariants

Each is easy to break silently; the test that holds it is named.

- **Every case of the hub's suite runs and passes**, but the 123 of a lone surrogate
  (`TestTheSuitePasses`). The port declares that it lacks `lone_surrogates`, `NOT_UNICODE` and
  `CODE_POINT`: its text is bytes, and the 5 of the second and the 4 of the third fall within the
  123, which are counted once. It has `octets`, and runs those 1,543. The suite is asked by the
  reader of case format version 3 in `hubsuite/`, of package `hubsuite_test`, of tests alone, whose
  shared files are copied byte for byte from ltr8-io/ltr8-datetime-go at `440755d`. Its
  `adapter_test.go` is the one file of it that names this library: it states the library as the
  reader asks it, and the figures of the run at the pin, each entry point's questions exactly.
  Every other file of `hubsuite/` is the same in every Go port of the family, and names no library
  (`TestTheSharedFilesNameNoLibrary`). Each case is asked of every read in each of its forms, a
  string, a range of one among octets of no UTF-8 and among characters the format reads, and octets
  whole, among others, with room past them and cut at their end; of the format of its options, of
  the standard one where it has none, of one made with the reader's caller refusals, and of one
  with each of them alone; of `AppendString`; and an accepted value of every write, into a
  destination with room and into a full one, and of each write that is a function: `NetworkText`,
  `EncodePunycode` and `URITemplate.ExpandMap`. A `*HostPortSyntaxError` holds the host's
  `*HostSyntaxError` inside it, as the adapter states. The line states every figure
  (`TestTheLineStatesEveryFigure`). The figures are those a count of the case files makes
  (`TestTheFiguresAreCountedFromTheCases`), and a run is held to them exactly
  (`TestTheFiguresOfTheAdapterAreHeld`). The suite is at its pin, and a checkout at another commit
  or of none is a fault, never a skip; a git checkout is held by its HEAD and its status
  (`TestACheckoutAtAnotherCommitOrNoneIsAFault`, `TestAGitCheckoutIsHeldByItsCommitAndItsStatus`,
  `TestTheEnvironmentNamesACheckoutHeldToThePin`, `TestTheScriptFetchesThePin`,
  `TestNoTestIsSkipped`). The shared `TestMain` refuses a `-run` or a `-skip` that leaves out
  `TestTheSuitePasses`, and `-short`, so that one test is run beside it, as
  `go test -run 'TestTheSuitePasses|TestName' ./hubsuite/`
  (`TestASelectionThatLeavesOutTheSuiteIsRefused`). An allowed difference is judged both ways
  (`TestAnAllowedDifferenceIsJudgedBothWays`). `AddrText`, the plain write of an address, and
  `MarshalText`, the value's own text, take no option: of a case of options each is held to the
  standard format's write of the value and its read of the text back.
- **The reader fails what is wrong.** Each plant of the hub's own tool, of an answer, of a layout
  and of a write, fails it by the hold its note names (`TestEachPlantOfTheHubFailsByItsHold`), and
  so does each table of the README it reads, planted (`TestEachTableOfTheReadmeIsHeldBothWays`).
  Each entry point planted wrong, or left out, fails its case, and so does the library's refusal in
  place of the reader's caller refusal (`TestEachEntryPlantedWrongFails`,
  `TestEachEntryLeftOutFails`, `TestALibraryRefusalInPlaceOfACallersFails`). The reader's own tests
  ask a made-up library of `hubsuite/madeup_test.go` through a made-up hub, and plant a fault of
  each hold in it: an answer, a refusal held whole, nothing of the input in a refusal of a read or a
  write, a caller's refusal handed what the shape names, a spelling out of bounds and its read back,
  ranges and octets as Go has them, checks that agree, and a difference
  (`TestTheMadeUpSuitePasses`, `TestEachFaultOfTheLibraryFailsByItsHold`,
  `TestEveryPlantIsOfTheLibrary`, `TestAWritersReasonGivenAsALimitIsHeldByName`,
  `TestTheEntriesOfTheMadeUpLibraryAreHeld`, `TestTheMadeUpFiguresAreCountedFromTheCases`,
  `TestEachTableOfTheMadeUpReadmeIsHeldBothWays`, `TestTheListingIsHeldToTheReadmeBothWays`,
  `TestAMadeUpCheckoutAtAnotherCommitIsAFault`, `TestAMadeUpDifferenceIsHeldBothWays`,
  `TestEachExportIsAskedOrSetAside`, `TestWhatIsNotHeldIsListed`,
  `TestARefusalOfAnotherPackageIsAFault`, `TestTheSurroundingsOfARangeAreHeld`,
  `TestAQuestionTheShapeDoesNotAskIsAFault`, `TestEachArgumentTheShapeNamesIsHanded`,
  `TestAWriteThatIsAFunctionIsNamedForIt`, `TestARefusalThatWrapsIsHeldToWhatTheAdapterStates`,
  `TestACaseSkippedByTwoDeclarationsIsCountedOnce`,
  `TestAnAnswerPlantedOnASkippedCaseIsPlantedAgain`, `TestTheFormsOfAReadAreHeld`,
  `TestABoundHandedIsHeldThoughTheAdapterReadsItNot`, `TestTheFigureOfAnOptionIsHeld`,
  `TestContinuesAreHeldToCharactersTheFormatReads`, `TestAWriteWithNoSpellingIsListed`,
  `TestAFigureOfNoNameAskedIsAFault`, `TestOctetsAreCountedByMaximalSubparts`,
  `TestThePartsHiddenAreHeldOfAReadThatIsAFunction`, `TestAStringOfBase16IsReadAsOctets`,
  `TestAWriteThatIsAFunctionAnswersAText`, `TestTheProseOfTheLengthsIsHeldOfMaxLengthAlone`,
  `TestTheCountedFiguresHoldEachName`, `TestEachPartOfARefusalAndAValueIsHeld`,
  `TestALengthRowWithAnOptionHoldsTheCasesThatSetIt`,
  `TestALimitOfTwoEndsHoldsATextToTheEndItBreaks`, `TestTwoMapsOfJSONAreTheSameOnlyByEveryKey`,
  `TestALengthOfNeitherEndIsBrokenByAnyOtherCount`,
  `TestThePartnerOfACaseIsOfItsFormatOptionsAndBound`, `TestTheRefusalACaseAsksIsOfItsKind`,
  `TestTheSmallRulesOfAPortsRefusal`, `TestTheWordsOfARefusalAreHeldInEachForm`,
  `TestATextIsAlteredOnlyPastTheIndex`, `TestACapabilityIsKnownByEachThatNamesIt`,
  `TestTheFigureOfABoundIsOfItsOptionAndItsRow`,
  `TestARefusalInsideAnotherIsOfTheLibraryToADepth`, `TestTheToolsNoteOfNoPlantIsNoPlant`,
  `TestAWriteDeclinesOnlyForTheCauseStated`,
  `TestAWriteThatIsAFunctionTakesTheFormatOnlyWhereItsFirstParameterDoes`,
  `TestTheNotesAreOneLineOfEachKind`, `TestAConstraintInForceByARuleIsStated`,
  `TestAMemberOfATypeOfSeveralFormatsIsStatedOnce`, `TestACaseAskedInNoRangeIsListed`,
  `TestAnAnswerIsComparedByItsType`, `TestOneTypeMayBeTheRefusalOfSeveralKinds`,
  `TestAFigureOfSeveralValuesIsHeldByEach`, `TestAFigureOfTheReadmeIsReadWithItsUnit`,
  `TestTheDigitBoundOfAWriteIsHeld`, `TestARunIsJudgedByMovingItAndByTheWordsOfOtherCases`,
  `TestARunOfTheTextAWriteWouldWriteIsListed`, `TestARunOfAnOctetsCaseIsMovedInTheOctets`,
  `TestAFormatOfNoHiddenPartsIsListed`, `TestAReadWhoseReceiverTakesNoCallerIsStated`,
  `TestAFormIsNamedByItsFunction`, `TestAVariadicFunctionIsCalled`,
  `TestARefusalOfOptionsAtAStepIsStated`, `TestAWritersReasonGivenAsASyntaxRefusalIsStated`,
  `TestTheCaseOfAPlantThatNamesAFaultMayFail`, `TestACopyKeepsTheModeOfEachFile`,
  `TestEachWritePlantOfTheHubFailsTheMadeUpReaderByItsHold`, `TestARowOfNoIndexIsNoPlantOfAnIndex`,
  `TestAnEntryUnderNoOptionIsHeldToTheStandardFormat`,
  `TestAnAccessorOfFieldsIsCountedAndASetAsideNamesATest`). Each check of the suite's files and of
  its README, and each statement of the adapter, planted wrong in the made-up hub, is found
  (`TestEachFaultOfTheMadeUpSuiteIsFound`, `TestEachStatementOfTheMadeUpAdapterIsHeld`).
- **A refusal is syntax, a constraint or a limit, and a family's kinds share an interface**
  (`TestRefusalsAreParserErrorsAndHaveBounds`, `TestPunycodeLimitIsALimitError`,
  `TestABoundOfZeroIsAFigure`).
- **A constraint error's `Bound` is the figure of the option broken**: a port, a prefix length, a
  level or a length, and -1 for a set, `Within`, `Excluding` and `Schemes`, and for the rule of the
  host bits. A caller's refusal of the same constraint, read and written, is handed the same
  figure, and no error holds the port, the prefix length or the level read, in a field or in its
  message (`TestEachConstraintsBoundIsTheOptionsFigure`, `TestASetsBoundIsNone`,
  `TestNoBoundsRefusalHoldsTheFigureReadFromTheText`).
- **The public surface is what the hub lists, documented, and has no dependency outside the
  family** (`TestThePublicSurface`, `TestNoDependencyOutsideTheFamily`).
- **Every code point has RFC 5892's derived property, and the contextual rules apply per
  occurrence** (`TestEveryCodePointHasItsDerivedProperty`,
  `TestContextRulesApplyPerOccurrence`), and each of RFC 5893's six Bidi rules has a label that
  breaks it (`TestEachBidiRule`).
- **Zero values are as documented, and a format's accessors answer its options**
  (`TestZeroValues`, `TestTheAccessorsAnswerTheOptions`).
- **No refusal shows the text, and the message of every kind of error is held whole**
  (`TestNoRefusalShowsTheText`, `TestMessages`, `TestEveryKindOfMessageIsHeldWhole`). A host and
  port unwraps to the host's refusal, and `HOST_TOO_LONG` to `NAME_TOO_LONG` (`TestHostPortUnwraps`,
  `TestHostTooLongUnwrapsToNameTooLong`).
- **The four options that narrow a read refuse as syntax**, each at its edges and in its place in
  the format's order: `RefuseIDN` after a label's size and before IDNA's rules, `RefuseNoPort` after
  the host, `RefuseRelative` before every component and `RefuseFragment` at the first `#`, and
  `HOST` under `RefuseIDN` unwraps to the host's `INTERNATIONALIZED_LABEL`
  (`TestRefuseIDNAtItsEdges`, `TestRefuseNoPortAtItsEdges`,
  `TestRefuseRelativeAndRefuseFragmentAtTheirEdges`). A write of a value under them refuses as the
  read of the text it would write, at the read's index into that text, the cause at its own
  (`TestTheWritesOfTheRefusingOptions`).
- **The kinds of the surface are types of their own**, and the errors are pointers that wrap
  nothing but a host and port's (`TestTheKindsOfTheSurface`). The options a format answers are
  copies, in order (`TestOptionsAreCopies`, `TestOptionsAreInOrderByAddressThenLength`).
- **An octet that is no UTF-8 is a character no format admits** (`TestOctetsThatAreNoUTF8`).
- **A text of two faults is refused for the first the reads find**: the literal of a host before
  what follows its `]`, and a second `::` before a group count (`TestTheFirstFaultOfATextOfTwo`).
  More of the same: `TestADotThenAtInADotAtomDomain`, `TestAnEmbeddedQuadAfterAHexLetter`,
  `TestAnIPvFutureNeedsADigit`, `TestTheTwoKindsOfArabicDigitsAreNotMixed`,
  `TestGereshAndGershayimFollowAHebrewLetter`, `TestAnOctetOfNoCharacterBeforeAMarkIsNotNFC`,
  and the index of a prefix on a list (`TestAPrefixOfACompositeIsRefusedAtTheName`,
  `TestEncodePunycodeTooLongHasNoIndex`).
- **A network is contained by another, and halved, as the hub's `docs/surface.md` states**
  (`TestNetworkContains`, `TestNetworkHalves`): the halves of the network's block with no host
  bit, the lower first, none at the full width, every length, in either family, and an
  IPv4-mapped network is of IPv6.
- **A value holds its own copy and no more than its text** (`TestValuesAreCopies`,
  `TestKeptValuesHoldNoLargerText`, `TestKeptValueSizes`, `TestAReadValueHoldsNoneOfTheText`), and
  an index counts from the start of the slice read (`TestIndexOfASlice`).
- **A read allocates only what it answers, and `Valid` nothing**
  (`TestNoReadAllocatesWhereItNeedNot`), but where the README's What allocates says otherwise, by
  the figures it states (`TestTheReadmesAllocationFigures`).
- **A length is judged before the text is parsed**, and before `UnmarshalText` copies it, and a text
  is counted once (`TestNoTextThatTheLengthRefusesIsRead`, `TestUnmarshalTextJudgesTheLengthFirst`).
  A format's quiet read and its check are held to it; a format's refusal of a length counts the
  text whole, once refused, to hold the count.
  A text of more than four octets for each code point of the maximum is not read at all, a text of
  at most the maximum is passed unread, and one between is read no further than the maximum
  (`TestAnOverlongTextIsReadNoFurtherThanItsMaximum`).
- **A length counts code points**, an ill-formed subpart of UTF-8 as one, at the limit, one under
  and one over, for characters of one to four octets and for the subparts `E2 82`, `F0 9F 98` and
  `BF` (`TestLengthsCountCodePoints`, `TestUnmarshalTextCountsCodePoints`,
  `TestPunycodeCountsCodePoints`, `TestALabelsCharactersAreCodePoints`). A local part stays 64
  octets (`TestALocalPartIsOctets`). A mailbox format's write counts the same, and a refusal of a
  length holds the count, of a character beyond U+FFFF as one (`TestMailboxWriteCountsCodePoints`,
  `TestALengthRefusalHoldsTheCount`), and a maximal subpart is one character wherever a character is
  read, as in the reserved hyphens (`TestTheReservedHyphensAreAtCharactersAndASubpartIsOne`). A
  length's message states the limit and no field holds it. A length's refusal holds `Constraint`,
  `Count` and `Bound`, in that order (`TestALengthRefusalsFieldsAreInOrder`).
- **Every path that refuses holds nothing of the text**, in no message, field, form that `fmt`
  or `encoding/json` shows, or cause (`TestEveryRefusalHoldsNothingOfTheText`).
- **A format and a template are shared between goroutines**, which read and write through one format
  at once (`TestShared`, `TestSharedFormatsOfAddresses`, `TestSharedFormatsOfHosts`,
  `TestSharedFormatsOfReferences`, run with `-race`).
- **A write trusts nothing it is handed**: the zero `Addr` and `Prefix`, an address with a zone, a
  prefix length past the width, an EUI of no width, the zero value of a host or a mailbox, a port
  past its range, a mailbox read under wider options, a text of no UTF-8, each refused as the README
  says, its destination as it was, and none panics (`TestAWriteTrustsNothingItIsHanded`,
  `TestAWriteOfAHostTrustsNothingItIsHanded`, `TestAWriteOfAReferenceTrustsNothingItIsHanded`).
  **Nothing of the caller's is kept or changed** by a read or a write
  (`TestNothingOfTheCallersIsKeptOrChanged`, `TestNothingOfTheCallersIsKeptByAHost`,
  `TestNothingOfTheCallersIsKeptByAReference`). **The checks do no refusal's work**: they allocate
  nothing, and answer true exactly where the read or the write succeeds, over generated texts of
  every form (`TestTheChecksDoNoRefusalsWork`, `TestTheChecksOfAHostDoNoRefusalsWork`,
  `TestTheChecksOfAReferenceDoNoRefusalsWork`), and a quiet read by a value function answers as its
  read (`TestTheQuietValueReadOfAReferenceAgrees`).
- **A format reads, refuses and writes as the Go shape of the formats says**. A caller's refusal is
  handed the text, its range and an index from the text's start, and a write's the text it would
  write and never the value (`TestACallersRefusalIsHandedWhatItSays`,
  `TestACallersRefusalOfAHostIsHandedWhatItSays`,
  `TestACallersRefusalOfAReferenceIsHandedWhatItSays`). A host and port's `Syntax` is handed the
  host's reason for `HOST` and `HOST_TOO_LONG`, the reason of the library's own refusal's cause
  under the format's options, and `""` for every other reason, of a read and of a write
  (`TestACallersRefusalOfAHostAndPortIsHandedTheHostsReason`,
  `TestTheHostsReasonOfXnZzIsTheFormatsOwn`,
  `TestAWriteOfAHostAndPortValueIsHandedTheHostsReason`). A read of a string hands the very string,
  and one of octets a string of its own, of the octets up to the range's end
  (`TestARefusalIsHandedTheVeryText`, `TestARefusalOfOctetsIsHandedTheTextToTheRangesEnd`). A range
  out of the text panics with the library's message, and a range of octets past their length
  whatever their capacity (`TestARangePastTheLengthPanics`,
  `TestARangePastTheLengthPanicsInAValueRead`,
  `TestARangePastTheLengthPanicsInATemplatesValueRead`). An address with a zone is unwritable to the
  format of either family (`TestAZonedAddressIsUnwritableToEitherFamily`). No quiet read, check or
  success calls a refusal (`TestTheQuietReadsCallNoRefusal`,
  `TestTheQuietReadsOfAHostCallNoRefusal`, `TestTheQuietReadsOfAReferenceCallNoRefusal`), a refusal
  that answers nil panics (`TestARefusalThatAnswersNilPanics`), and so does the zero format
  (`TestTheZeroFormatPanics`). A write never asks a format's `ReadRefusal`, and answers the
  library's own error where it has no `WriteRefusal` (`TestAWriteNeverAsksTheReadRefusal`,
  `TestAWriteOfAHostNeverAsksTheReadRefusal`, `TestAWriteOfAReferenceNeverAsksTheReadRefusal`); a
  read never asks the `WriteRefusal` (`TestAReadNeverAsksTheWriteRefusal`,
  `TestAReadOfAHostNeverAsksTheWriteRefusal`, `TestAReadOfAReferenceNeverAsksTheWriteRefusal`); and
  a nil pointer of the caller's type in a refusal is called (`TestATypedNilRefusalIsTheCallers`).
  Options that no format holds are an `*OptionError` and no format (`TestOptionsThatNoFormatHolds`),
  and the accessors make the format again (`TestTheAccessorsMakeTheFormatAgain`). What a format
  writes it reads back, what it would refuse of that text the write refuses alike, a refused write
  leaves the destination as it was, and a value of no text is a `*TextError` (`TestTheWriteRule`,
  `TestTheWriteRuleOfAHost`, `TestTheWriteRuleOfAReference`); the parts write as the value does, and
  the value function hands them (`TestThePartsWriteAsTheValue`). Every read of every format runs
  every case of its family, a range among other text and octets among them
  (`TestTheSuitePasses`). A caller binds a type to one read and one write by their signatures alone
  (`tie/`, `TestAFieldBindsByShape`, `TestACallersTypeBindsThroughTheValueFunction`).
- **JSON and text forms** are as the README says (`TestJSON`, `TestJSONV2`): `MarshalText` is the
  value's own text, as 1.0.0 wrote it, under no format and held to no length, and `UnmarshalText`
  reads as the standard format does (`TestMarshalTextIsTheValuesOwnText`); each value's `String`,
  `MarshalText` and `UnmarshalText` agree on its own text (`TestTheOwnTextOfEachValue`), and the
  makers of a host and of an expansion's variables make what they are given
  (`TestTheMakersOfValues`).
- **The README's lengths are the constants** (`TestReadmeLengths`).
- **The dearest texts are searched for, not guessed**: no name tried allocates or takes more per
  octet than the ceilings, and a host name has no maximum length, so the README says what a name
  costs by its length (`TestNoTextIsDearerThanTheCeiling`; `TestCostReport` prints, with
  `LTR8_COST=1`), and what the count costs a refused length (`TestCountReport`, the same).
  `BenchmarkRead` and `BenchmarkExpand` check the answer before the clock.
- **A Punycode that decodes encodes to itself**, which is why a label is not encoded again to be
  judged (`TestADecodedPunycodeEncodesToItself`).
- **Every read agrees with itself, and no byte panics one** (`FuzzRead`).
- **Source and prose are clean** (`TestNoLiteralControlCharacters`, `TestLinesAreWithin100Columns`,
  `TestEveryTestThatClaudeMdNamesExists`).
