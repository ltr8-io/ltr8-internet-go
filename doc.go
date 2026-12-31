// Package internet reads the text forms of network identifiers, each to its RFC: IPv4 and IPv6
// addresses (RFC 3986 section 3.2.2, RFC 4291) and networks (RFC 4632), EUI-48 and EUI-64
// addresses (RFC 9542), host names by IDNA2008 (RFC 5890 to 5893) and Punycode (RFC 3492), hosts
// and ports, mailboxes (RFC 5321, RFC 5322, RFC 6531), URI and IRI references (RFC 3986,
// RFC 3987) and URI Templates (RFC 6570).
//
// An address is a [net/netip.Addr] and a network a [net/netip.Prefix], read and written by a
// format, such as [IPv4AddressFormat], made of options and shared by any number of goroutines.
// [StandardIPv4Address] and its kin are the formats of no option. A format reads a string, a range
// of one or a range of octets, to its type, to the text as given, or to a caller's type by a value
// function such as [ParseIPv4AddressValue]; it writes what it reads, and refuses to write a value
// its read would refuse in its text. [ParseIPv4Network] reads a network with the host bits kept. An
// EUI is a []byte of six or eight octets, or a uint64, read and written by an [EUIFormat]. A host
// name, a host, a host and port, a mailbox, a reference and a template are read and written by
// [HostNameFormat], [HostFormat], [HostPortFormat], [MailboxFormat], [IRIFormat] and
// [URITemplateFormat], and are values of the library's own, each of which holds its own copy of its
// text and does not change. Their zero values are described where each type is.
//
// A read refuses with a typed error that carries a [Reason], the stable code that every port gives,
// and an index, as the hub's suite states them: [*AddressSyntaxError], [*NetworkSyntaxError],
// [*EUISyntaxError], [*HostSyntaxError], [*HostPortSyntaxError], [*PunycodeSyntaxError],
// [*IRISyntaxError], [*MailboxSyntaxError] and [*URITemplateSyntaxError]. An option that narrows
// what the grammar reads, such as [IRIOptions.RefuseFragment], refuses as syntax too. A refusal by
// an option that judges the value read is a [*AddressConstraintError] and its kin, which name the
// [Constraint] and hold the option's figure as Bound, -1 for a set and for the rule of a network's
// host bits, and of a length the text's code points as Count. A text past a limit that no option
// moves, Punycode of more than 256 code points, is a [*PunycodeLimitError]. Each family's refusals
// share an interface, such as [AddressParserError] and [PunycodeError], which errors.As finds. An
// error holds nothing of the text, so that no way of printing it shows a character of it.
//
// A text is a string, which holds any bytes, and an index counts bytes. One read serves a text and
// its octets: an octet that is part of no UTF-8 character is a character that no format admits. A
// read of part of a larger text is a read of a slice of it, and an index counts from the slice's
// start.
//
// A reference and a URI Template are read to 8,192 code points by default, and a mailbox whose
// domain is any dot-atom to 1,024, which a format raises to eight times that. A length counts code
// points, each ill-formed subpart of UTF-8 as one, and is judged before the text is parsed. A host
// name, a host and port, an address, a network and an EUI are bounded by their standards, and so is
// a mailbox's local part, in octets; Punycode by itself is held to 256 code points with no option.
//
// A host name is judged by IDNA2008's rules, with RFC 5892's properties calculated from the tables
// of the Go's own unicode package and the answers of ltr8-unicode-identifier-go, so that the
// library carries no table of Unicode and moves with the Go that builds the program. UTS #46 is not
// applied: nothing is mapped, and ASCII upper case is folded alone.
//
// This is the Go port of ltr8-internet, a library that answers alike in several languages:
// https://github.com/ltr8-io/ltr8-internet.
package internet
