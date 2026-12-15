# Changelog

What each version of `ltr8-internet-go` changed. The versions are the project's, the same in every
port.

## Unreleased

The first implementation of the library. It reads IPv4 and IPv6 addresses and networks, EUI-48 and
EUI-64 addresses, host names by IDNA2008 and Punycode, hosts and ports, mailboxes, URI and IRI
references, and URI Templates, and expands a template. It passes the hub's conformance suite but for
the cases of a lone surrogate, which a Go string cannot hold.

- The module requires `ltr8.io/unicode-units` v1.0.0, beside `ltr8.io/unicode-identifier`.
- An ill-formed subpart of UTF-8 is one character wherever a character is read: a host name's
  reserved hyphens (`--` at the third and fourth place) are found by characters, where each bad
  octet was one, and answered `RESERVED_HYPHENS` or `CHARACTER_NOT_PERMITTED` otherwise than the
  other ports for such a text.
- A length limit counts code points, where it counted octets: the `MinLength` and `MaxLength` of a
  URI or IRI reference, a URI Template and a mailbox of dot atoms, and Punycode's 256. The defaults
  and upper bounds are the same figures, and `MaxLength()` and the constants say code points. Each
  ill-formed subpart of UTF-8 counts one. A reference of 8,192 characters of two octets is read,
  where 8,192 octets refused it. A label's 63, a name's 253 and a local part's 64 stay octets, and
  a label's characters, 59 at most beyond ASCII, count code points.
- The message of a refused length states the limit in code points, as `internet: reference:
  MAX_LENGTH, more than 8192 code points`, and of a Punycode `TOO_LONG` the 256. No exported field
  holds the limit.
- `UnmarshalText` of a reference and a template counts code points as the parsers do.
- A refusal holds nothing of the text, as before, and a test holds it for each path that refuses.
