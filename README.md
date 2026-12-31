# ltr8-internet-go

Network identifiers for Go, read strictly to their RFCs: IP addresses and networks, EUI-48 and
EUI-64 addresses, host names with IDNA2008 and Punycode, hosts and ports, mailboxes, URI and IRI
references, and URI Templates. A text that is no identifier is refused with an error that carries a
stable reason and the byte where the text goes wrong.

It is the Go port of the ltr8-internet project, one library in several languages, whose hub is
[ltr8-io/ltr8-internet](https://github.com/ltr8-io/ltr8-internet). This port's page is
https://ltr8.io/internet/go, and the documentation of the ltr8 libraries is published at
https://ltr8.io.

The formats this README describes are on `main` and in no release. The release below has the
parsers that the changelog's `Unreleased` says the formats replace:

```
go get ltr8.io/internet@v1.0.0
```

## Use

```go
import internet "ltr8.io/internet"

a, err := internet.StandardIPv6Address.Parse("2001:DB8::1") // a netip.Addr
out, err := internet.StandardIPv6Address.Append(nil, a)     // "2001:db8::1"
n, err := internet.StandardIPv4Network.Parse("10.0.0.0/8")  // a netip.Prefix, with no host bits
n, err = internet.ParseIPv4Network("10.1.2.3/8")            // the host bits are kept
eui, err := internet.StandardEUI.ParseUint64("00-1B-63-84-45-E6")
name, err := internet.StandardHostName.Parse("Bücher.Example")
name.Unicode()                                        // "bücher.example"
name.ASCII()                                          // "xn--bcher-kva.example"
hp, err := internet.StandardHostPort.Parse("[::1]:8080")
m, err := internet.StandardMailbox.Parse("user@example.com")
r, err := internet.StandardIRI.Parse("https://example.org/a?b#c")
t, err := internet.StandardURITemplate.Parse("/users{/id}{?q,page}")
out, err := t.ExpandMap(map[string]internet.Value{"id": internet.StringValue("a b")})
```

Each read has a `Valid` form that allocates nothing for an address, a network, an EUI, an ASCII
host name, a mailbox, a reference and a template.

### Formats

An address, a network, an EUI, a host name, a host, a host and port, a mailbox, a reference and a
template are read and written by a format, made of options and immutable, which any number of
goroutines share: `IPv4AddressFormat`, `IPv6AddressFormat`, `IPv4NetworkFormat`,
`IPv6NetworkFormat`, `EUIFormat`, `HostNameFormat`, `HostFormat`, `HostPortFormat`,
`MailboxFormat`, `IRIFormat` and `URITemplateFormat`.
`NewIPv4AddressFormat(IPv4AddressOptions{Within: ...})` makes one, and the format of no option is a
package variable: `StandardIPv4Address`, `StandardIPv6Address`, `StandardIPv4Network`,
`StandardIPv6Network`, `StandardEUI`, `StandardEUI64`, `StandardHostName`, `StandardHost`,
`StandardHostPort`, `StandardMailbox`, `StandardIRI`, `StandardURI` and `StandardURITemplate`. An
`IRIFormat` reads under its `Grammar`, `GrammarIRI` (RFC 3987) unless `GrammarURI` (RFC 3986) is
given. Options are a struct, with a pointer where zero is a value
of its own and a nil list for none; options that no format holds are refused with an `*OptionError`,
and no format beside it. The zero format reads nothing, and panics where it is used.

Four options narrow what a format reads, and each is a `bool`, false where unset, which is the
standard's reading: `RefuseIDN` of a host name and of a host and port, `RefuseNoPort` of a host and
port, and `RefuseRelative` and `RefuseFragment` of a reference. Each refuses as syntax, with a
reason and an index, in its place in the format's order, after a length and before every other
option:

| Option | Refuses | Reason | Index |
|---|---|---|---|
| `RefuseIDN` | a name with a label that begins `xn--`, in any case, or holds an octet beyond ASCII, once the label's size is judged and before IDNA's rules | `INTERNATIONALIZED_LABEL`; of a host and port `HOST` at the same index, which unwraps to it | the label's start |
| `RefuseNoPort` | no `:` after the host, or nothing after it, once the host is read | `MISSING_PORT` | the text's length |
| `RefuseRelative` | a reference with no scheme, before every component; under `GrammarURI` after `NON_ASCII` | `MISSING_SCHEME` | 0 |
| `RefuseFragment` | a reference with a `#`, after every fault before it and before every other after it; under `GrammarURI` after `NON_ASCII` | `FRAGMENT` | the first `#` |

A write refuses a value as the read of its text would: a host name's write is its U-labels, so a
name with an internationalized label is refused under `RefuseIDN` whatever spelling it was read
from. The refusal is the read's of the text the write would make, with its index into that text, and
a caller's write refusal is handed that text: a host name's `INTERNATIONALIZED_LABEL` at the start
of its first internationalized label, a host and port's `HOST` there with its cause at the same
index, and `MISSING_PORT` at the text's length. A reference's write is of its text, and is refused
at the read's index.

A format reads a text in fifteen ways: `Parse` the whole of a string, `ParseRange` a range of one,
and `ParseBytes` a range of octets, each with a quiet `TryParse...` that answers false where the
read refuses, and `Valid`, `ValidRange` and `ValidBytes`; `ParseString` and `TryParseString`, in the
same three forms, read the text as given and answer it. An index counts from the start of the text
and not from the range. A range out of the text panics with the library's message, and a range of
octets past their length does so whatever the array's capacity holds. An EUI's format reads to a
`uint64` as well, by `ParseUint64` and its forms. `ParseIPv4AddressValue` and its kin read to a
caller's own type, by a function handed the parts: an IPv4 address's 32 bits, an IPv6 address's two
halves, a network's bits and prefix length, an EUI's number, a host name's text and whether it is
an IDN, a host's by three functions, one of each kind, a host and port's the same with the port, a
mailbox's text and its `@`, a reference's text and where each part stands in it, and a template's
text and its level. A template is read from a string alone, and from no octets. A read by a value
function does not make a host name's two forms.

A format writes by `Append(dst, v)`, by `Append` of the parts (`AppendBits`, `AppendUint64`,
`AppendIPv4Bits` and `AppendIPv6Bits` of a host and of a host and port), and by
`AppendString` of a text as given, with `Writable` of each. What it writes it reads back. A value
that its read would refuse in its text is refused alike, for the same reason, index or constraint:
an IPv6 address written by an IPv4 format, a network with host bits, an address that `Within`
refuses. A value that no text spells is a `*TextError` of its `TextReason`: the zero `Addr` or
`Prefix` (`ZERO_ADDRESS`), an address with a zone (`SCOPED_ADDRESS`), a prefix length outside the
width (`PREFIX_LENGTH`), an EUI of the other width (`EUI_WIDTH`) and a port outside -1 to 65535
written by parts (`PORT`). A `*TextError` is a write's alone, and implements no family's
interface: `errors.As` to an `AddressParserError` or a `NetworkParserError` does not find it. The
zero `HostName`, `Host`, `HostPort` and `Mailbox` are refused as the read refuses the empty text. A
refused write leaves the destination as it was.

A caller who wants errors of its own gives a format a `ReadRefusal` and a `WriteRefusal`, an
interface of one method a kind of refusal, handed the text, its range and why: a network's has
`Syntax`, `Constraint`, `HostBits` and `Bound`, a host and port's a `Bound` of its port, and a
mailbox's, a reference's and a template's a `Length`, handed the text's count of code points and the
bound; a reference's `Constraint` is handed where its scheme ends, and a template's `Bound` its
level and `MaxLevel`. A host and port's `Syntax` is handed one more, the host's reason: for `HOST`
and `HOST_TOO_LONG` the reason the host is refused for under the format's options, `RefuseIDN` among
them, so that `xn--zz:80` hands `NOT_AN_A_LABEL` without it and `INTERNATIONALIZED_LABEL` with it,
and `""`, which is no reason, for every other reason. A read of a string hands the very string, and
a read of octets a string of its own of the octets up to the range's end, so that every index is an
index into what it is handed. A write's refusal is handed the text it would write and never the
value. Each is asked only of its own: a write never asks the `ReadRefusal`, and a read never asks
the `WriteRefusal`, so a format of one of them answers the library's own errors where the other is
nil. A refusal is nil only where the field is: a nil pointer of the caller's type in it is the
caller's refusal, and is called, as Go calls a method of a nil pointer.

A reference and a template are written as the text they hold, which is how they were read: a
write refuses one that its read would refuse, read under another grammar or other options. A
template's expansion, `Expand`, is no write of its text, and stays on the template.

An address is a `net/netip.Addr` and a network a `net/netip.Prefix`, the host's own types. An EUI is
a `[]byte` of six or eight octets, or a `uint64`. A host name, a host, a host and port, a mailbox, a
reference and a template are types of the package, since the standard library has none that holds
them exactly.

### What the formats replace

The release has parsers, and `main` has formats in their place. Each name that 1.0.0 had and
`main` has not, and its call now:

| 1.0.0 | Now |
|---|---|
| `ParseIPv4(s)`, `ParseIPv6(s)` | `StandardIPv4Address.Parse(s)`, `StandardIPv6Address.Parse(s)` |
| `ValidIPv4(s)`, `ValidIPv6(s)` | `StandardIPv4Address.Valid(s)`, `StandardIPv6Address.Valid(s)` |
| `NewIPv4Parser(AddressOptions{...})`, `NewIPv6Parser`, `IPv4Parser`, `IPv6Parser` | `NewIPv4AddressFormat(IPv4AddressOptions{...})`, `NewIPv6AddressFormat`, `*IPv4AddressFormat`, `*IPv6AddressFormat` |
| `NewIPv4NetworkParser(NetworkOptions{...})`, `NewIPv6NetworkParser`, `IPv4NetworkParser`, `IPv6NetworkParser` | `NewIPv4NetworkFormat(IPv4NetworkOptions{...})`, `NewIPv6NetworkFormat`, `*IPv4NetworkFormat`, `*IPv6NetworkFormat`; `MinPrefix` and `MaxPrefix` are `*int64` |
| `ParseEUI48(s)`, `ParseEUI64(s)`, a `[6]byte` and an `[8]byte` | `StandardEUI.Parse(s)`, `StandardEUI64.Parse(s)`, a `[]byte`; or `ParseUint64(s)`, a `uint64` |
| `ValidEUI48(s)`, `ValidEUI64(s)` | `StandardEUI.Valid(s)`, `StandardEUI64.Valid(s)` |
| `EUI48Text(e)`, `EUI64Text(e)` | `StandardEUI.Append(nil, e[:])`, `StandardEUI64.Append(nil, e[:])` |
| `ParseHostName(s)`, `ValidHostName(s)`, `NewHostNameParser(o)`, `HostNameParser` | `StandardHostName.Parse(s)`, `StandardHostName.Valid(s)`, `NewHostNameFormat(o)`, `*HostNameFormat` |
| `ParseHost(s)`, `ValidHost(s)` | `StandardHost.Parse(s)`, `StandardHost.Valid(s)`; `NewHostFormat(HostOptions{...})` is new |
| `ParseHostPort(s)`, `ValidHostPort(s)`, `NewHostPortParser(o)`, `HostPortParser` | `StandardHostPort.Parse(s)`, `StandardHostPort.Valid(s)`, `NewHostPortFormat(o)`, `*HostPortFormat` |
| `ParseMailbox(s)`, `ValidMailbox(s)`, `NewMailboxParser(o)`, `MailboxParser` | `StandardMailbox.Parse(s)`, `StandardMailbox.Valid(s)`, `NewMailboxFormat(o)`, `*MailboxFormat` |
| `ParseURI(s)`, `ValidURI(s)`, `NewURIParser(o)` | `StandardURI.Parse(s)`, `StandardURI.Valid(s)`, `NewIRIFormat(IRIOptions{Grammar: GrammarURI, ...})` |
| `ParseIRI(s)`, `ValidIRI(s)`, `NewIRIParser(o)`, `IRIParser` | `StandardIRI.Parse(s)`, `StandardIRI.Valid(s)`, `NewIRIFormat(o)`, `*IRIFormat` |
| `ParseURITemplate(s)`, `ValidURITemplate(s)`, `NewURITemplateParser(o)`, `URITemplateParser` | `StandardURITemplate.Parse(s)`, `StandardURITemplate.Valid(s)`, `NewURITemplateFormat(o)`, `*URITemplateFormat` |
| a parser's `Parse(s)` and `Valid(s)` | a format's `Parse(s)` and `Valid(s)`, and its other reads |
| a parser's `Violation(v)` | a format's `Writable(v)`, and `Append(nil, v)` for the refusal |
| a parser's `Options()` | a format's accessors, `f.MaxLength()` and its kin, each a copy |
| a parser's `Equal(o)` | none: two formats compare by identity, or by their accessors |
| a parser's `MarshalText` and `UnmarshalText`, which answered `ErrNoText` | none: a format has no text form |
| `ConstraintNotAValue` | none: no read gives it, and a write of a value that no text spells is a `*TextError` |
| `HostNameOptions{AllowIDN: new(false)}`, `HostPortOptions{AllowIDN: new(false), AllowNoPort: new(false)}` | `HostNameOptions{RefuseIDN: true}`, `HostPortOptions{RefuseIDN: true, RefuseNoPort: true}`; an `AllowIDN` or `AllowNoPort` of `new(true)` is the option unset |
| `IRIOptions{AllowRelative: new(false), AllowFragment: new(false)}` | `IRIOptions{RefuseRelative: true, RefuseFragment: true}`; an `AllowRelative` or `AllowFragment` of `new(true)` is the option unset |
| a format's `AllowIDN()`, `AllowNoPort()`, `AllowRelative()` and `AllowFragment()` | `RefuseIDN()`, `RefuseNoPort()`, `RefuseRelative()` and `RefuseFragment()`, of the opposite sense |
| `*HostNameConstraintError` and `ConstraintAllowIDN`; `ConstraintAllowNoPort`, `ConstraintAllowRelative` and `ConstraintAllowFragment` | a syntax error: `*HostSyntaxError` of `ReasonInternationalizedLabel`, `*HostPortSyntaxError` of `ReasonHost` or `ReasonMissingPort`, `*IRISyntaxError` of `ReasonMissingScheme` or `ReasonFragment` |
| the `Constraint` method of `HostNameReadRefusal`, `HostNameWriteRefusal`, `HostPortReadRefusal` and `HostPortWriteRefusal` | its `Syntax`, which is handed the reason and the index |

`ParseIPv4Network`, `ParseIPv6Network`, `ValidIPv4Network` and `ValidIPv6Network`, which keep the
host bits, stay, as do `AddrText`, `NetworkText`, `NetworkContains` and `NetworkHalves`.

### What allocates

A check, `Valid` or `Writable`, and a quiet read, `TryParse`, of a text refused allocate nothing. A
refused read or write allocates its error alone, and a write that succeeds nothing beyond growing
`dst`. A read answers an address, a network and an EUI's `uint64` with no allocation, and an EUI's
`[]byte` with one. These part from that, and `TestTheReadmesAllocationFigures` holds each, on a
platform of 64 bits; a normalized name allocates once less on one of 32 bits:

- A host name's read makes its two forms: `Parse` of `www.example.com` allocates 5 times, and of
  `bücher.example` 18.
- A host name with a U-label or an A-label is normalized, through ltr8-unicode-identifier, for any
  read or check, of a text read or refused: `Valid` of `bücher.example` allocates 13 times, and of
  `xn--bcher-kva.example` 12. So is a label that holds an octet beyond ASCII and is no UTF-8, which
  is judged as a U-label is, and refused: `Valid` of `a`, the octet FF and `b` allocates 2 times, of
  the octet FF alone once, and `ValidBytes` of the three octets 3 times. The reads and checks of a
  host and of a host and port with such a name allocate alike, and so do `WritableString` and
  `AppendString`. A reference with such a host is not
  normalized, and its `Valid` allocates nothing.
- A mailbox, a reference and a template copy the text they hold, once, so that they keep none of
  the caller's string.

### Errors

A read refuses with a typed error: `*AddressSyntaxError`, `*NetworkSyntaxError`, `*EUISyntaxError`,
`*HostSyntaxError`, `*HostPortSyntaxError`, `*PunycodeSyntaxError`, `*IRISyntaxError`,
`*MailboxSyntaxError` or `*URITemplateSyntaxError`. Each has a `Reason`, the stable code the hub's
suite names, and an `Index`, the byte of the text where it goes wrong, or -1. The suite counts code
points, and this port counts bytes: the two agree on ASCII. A text refused by an option that judges
the value read is refused with the `*...ConstraintError` of its type, which names the `Constraint`
and has no index; the four options that narrow the read refuse as syntax (Formats). An error
holds nothing of the text: `%v`, `%+v`, `%#v` and `encoding/json` show a reason and an index and no
character of it. A minor version may add a reason or a constraint; a caller that matches every
one keeps a default arm.

A refusal is one of three kinds: syntax, a constraint, or a limit. Every `*...ConstraintError` has
a `Bound`, an `int64`, the figure of the option that was broken: the `MinLength` or `MaxLength` that
the text was held to, in code points, the `MinPort` or `MaxPort` that the port was held to, the
`MinPrefix` or `MaxPrefix` that the prefix length was held to, and the `MaxLevel` that the
template's level was held to. It is -1 for a set, `Within`, `Excluding` and `Schemes`, and for the
rule of a network's host bits. It is never the port, the prefix length or the level read, which a
caller's refusal is handed and the library's error holds nowhere. The error of a reference, a
mailbox and a URI Template has a `Count` beside it, the text's length in code points, and -1 where
the constraint is no length. A limit is a refusal that no option moves: Punycode of more than
256 code points, read or written, is a `*PunycodeLimitError` with `Limit` (`LimitTooLong`, text
`TOO_LONG`), `Bound` (256, an `int64`) and `Index` (-1 of a text written). Each family has an
interface that its errors alone implement, `AddressParserError`, `NetworkParserError`,
`HostParserError`, `IRIParserError`, `MailboxParserError`, `URITemplateParserError` and
`HostPortParserError`, and `PunycodeError` for the two Punycode errors; `errors.As` finds any. The
EUI family has one kind and no interface. An `*ExpansionError` and an `*OptionError` are none of
them.

### Zero values

The zero `HostName`, `Host`, `HostPort` and `Mailbox` are no value: they are empty, `IsZero` says
so, and `MarshalText` answers `ErrZero`. The zero `IRI` and the zero `URITemplate` are the empty
reference and the empty template, which are values, and are written where a format reads the
empty text. A zero `Value` is the empty string, which is defined.

### Text and JSON

A value that holds a text implements `MarshalText` and `UnmarshalText`. `MarshalText` is the value's
own text, as 1.0.0 wrote it: it takes no format and no option, and is held to no length, so a
mailbox read under `AllowInternationalized` or a reference read under a raised `MaxLength` is
written as it was read. The zero value of a type that is no value answers `ErrZero`. `UnmarshalText`
reads as the standard format does, and changes nothing where it refuses, so such a value is read
back by a format of the options it was read under. What it reads to differs by type. A reference and
a template are read to the default length, which is judged before the text is copied. A host name, a
host, a host and port and a mailbox have no total length by default, so the text is copied once, to
a `string`, and read as long as it is, and a refusal keeps nothing: a mailbox of 10,485,763 octets
was refused with `DOMAIN_TOO_LONG` after its labels were read, and allocated 10,493,976 B. An
address, a network and an EUI are bounded by their forms. A `Value` answers `ErrNoText`, so that
`encoding/json` does not write it as `{}`; a format is no value, and has no text form. Under
`encoding/json/v2` (Go 1.27), `null` sets a value to its zero, a lone surrogate or an octet that is
no UTF-8 is refused before the library is asked, and a refusal is wrapped in a
`*json.SemanticError`; `TestJSONV2` holds each.

### What the host's parsers read

Each of these was run, on Go 1.27.5. `netip.ParseAddr` takes a zone (`fe80::1%eth0`), which is no
part of an address here. `net.ParseMAC` takes the dotted form `0000.5e00.5301` and addresses of 20
octets, which RFC 9542 does not write. `net.SplitHostPort` takes `a_b!:80`, a host that is no name.
`net/url.Parse` takes `http://a_b!/p q` and writes the space as `%20`, and `net/mail.ParseAddress`
reads a display name. This library hands none of its reads to them. `netip` is used for the value.

## Host names

A name is judged by IDNA2008 (RFC 5890 to 5893): a label of ASCII is letters, digits and hyphens, an
A-label (`xn--`) is decoded and must be the A-label of a valid U-label, and a U-label is judged by
RFC 5892's derived property of each code point, its contextual rules for each occurrence of one
(RFC 5892 erratum 3312), and RFC 5893's six Bidi rules for a name that holds a right-to-left label.
ASCII letters are folded to lower case and nothing else is mapped: UTS #46 is not applied.

**The Unicode is the host's.** The port carries no Unicode table. `unicode` (the Go's own) gives
General_Category, and ltr8-unicode-identifier-go gives NFKC_Casefold, Default_Ignorable_Code_Point,
White_Space, Script, Joining_Type, Bidi_Class and Virama. A name that is valid under one version of
Unicode may be refused under an older one, for a code point assigned between them. Go 1.26 has
Unicode 15.0 and Go 1.27 has 17.0.

**The two dependencies are released versions.** `go.mod` requires `ltr8.io/unicode-units` at
`v1.0.1`, which counts a text's code points for each length limit and for a label's characters, and
`ltr8.io/unicode-identifier` (the repository ltr8-io/ltr8-unicode-identifier-go) at `v1.1.0`.
The identifier library brings `golang.org/x/text` in, for normalization. This package
imports it nowhere, and the sources, the tests and a test of the imports say so; it reaches it
only through that library.

## Lengths

A length is judged before the text is parsed, and a text past it is refused with a constraint error
that names `MaxLength` and has no index. A length is the text's code points, and each ill-formed
subpart of UTF-8 counts as one, as ltr8-unicode-units counts them: a text of `n` octets is of `n/4`
to `n` code points, so one of at most the maximum is passed without a read, one of more than four
times it is refused without a read, and one between is read until its count passes the maximum.
The message states the limit, as `internet: reference: MAX_LENGTH, more than 8192 code points`, and
the error's `Bound` holds it.

| Type | Default | Upper bound | Whose |
|---|---|---|---|
| URI, IRI and URI Template | 8,192 code points | 65,536 code points | the library's |
| Mailbox, with `AllowDotAtomDomain` | 1,024 code points | 8,192 code points | the library's |
| Punycode | 256 code points | 256 code points | the library's, with no option |

The default is above the 8,000 octets that RFC 9110 section 4.1 asks every recipient to take. A
text longer than the upper bound is work for a parser of one's own. A limit that a standard states
stays in octets, as RFC 1035 and RFC 5321 state it: a label's 63, a name's 253 and a local part's
64. To raise the default:

```go
f, err := internet.NewIRIFormat(internet.IRIOptions{Grammar: internet.GrammarURI,
	MaxLength: new(int64(65536))})
```

Nothing else has an option: a host name is refused past RFC 1035's 253 octets and 63 a label, but
only after its labels are read (Cost), an address, a network and an EUI are bounded by their
formats, a host and port by the two, a mailbox without a dot-atom domain by RFC 5321's 64 octets of
a local part and its domain, judged the same way, and Punycode is held to 256 code points read and
written (`MaxPunycodeLength`), the library's own limit, which for Punycode, an ASCII text, is its
octets as well. A writer is not limited: `Expand` writes as
long a text as its values make it, and a caller who expands a large value is the one who holds it.

## Cost

Measured on an Apple M-series machine, Go 1.27.5, one thread, one read of each text. Times are no
promise. `LTR8_COST=1 go test -run 'TestCostReport|TestNoTextIsDearer' -v` prints them.

**A host name has no bound on its cost but the text's length.** The contract judges `NAME_TOO_LONG`
after the labels, so every label of a name of any length is read, and a name has no maximum length
here. This reaches every read of `HostNameFormat`, `HostFormat` and `HostPortFormat`,
`UnmarshalText` of each and `encoding/json`, and `MailboxFormat`, whose domain is read as a host
name before `DOMAIN_TOO_LONG` is judged: a 1 MB domain of A-labels is read in the time of the table,
with or without `AllowInternationalized`. A mailbox with `AllowDotAtomDomain` is bounded at 1,024
code points by default. Cost grows with the text, linearly, and a caller who takes a name from a
source that is not bounded bounds it first. Reading a megabyte of labels takes:

| Name | Time per MB | Allocated, a multiple of the name |
|---|---|---|
| A-labels of 56 of 한, 63 octets: the dearest by time | 630 ms | 94 times |
| A-labels of 29 of 한, 36 octets | 570 ms | 105 times |
| labels of one character, `é`: the dearest by memory | 430 ms | 489 times |
| A-labels of 30 `é`, 36 octets | 420 ms | 67 times |
| U-labels of 56 of 한, 168 octets | 260 ms | 39 times |
| U-labels of 40 `é`, 80 octets | 250 ms | 38 times |
| labels of 30 Arabic letters, 60 octets | 130 ms | 20 times |
| labels of Katakana middle dot and a hiragana, 6 octets | 105 ms | 45 times |

한 is a syllable with a final consonant. A syllable without one, such as 가, is cheaper, at 74, 83 and
31 times in the same three rows. The times were taken on a machine under load (a load average of
about 95), once each, and are about half as long again as on an idle one; the order and the
allocations are what to take from the table.

`Valid` and `Parse` cost the same to within the copy of the text that `Parse` keeps: each label is
judged once, and a label of a right-to-left name is judged again for the Bidi rule only. An 8 MB
name costs eight times a megabyte, and its GC adds to that on a small machine. The cost is the
normalization of a label, `NFKC_Casefold`, which ltr8-unicode-identifier asks of
`golang.org/x/text`: about three quarters of the time. A label of ASCII allocates nothing in
`Valid`.

`TestNoTextIsDearerThanTheCeiling` is the search. It builds names from a sample of the code points
that a label may hold, with labels of 1 to 59 of each and the longest that is read, as U-labels and
as A-labels, and reads each through each read that takes a name. It asserts, always, that none
allocates more than 700 bytes an octet, which is exact. With `LTR8_COST=1` it samples every 61st
code point, where it otherwise takes every 1,499th, and asserts that none takes more than 2
microseconds an octet, and it logs the dearest by bytes and by time. A clock is no part of a test
that runs everywhere. It does not prove that no dearer text exists.

The other reads, measured at their greatest length (`TestCostReport`):

| Dearest text | Time per MB | Memory, as a multiple of the text |
|---|---|---|
| a URI of 65,536 code points, `?` in a query | 5.5 ms | none for `Valid`, the text once for `Parse` |
| a URI of 65,536 code points, `:` | 5.0 ms | as above |
| an IRI of 65,536 code points of a two-octet character (131,066 octets) | 4.8 ms | as above |
| an IRI of 65,536 code points of a four-octet character (262,126 octets) | 4.2 ms | as above |
| a template of 65,536 code points, `{a}` | 3.1 ms | as above |
| a template of 65,536 code points of a four-octet literal (262,144 octets) | 2.6 ms | as above |
| a dot-atom mailbox of 8,192 code points (`AllowDotAtomDomain`) | 1.3 to 2.9 ms | as above |
| Punycode of 256 code points | 3 microseconds a read | 6 times |

**The count of a refused length.** A refusal of a length holds the text's count of code points, so
a format's read counts the whole text once it has refused it. Its quiet read and its check count
nothing past the bound. A reference of a megabyte past `MaxLength`, by `LTR8_COST=1 go test -run
TestCountReport -v`:

| A text of 1 MB refused | Code points | `Parse`, which counts | `Valid` |
|---|---|---|---|
| ASCII | 1,048,576 | 1.0 ms | 123 ns |
| characters of two to four octets, U+00E9, U+4E2D and U+1F600 | 349,530 | 3.4 ms | 123 ns |
| ill-formed octets, each `FF` | 1,048,576 | 18.8 ms | 113 ns |

Each `Parse` allocates once, for the error, and each `Valid` nothing. The times were taken once,
under a load average of about 54.

The writer of an expansion is not limited: one 2 MB value of a two-octet character expands to 6 MB
in 9 ms and allocates about 19 times the value.

## Standards read

RFC 3986 and 3987 (URI, IRI), RFC 4291, 4632, 5952 and 3986 section 3.2.2 (addresses), RFC 9542
(EUI), RFC 1035 and 1123 (host names), RFC 5890 to 5894 (IDNA2008) and RFC 3492 (Punycode), RFC
5321, 5322, 6531 and 6532 (mailboxes), RFC 9110 section 4.1 (lengths) and RFC 6570 (URI Templates),
with the errata of RFC 3986 5428, RFC 4291 6596, RFC 3492 265, RFC 5892 3312, RFC 5890 4823 and
4824, and RFC 6570 6937. The hub's conformance suite, at the commit `scripts/fetch-references.sh`
pins, holds the answers they leave open. The tests in `hubsuite/` ask the library every case of it,
and run the hub's tool, which needs Python 3.13 or later.

## Origin

This port is written from the hub's documents, `docs/surface.md` and `docs/differences.md`, its
conformance suite, and the text of the RFCs above.

## Requirements

Go 1.26 or later. The module's two dependencies are of the family: ltr8-unicode-units-go (the module
`ltr8.io/unicode-units`, at `v1.0.1`), which counts the lengths, and ltr8-unicode-identifier-go.

## Building

```sh
./scripts/fetch-references.sh    # the hub's conformance suite and its tools, which hubsuite/ reads
test -z "$(gofmt -l .)"
go mod tidy -diff
go vet ./...
go test ./...
go test -race -run 'TestShared' .
go test -run '^$' -fuzz FuzzRead -fuzztime 30s -fuzzminimizetime 10x .
GOARCH=386 go test ./...         # where an int has 32 bits; it runs on x86 alone
```

## Issues and contributions

Every port of the project answers the same questions, and the ports agree on `MAJOR.MINOR`, and the
patch is each port's own: every port at one `MAJOR.MINOR` gives the same answers, but for the
[differences the hub lists](https://github.com/ltr8-io/ltr8-internet/blob/main/docs/differences.md).

A problem with this library, or with the project, is reported at the hub's
[issues](https://github.com/ltr8-io/ltr8-internet/issues), whichever port it concerns. Pull requests
are not accepted here: the ports must answer alike, so a change is made by the project across every
port at once, from an issue at the hub, which a pull request to one port cannot do. The hub's
[CONTRIBUTING.md](https://github.com/ltr8-io/ltr8-internet/blob/main/CONTRIBUTING.md) gives the
policy in full.

## Licence

Copyright (c) 2026, [Litterat Pty Ltd](https://litterat.io).

Apache License 2.0; see [LICENSE](LICENSE).
