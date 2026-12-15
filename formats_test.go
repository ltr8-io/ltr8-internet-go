package internet_test

import "slices"

func names(lists ...[]string) []string { return slices.Concat(lists...) }

var (
	addressReasons = []string{"UNEXPECTED_CHARACTER", "UNEXPECTED_END", "LEADING_ZERO", "OCTET_ABOVE_255",
		"OCTET_COUNT", "GROUP_TOO_LONG", "GROUP_COUNT", "SECOND_COMPRESSION"}
	hostNameReasons = []string{"EMPTY", "PERCENT_ENCODED", "TRAILING_DOT", "EMPTY_LABEL", "NOT_AN_A_LABEL",
		"LABEL_CHARACTER", "LABEL_HYPHEN", "RESERVED_HYPHENS", "NOT_NFC", "LEADING_COMBINING_MARK",
		"CHARACTER_NOT_PERMITTED", "LABEL_TOO_LONG", "LAST_LABEL_DIGIT", "BIDI_RULE", "NAME_TOO_LONG"}
	referenceReasons = []string{"NON_ASCII", "CHARACTER", "PERCENT_ENCODING", "PRIVATE_USE", "NOT_UCSCHAR",
		"UNCLOSED_IP_LITERAL", "AFTER_IP_LITERAL", "IPV6_ADDRESS", "IP_FUTURE", "PORT", "COLON_IN_FIRST_SEGMENT"}
	networkOptions = []string{"min_prefix", "max_prefix", "within", "excluding"}
	lengthOptions  = []string{"min_length", "max_length"}
)

// The formats of the hub's README: their options, reasons and constraints, as the contract's reader
// holds a case to them.
var formats = map[string]suiteFormat{
	"ipv4": {options: []string{"within", "excluding"}, reasons: addressReasons[:5],
		constraints: []string{"within", "excluding"}, indexed: true, writes: true},
	"ipv6": {options: []string{"within", "excluding"}, reasons: addressReasons,
		constraints: []string{"within", "excluding"}, indexed: true, writes: true},
	"cidr4": {reasons: []string{"SLASH", "PREFIX_LENGTH", "PREFIX_ABOVE_WIDTH", "ADDRESS"}, indexed: true, writes: true},
	"cidr6": {reasons: []string{"SLASH", "PREFIX_LENGTH", "PREFIX_ABOVE_WIDTH", "ADDRESS"}, indexed: true, writes: true},
	"cidr4-network": {options: networkOptions, reasons: []string{"SLASH", "PREFIX_LENGTH", "PREFIX_ABOVE_WIDTH", "ADDRESS"},
		constraints: append(slices.Clone(networkOptions), "zero_host_bits"), defaults: []string{"zero_host_bits"},
		indexed: true, writes: true},
	"cidr6-network": {options: networkOptions, reasons: []string{"SLASH", "PREFIX_LENGTH", "PREFIX_ABOVE_WIDTH", "ADDRESS"},
		constraints: append(slices.Clone(networkOptions), "zero_host_bits"), defaults: []string{"zero_host_bits"},
		indexed: true, writes: true},
	"eui48": {reasons: []string{"DIGIT", "SEPARATOR", "LENGTH"}, indexed: true, writes: true},
	"eui64": {reasons: []string{"DIGIT", "SEPARATOR", "LENGTH"}, indexed: true, writes: true},
	"host-name": {options: []string{"allow_idn"}, constraints: []string{"allow_idn"}, reasons: hostNameReasons,
		indexed: false, writes: true},
	"host": {reasons: names(hostNameReasons, []string{"ZONE_IDENTIFIER", "NOT_IPV6", "NOT_IPV4"}, addressReasons),
		indexed: false, writes: true},
	"mailbox": {options: names(lengthOptions, []string{"allow_dot_atom_domain", "allow_internationalized"}),
		constraints: lengthOptions, defaults: []string{"max_length"},
		reasons: []string{"MISSING_AT", "SECOND_AT", "EMPTY_LOCAL_PART", "EMPTY_DOMAIN", "EMPTY_ATOM", "CHARACTER",
			"LOCAL_PART_TOO_LONG", "DOMAIN", "DOMAIN_TOO_LONG"}},
	"uri-reference": {options: names(lengthOptions, []string{"allow_relative", "schemes", "allow_fragment"}),
		constraints: names(lengthOptions, []string{"allow_relative", "schemes", "allow_fragment"}),
		defaults:    []string{"max_length"}, reasons: referenceReasons, indexed: true},
	"iri-reference": {options: names(lengthOptions, []string{"allow_relative", "schemes", "allow_fragment"}),
		constraints: names(lengthOptions, []string{"allow_relative", "schemes", "allow_fragment"}),
		defaults:    []string{"max_length"}, reasons: referenceReasons, indexed: true},
	"punycode": {reasons: []string{"TOO_LONG", "NOT_BASIC", "DIGIT", "TRUNCATED", "OVERFLOW", "CODE_POINT"},
		indexed: false, writes: true},
	"uri-template": {options: names(lengthOptions, []string{"max_level"}),
		constraints: names(lengthOptions, []string{"max_level"}), defaults: []string{"max_length"},
		reasons: []string{"LITERAL", "NOT_UCSCHAR", "PERCENT_ENCODING", "UNCLOSED_EXPRESSION", "RESERVED_OPERATOR",
			"VARIABLE_NAME", "MODIFIER"}, indexed: true},
	"uri-template-expansion": {reasons: []string{"PREFIX_OF_COMPOSITE", "NOT_UNICODE"}, writes: true},
	"host-port": {options: []string{"allow_idn", "allow_no_port", "min_port", "max_port"},
		constraints: []string{"allow_idn", "allow_no_port", "min_port", "max_port"},
		reasons: []string{"UNCLOSED_IP_LITERAL", "AFTER_IP_LITERAL", "UNBRACKETED_IPV6", "HOST", "HOST_TOO_LONG", "PORT",
			"PORT_RANGE"}, writes: true},
}
