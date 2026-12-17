# Changelog

What each version of `ltr8.io/internet` changed. Its `MAJOR.MINOR` is the project's, the same in
every port; its patch is this port's own.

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
