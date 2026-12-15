# Changelog

What each version of `ltr8-internet-go` changed. The versions are the project's, the same in every
port.

## Unreleased

The first implementation of the library. It reads IPv4 and IPv6 addresses and networks, EUI-48 and
EUI-64 addresses, host names by IDNA2008 and Punycode, hosts and ports, mailboxes, URI and IRI
references, and URI Templates, and expands a template. It passes the hub's conformance suite but for
the cases of a lone surrogate, which a Go string cannot hold.
