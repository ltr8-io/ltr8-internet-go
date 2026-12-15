package internet

import (
	"errors"

	units "ltr8.io/unicode-units"
)

// ErrNoText is what a MarshalText or an UnmarshalText answers for a type that has no text form: a
// parser, and a Value. Without the methods encoding/json would write such a struct as {}, with no
// error.
var ErrNoText = errors.New("internet: the type has no text form")

// ErrZero is what a MarshalText answers for the zero value of a type that is no value.
var ErrZero = errors.New("internet: the zero value is no value of the type, and has no text")

// The text of a value is the text that the library writes for it, and UnmarshalText reads it as the
// Parse function does, to the default length: a value that was written longer is read again by a
// parser of a greater maximum. encoding/json calls UnmarshalText for a JSON string and for nothing
// else, and encoding/json/v2 does the same, refusing a text that is no UTF-8 before the method is
// asked, and wrapping its error in a *json.SemanticError.

// MarshalText is the name's Unicode form. The zero HostName answers ErrZero.
func (n HostName) MarshalText() ([]byte, error) {
	if n.IsZero() {
		return nil, ErrZero
	}
	return []byte(n.unicode), nil
}

// UnmarshalText reads a host name, as ParseHostName does. It changes nothing where it refuses.
func (n *HostName) UnmarshalText(text []byte) error {
	v, err := ParseHostName(string(text))
	if err != nil {
		return err
	}
	*n = v
	return nil
}

// MarshalText is the host's text, as String writes it. The zero Host answers ErrZero.
func (h Host) MarshalText() ([]byte, error) {
	if h.IsZero() {
		return nil, ErrZero
	}
	return []byte(h.String()), nil
}

// UnmarshalText reads a host, as ParseHost does. It changes nothing where it refuses.
func (h *Host) UnmarshalText(text []byte) error {
	v, err := ParseHost(string(text))
	if err != nil {
		return err
	}
	*h = v
	return nil
}

// MarshalText is the host and port's text, as String writes it. The zero HostPort answers ErrZero.
func (h HostPort) MarshalText() ([]byte, error) {
	if h.host.IsZero() {
		return nil, ErrZero
	}
	return []byte(h.String()), nil
}

// UnmarshalText reads a host and a port, as ParseHostPort does. It changes nothing where it
// refuses.
func (h *HostPort) UnmarshalText(text []byte) error {
	v, err := ParseHostPort(string(text))
	if err != nil {
		return err
	}
	*h = v
	return nil
}

// MarshalText is the reference as written. The zero IRI is the empty reference, and writes empty.
func (r IRI) MarshalText() ([]byte, error) { return []byte(r.text), nil }

// UnmarshalText reads an IRI reference, as ParseIRI does, which reads every URI reference too. It
// changes nothing where it refuses.
func (r *IRI) UnmarshalText(text []byte) error {
	if units.LongerThanCodePointsBytes(text, DefaultReferenceMaxLength) {
		return &IRIConstraintError{ConstraintMaxLength, limitOf(DefaultReferenceMaxLength)}
	}
	v, err := IRIParser{iri: true}.read(string(text), true)
	if err != nil {
		return err
	}
	*r = v
	return nil
}

// MarshalText is the mailbox as written. The zero Mailbox answers ErrZero.
func (m Mailbox) MarshalText() ([]byte, error) {
	if m.text == "" {
		return nil, ErrZero
	}
	return []byte(m.text), nil
}

// UnmarshalText reads a mailbox, as ParseMailbox does. It changes nothing where it refuses.
func (m *Mailbox) UnmarshalText(text []byte) error {
	v, err := ParseMailbox(string(text))
	if err != nil {
		return err
	}
	*m = v
	return nil
}

// MarshalText is the template as written. The zero URITemplate is the empty template, and writes
// empty.
func (t URITemplate) MarshalText() ([]byte, error) { return []byte(t.text), nil }

// UnmarshalText reads a template, as ParseURITemplate does. It changes nothing where it refuses.
func (t *URITemplate) UnmarshalText(text []byte) error {
	if units.LongerThanCodePointsBytes(text, DefaultTemplateMaxLength) {
		return &URITemplateConstraintError{ConstraintMaxLength, limitOf(DefaultTemplateMaxLength)}
	}
	v, err := URITemplateParser{}.read(string(text))
	if err != nil {
		return err
	}
	*t = v
	return nil
}

// A type that has no text form answers ErrNoText, so that encoding/json does not write it as {}.

// MarshalText answers ErrNoText.
func (IPv4Parser) MarshalText() ([]byte, error) { return nil, ErrNoText }

// UnmarshalText answers ErrNoText.
func (*IPv4Parser) UnmarshalText([]byte) error { return ErrNoText }

// MarshalText answers ErrNoText.
func (IPv6Parser) MarshalText() ([]byte, error) { return nil, ErrNoText }

// UnmarshalText answers ErrNoText.
func (*IPv6Parser) UnmarshalText([]byte) error { return ErrNoText }

// MarshalText answers ErrNoText.
func (IPv4NetworkParser) MarshalText() ([]byte, error) { return nil, ErrNoText }

// UnmarshalText answers ErrNoText.
func (*IPv4NetworkParser) UnmarshalText([]byte) error { return ErrNoText }

// MarshalText answers ErrNoText.
func (IPv6NetworkParser) MarshalText() ([]byte, error) { return nil, ErrNoText }

// UnmarshalText answers ErrNoText.
func (*IPv6NetworkParser) UnmarshalText([]byte) error { return ErrNoText }

// MarshalText answers ErrNoText.
func (HostNameParser) MarshalText() ([]byte, error) { return nil, ErrNoText }

// UnmarshalText answers ErrNoText.
func (*HostNameParser) UnmarshalText([]byte) error { return ErrNoText }

// MarshalText answers ErrNoText.
func (HostPortParser) MarshalText() ([]byte, error) { return nil, ErrNoText }

// UnmarshalText answers ErrNoText.
func (*HostPortParser) UnmarshalText([]byte) error { return ErrNoText }

// MarshalText answers ErrNoText.
func (IRIParser) MarshalText() ([]byte, error) { return nil, ErrNoText }

// UnmarshalText answers ErrNoText.
func (*IRIParser) UnmarshalText([]byte) error { return ErrNoText }

// MarshalText answers ErrNoText.
func (MailboxParser) MarshalText() ([]byte, error) { return nil, ErrNoText }

// UnmarshalText answers ErrNoText.
func (*MailboxParser) UnmarshalText([]byte) error { return ErrNoText }

// MarshalText answers ErrNoText.
func (URITemplateParser) MarshalText() ([]byte, error) { return nil, ErrNoText }

// UnmarshalText answers ErrNoText.
func (*URITemplateParser) UnmarshalText([]byte) error { return ErrNoText }

// MarshalText answers ErrNoText.
func (Value) MarshalText() ([]byte, error) { return nil, ErrNoText }

// UnmarshalText answers ErrNoText.
func (*Value) UnmarshalText([]byte) error { return ErrNoText }
