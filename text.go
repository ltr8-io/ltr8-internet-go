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

// The text of a value is what the standard format writes, and UnmarshalText reads it as the
// standard format does, to the default length: a value read under wider options is written and read
// again by a format of them, and MarshalText refuses it as the standard format's write does.
// encoding/json calls UnmarshalText for a JSON string and for nothing else, and encoding/json/v2
// does the same, refusing a text that is no UTF-8 before the method is asked, and wrapping its
// error in a *json.SemanticError.

// MarshalText is the name's Unicode form, as [StandardHostName] writes it. The zero HostName
// answers ErrZero.
func (n HostName) MarshalText() ([]byte, error) {
	if n.IsZero() {
		return nil, ErrZero
	}
	return StandardHostName.Append(nil, n)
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

// MarshalText is the host's text, as [StandardHost] writes it, which is as String writes it. The
// zero Host answers ErrZero.
func (h Host) MarshalText() ([]byte, error) {
	if h.IsZero() {
		return nil, ErrZero
	}
	return StandardHost.Append(nil, h)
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

// MarshalText is the host and port's text, as [StandardHostPort] writes it, which is as String
// writes it. The zero HostPort answers ErrZero.
func (h HostPort) MarshalText() ([]byte, error) {
	if h.host.IsZero() {
		return nil, ErrZero
	}
	return StandardHostPort.Append(nil, h)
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

// MarshalText is the reference as written, where [StandardIRI] writes it: a reference of more than
// 8,192 code points is refused, as UnmarshalText would refuse its text. The zero IRI is the empty
// reference, and writes empty.
func (r IRI) MarshalText() ([]byte, error) { return StandardIRI.Append(nil, r) }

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

// MarshalText is the mailbox as written, where [StandardMailbox] writes it: a mailbox read under
// AllowDotAtomDomain or AllowInternationalized that RFC 5321's mailbox does not hold is refused, as
// UnmarshalText would refuse its text. The zero Mailbox answers ErrZero.
func (m Mailbox) MarshalText() ([]byte, error) {
	if m.text == "" {
		return nil, ErrZero
	}
	return StandardMailbox.Append(nil, m)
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

// MarshalText is the template as written, where [StandardURITemplate] writes it: a template of more
// than 8,192 code points is refused, as UnmarshalText would refuse its text. The zero URITemplate
// is the empty template, and writes empty.
func (t URITemplate) MarshalText() ([]byte, error) { return StandardURITemplate.Append(nil, t) }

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
