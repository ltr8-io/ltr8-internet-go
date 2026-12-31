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

	ReasonEmpty                  Reason = "EMPTY"
	ReasonPercentEncoded         Reason = "PERCENT_ENCODED"
	ReasonTrailingDot            Reason = "TRAILING_DOT"
	ReasonEmptyLabel             Reason = "EMPTY_LABEL"
	ReasonInternationalizedLabel Reason = "INTERNATIONALIZED_LABEL"
	ReasonNotAnALabel            Reason = "NOT_AN_A_LABEL"
	ReasonLabelCharacter         Reason = "LABEL_CHARACTER"
	ReasonLabelHyphen            Reason = "LABEL_HYPHEN"
	ReasonReservedHyphens        Reason = "RESERVED_HYPHENS"
	ReasonNotNFC                 Reason = "NOT_NFC"
	ReasonLeadingCombiningMark   Reason = "LEADING_COMBINING_MARK"
	ReasonCharacterNotPermitted  Reason = "CHARACTER_NOT_PERMITTED"
	ReasonLabelTooLong           Reason = "LABEL_TOO_LONG"
	ReasonLastLabelDigit         Reason = "LAST_LABEL_DIGIT"
	ReasonBidiRule               Reason = "BIDI_RULE"
	ReasonNameTooLong            Reason = "NAME_TOO_LONG"
	ReasonZoneIdentifier         Reason = "ZONE_IDENTIFIER"
	ReasonNotIPv6                Reason = "NOT_IPV6"
	ReasonNotIPv4                Reason = "NOT_IPV4"
	ReasonMissingAt              Reason = "MISSING_AT"
	ReasonSecondAt               Reason = "SECOND_AT"
	ReasonEmptyLocalPart         Reason = "EMPTY_LOCAL_PART"
	ReasonEmptyDomain            Reason = "EMPTY_DOMAIN"
	ReasonEmptyAtom              Reason = "EMPTY_ATOM"
	ReasonCharacter              Reason = "CHARACTER"
	ReasonLocalPartTooLong       Reason = "LOCAL_PART_TOO_LONG"
	ReasonDomain                 Reason = "DOMAIN"
	ReasonDomainTooLong          Reason = "DOMAIN_TOO_LONG"
	ReasonNonASCII               Reason = "NON_ASCII"
	ReasonPercentEncoding        Reason = "PERCENT_ENCODING"
	ReasonPrivateUse             Reason = "PRIVATE_USE"
	ReasonNotUCSChar             Reason = "NOT_UCSCHAR"
	ReasonUnclosedIPLiteral      Reason = "UNCLOSED_IP_LITERAL"
	ReasonAfterIPLiteral         Reason = "AFTER_IP_LITERAL"
	ReasonIPv6Address            Reason = "IPV6_ADDRESS"
	ReasonIPFuture               Reason = "IP_FUTURE"
	ReasonPort                   Reason = "PORT"
	ReasonColonInFirstSegment    Reason = "COLON_IN_FIRST_SEGMENT"
	ReasonMissingScheme          Reason = "MISSING_SCHEME"
	ReasonFragment               Reason = "FRAGMENT"
	ReasonNotBasic               Reason = "NOT_BASIC"
	ReasonTruncated              Reason = "TRUNCATED"
	ReasonOverflow               Reason = "OVERFLOW"
	ReasonCodePoint              Reason = "CODE_POINT"
	ReasonLiteral                Reason = "LITERAL"
	ReasonUnclosedExpression     Reason = "UNCLOSED_EXPRESSION"
	ReasonReservedOperator       Reason = "RESERVED_OPERATOR"
	ReasonVariableName           Reason = "VARIABLE_NAME"
	ReasonModifier               Reason = "MODIFIER"
	ReasonUnbracketedIPv6        Reason = "UNBRACKETED_IPV6"
	ReasonHost                   Reason = "HOST"
	ReasonHostTooLong            Reason = "HOST_TOO_LONG"
	ReasonMissingPort            Reason = "MISSING_PORT"
	ReasonPortRange              Reason = "PORT_RANGE"
	ReasonPrefixOfComposite      Reason = "PREFIX_OF_COMPOSITE"
	ReasonNotUnicode             Reason = "NOT_UNICODE"
)

// A Constraint is the option, or the rule, that refused a text or a value, named as the hub's suite
// names it, in upper case: MAX_LENGTH is the option max_length. A minor version may add a
// constraint, so a switch over a Constraint has a default.
type Constraint string

// The constraints.
const (
	ConstraintWithin       Constraint = "WITHIN"
	ConstraintExcluding    Constraint = "EXCLUDING"
	ConstraintMinPrefix    Constraint = "MIN_PREFIX"
	ConstraintMaxPrefix    Constraint = "MAX_PREFIX"
	ConstraintZeroHostBits Constraint = "ZERO_HOST_BITS"
	ConstraintMinLength    Constraint = "MIN_LENGTH"
	ConstraintMaxLength    Constraint = "MAX_LENGTH"
	ConstraintSchemes      Constraint = "SCHEMES"
	ConstraintMaxLevel     Constraint = "MAX_LEVEL"
	ConstraintMinPort      Constraint = "MIN_PORT"
	ConstraintMaxPort      Constraint = "MAX_PORT"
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

// lengthMessage is a length constraint's message: the constraint, and the figure that the length
// was held to, in code points, where the error has it. A Bound of -1 is none and 0 or more is a
// figure: a caller that builds the error sets Bound, since the zero value is 0.
func lengthMessage(what string, c Constraint, bound int64) string {
	s := constraintMessage(what, c)
	if bound < 0 || c != ConstraintMinLength && c != ConstraintMaxLength {
		return s
	}
	if c == ConstraintMinLength {
		return s + ", fewer than " + strconv.FormatInt(bound, 10) + " code points"
	}
	return s + ", more than " + strconv.FormatInt(bound, 10) + " code points"
}

// The syntax errors. Each holds a reason and an index and nothing of the text, so that no way of
// printing one shows a character of it. An index counts bytes of the text, and is -1 where the
// reason names no place.

// An AddressSyntaxError is the refusal of a text read as an IPv4 or an IPv6 address.
type AddressSyntaxError struct {
	Reason Reason
	Index  int
}

// Error says why, and where, and never quotes the text.
func (e *AddressSyntaxError) Error() string {
	return refusal{e.Reason, e.Index}.message("internet: address")
}

// A NetworkSyntaxError is the refusal of a text read as a network.
type NetworkSyntaxError struct {
	Reason Reason
	Index  int
}

// Error says why, and where, and never quotes the text.
func (e *NetworkSyntaxError) Error() string {
	return refusal{e.Reason, e.Index}.message("internet: network")
}

// An EUISyntaxError is the refusal of a text read as an EUI-48 or an EUI-64.
type EUISyntaxError struct {
	Reason Reason
	Index  int
}

// Error says why, and where, and never quotes the text.
func (e *EUISyntaxError) Error() string { return refusal{e.Reason, e.Index}.message("internet: EUI") }

// A HostSyntaxError is the refusal of a text read as a host name or a host.
type HostSyntaxError struct {
	Reason Reason
	Index  int
}

// Error says why, and where, and never quotes the text.
func (e *HostSyntaxError) Error() string { return refusal{e.Reason, e.Index}.message("internet: host") }

// A PunycodeSyntaxError is the refusal of a text read or written as Punycode that no limit
// explains: an integer past 2^31 - 1, a code point that is no Unicode, a character that is no
// digit.
type PunycodeSyntaxError struct {
	Reason Reason
	Index  int
}

// Error says why, and where, and never quotes the text.
func (e *PunycodeSyntaxError) Error() string {
	return refusal{e.Reason, e.Index}.message("internet: Punycode")
}

// A Limit is a bound that no option moves: a caller must store the value another way, or use
// another reader. Its text is the suite's. A minor version may add one, so a switch over a Limit
// has a default.
type Limit string

// The limits.
const (
	// LimitTooLong: Punycode of more than 256 code points, read, or written from a text whose
	// Punycode would be longer.
	LimitTooLong Limit = "TOO_LONG"
)

// A PunycodeLimitError is the refusal of a text read or written as Punycode that is past a [Limit].
// It holds the limit, its figure and an index, and nothing of the text.
type PunycodeLimitError struct {
	// Limit is the limit that the text is past.
	Limit Limit
	// Bound is the limit's figure: 256 code points.
	Bound int64
	// Index counts bytes from the start of the text read, and is -1 of a text written.
	Index int
}

// Error says which limit, its figure and where, and never quotes the text.
func (e *PunycodeLimitError) Error() string {
	s := "internet: Punycode: " + string(e.Limit)
	if e.Index >= 0 {
		s += " at byte " + strconv.Itoa(e.Index)
	}
	return s + ", more than " + strconv.FormatInt(e.Bound, 10) + " code points"
}

// reasonTooLong is the reason that a Punycode read or write fails with past its limit, which a
// caller sees as [LimitTooLong].
const reasonTooLong = "TOO_LONG"

// punycodeRefusal is the error of a failure of a read or a write of Punycode: a limit error for
// the one past 256 code points, and a syntax error for any other.
func punycodeRefusal(f refusal) error {
	if f.reason == reasonTooLong {
		return &PunycodeLimitError{Limit: LimitTooLong, Bound: MaxPunycodeLength, Index: f.index}
	}
	return &PunycodeSyntaxError{f.reason, f.index}
}

// An IRISyntaxError is the refusal of a text read as a URI or an IRI reference.
type IRISyntaxError struct {
	Reason Reason
	Index  int
}

// Error says why, and where, and never quotes the text.
func (e *IRISyntaxError) Error() string {
	return refusal{e.Reason, e.Index}.message("internet: reference")
}

// A MailboxSyntaxError is the refusal of a text read as a mailbox.
type MailboxSyntaxError struct {
	Reason Reason
	Index  int
}

// Error says why, and where, and never quotes the text.
func (e *MailboxSyntaxError) Error() string {
	return refusal{e.Reason, e.Index}.message("internet: mailbox")
}

// A URITemplateSyntaxError is the refusal of a text read as a URI Template.
type URITemplateSyntaxError struct {
	Reason Reason
	Index  int
}

// Error says why, and where, and never quotes the text.
func (e *URITemplateSyntaxError) Error() string {
	return refusal{e.Reason, e.Index}.message("internet: URI Template")
}

// A HostPortSyntaxError is the refusal of a text read as a host and a port. For every reason but
// ReasonHost and ReasonHostTooLong it holds no host's refusal; for those two, Unwrap gives the
// host's.
type HostPortSyntaxError struct {
	Reason Reason
	Index  int
	cause  *HostSyntaxError
}

// Error says why, and where, and never quotes the text.
func (e *HostPortSyntaxError) Error() string {
	return refusal{e.Reason, e.Index}.message("internet: host and port")
}

// Unwrap is the host's refusal where the reason is ReasonHost or ReasonHostTooLong, and nil
// otherwise.
func (e *HostPortSyntaxError) Unwrap() error {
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
// text. Each has a Bound: the figure of the option that was broken, where that figure is a whole
// number, and -1 for a constraint with no such figure, a set or a rule. It is never a figure read
// from the text: of a port, a prefix length or a level read, a caller's refusal is handed it, and
// the library's own error holds none. A caller that builds the error sets Bound, since Go's zero
// value is 0, and -1 means none.

// An AddressConstraintError is the refusal of an address by Within or Excluding, or of a value that
// is no address.
type AddressConstraintError struct {
	Constraint Constraint

	// Bound is -1: Within and Excluding are sets of networks, and have no figure.
	Bound int64
}

// Error names the constraint.
func (e *AddressConstraintError) Error() string {
	return constraintMessage("internet: address", e.Constraint)
}

// A NetworkConstraintError is the refusal of a network by a rule or an option.
type NetworkConstraintError struct {
	Constraint Constraint

	// Bound is the MinPrefix or the MaxPrefix that the prefix length was held to, and -1 for
	// ZeroHostBits, Within and Excluding. It is the option's figure, or its default's, and never
	// the prefix length read.
	Bound int64
}

// Error names the constraint.
func (e *NetworkConstraintError) Error() string {
	return constraintMessage("internet: network", e.Constraint)
}

// An IRIConstraintError is the refusal of a reference by MinLength, MaxLength or Schemes.
type IRIConstraintError struct {
	Constraint Constraint

	// Count is the text's length in code points, each ill-formed subpart of UTF-8 as one, where
	// the text was refused for its length, and -1 for every other constraint: of a write, the text
	// it would have written. It is a figure and nothing of the text.
	Count int64

	// Bound is the MinLength or the MaxLength that the text was held to, in code points, and -1 for
	// every other constraint. It is the option's figure and nothing of the text. A caller that
	// builds the error sets Bound, since Go's zero value is 0, and -1 means none.
	Bound int64
}

// Error names the constraint, and for a length the figure in code points.
func (e *IRIConstraintError) Error() string {
	return lengthMessage("internet: reference", e.Constraint, e.Bound)
}

// A MailboxConstraintError is the refusal of a mailbox for its length, which MinLength or
// MaxLength names.
type MailboxConstraintError struct {
	Constraint Constraint

	// Count is the text's length in code points, each ill-formed subpart of UTF-8 as one, where
	// the text was refused for its length, and -1 for every other constraint: of a write, the text
	// it would have written. It is a figure and nothing of the text.
	Count int64

	// Bound is the MinLength or the MaxLength that the text was held to, in code points, and -1 for
	// every other constraint. It is the option's figure and nothing of the text. A caller that
	// builds the error sets Bound, since Go's zero value is 0, and -1 means none.
	Bound int64
}

// Error names the constraint, and for a length the figure in code points.
func (e *MailboxConstraintError) Error() string {
	return lengthMessage("internet: mailbox", e.Constraint, e.Bound)
}

// A URITemplateConstraintError is the refusal of a template by MinLength, MaxLength or MaxLevel.
type URITemplateConstraintError struct {
	Constraint Constraint

	// Count is the text's length in code points, each ill-formed subpart of UTF-8 as one, where
	// the text was refused for its length, and -1 for every other constraint: of a write, the text
	// it would have written. It is a figure and nothing of the text.
	Count int64

	// Bound is the MinLength or the MaxLength that the text was held to, in code points, or the
	// MaxLevel that the template's level was held to, and -1 for every other constraint. It is the
	// option's figure, or its default's, and never the level read. A caller that builds the error
	// sets Bound, since Go's zero value is 0, and -1 means none.
	Bound int64
}

// Error names the constraint, and for a length the figure in code points.
func (e *URITemplateConstraintError) Error() string {
	return lengthMessage("internet: URI Template", e.Constraint, e.Bound)
}

// A HostPortConstraintError is the refusal of a host and port's port by MinPort or MaxPort.
type HostPortConstraintError struct {
	Constraint Constraint

	// Bound is the MinPort or the MaxPort that the port was held to: the option's figure, and never
	// the port read.
	Bound int64
}

// Error names the constraint.
func (e *HostPortConstraintError) Error() string {
	return constraintMessage("internet: host and port", e.Constraint)
}

// An OptionError is the refusal of options that no format can be made of. Option names the first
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

// The interfaces of a family's refusals. Each holds the errors of one family that share a syntax
// error, and no other type implements it. A caller finds any with errors.As and a pointer to the
// interface. A later version may add a kind of refusal, so a type switch over one has a default.

// An AddressParserError is a refusal of a read of an IPv4 or an IPv6 address: a
// [*AddressSyntaxError] or an [*AddressConstraintError].
type AddressParserError interface {
	error
	addressParserError()
}

func (*AddressSyntaxError) addressParserError()     {}
func (*AddressConstraintError) addressParserError() {}

// A NetworkParserError is a refusal of a read of a network: a [*NetworkSyntaxError] or a
// [*NetworkConstraintError].
type NetworkParserError interface {
	error
	networkParserError()
}

func (*NetworkSyntaxError) networkParserError()     {}
func (*NetworkConstraintError) networkParserError() {}

// A HostParserError is a refusal of a read of a host name or a host: a [*HostSyntaxError], since no
// option of either refuses as a constraint.
type HostParserError interface {
	error
	hostParserError()
}

func (*HostSyntaxError) hostParserError() {}

// A PunycodeError is a refusal of a read or a write of Punycode: a [*PunycodeSyntaxError] or a
// [*PunycodeLimitError].
type PunycodeError interface {
	error
	punycodeError()
}

func (*PunycodeSyntaxError) punycodeError() {}
func (*PunycodeLimitError) punycodeError()  {}

// An IRIParserError is a refusal of a read of a URI or an IRI reference: an [*IRISyntaxError] or
// an [*IRIConstraintError].
type IRIParserError interface {
	error
	iriParserError()
}

func (*IRISyntaxError) iriParserError()     {}
func (*IRIConstraintError) iriParserError() {}

// A MailboxParserError is a refusal of a read of a mailbox: a [*MailboxSyntaxError] or a
// [*MailboxConstraintError].
type MailboxParserError interface {
	error
	mailboxParserError()
}

func (*MailboxSyntaxError) mailboxParserError()     {}
func (*MailboxConstraintError) mailboxParserError() {}

// A URITemplateParserError is a refusal of a read of a URI Template: a [*URITemplateSyntaxError] or
// a [*URITemplateConstraintError]. An [*ExpansionError] is none.
type URITemplateParserError interface {
	error
	uriTemplateParserError()
}

func (*URITemplateSyntaxError) uriTemplateParserError()     {}
func (*URITemplateConstraintError) uriTemplateParserError() {}

// A HostPortParserError is a refusal of a read of a host and a port: a [*HostPortSyntaxError] or a
// [*HostPortConstraintError].
type HostPortParserError interface {
	error
	hostPortParserError()
}

func (*HostPortSyntaxError) hostPortParserError()     {}
func (*HostPortConstraintError) hostPortParserError() {}

// A TextReason is why a value has no text that a format writes: what the value holds that no form
// of the format spells. It is a reason of its own, and no [Reason] of a text, and one fault has one
// TextReason in every format that can meet it. A later version may add one, so a switch over a
// TextReason has a default.
type TextReason string

// The reasons of a value that has no text.
const (
	// TextReasonScopedAddress: an IPv6 address with a zone, which RFC 4291's text has no place
	// for, written by a format of an IPv6 address or of an IPv4 address.
	TextReasonScopedAddress TextReason = "SCOPED_ADDRESS"
	// TextReasonEUIWidth: an EUI of another width than the format's: octets of another length, or
	// a number with a bit set above the 48th for an EUI-48.
	TextReasonEUIWidth TextReason = "EUI_WIDTH"
	// TextReasonPrefixLength: a network whose prefix length is outside 0 to the width of its
	// family's address, 32 for IPv4 and 128 for IPv6, as a [net/netip.Prefix] that PrefixFrom made
	// of another length holds.
	TextReasonPrefixLength TextReason = "PREFIX_LENGTH"
	// TextReasonPort: a port outside 0 to 65535 that is not -1, which a write by parts is handed
	// for no port.
	TextReasonPort TextReason = "PORT"
	// TextReasonZeroAddress: the zero [net/netip.Addr], which is no address, or the
	// zero [net/netip.Prefix], whose address it is.
	TextReasonZeroAddress TextReason = "ZERO_ADDRESS"
)

// A TextError is the refusal of a write of a value that no text of the format spells. It names no
// index, since there is no text, and holds nothing of the value.
type TextError struct {
	// Reason is what the value holds that the format has no text for.
	Reason TextReason
}

// Error says what the value holds, and shows none of it.
func (e *TextError) Error() string {
	return "internet: the value has no text of the format: " + string(e.Reason)
}
