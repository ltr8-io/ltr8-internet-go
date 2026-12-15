package internet

import "strconv"

// A Reason is the stable code of why a text is refused, the contract between the ports of the
// library: the name the hub's suite gives it. A Reason is a string, so that a code the library adds
// needs no change of a type. The reasons of each format are listed in the hub's
// conformance/cases/README.md.
type Reason string

// The reasons of every format. A format has the ones its refusals use, and no other.
const (
	UnexpectedCharacter Reason = "UNEXPECTED_CHARACTER"
	UnexpectedEnd       Reason = "UNEXPECTED_END"
	LeadingZero         Reason = "LEADING_ZERO"
	OctetAbove255       Reason = "OCTET_ABOVE_255"
	OctetCount          Reason = "OCTET_COUNT"
	GroupTooLong        Reason = "GROUP_TOO_LONG"
	GroupCount          Reason = "GROUP_COUNT"
	SecondCompression   Reason = "SECOND_COMPRESSION"

	Slash            Reason = "SLASH"
	PrefixLength     Reason = "PREFIX_LENGTH"
	PrefixAboveWidth Reason = "PREFIX_ABOVE_WIDTH"
	Address          Reason = "ADDRESS"

	Digit     Reason = "DIGIT"
	Separator Reason = "SEPARATOR"
	Length    Reason = "LENGTH"

	Empty                 Reason = "EMPTY"
	PercentEncoded        Reason = "PERCENT_ENCODED"
	TrailingDot           Reason = "TRAILING_DOT"
	EmptyLabel            Reason = "EMPTY_LABEL"
	NotAnALabel           Reason = "NOT_AN_A_LABEL"
	LabelCharacter        Reason = "LABEL_CHARACTER"
	LabelHyphen           Reason = "LABEL_HYPHEN"
	ReservedHyphens       Reason = "RESERVED_HYPHENS"
	NotNFC                Reason = "NOT_NFC"
	LeadingCombiningMark  Reason = "LEADING_COMBINING_MARK"
	CharacterNotPermitted Reason = "CHARACTER_NOT_PERMITTED"
	LabelTooLong          Reason = "LABEL_TOO_LONG"
	LastLabelDigit        Reason = "LAST_LABEL_DIGIT"
	BidiRule              Reason = "BIDI_RULE"
	NameTooLong           Reason = "NAME_TOO_LONG"
	ZoneIdentifier        Reason = "ZONE_IDENTIFIER"
	NotIPv6               Reason = "NOT_IPV6"
	NotIPv4               Reason = "NOT_IPV4"
	MissingAt             Reason = "MISSING_AT"
	SecondAt              Reason = "SECOND_AT"
	EmptyLocalPart        Reason = "EMPTY_LOCAL_PART"
	EmptyDomain           Reason = "EMPTY_DOMAIN"
	EmptyAtom             Reason = "EMPTY_ATOM"
	Character             Reason = "CHARACTER"
	LocalPartTooLong      Reason = "LOCAL_PART_TOO_LONG"
	Domain                Reason = "DOMAIN"
	DomainTooLong         Reason = "DOMAIN_TOO_LONG"
	NonASCII              Reason = "NON_ASCII"
	PercentEncoding       Reason = "PERCENT_ENCODING"
	PrivateUse            Reason = "PRIVATE_USE"
	NotUCSChar            Reason = "NOT_UCSCHAR"
	UnclosedIPLiteral     Reason = "UNCLOSED_IP_LITERAL"
	AfterIPLiteral        Reason = "AFTER_IP_LITERAL"
	IPv6Address           Reason = "IPV6_ADDRESS"
	IPFuture              Reason = "IP_FUTURE"
	Port                  Reason = "PORT"
	ColonInFirstSegment   Reason = "COLON_IN_FIRST_SEGMENT"
	TooLong               Reason = "TOO_LONG"
	NotBasic              Reason = "NOT_BASIC"
	Truncated             Reason = "TRUNCATED"
	Overflow              Reason = "OVERFLOW"
	CodePoint             Reason = "CODE_POINT"
	Literal               Reason = "LITERAL"
	UnclosedExpression    Reason = "UNCLOSED_EXPRESSION"
	ReservedOperator      Reason = "RESERVED_OPERATOR"
	VariableName          Reason = "VARIABLE_NAME"
	Modifier              Reason = "MODIFIER"
	UnbracketedIPv6       Reason = "UNBRACKETED_IPV6"
	HostReason            Reason = "HOST"
	HostTooLong           Reason = "HOST_TOO_LONG"
	PortRange             Reason = "PORT_RANGE"
	PrefixOfComposite     Reason = "PREFIX_OF_COMPOSITE"
	NotUnicode            Reason = "NOT_UNICODE"
)

// A Constraint is the option, or the rule, that refused a text or a value, named as the hub's suite
// names it, in upper case: MAX_LENGTH is the option max_length.
type Constraint string

// The constraints.
const (
	Within        Constraint = "WITHIN"
	Excluding     Constraint = "EXCLUDING"
	MinPrefix     Constraint = "MIN_PREFIX"
	MaxPrefix     Constraint = "MAX_PREFIX"
	ZeroHostBits  Constraint = "ZERO_HOST_BITS"
	AllowIDN      Constraint = "ALLOW_IDN"
	MinLength     Constraint = "MIN_LENGTH"
	MaxLength     Constraint = "MAX_LENGTH"
	AllowRelative Constraint = "ALLOW_RELATIVE"
	Schemes       Constraint = "SCHEMES"
	AllowFragment Constraint = "ALLOW_FRAGMENT"
	MaxLevel      Constraint = "MAX_LEVEL"
	AllowNoPort   Constraint = "ALLOW_NO_PORT"
	MinPort       Constraint = "MIN_PORT"
	MaxPort       Constraint = "MAX_PORT"
	NotAValue     Constraint = "VALUE"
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

// Error says why, and where, and never quotes the text.
func (e *PunycodeError) Error() string {
	return refusal{e.Reason, e.Index}.message("internet: Punycode")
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
// HostReason and HostTooLong it holds no host's refusal; for those two, Unwrap gives the host's.
type HostPortParseError struct {
	Reason Reason
	Index  int
	cause  *HostParseError
}

// Error says why, and where, and never quotes the text.
func (e *HostPortParseError) Error() string {
	return refusal{e.Reason, e.Index}.message("internet: host and port")
}

// Unwrap is the host's refusal where the reason is HostReason or HostTooLong, and nil otherwise.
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
type IRIConstraintError struct{ Constraint Constraint }

// Error names the constraint.
func (e *IRIConstraintError) Error() string {
	return constraintMessage("internet: reference", e.Constraint)
}

// A MailboxConstraintError is the refusal of a mailbox for its length, which MinLength or
// MaxLength names.
type MailboxConstraintError struct{ Constraint Constraint }

// Error names the constraint.
func (e *MailboxConstraintError) Error() string {
	return constraintMessage("internet: mailbox", e.Constraint)
}

// A URITemplateConstraintError is the refusal of a template by MinLength, MaxLength or MaxLevel.
type URITemplateConstraintError struct{ Constraint Constraint }

// Error names the constraint.
func (e *URITemplateConstraintError) Error() string {
	return constraintMessage("internet: URI Template", e.Constraint)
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
