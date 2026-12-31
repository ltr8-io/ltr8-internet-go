# Changelog

What each version of `ltr8.io/internet` changed. Its `MAJOR.MINOR` is the project's, the same in
every port; its patch is this port's own.

## 1.1.0 - YYYY-MM-DD

- **Formats replace the parsers of addresses, networks and EUIs.** `IPv4AddressFormat`,
  `IPv6AddressFormat`, `IPv4NetworkFormat`, `IPv6NetworkFormat` and `EUIFormat` each read and
  write one type under the options they are made of, and are made by `NewIPv4AddressFormat` and
  its kin, a pointer beside an `*OptionError`. The format beside that error is nil, where the
  parser beside 1.0.0's was the zero parser, a value. The formats of no option are
  `StandardIPv4Address`, `StandardIPv6Address`, `StandardIPv4Network`, `StandardIPv6Network`,
  `StandardEUI` and `StandardEUI64`. Each has fifteen reads: of a string, a range of one and a
  range of octets, by `Parse`, `TryParse`, `ParseString`, `TryParseString` and `Valid`; and an EUI's
  `ParseUint64` in the same forms. `ParseIPv4AddressValue` and its kin read to a caller's type.
- **Writes.** A format writes by `Append`, by its parts (`AppendBits`, `AppendUint64`) and by
  `AppendString`, each with `Writable`. A value its read would refuse in its text is refused alike;
  a value that no text spells is a `*TextError`, whose `TextReason` is `ZERO_ADDRESS`,
  `SCOPED_ADDRESS`, `PREFIX_LENGTH` or `EUI_WIDTH`.
- **A caller's own errors.** A format's options take a `ReadRefusal` and a `WriteRefusal`, which
  make the error of each kind of refusal. A network's has `HostBits` and `Bound`, which are handed
  the prefix length and the bound broken.
- **Removed**, with the parsers they were: `ParseIPv4`, `ParseIPv6`, `ValidIPv4`, `ValidIPv6`,
  `IPv4Parser`, `IPv6Parser`, `NewIPv4Parser`, `NewIPv6Parser`, `AddressOptions`,
  `IPv4NetworkParser`, `IPv6NetworkParser`, `NewIPv4NetworkParser`, `NewIPv6NetworkParser`,
  `NetworkOptions`, `ParseEUI48`, `ParseEUI64`, `ValidEUI48`, `ValidEUI64`, `EUI48Text` and
  `EUI64Text`. Their options are `IPv4AddressOptions`, `IPv6AddressOptions`, `IPv4NetworkOptions`
  and `IPv6NetworkOptions`, whose `MinPrefix` and `MaxPrefix` are `*int64`. A parser's `Violation`
  is a format's `Writable` and `Append`, and its `Options` the format's accessors, which answer a
  copy and whether the option is set. `ParseIPv4Network`, `ParseIPv6Network`, `ValidIPv4Network`
  and `ValidIPv6Network`, which keep the host bits, stay, as do `AddrText`, `NetworkText`,
  `NetworkContains` and `NetworkHalves`.
- **An EUI** is a `[]byte` of its width, or a `uint64`, where it was a `[6]byte` or an `[8]byte`.
- **Formats replace the parsers of host names, hosts, hosts and ports and mailboxes.**
  `HostNameFormat`, `HostFormat`, `HostPortFormat` and `MailboxFormat`, made by
  `NewHostNameFormat` and its kin, with `StandardHostName`, `StandardHost`, `StandardHostPort` and
  `StandardMailbox`, read as the address formats do. `ParseHostNameValue`, `ParseHostValue`,
  `ParseHostPortValue` and `ParseMailboxValue` read to a caller's type without making a name's two
  forms. A host and a host and port write by parts too, `AppendIPv4Bits` and `AppendIPv6Bits`, a
  port of -1 for none; a port outside -1 to 65535 is a `*TextError` of `PORT`. A host and port's
  refusal has `Bound` for `MinPort` and `MaxPort`, and a mailbox's `Length`, handed the count and
  the bound.
- **A host and port's `Syntax` is handed the host's reason.** `HostPortReadRefusal.Syntax` and
  `HostPortWriteRefusal.Syntax` take a last argument, `hostReason Reason`: for `HOST` and
  `HOST_TOO_LONG` the reason the host is refused for under the format's options, which is the
  reason of the library's own refusal's cause, and `""` for every other reason. `xn--zz:80` is
  `HOST` at 0 for `NOT_AN_A_LABEL`, and under `RefuseIDN` for `INTERNATIONALIZED_LABEL`, so a
  caller words its refusal from the argument and reads the text no second time. A caller's type
  that implements either interface without the argument no longer compiles.
- **Removed**, with the parsers they were: `ParseHostName`, `ValidHostName`, `ParseHost`,
  `ValidHost`, `ParseHostPort`, `ValidHostPort`, `ParseMailbox`, `ValidMailbox`, `HostNameParser`,
  `NewHostNameParser`, `HostPortParser`, `NewHostPortParser`, `MailboxParser` and
  `NewMailboxParser`. `HostNameOptions`, `HostPortOptions` and `MailboxOptions` are the formats'
  options now, with the refusals among them; `MailboxOptions.AllowDotAtomDomain` and
  `AllowInternationalized` are `bool`, false where unset as they were, and its `MinLength` and
  `MaxLength` `*int64`. `HostOptions` is new. `UnmarshalText` of each value reads as its standard
  format does, which is as the function it named did.
- **A mailbox format's write refuses what its read refuses.** `MailboxParser.Violation` judged a
  mailbox's length alone, and that only under `AllowDotAtomDomain`, so it admitted a mailbox read
  under wider options than the parser's. A format's `Append` and `Writable` judge the mailbox's text
  as its read would: a mailbox read under `AllowInternationalized` or `AllowDotAtomDomain` is
  refused by a format without them, with the syntax refusal its read gives (`CHARACTER`, `DOMAIN`,
  `DOMAIN_TOO_LONG`, `LOCAL_PART_TOO_LONG`).
- **Formats replace the parsers of references and templates.** `IRIFormat`, made by
  `NewIRIFormat`, reads under its `Grammar`, `GrammarIRI` until `GrammarURI` is given, and
  `StandardIRI` and `StandardURI` are the two of no other option. `URITemplateFormat`, made by
  `NewURITemplateFormat`, with `StandardURITemplate`, reads a string or a range of one, and no
  octets. Each writes the text a value holds, where its read admits it. `ParseIRIValue` hands a
  caller's function the reference's text and where its parts stand, and `ParseURITemplateValue`
  the template's text and level. A reference's refusal has `Length` and a `Constraint` handed where
  the scheme ends; a template's has `Length` and a `Bound` of its level.
- **Removed**, with the parsers they were: `ParseURI`, `ParseIRI`, `ValidURI`, `ValidIRI`,
  `IRIParser`, `NewURIParser`, `NewIRIParser`, `ParseURITemplate`, `ValidURITemplate`,
  `URITemplateParser` and `NewURITemplateParser`, and `ConstraintNotAValue`, which no read gives.
  `IRIOptions` and `URITemplateOptions` are the formats' options now: their `MinLength` and
  `MaxLength` are `*int64`, `IRIOptions` has `Grammar`, and each has the refusals. `MaxLevel` is
  as it was; `AllowRelative` and `AllowFragment` are replaced, below.
- **A reference's and a template's refusal of a length holds the count.** `IRIConstraintError.Bound`
  and `URITemplateConstraintError.Bound` are `int64`, and `Count`, new in each and declared before
  `Bound`, is the text's length in code points, -1 where the constraint is no length. A format's
  refusal of a length counts the text whole once it is refused; `UnmarshalText` reads as the
  standard format does.
- **A mailbox's refusal of a length holds the count.** `MailboxConstraintError.Bound` is an `int64`,
  and `Count`, new, is the text's length in code points, -1 where the constraint is no length. Its
  fields are `Constraint`, `Count` and `Bound`, in that order, so a composite literal of 1.0.0's two
  fields does not compile. The message is as it was. A format's refusal counts the text whole, once
  it is refused; its quiet read and its check read no further than before.
- **Every constraint error's `Bound` is the figure of the option broken.**
  `HostPortConstraintError`, `NetworkConstraintError` and `AddressConstraintError` each gain
  `Bound`, an `int64` declared after `Constraint`, so a composite literal of their one field without
  its name does not compile. A host and port's is the `MinPort` or the `MaxPort` that the port was
  held to, and a network's the `MinPrefix` or the `MaxPrefix` that the prefix length was held to,
  and -1 for `ZERO_HOST_BITS`, `WITHIN` and `EXCLUDING`; an address's is -1, since `Within` and
  `Excluding` are sets. A URI Template's `Bound` of `MAX_LEVEL`, which was -1, is now the `MaxLevel`
  that the template's level was held to: a caller that tells a length from another constraint by a
  `Bound` of -1 tells it by `Constraint`. No error holds the port, the prefix length or the level
  read, and no message changes. A caller's refusal is handed what it was.
- **The suite.** The pin moves to ltr8-io/ltr8-internet at `fca64b7`, written to version 3 of the
  case format, and the suite is read by the family's shared Go reader in `hubsuite/`, a package of
  tests alone, which adds no exported name and no dependency.
- **Four options that narrow a read are renamed, of the opposite sense, and refuse as syntax. This
  breaks a caller** (ltr8-io/ltr8-internet#80). `HostNameOptions.AllowIDN`,
  `HostPortOptions.AllowIDN` and `AllowNoPort`, and `IRIOptions.AllowRelative` and `AllowFragment`,
  each a `*bool` true where unset that refused as a constraint named for it, are gone, with no
  alias. In their place `RefuseIDN`, `RefuseNoPort`, `RefuseRelative` and `RefuseFragment` are each
  a `bool`, false where unset, and refuse with a reason and an index, in their place in the format's
  order: `INTERNATIONALIZED_LABEL` at the label's start, after the label's size and before IDNA's
  rules, and of a host and port `HOST` at the same index, which unwraps to it; `MISSING_PORT` at the
  text's length, after the host; `MISSING_SCHEME` at 0, before every component and under
  `GrammarURI` after `NON_ASCII`; and `FRAGMENT` at the first `#`, after every fault before it and
  before every other after it. The reasons are new: `ReasonInternationalizedLabel`,
  `ReasonMissingPort`, `ReasonMissingScheme` and `ReasonFragment`. A format's `AllowIDN`,
  `AllowNoPort`, `AllowRelative` and `AllowFragment` are `RefuseIDN`, `RefuseNoPort`,
  `RefuseRelative` and `RefuseFragment`, of the opposite sense. A syntax refusal comes before every
  constraint but a length, and each of the four is judged in its place in the grammar where the
  constraint was judged after the whole grammar, so these answers move. Under `RefuseFragment` a
  text with a fragment that `Schemes` refuses is `FRAGMENT`, where it was `SCHEMES`, and a text
  whose first fault is after its `#` is `FRAGMENT`, where it was that fault. Under `RefuseRelative`
  a text with no scheme is `MISSING_SCHEME` at 0 whatever its components hold, where a fault in one
  was that fault: `1a:b` and `ht tp://x` were `COLON_IN_FIRST_SEGMENT` at 2 and 5, and `a<b`
  `CHARACTER` at 1. Under `RefuseIDN` a name with an internationalized label is
  `INTERNATIONALIZED_LABEL` at that label, where a fault IDNA's rules found in it, or a fault in a
  later label or of the name, was that fault: `BÜCHER.example` was `CHARACTER_NOT_PERMITTED` at 1,
  `xn--a.example` `CHARACTER_NOT_PERMITTED` at 0, `bücher..a` `EMPTY_LABEL` at 8 and `bücher.a_b`
  `LABEL_CHARACTER` at 9; a fault in an earlier label is still that fault. Under `RefuseNoPort` no
  text moves but from `ALLOW_NO_PORT` to `MISSING_PORT`: a fault of the delimiters or the host comes
  first as it did, and a fault of a port's characters is of a port that is there. A write refuses
  a value as the read of its text would: a host name's write is its U-labels, so a name read from
  an A-label is refused under `RefuseIDN` as one read from a U-label is, at the index the read of
  the written text gives, into that text, which a caller's write refusal is handed: a host and
  port's `HOST` there, its cause at the same index, and `MISSING_PORT` at the text's length. A
  format made without the four answers every text and value as before.
- **Removed**, with the four: `ConstraintAllowIDN`, `ConstraintAllowNoPort`,
  `ConstraintAllowRelative` and `ConstraintAllowFragment`; `HostNameConstraintError`, whose one
  constraint was `ALLOW_IDN`, so a `HostParserError` is a `*HostSyntaxError` alone; and the
  `Constraint` method of `HostNameReadRefusal`, `HostNameWriteRefusal`, `HostPortReadRefusal` and
  `HostPortWriteRefusal`, which those constraints alone called. `HostPortConstraintError` stays, for
  `MIN_PORT` and `MAX_PORT`, and `IRIReadRefusal.Constraint` and `IRIWriteRefusal.Constraint` for
  `SCHEMES`.
- **To move**, a caller writes `RefuseIDN: true` for `AllowIDN: new(false)`, and so of the other
  three, and leaves the option unset for `new(true)`; matches a `*HostSyntaxError`,
  `*HostPortSyntaxError` or `*IRISyntaxError` of the new reason where it matched a constraint of the
  old name; and moves a caller's refusal's `Constraint` of the four to its `Syntax`.

## 1.0.0 - 2026-12-17

The first release. It reads IPv4 and IPv6 addresses and networks, EUI-48 and EUI-64 addresses, host
names by IDNA2008 with Punycode, hosts and hosts with a port, mailboxes, URI and IRI references, and
URI Templates, which it also expands. It passes the hub's conformance suite but for the cases of a
lone surrogate, which a Go string cannot hold.

- **Dependencies.** The module requires `ltr8.io/unicode-units` v1.0.1 and
  `ltr8.io/unicode-identifier` v1.1.0, both of the family.
- **Values.** An address is a `netip.Addr` and a network a `netip.Prefix`, of either family, and an
  EUI a `[6]byte` or an `[8]byte`. A host name, a host, a host and port, a reference, a mailbox and
  a template are structs whose fields are not exported. A text is a `string`, which holds any bytes,
  so one read serves a text and its octets, and an index counts bytes.
- **Refusals.** A refusal is syntax, a constraint or a limit. Each family has an interface that its
  errors alone implement, the target of `errors.As`: `AddressParserError`, `NetworkParserError`,
  `HostParserError`, `HostPortParserError`, `IRIParserError`, `MailboxParserError`,
  `URITemplateParserError` and `PunycodeError`. A later minor version may add a kind, so a type
  switch over one keeps a `default`. The EUI family has one kind, `*EUISyntaxError`, and no
  interface, and `*ExpansionError` and `*OptionError` are outside them.
- **What a refusal holds.** A refusal gives its reason, its index and the option broken, and
  nothing of the text: no message or field holds a byte of it. A `*HostPortSyntaxError` of reason
  `HOST` unwraps to the host's `*HostSyntaxError`.
- **Lengths.** A URI or IRI reference and a URI Template are read to 8,192 code points, and a
  mailbox of dot atoms to 1,024, unless a parser sets `MaxLength`, to 65,536 and 8,192 at most.
  Each ill-formed subpart of UTF-8 counts one, here and wherever a character is read. A length
  refused is an `*IRIConstraintError`, a `*MailboxConstraintError` or a
  `*URITemplateConstraintError` whose `Bound` is the figure the text was held to, and -1 for every
  other constraint; the message states it, as `internet: reference: MAX_LENGTH, more than 8192 code
  points`. `UnmarshalText` of a reference and a template counts as the parsers do. A label's 63, a
  name's 253 and a local part's 64 count octets, as their standards state them.
- **Punycode.** Punycode past 256 code points, read or written, is a `*PunycodeLimitError` with
  `Limit` (`LimitTooLong`, text `TOO_LONG`), `Bound` (256) and `Index` (-1 of a text written), a
  limit that no option moves.
- **Unicode.** A host name beyond ASCII is judged by the Unicode of the Go that builds it: 15.0 in
  Go 1.26 and 17.0 in Go 1.27.
