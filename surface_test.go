package internet_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The surface is what the hub's docs/surface.md lists for the Go and nothing more: what is public
// after 1.0.0 cannot be taken away. A name added here is added to the hub's docs/surface.md too.
var wantSurface = []string{
	"AddrText", "AddressConstraintError", "AddressConstraintError.Constraint",
	"AddressConstraintError.Error", "AddressParserError", "AddressSyntaxError",
	"AddressSyntaxError.Error", "AddressSyntaxError.Index", "AddressSyntaxError.Reason",
	"Constraint", "ConstraintAllowFragment", "ConstraintAllowIDN", "ConstraintAllowNoPort",
	"ConstraintAllowRelative", "ConstraintExcluding", "ConstraintMaxLength", "ConstraintMaxLevel",
	"ConstraintMaxPort", "ConstraintMaxPrefix", "ConstraintMinLength", "ConstraintMinPort",
	"ConstraintMinPrefix", "ConstraintSchemes", "ConstraintWithin", "ConstraintZeroHostBits",
	"DecodePunycode", "DefaultMailboxMaxLength", "DefaultReferenceMaxLength",
	"DefaultTemplateMaxLength", "EUI48", "EUI64", "EUIFormat", "EUIFormat.Append",
	"EUIFormat.AppendString", "EUIFormat.AppendUint64", "EUIFormat.Parse", "EUIFormat.ParseBytes",
	"EUIFormat.ParseRange", "EUIFormat.ParseString", "EUIFormat.ParseStringBytes",
	"EUIFormat.ParseStringRange", "EUIFormat.ParseUint64", "EUIFormat.ParseUint64Bytes",
	"EUIFormat.ParseUint64Range", "EUIFormat.TryParse", "EUIFormat.TryParseBytes",
	"EUIFormat.TryParseRange", "EUIFormat.TryParseString", "EUIFormat.TryParseStringBytes",
	"EUIFormat.TryParseStringRange", "EUIFormat.TryParseUint64", "EUIFormat.TryParseUint64Bytes",
	"EUIFormat.TryParseUint64Range", "EUIFormat.Valid", "EUIFormat.ValidBytes",
	"EUIFormat.ValidRange", "EUIFormat.Width", "EUIFormat.Writable", "EUIFormat.WritableString",
	"EUIFormat.WritableUint64", "EUIOptions", "EUIOptions.ReadRefusal", "EUIOptions.Width",
	"EUIOptions.WriteRefusal", "EUIReadRefusal", "EUISyntaxError", "EUISyntaxError.Error",
	"EUISyntaxError.Index", "EUISyntaxError.Reason", "EUIWidth", "EUIWriteRefusal",
	"EncodePunycode", "ErrNoText", "ErrZero", "ExpansionError", "ExpansionError.Error",
	"ExpansionError.Index", "ExpansionError.Reason", "Grammar", "GrammarIRI", "GrammarURI", "Host",
	"Host.Addr", "Host.IsZero", "Host.MarshalText", "Host.Name", "Host.String",
	"Host.UnmarshalText", "HostFormat", "HostFormat.Append", "HostFormat.AppendIPv4Bits",
	"HostFormat.AppendIPv6Bits", "HostFormat.AppendString", "HostFormat.Parse",
	"HostFormat.ParseBytes", "HostFormat.ParseRange", "HostFormat.ParseString",
	"HostFormat.ParseStringBytes", "HostFormat.ParseStringRange", "HostFormat.TryParse",
	"HostFormat.TryParseBytes", "HostFormat.TryParseRange", "HostFormat.TryParseString",
	"HostFormat.TryParseStringBytes", "HostFormat.TryParseStringRange", "HostFormat.Valid",
	"HostFormat.ValidBytes", "HostFormat.ValidRange", "HostFormat.Writable",
	"HostFormat.WritableIPv4Bits", "HostFormat.WritableIPv6Bits", "HostFormat.WritableString",
	"HostName", "HostName.ASCII", "HostName.IsZero", "HostName.MarshalText", "HostName.String",
	"HostName.Unicode", "HostName.UnmarshalText", "HostNameConstraintError",
	"HostNameConstraintError.Constraint", "HostNameConstraintError.Error", "HostNameFormat",
	"HostNameFormat.AllowIDN", "HostNameFormat.Append", "HostNameFormat.AppendString",
	"HostNameFormat.Parse", "HostNameFormat.ParseBytes", "HostNameFormat.ParseRange",
	"HostNameFormat.ParseString", "HostNameFormat.ParseStringBytes",
	"HostNameFormat.ParseStringRange", "HostNameFormat.TryParse", "HostNameFormat.TryParseBytes",
	"HostNameFormat.TryParseRange", "HostNameFormat.TryParseString",
	"HostNameFormat.TryParseStringBytes", "HostNameFormat.TryParseStringRange",
	"HostNameFormat.Valid", "HostNameFormat.ValidBytes", "HostNameFormat.ValidRange",
	"HostNameFormat.Writable", "HostNameFormat.WritableString", "HostNameOptions",
	"HostNameOptions.AllowIDN", "HostNameOptions.ReadRefusal", "HostNameOptions.WriteRefusal",
	"HostNameReadRefusal", "HostNameWriteRefusal", "HostOfAddr", "HostOfName", "HostOptions",
	"HostOptions.ReadRefusal", "HostOptions.WriteRefusal", "HostParserError", "HostPort",
	"HostPort.Host", "HostPort.MarshalText", "HostPort.Port", "HostPort.String",
	"HostPort.UnmarshalText", "HostPortConstraintError", "HostPortConstraintError.Constraint",
	"HostPortConstraintError.Error", "HostPortFormat", "HostPortFormat.AllowIDN",
	"HostPortFormat.AllowNoPort", "HostPortFormat.Append", "HostPortFormat.AppendIPv4Bits",
	"HostPortFormat.AppendIPv6Bits", "HostPortFormat.AppendString", "HostPortFormat.MaxPort",
	"HostPortFormat.MinPort", "HostPortFormat.Parse", "HostPortFormat.ParseBytes",
	"HostPortFormat.ParseRange", "HostPortFormat.ParseString", "HostPortFormat.ParseStringBytes",
	"HostPortFormat.ParseStringRange", "HostPortFormat.TryParse", "HostPortFormat.TryParseBytes",
	"HostPortFormat.TryParseRange", "HostPortFormat.TryParseString",
	"HostPortFormat.TryParseStringBytes", "HostPortFormat.TryParseStringRange",
	"HostPortFormat.Valid", "HostPortFormat.ValidBytes", "HostPortFormat.ValidRange",
	"HostPortFormat.Writable", "HostPortFormat.WritableIPv4Bits", "HostPortFormat.WritableIPv6Bits",
	"HostPortFormat.WritableString", "HostPortOptions", "HostPortOptions.AllowIDN",
	"HostPortOptions.AllowNoPort", "HostPortOptions.MaxPort", "HostPortOptions.MinPort",
	"HostPortOptions.ReadRefusal", "HostPortOptions.WriteRefusal", "HostPortParserError",
	"HostPortReadRefusal", "HostPortSyntaxError", "HostPortSyntaxError.Error",
	"HostPortSyntaxError.Index", "HostPortSyntaxError.Reason", "HostPortSyntaxError.Unwrap",
	"HostPortWriteRefusal", "HostReadRefusal", "HostSyntaxError", "HostSyntaxError.Error",
	"HostSyntaxError.Index", "HostSyntaxError.Reason", "HostWriteRefusal", "IDNABidiViolation",
	"IDNACharacterViolation", "IDNAContextJ", "IDNAContextO", "IDNADisallowed",
	"IDNAHasRightToLeft", "IDNAPValid", "IDNAProperty", "IDNAProperty.String", "IDNAPropertyOf",
	"IDNAUnassigned", "IPv4AddressFormat", "IPv4AddressFormat.Append",
	"IPv4AddressFormat.AppendBits", "IPv4AddressFormat.AppendString", "IPv4AddressFormat.Excluding",
	"IPv4AddressFormat.Parse", "IPv4AddressFormat.ParseBytes", "IPv4AddressFormat.ParseRange",
	"IPv4AddressFormat.ParseString", "IPv4AddressFormat.ParseStringBytes",
	"IPv4AddressFormat.ParseStringRange", "IPv4AddressFormat.TryParse",
	"IPv4AddressFormat.TryParseBytes", "IPv4AddressFormat.TryParseRange",
	"IPv4AddressFormat.TryParseString", "IPv4AddressFormat.TryParseStringBytes",
	"IPv4AddressFormat.TryParseStringRange", "IPv4AddressFormat.Valid",
	"IPv4AddressFormat.ValidBytes", "IPv4AddressFormat.ValidRange", "IPv4AddressFormat.Within",
	"IPv4AddressFormat.Writable", "IPv4AddressFormat.WritableBits",
	"IPv4AddressFormat.WritableString", "IPv4AddressOptions", "IPv4AddressOptions.Excluding",
	"IPv4AddressOptions.ReadRefusal", "IPv4AddressOptions.Within",
	"IPv4AddressOptions.WriteRefusal", "IPv4AddressReadRefusal", "IPv4AddressWriteRefusal",
	"IPv4NetworkFormat", "IPv4NetworkFormat.Append", "IPv4NetworkFormat.AppendBits",
	"IPv4NetworkFormat.AppendString", "IPv4NetworkFormat.Excluding", "IPv4NetworkFormat.MaxPrefix",
	"IPv4NetworkFormat.MinPrefix", "IPv4NetworkFormat.Parse", "IPv4NetworkFormat.ParseBytes",
	"IPv4NetworkFormat.ParseRange", "IPv4NetworkFormat.ParseString",
	"IPv4NetworkFormat.ParseStringBytes", "IPv4NetworkFormat.ParseStringRange",
	"IPv4NetworkFormat.TryParse", "IPv4NetworkFormat.TryParseBytes",
	"IPv4NetworkFormat.TryParseRange", "IPv4NetworkFormat.TryParseString",
	"IPv4NetworkFormat.TryParseStringBytes", "IPv4NetworkFormat.TryParseStringRange",
	"IPv4NetworkFormat.Valid", "IPv4NetworkFormat.ValidBytes", "IPv4NetworkFormat.ValidRange",
	"IPv4NetworkFormat.Within", "IPv4NetworkFormat.Writable", "IPv4NetworkFormat.WritableBits",
	"IPv4NetworkFormat.WritableString", "IPv4NetworkOptions", "IPv4NetworkOptions.Excluding",
	"IPv4NetworkOptions.MaxPrefix", "IPv4NetworkOptions.MinPrefix",
	"IPv4NetworkOptions.ReadRefusal", "IPv4NetworkOptions.Within",
	"IPv4NetworkOptions.WriteRefusal", "IPv4NetworkReadRefusal", "IPv4NetworkWriteRefusal",
	"IPv6AddressFormat", "IPv6AddressFormat.Append", "IPv6AddressFormat.AppendBits",
	"IPv6AddressFormat.AppendString", "IPv6AddressFormat.Excluding", "IPv6AddressFormat.Parse",
	"IPv6AddressFormat.ParseBytes", "IPv6AddressFormat.ParseRange", "IPv6AddressFormat.ParseString",
	"IPv6AddressFormat.ParseStringBytes", "IPv6AddressFormat.ParseStringRange",
	"IPv6AddressFormat.TryParse", "IPv6AddressFormat.TryParseBytes",
	"IPv6AddressFormat.TryParseRange", "IPv6AddressFormat.TryParseString",
	"IPv6AddressFormat.TryParseStringBytes", "IPv6AddressFormat.TryParseStringRange",
	"IPv6AddressFormat.Valid", "IPv6AddressFormat.ValidBytes", "IPv6AddressFormat.ValidRange",
	"IPv6AddressFormat.Within", "IPv6AddressFormat.Writable", "IPv6AddressFormat.WritableBits",
	"IPv6AddressFormat.WritableString", "IPv6AddressOptions", "IPv6AddressOptions.Excluding",
	"IPv6AddressOptions.ReadRefusal", "IPv6AddressOptions.Within",
	"IPv6AddressOptions.WriteRefusal", "IPv6AddressReadRefusal", "IPv6AddressWriteRefusal",
	"IPv6NetworkFormat", "IPv6NetworkFormat.Append", "IPv6NetworkFormat.AppendBits",
	"IPv6NetworkFormat.AppendString", "IPv6NetworkFormat.Excluding", "IPv6NetworkFormat.MaxPrefix",
	"IPv6NetworkFormat.MinPrefix", "IPv6NetworkFormat.Parse", "IPv6NetworkFormat.ParseBytes",
	"IPv6NetworkFormat.ParseRange", "IPv6NetworkFormat.ParseString",
	"IPv6NetworkFormat.ParseStringBytes", "IPv6NetworkFormat.ParseStringRange",
	"IPv6NetworkFormat.TryParse", "IPv6NetworkFormat.TryParseBytes",
	"IPv6NetworkFormat.TryParseRange", "IPv6NetworkFormat.TryParseString",
	"IPv6NetworkFormat.TryParseStringBytes", "IPv6NetworkFormat.TryParseStringRange",
	"IPv6NetworkFormat.Valid", "IPv6NetworkFormat.ValidBytes", "IPv6NetworkFormat.ValidRange",
	"IPv6NetworkFormat.Within", "IPv6NetworkFormat.Writable", "IPv6NetworkFormat.WritableBits",
	"IPv6NetworkFormat.WritableString", "IPv6NetworkOptions", "IPv6NetworkOptions.Excluding",
	"IPv6NetworkOptions.MaxPrefix", "IPv6NetworkOptions.MinPrefix",
	"IPv6NetworkOptions.ReadRefusal", "IPv6NetworkOptions.Within",
	"IPv6NetworkOptions.WriteRefusal", "IPv6NetworkReadRefusal", "IPv6NetworkWriteRefusal", "IRI",
	"IRI.Fragment", "IRI.Host", "IRI.HostKind", "IRI.IsRelative", "IRI.MarshalText", "IRI.Path",
	"IRI.Port", "IRI.Query", "IRI.Scheme", "IRI.String", "IRI.UnmarshalText", "IRI.Userinfo",
	"IRIConstraintError", "IRIConstraintError.Bound", "IRIConstraintError.Constraint",
	"IRIConstraintError.Count", "IRIConstraintError.Error", "IRIFormat", "IRIFormat.AllowFragment",
	"IRIFormat.AllowRelative", "IRIFormat.Append", "IRIFormat.AppendString", "IRIFormat.Grammar",
	"IRIFormat.MaxLength", "IRIFormat.MinLength", "IRIFormat.Parse", "IRIFormat.ParseBytes",
	"IRIFormat.ParseRange", "IRIFormat.ParseString", "IRIFormat.ParseStringBytes",
	"IRIFormat.ParseStringRange", "IRIFormat.Schemes", "IRIFormat.TryParse",
	"IRIFormat.TryParseBytes", "IRIFormat.TryParseRange", "IRIFormat.TryParseString",
	"IRIFormat.TryParseStringBytes", "IRIFormat.TryParseStringRange", "IRIFormat.Valid",
	"IRIFormat.ValidBytes", "IRIFormat.ValidRange", "IRIFormat.Writable",
	"IRIFormat.WritableString", "IRIOptions", "IRIOptions.AllowFragment",
	"IRIOptions.AllowRelative", "IRIOptions.Grammar", "IRIOptions.MaxLength",
	"IRIOptions.MinLength", "IRIOptions.ReadRefusal", "IRIOptions.Schemes",
	"IRIOptions.WriteRefusal", "IRIParserError", "IRIReadRefusal", "IRISyntaxError",
	"IRISyntaxError.Error", "IRISyntaxError.Index", "IRISyntaxError.Reason", "IRIWriteRefusal",
	"Limit", "LimitTooLong", "ListValue", "Mailbox", "Mailbox.Domain", "Mailbox.LocalPart",
	"Mailbox.MarshalText", "Mailbox.String", "Mailbox.UnmarshalText", "MailboxConstraintError",
	"MailboxConstraintError.Bound", "MailboxConstraintError.Constraint",
	"MailboxConstraintError.Count", "MailboxConstraintError.Error", "MailboxFormat",
	"MailboxFormat.AllowDotAtomDomain", "MailboxFormat.AllowInternationalized",
	"MailboxFormat.Append", "MailboxFormat.AppendString", "MailboxFormat.MaxLength",
	"MailboxFormat.MinLength", "MailboxFormat.Parse", "MailboxFormat.ParseBytes",
	"MailboxFormat.ParseRange", "MailboxFormat.ParseString", "MailboxFormat.ParseStringBytes",
	"MailboxFormat.ParseStringRange", "MailboxFormat.TryParse", "MailboxFormat.TryParseBytes",
	"MailboxFormat.TryParseRange", "MailboxFormat.TryParseString",
	"MailboxFormat.TryParseStringBytes", "MailboxFormat.TryParseStringRange", "MailboxFormat.Valid",
	"MailboxFormat.ValidBytes", "MailboxFormat.ValidRange", "MailboxFormat.Writable",
	"MailboxFormat.WritableString", "MailboxOptions", "MailboxOptions.AllowDotAtomDomain",
	"MailboxOptions.AllowInternationalized", "MailboxOptions.MaxLength", "MailboxOptions.MinLength",
	"MailboxOptions.ReadRefusal", "MailboxOptions.WriteRefusal", "MailboxParserError",
	"MailboxReadRefusal", "MailboxSyntaxError", "MailboxSyntaxError.Error",
	"MailboxSyntaxError.Index", "MailboxSyntaxError.Reason", "MailboxWriteRefusal",
	"MaxPunycodeLength", "NetworkConstraintError", "NetworkConstraintError.Constraint",
	"NetworkConstraintError.Error", "NetworkContains", "NetworkHalves", "NetworkParserError",
	"NetworkSyntaxError", "NetworkSyntaxError.Error", "NetworkSyntaxError.Index",
	"NetworkSyntaxError.Reason", "NetworkText", "NewEUIFormat", "NewHostFormat",
	"NewHostNameFormat", "NewHostNoPort", "NewHostPort", "NewHostPortFormat",
	"NewIPv4AddressFormat", "NewIPv4NetworkFormat", "NewIPv6AddressFormat", "NewIPv6NetworkFormat",
	"NewIRIFormat", "NewMailboxFormat", "NewURITemplateFormat", "OptionError", "OptionError.Error",
	"OptionError.Option", "Pair", "Pair.Name", "Pair.Value", "PairsValue", "ParseEUIValue",
	"ParseEUIValueBytes", "ParseEUIValueRange", "ParseHostNameValue", "ParseHostNameValueBytes",
	"ParseHostNameValueRange", "ParseHostPortValue", "ParseHostPortValueBytes",
	"ParseHostPortValueRange", "ParseHostValue", "ParseHostValueBytes", "ParseHostValueRange",
	"ParseIPv4AddressValue", "ParseIPv4AddressValueBytes", "ParseIPv4AddressValueRange",
	"ParseIPv4Network", "ParseIPv4NetworkValue", "ParseIPv4NetworkValueBytes",
	"ParseIPv4NetworkValueRange", "ParseIPv6AddressValue", "ParseIPv6AddressValueBytes",
	"ParseIPv6AddressValueRange", "ParseIPv6Network", "ParseIPv6NetworkValue",
	"ParseIPv6NetworkValueBytes", "ParseIPv6NetworkValueRange", "ParseIRIValue",
	"ParseIRIValueBytes", "ParseIRIValueRange", "ParseMailboxValue", "ParseMailboxValueBytes",
	"ParseMailboxValueRange", "ParseURITemplateValue", "ParseURITemplateValueRange",
	"PunycodeError", "PunycodeLimitError", "PunycodeLimitError.Bound", "PunycodeLimitError.Error",
	"PunycodeLimitError.Index", "PunycodeLimitError.Limit", "PunycodeSyntaxError",
	"PunycodeSyntaxError.Error", "PunycodeSyntaxError.Index", "PunycodeSyntaxError.Reason",
	"Reason", "ReasonAddress", "ReasonAfterIPLiteral", "ReasonBidiRule", "ReasonCharacter",
	"ReasonCharacterNotPermitted", "ReasonCodePoint", "ReasonColonInFirstSegment", "ReasonDigit",
	"ReasonDomain", "ReasonDomainTooLong", "ReasonEmpty", "ReasonEmptyAtom", "ReasonEmptyDomain",
	"ReasonEmptyLabel", "ReasonEmptyLocalPart", "ReasonGroupCount", "ReasonGroupTooLong",
	"ReasonHost", "ReasonHostTooLong", "ReasonIPFuture", "ReasonIPv6Address",
	"ReasonLabelCharacter", "ReasonLabelHyphen", "ReasonLabelTooLong", "ReasonLastLabelDigit",
	"ReasonLeadingCombiningMark", "ReasonLeadingZero", "ReasonLength", "ReasonLiteral",
	"ReasonLocalPartTooLong", "ReasonMissingAt", "ReasonModifier", "ReasonNameTooLong",
	"ReasonNonASCII", "ReasonNotAnALabel", "ReasonNotBasic", "ReasonNotIPv4", "ReasonNotIPv6",
	"ReasonNotNFC", "ReasonNotUCSChar", "ReasonNotUnicode", "ReasonOctetAbove255",
	"ReasonOctetCount", "ReasonOverflow", "ReasonPercentEncoded", "ReasonPercentEncoding",
	"ReasonPort", "ReasonPortRange", "ReasonPrefixAboveWidth", "ReasonPrefixLength",
	"ReasonPrefixOfComposite", "ReasonPrivateUse", "ReasonReservedHyphens",
	"ReasonReservedOperator", "ReasonSecondAt", "ReasonSecondCompression", "ReasonSeparator",
	"ReasonSlash", "ReasonTrailingDot", "ReasonTruncated", "ReasonUnbracketedIPv6",
	"ReasonUnclosedExpression", "ReasonUnclosedIPLiteral", "ReasonUnexpectedCharacter",
	"ReasonUnexpectedEnd", "ReasonVariableName", "ReasonZoneIdentifier", "StandardEUI",
	"StandardEUI64", "StandardHost", "StandardHostName", "StandardHostPort", "StandardIPv4Address",
	"StandardIPv4Network", "StandardIPv6Address", "StandardIPv6Network", "StandardIRI",
	"StandardMailbox", "StandardURI", "StandardURITemplate", "StringValue", "TextError",
	"TextError.Error", "TextError.Reason", "TextReason", "TextReasonEUIWidth", "TextReasonPort",
	"TextReasonPrefixLength", "TextReasonScopedAddress", "TextReasonZeroAddress",
	"TryParseEUIValue", "TryParseEUIValueBytes", "TryParseEUIValueRange", "TryParseHostNameValue",
	"TryParseHostNameValueBytes", "TryParseHostNameValueRange", "TryParseHostPortValue",
	"TryParseHostPortValueBytes", "TryParseHostPortValueRange", "TryParseHostValue",
	"TryParseHostValueBytes", "TryParseHostValueRange", "TryParseIPv4AddressValue",
	"TryParseIPv4AddressValueBytes", "TryParseIPv4AddressValueRange", "TryParseIPv4NetworkValue",
	"TryParseIPv4NetworkValueBytes", "TryParseIPv4NetworkValueRange", "TryParseIPv6AddressValue",
	"TryParseIPv6AddressValueBytes", "TryParseIPv6AddressValueRange", "TryParseIPv6NetworkValue",
	"TryParseIPv6NetworkValueBytes", "TryParseIPv6NetworkValueRange", "TryParseIRIValue",
	"TryParseIRIValueBytes", "TryParseIRIValueRange", "TryParseMailboxValue",
	"TryParseMailboxValueBytes", "TryParseMailboxValueRange", "TryParseURITemplateValue",
	"TryParseURITemplateValueRange", "URITemplate", "URITemplate.Expand", "URITemplate.ExpandMap",
	"URITemplate.Level", "URITemplate.MarshalText", "URITemplate.String",
	"URITemplate.UnmarshalText", "URITemplate.Variables", "URITemplateConstraintError",
	"URITemplateConstraintError.Bound", "URITemplateConstraintError.Constraint",
	"URITemplateConstraintError.Count", "URITemplateConstraintError.Error", "URITemplateFormat",
	"URITemplateFormat.Append", "URITemplateFormat.AppendString", "URITemplateFormat.MaxLength",
	"URITemplateFormat.MaxLevel", "URITemplateFormat.MinLength", "URITemplateFormat.Parse",
	"URITemplateFormat.ParseRange", "URITemplateFormat.ParseString",
	"URITemplateFormat.ParseStringRange", "URITemplateFormat.TryParse",
	"URITemplateFormat.TryParseRange", "URITemplateFormat.TryParseString",
	"URITemplateFormat.TryParseStringRange", "URITemplateFormat.Valid",
	"URITemplateFormat.ValidRange", "URITemplateFormat.Writable",
	"URITemplateFormat.WritableString", "URITemplateOptions", "URITemplateOptions.MaxLength",
	"URITemplateOptions.MaxLevel", "URITemplateOptions.MinLength", "URITemplateOptions.ReadRefusal",
	"URITemplateOptions.WriteRefusal", "URITemplateParserError", "URITemplateReadRefusal",
	"URITemplateSyntaxError", "URITemplateSyntaxError.Error", "URITemplateSyntaxError.Index",
	"URITemplateSyntaxError.Reason", "URITemplateWriteRefusal", "UpperMailboxMaxLength",
	"UpperReferenceMaxLength", "UpperTemplateMaxLength", "ValidIPv4Network", "ValidIPv6Network",
	"Value", "Value.MarshalText", "Value.UnmarshalText",
}

func sources(t *testing.T) (*token.FileSet, []*ast.File) {
	t.Helper()
	fset := token.NewFileSet()
	matches, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	for _, name := range matches {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, name, nil, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	return fset, files
}

// exported lists the exported names of the package, with the exported methods and fields of its
// types, and says which of them lack a doc comment.
func exported(t *testing.T) (names, undocumented []string) {
	t.Helper()
	_, files := sources(t)
	add := func(name string, documented bool) {
		names = append(names, name)
		if !documented {
			undocumented = append(undocumented, name)
		}
	}
	for _, file := range files {
		if file.Name.Name != "internet" {
			t.Errorf("the package is %s", file.Name.Name)
		}
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if !d.Name.IsExported() {
					continue
				}
				name := d.Name.Name
				if d.Recv != nil {
					typ := d.Recv.List[0].Type
					if star, ok := typ.(*ast.StarExpr); ok {
						typ = star.X
					}
					recv := typ.(*ast.Ident).Name
					if !ast.IsExported(recv) {
						continue
					}
					name = recv + "." + name
				}
				add(name, d.Doc != nil)
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						if !s.Name.IsExported() {
							continue
						}
						add(s.Name.Name, d.Doc != nil || s.Doc != nil)
						if st, ok := s.Type.(*ast.StructType); ok {
							for _, field := range st.Fields.List {
								for _, fn := range field.Names {
									if fn.IsExported() {
										add(s.Name.Name+"."+fn.Name, d.Doc != nil || s.Doc != nil)
									}
								}
							}
						}
					case *ast.ValueSpec:
						for _, n := range s.Names {
							if n.IsExported() {
								add(n.Name, d.Doc != nil || s.Doc != nil)
							}
						}
					}
				}
			}
		}
	}
	slices.Sort(names)
	return names, undocumented
}

func TestThePublicSurface(t *testing.T) {
	names, undocumented := exported(t)
	want := slices.Sorted(slices.Values(wantSurface))
	if !slices.Equal(names, want) {
		t.Errorf("the exported names:\n got %q\nwant %q", names, want)
	}
	if len(undocumented) != 0 {
		t.Errorf("no doc comment: %v", undocumented)
	}
}

// A library's runtime dependencies are of the ltr8 family alone: this one has the one library of
// Unicode, and imports nothing else that is not the standard library's.
func TestNoDependencyOutsideTheFamily(t *testing.T) {
	fset := token.NewFileSet()
	matches, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range matches {
		file, err := parser.ParseFile(fset, name, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, spec := range file.Imports {
			path, _ := strconv.Unquote(spec.Path.Value)
			first, _, _ := strings.Cut(path, "/")
			family := strings.HasPrefix(path, "github.com/ltr8-io/ltr8-") || strings.HasPrefix(path, "ltr8.io/")
			if strings.Contains(first, ".") && !family {
				t.Errorf("%s imports %s", name, path)
			}
			if path == "unsafe" && name != "guard_test.go" || path == "reflect" && !strings.HasSuffix(name, "_test.go") {
				t.Errorf("%s imports %s", name, path)
			}
			if strings.HasPrefix(path, "golang.org/x/text") {
				t.Errorf("%s asks x/text for a form, which the library does not", name)
			}
		}
	}
	mod, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(mod), "replace") {
		t.Errorf("go.mod holds a replace:\n%s", mod)
	}
	if !strings.Contains(string(mod), "\ngo 1.26.0\n") {
		t.Errorf("go.mod does not name the oldest Go that the library needs, 1.26.0:\n%s", mod)
	}
	for _, line := range strings.Split(string(mod), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "github.com/") && !strings.Contains(line, "ltr8-io/ltr8-") &&
			!strings.Contains(line, "module") {
			t.Errorf("go.mod requires outside the family: %s", line)
		}
	}
}
