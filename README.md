# ltr8-internet-go

Network identifiers for Go, read strictly to their RFCs: IP addresses and networks, EUI-48 and
EUI-64 addresses, host names with IDNA2008 and Punycode, hosts and ports, mailboxes, URI and IRI
references, and URI Templates. A text that is no identifier is refused with an error that carries a
stable reason and the byte where the text goes wrong.

It is the Go port of the ltr8-internet project, one library in several languages, whose hub is
[ltr8-io/ltr8-internet](https://github.com/ltr8-io/ltr8-internet). Nothing is released.

## Use

```go
import internet "github.com/ltr8-io/ltr8-internet-go"

a, err := internet.ParseIPv6("2001:DB8::1")           // a netip.Addr
n, err := internet.ParseIPv4Network("10.1.2.3/8")     // a netip.Prefix; the host bits are kept
name, err := internet.ParseHostName("Bücher.Example")
name.Unicode()                                        // "bücher.example"
name.ASCII()                                          // "xn--bcher-kva.example"
hp, err := internet.ParseHostPort("[::1]:8080")
m, err := internet.ParseMailbox("user@example.com")
r, err := internet.ParseIRI("https://example.org/a?b#c")
t, err := internet.ParseURITemplate("/users{/id}{?q,page}")
out, err := t.ExpandMap(map[string]internet.Value{"id": internet.StringValue("a b")})
```

Each read has a `Valid` form that allocates nothing for an address, a network, an EUI, an ASCII
host name and a template. A parser holds the read to options: `NewIPv4Parser(AddressOptions{Within:
...})`, `NewIPv4NetworkParser`, `NewHostNameParser`, `NewHostPortParser`, `NewMailboxParser`,
`NewURIParser`, `NewIRIParser`, `NewURITemplateParser`. Each has `Parse`, `Valid`, `Violation`,
`Options` and `Equal`. Options are a struct, with a pointer where zero is a value of its own and a
nil list for none; an option that admits nothing is refused with an `*OptionError`.

An address is a `net/netip.Addr` and a network a `net/netip.Prefix`, the host's own types. An EUI is
a `[6]byte` or a `[8]byte`. A host name, a host, a host and port, a mailbox, a reference and a
template are types of the package, since the standard library has none that holds them exactly.

### Errors

A read refuses with a typed error: `*AddressParseError`, `*NetworkParseError`, `*EUIParseError`,
`*HostParseError`, `*HostPortParseError`, `*PunycodeError`, `*IRIParseError`, `*MailboxParseError`
or `*URITemplateParseError`. Each has a `Reason`, the stable code the hub's suite names, and an
`Index`, the byte of the text where it goes wrong, or -1. The suite counts code points, and this
port counts bytes: the two agree on ASCII. A text refused by an option is refused with the
`*...ConstraintError` of its type, which names the `Constraint` and has no index. An error holds
nothing of the text: `%v`, `%+v`, `%#v` and `encoding/json` show a reason and an index and no
character of it.

### Zero values

The zero `HostName`, `Host`, `HostPort` and `Mailbox` are no value: they are empty, `IsZero` says
so, and `MarshalText` answers `ErrZero`. The zero `IRI` and the zero `URITemplate` are the empty
reference and the empty template, which are values. A zero parser is the parser of no option. A
zero `Value` is the empty string, which is defined.

### Text and JSON

A value that holds a text implements `MarshalText` and `UnmarshalText`. `UnmarshalText` reads to
the default length, and changes nothing where it refuses. A parser and a `Value` answer `ErrNoText`,
so that `encoding/json` does not write them as `{}`. Under `encoding/json/v2` (Go 1.27), `null`
sets a value to its zero, a lone surrogate or an octet that is no UTF-8 is refused before the
library is asked, and a refusal is wrapped in a `*json.SemanticError`; `TestJSONV2` holds each.

### What the host's parsers read

`netip.ParseAddr` takes zones, and an IPv4-mapped address in forms RFC 4291 does not write.
`net.ParseMAC` takes forms RFC 9542 does not name. `net.SplitHostPort` takes a host that is no name.
`net/url.Parse` takes texts that RFC 3986 refuses and `net/mail.ParseAddress` reads a display name,
a group and a comment. This library hands none of its reads to them. `netip` is used for the value,
and a zoned address is not a value here.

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

**The dependency is pinned by a pseudo-version.** `go.mod` requires ltr8-unicode-identifier-go at
`v0.0.0-20261215060704-7784ab3bcfd1`, its `main` at the merge of its first implementation, which is
not yet released or tagged. CI fetches it from its repository with `GOPRIVATE=github.com/ltr8-io/*`
and never from a proxy. It moves to its released version before this port is released. That library
brings `golang.org/x/text` in; this one never asks it for a form.

## Lengths

A text past a length is refused before any byte of it is read, with a constraint error that names
`MaxLength` and has no index. The lengths are in octets of UTF-8.

| Type | Default | Upper bound | Whose |
|---|---|---|---|
| URI, IRI and URI Template | 8,192 | 65,536 | the library's |
| Mailbox, with `AllowDotAtomDomain` | 1,024 | 8,192 | the library's |

The default is above the 8,000 octets that RFC 9110 section 4.1 asks every recipient to take. A
text longer than the upper bound is work for a parser of one's own. To raise the default:

```go
n := 65536
p, err := internet.NewURIParser(internet.IRIOptions{MaxLength: &n})
```

Nothing else has an option: a host name is bounded by RFC 1035's 253 octets and 63 a label, an
address, a network and an EUI by their formats, a host and port by the two, a mailbox without a
dot-atom domain by RFC 5321's 64 octets of a local part and its domain, and Punycode is held to 256
octets read and written (`MaxPunycodeLength`), the library's own limit. A writer is not limited:
`Expand` writes as long a text as its values make it, and a caller who expands a large value is
the one who holds it.

## Cost

Measured by `LTR8_COST=1 go test -run TestCostSearch -v` on an Apple M-series machine, Go 1.27.5,
over the texts that each read admits at its greatest, one read of each text, counting what the read
allocates. Times are of one thread and are no promise.

| Dearest text | Time per MB | Memory, as a multiple of the text |
|---|---|---|
| a URI of 65,536 octets of `?` in a query | 5.5 ms | none for `Valid`, the text once for `Parse` |
| a URI of 65,536 octets of `:` | 5.0 ms | as above |
| a template of 65,536 octets | 3.2 ms | none for `Valid`, the text once for `Parse` |
| a mailbox of 8,192 octets | 1.5 to 1.8 ms | none for `Valid`, the text once for `Parse` |
| a host name of U-labels, 412 octets | 260 ms | 594 times (245 KB per name) |
| a host name of Arabic labels, 412 octets | 175 ms | 33 times |

A host name is the dearest read per octet, and it is bounded at 253 octets of ASCII, so a name costs
at most about 110 microseconds. The writer of an expansion is not limited: one 2 MB value of a
two-octet character expands to 6 MB in 9 ms and allocates about 19 times the value.

## Standards read

RFC 3986 and 3987 (URI, IRI), RFC 4291, 4632, 5952 and 3986 section 3.2.2 (addresses), RFC 9542
(EUI), RFC 1035 and 1123 (host names), RFC 5890 to 5894 (IDNA2008) and RFC 3492 (Punycode), RFC
5321, 5322, 6531 and 6532 (mailboxes), RFC 9110 section 4.1 (lengths) and RFC 6570 (URI Templates),
with the errata of RFC 3986 5428, RFC 4291 6596, RFC 3492 265, RFC 5892 3312, RFC 5890 4823 and
4824, and RFC 6570 6937. The hub's conformance suite, at the commit `scripts/fetch-references.sh`
pins, holds the answers they leave open.



## Requirements

Go 1.26 or later. The module's one dependency is ltr8-unicode-identifier-go.

## Building

```sh
./scripts/fetch-references.sh    # the conformance suite the tests read, from the hub
test -z "$(gofmt -l .)"
go mod tidy -diff
go vet ./...
go test ./...
go test -run '^$' -fuzz FuzzRead -fuzztime 30s -fuzzminimizetime 10x .
GOARCH=386 go test ./...         # where an int has 32 bits; it runs on x86 alone
```

## Issues and contributions

Every port of the project answers the same questions, and the same version number means the same
answers in each, but for the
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
