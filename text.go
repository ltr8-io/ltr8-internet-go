package internet

import (
	"errors"
)

// ErrNoText is what a MarshalText or an UnmarshalText answers for a type that has no text form: a
// Value. Without the methods encoding/json would write such a struct as {}, with no
// error.
var ErrNoText = errors.New("internet: the type has no text form")

// ErrZero is what a MarshalText answers for the zero value of a type that is no value.
var ErrZero = errors.New("internet: the zero value is no value of the type, and has no text")

// The text of a value is its own text, which MarshalText writes as 1.0.0 did, under no format and
// held to no length. UnmarshalText reads it as the standard format does, to the default length: a
// value read under wider options is written by MarshalText, and read again by a format of them.
// encoding/json calls UnmarshalText for a JSON string and for nothing else, and encoding/json/v2
// does the same, refusing a text that is no UTF-8 before the method is asked, and wrapping its
// error in a *json.SemanticError.

// MarshalText is the name's Unicode form. The zero HostName answers ErrZero.
func (n HostName) MarshalText() ([]byte, error) {
	if n.IsZero() {
		return nil, ErrZero
	}
	return []byte(n.unicode), nil
}

// UnmarshalText reads a host name, as [StandardHostName] does. It changes nothing where it
// refuses.
func (n *HostName) UnmarshalText(text []byte) error {
	v, err := StandardHostName.ParseBytes(text, 0, len(text))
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

// UnmarshalText reads a host, as [StandardHost] does. It changes nothing where it refuses.
func (h *Host) UnmarshalText(text []byte) error {
	v, err := StandardHost.ParseBytes(text, 0, len(text))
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

// UnmarshalText reads a host and a port, as [StandardHostPort] does. It changes nothing where it
// refuses.
func (h *HostPort) UnmarshalText(text []byte) error {
	v, err := StandardHostPort.ParseBytes(text, 0, len(text))
	if err != nil {
		return err
	}
	*h = v
	return nil
}

// MarshalText is the reference as written, of any length and of the grammar it was read under. The
// zero IRI is the empty reference, and writes empty.
func (r IRI) MarshalText() ([]byte, error) { return []byte(r.text), nil }

// UnmarshalText reads an IRI reference, as [StandardIRI] does, which reads every URI reference
// too. It changes nothing where it refuses.
func (r *IRI) UnmarshalText(text []byte) error {
	v, err := StandardIRI.ParseBytes(text, 0, len(text))
	if err != nil {
		return err
	}
	*r = v
	return nil
}

// MarshalText is the mailbox as written, of the options it was read under. The zero Mailbox answers
// ErrZero.
func (m Mailbox) MarshalText() ([]byte, error) {
	if m.text == "" {
		return nil, ErrZero
	}
	return []byte(m.text), nil
}

// UnmarshalText reads a mailbox, as [StandardMailbox] does. It changes nothing where it refuses.
func (m *Mailbox) UnmarshalText(text []byte) error {
	v, err := StandardMailbox.ParseBytes(text, 0, len(text))
	if err != nil {
		return err
	}
	*m = v
	return nil
}

// MarshalText is the template as written, of any length. The zero URITemplate is the empty
// template, and writes empty.
func (t URITemplate) MarshalText() ([]byte, error) { return []byte(t.text), nil }

// UnmarshalText reads a template, as [StandardURITemplate] does. It changes nothing where it
// refuses.
func (t *URITemplate) UnmarshalText(text []byte) error {
	v, err := parseURITemplate(StandardURITemplate, text, 0, len(text))
	if err != nil {
		return err
	}
	*t = v
	return nil
}

// A type that has no text form answers ErrNoText, so that encoding/json does not write it as {}.

// MarshalText answers ErrNoText.
func (Value) MarshalText() ([]byte, error) { return nil, ErrNoText }

// UnmarshalText answers ErrNoText.
func (*Value) UnmarshalText([]byte) error { return ErrNoText }
