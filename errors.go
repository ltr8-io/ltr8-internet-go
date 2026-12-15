package internet

import "strconv"

// A Reason is the stable code of why a text is refused, the contract between the ports of the
// library: the name the hub's suite gives it. A Reason is a string, so that a code the library adds
// needs no change of a type. The reasons of each format are listed in the hub's
// conformance/cases/README.md. A minor version may add a reason, so a switch over a Reason has a
// default.
type Reason string

// The reasons of every format. A format has the ones its refusals use, and no other.
const (
	ReasonUnexpectedCharacter Reason = "UNEXPECTED_CHARACTER"
	ReasonUnexpectedEnd       Reason = "UNEXPECTED_END"
	ReasonLeadingZero         Reason = "LEADING_ZERO"
	ReasonOctetAbove255       Reason = "OCTET_ABOVE_255"
	ReasonOctetCount          Reason = "OCTET_COUNT"
	ReasonGroupTooLong        Reason = "GROUP_TOO_LONG"
	ReasonGroupCount          Reason = "GROUP_COUNT"
	ReasonSecondCompression   Reason = "SECOND_COMPRESSION"

	ReasonSlash            Reason = "SLASH"
	ReasonPrefixLength     Reason = "PREFIX_LENGTH"
	ReasonPrefixAboveWidth Reason = "PREFIX_ABOVE_WIDTH"
	ReasonAddress          Reason = "ADDRESS"

	ReasonDigit     Reason = "DIGIT"
	ReasonSeparator Reason = "SEPARATOR"
	ReasonLength    Reason = "LENGTH"

	ReasonEmpty                 Reason = "EMPTY"
	ReasonPercentEncoded        Reason = "PERCENT_ENCODED"
	ReasonTrailingDot           Reason = "TRAILING_DOT"
	ReasonEmptyLabel            Reason = "EMPTY_LABEL"
	ReasonNotAnALabel           Reason = "NOT_AN_A_LABEL"
	ReasonLabelCharacter        Reason = "LABEL_CHARACTER"
	ReasonLabelHyphen           Reason = "LABEL_HYPHEN"
	ReasonReservedHyphens       Reason = "RESERVED_HYPHENS"
	ReasonNotNFC                Reason = "NOT_NFC"
	ReasonLeadingCombiningMark  Reason = "LEADING_COMBINING_MARK"
	ReasonCharacterNotPermitted Reason = "CHARACTER_NOT_PERMITTED"
	ReasonLabelTooLong          Reason = "LABEL_TOO_LONG"
	ReasonLastLabelDigit        Reason = "LAST_LABEL_DIGIT"
	ReasonBidiRule              Reason = "BIDI_RULE"
	ReasonNameTooLong           Reason = "NAME_TOO_LONG"
	ReasonZoneIdentifier        Reason = "ZONE_IDENTIFIER"
	ReasonNotIPv6               Reason = "NOT_IPV6"
	ReasonNotIPv4               Reason = "NOT_IPV4"
	ReasonMissingAt             Reason = "MISSING_AT"
	ReasonSecondAt              Reason = "SECOND_AT"
	ReasonEmptyLocalPart        Reason = "EMPTY_LOCAL_PART"
	ReasonEmptyDomain           Reason = "EMPTY_DOMAIN"
	ReasonEmptyAtom             Reason = "EMPTY_ATOM"
	ReasonCharacter             Reason = "CHARACTER"
	ReasonLocalPartTooLong      Reason = "LOCAL_PART_TOO_LONG"
	ReasonDomain                Reason = "DOMAIN"
	ReasonDomainTooLong         Reason = "DOMAIN_TOO_LONG"
	ReasonNonASCII              Reason = "NON_ASCII"
	ReasonPercentEncoding       Reason = "PERCENT_ENCODING"
	ReasonPrivateUse            Reason = "PRIVATE_USE"
	ReasonNotUCSChar            Reason = "NOT_UCSCHAR"
	ReasonUnclosedIPLiteral     Reason = "UNCLOSED_IP_LITERAL"
	ReasonAfterIPLiteral        Reason = "AFTER_IP_LITERAL"
	ReasonIPv6Address           Reason = "IPV6_ADDRESS"
	ReasonIPFuture              Reason = "IP_FUTURE"
	ReasonPort                  Reason = "PORT"
	ReasonColonInFirstSegment   Reason = "COLON_IN_FIRST_SEGMENT"
	ReasonTooLong               Reason = "TOO_LONG"
	ReasonNotBasic              Reason = "NOT_BASIC"
	ReasonTruncated             Reason = "TRUNCATED"
	ReasonOverflow              Reason = "OVERFLOW"
	ReasonCodePoint             Reason = "CODE_POINT"
	ReasonLiteral               Reason = "LITERAL"
	ReasonUnclosedExpression    Reason = "UNCLOSED_EXPRESSION"
	ReasonReservedOperator      Reason = "RESERVED_OPERATOR"
	ReasonVariableName          Reason = "VARIABLE_NAME"
	ReasonModifier              Reason = "MODIFIER"
	ReasonUnbracketedIPv6       Reason = "UNBRACKETED_IPV6"
	ReasonHost                  Reason = "HOST"
	ReasonHostTooLong           Reason = "HOST_TOO_LONG"
	ReasonPortRange             Reason = "PORT_RANGE"
	ReasonPrefixOfComposite     Reason = "PREFIX_OF_COMPOSITE"
	ReasonNotUnicode            Reason = "NOT_UNICODE"
)

// A Constraint is the option, or the rule, that refused a text or a value, named as the hub's suite
// names it, in upper case: MAX_LENGTH is the option max_length. A minor version may add a
// constraint, so a switch over a Constraint has a default.
type Constraint string

// The constraints.
const (
	ConstraintWithin        Constraint = "WITHIN"
	ConstraintExcluding     Constraint = "EXCLUDING"
	ConstraintMinPrefix     Constraint = "MIN_PREFIX"
	ConstraintMaxPrefix     Constraint = "MAX_PREFIX"
	ConstraintZeroHostBits  Constraint = "ZERO_HOST_BITS"
	ConstraintAllowIDN      Constraint = "ALLOW_IDN"
	ConstraintMinLength     Constraint = "MIN_LENGTH"
	ConstraintMaxLength     Constraint = "MAX_LENGTH"
	ConstraintAllowRelative Constraint = "ALLOW_RELATIVE"
	ConstraintSchemes       Constraint = "SCHEMES"
	ConstraintAllowFragment Constraint = "ALLOW_FRAGMENT"
	ConstraintMaxLevel      Constraint = "MAX_LEVEL"
	ConstraintAllowNoPort   Constraint = "ALLOW_NO_PORT"
	ConstraintMinPort       Constraint = "MIN_PORT"
	ConstraintMaxPort       Constraint = "MAX_PORT"
	ConstraintNotAValue     Constraint = "VALUE"
)

// refusal is what a read finds: the reason, and the byte where the text goes wrong, or -1.
type refusal struct {
	reason Reason
	index  int
}

func (r refusal) message(what string) string {
	s := what + ": " + string(r.reason)
	if r.index >= 0 {
		s += " at byte " + strconv.Itoa(r.index)
	}
	return s
}

func constraintMessage(what string, c Constraint) string { return what + ": " + string(c) }

// A bound is the limit of a length that a refusal states, in code points. Only the message of the
// error reads it, so that no field of the error is public. An error that a caller built has none.
type bound struct {
	n   int
	set bool
}

func limitOf(n int) bound { return bound{n, true} }

// lengthMessage is a length constraint's message: the constraint, and the limit that was broken
// where the error has it.
func lengthMessage(what string, c Constraint, b bound) string {
	s := constraintMessage(what, c)
	if !b.set {
		return s
	}
	if c == ConstraintMinLength {
		return s + ", fewer than " + strconv.Itoa(b.n) + " code points"
	}
	return s + ", more than " + strconv.Itoa(b.n) + " code points"
}

// The syntax errors. Each holds a reason and an index and nothing of the text, so that no way of
// printing one shows a character of it. An index counts bytes of the text, and is -1 where the
// reason names no place.

// An AddressParseError is the refusal of a text read as an IPv4 or an IPv6 address.
type AddressParseError struct {
	Reason Reason
	Index  int
}

// Error says why, and where, and never quotes the text.
func (e *AddressParseError) Error() string {
	return refusal{e.Reason, e.Index}.message("internet: address")
}

// A NetworkParseError is the refusal of a text read as a network.
type NetworkParseError struct {
	Reason Reason
	Index  int
}

// Error says why, and where, and never quotes the text.
func (e *NetworkParseError) Error() string {
	return refusal{e.Reason, e.Index}.message("internet: network")
}

// An EUIParseError is the refusal of a text read as an EUI-48 or an EUI-64.
type EUIParseError struct {
	Reason Reason
	Index  int
}

// Error says why, and where, and never quotes the text.
func (e *EUIParseError) Error() string { return refusal{e.Reason, e.Index}.message("internet: EUI") }

// A HostParseError is the refusal of a text read as a host name or a host.
type HostParseError struct {
	Reason Reason
	Index  int
}

// Error says why, and where, and never quotes the text.
func (e *HostParseError) Error() string { return refusal{e.Reason, e.Index}.message("internet: host") }

// A PunycodeError is the refusal of a text read or written as Punycode.
type PunycodeError struct {
	Reason Reason
	Index  int
}

// Error says why, and where, and never quotes the text. For ReasonTooLong it states the limit, 256
// code points.
func (e *PunycodeError) Error() string {
	s := refusal{e.Reason, e.Index}.message("internet: Punycode")
	if e.Reason == ReasonTooLong {
		s += ", more than " + strconv.Itoa(MaxPunycodeLength) + " code points"
	}
	return s
}

// An IRIParseError is the refusal of a text read as a URI or an IRI reference.
type IRIParseError struct {
	Reason Reason
	Index  int
}

// Error says why, and where, and never quotes the text.
func (e *IRIParseError) Error() string {
	return refusal{e.Reason, e.Index}.message("internet: reference")
}

// A MailboxParseError is the refusal of a text read as a mailbox.
type MailboxParseError struct {
	Reason Reason
	Index  int
}

// Error says why, and where, and never quotes the text.
func (e *MailboxParseError) Error() string {
	return refusal{e.Reason, e.Index}.message("internet: mailbox")
}

// A URITemplateParseError is the refusal of a text read as a URI Template.
type URITemplateParseError struct {
	Reason Reason
	Index  int
}

// Error says why, and where, and never quotes the text.
func (e *URITemplateParseError) Error() string {
	return refusal{e.Reason, e.Index}.message("internet: URI Template")
}

// A HostPortParseError is the refusal of a text read as a host and a port. For every reason but
// ReasonHost and ReasonHostTooLong it holds no host's refusal; for those two, Unwrap gives the
// host's.
type HostPortParseError struct {
	Reason Reason
	Index  int
	cause  *HostParseError
}

// Error says why, and where, and never quotes the text.
func (e *HostPortParseError) Error() string {
	return refusal{e.Reason, e.Index}.message("internet: host and port")
}

// Unwrap is the host's refusal where the reason is ReasonHost or ReasonHostTooLong, and nil
// otherwise.
func (e *HostPortParseError) Unwrap() error {
	if e.cause == nil {
		return nil
	}
	return e.cause
}

// An ExpansionError is the refusal of an expansion: a value that no expansion can write. Index is
// the byte of the template where the name of the variable stands.
type ExpansionError struct {
	Reason Reason
	Index  int
}

// Error says why, and where in the template, and never quotes the template or a value.
func (e *ExpansionError) Error() string {
	return refusal{e.Reason, e.Index}.message("internet: expansion")
}

// The constraint errors. Each names the option or the rule that refused, and holds nothing of the
// text.

// An AddressConstraintError is the refusal of an address by Within or Excluding, or of a value that
// is no address.
type AddressConstraintError struct{ Constraint Constraint }

// Error names the constraint.
func (e *AddressConstraintError) Error() string {
	return constraintMessage("internet: address", e.Constraint)
}

// A NetworkConstraintError is the refusal of a network by a rule or an option.
type NetworkConstraintError struct{ Constraint Constraint }

// Error names the constraint.
func (e *NetworkConstraintError) Error() string {
	return constraintMessage("internet: network", e.Constraint)
}

// A HostNameConstraintError is the refusal of a host name by AllowIDN.
type HostNameConstraintError struct{ Constraint Constraint }

// Error names the constraint.
func (e *HostNameConstraintError) Error() string {
	return constraintMessage("internet: host name", e.Constraint)
}

// An IRIConstraintError is the refusal of a reference by an option, MinLength and MaxLength among
// them.
type IRIConstraintError struct {
	Constraint Constraint

	// limit is the length that MinLength or MaxLength set, which only the message states.
	limit bound
}

// Error names the constraint, and for a length the limit in code points.
func (e *IRIConstraintError) Error() string {
	return lengthMessage("internet: reference", e.Constraint, e.limit)
}

// A MailboxConstraintError is the refusal of a mailbox for its length, which MinLength or
// MaxLength names.
type MailboxConstraintError struct {
	Constraint Constraint

	// limit is the length that MinLength or MaxLength set, which only the message states.
	limit bound
}

// Error names the constraint, and for a length the limit in code points.
func (e *MailboxConstraintError) Error() string {
	return lengthMessage("internet: mailbox", e.Constraint, e.limit)
}

// A URITemplateConstraintError is the refusal of a template by MinLength, MaxLength or MaxLevel.
type URITemplateConstraintError struct {
	Constraint Constraint

	// limit is the length that MinLength or MaxLength set, which only the message states.
	limit bound
}

// Error names the constraint, and for a length the limit in code points.
func (e *URITemplateConstraintError) Error() string {
	return lengthMessage("internet: URI Template", e.Constraint, e.limit)
}

// A HostPortConstraintError is the refusal of a host and port by an option.
type HostPortConstraintError struct{ Constraint Constraint }

// Error names the constraint.
func (e *HostPortConstraintError) Error() string {
	return constraintMessage("internet: host and port", e.Constraint)
}

// An OptionError is the refusal of options that no parser can be made of. Option names the first
// that admits nothing or is out of range, in the order of the struct's fields. Its message holds no
// value.
type OptionError struct {
	// Option is the name of the field, as the struct has it: "MaxPrefix".
	Option string
}

// Error names the option.
func (e *OptionError) Error() string {
	return "internet: options admit nothing or are out of range: " + e.Option
}
