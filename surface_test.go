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
	"AddressParserError", "HostParserError", "HostPortParserError", "IRIConstraintError.Bound",
	"IRIParserError", "Limit", "LimitTooLong", "MailboxConstraintError.Bound",
	"MailboxParserError", "NetworkParserError", "PunycodeError", "PunycodeLimitError",
	"PunycodeLimitError.Bound", "PunycodeLimitError.Error", "PunycodeLimitError.Index",
	"PunycodeLimitError.Limit", "URITemplateConstraintError.Bound", "URITemplateParserError",
	"AddrText", "AddressConstraintError", "AddressConstraintError.Constraint",
	"AddressConstraintError.Error", "AddressOptions", "AddressOptions.Excluding",
	"AddressOptions.Within", "AddressSyntaxError", "AddressSyntaxError.Error",
	"AddressSyntaxError.Index", "AddressSyntaxError.Reason", "Constraint", "ConstraintAllowFragment",
	"ConstraintAllowIDN", "ConstraintAllowNoPort", "ConstraintAllowRelative", "ConstraintExcluding",
	"ConstraintMaxLength", "ConstraintMaxLevel", "ConstraintMaxPort", "ConstraintMaxPrefix",
	"ConstraintMinLength", "ConstraintMinPort", "ConstraintMinPrefix", "ConstraintNotAValue",
	"ConstraintSchemes", "ConstraintWithin", "ConstraintZeroHostBits", "IDNAContextJ", "IDNAContextO",
	"DecodePunycode", "DefaultMailboxMaxLength", "DefaultReferenceMaxLength",
	"DefaultTemplateMaxLength", "IDNADisallowed", "EUI48Text", "EUI64Text", "EUISyntaxError",
	"EUISyntaxError.Error", "EUISyntaxError.Index", "EUISyntaxError.Reason", "EncodePunycode",
	"ErrNoText", "ErrZero", "ExpansionError", "ExpansionError.Error", "ExpansionError.Index",
	"ExpansionError.Reason", "Host", "Host.Addr", "Host.IsZero", "Host.MarshalText", "Host.Name",
	"Host.String", "Host.UnmarshalText", "HostName", "HostName.ASCII", "HostName.IsZero",
	"HostName.MarshalText", "HostName.String", "HostName.Unicode", "HostName.UnmarshalText",
	"HostNameConstraintError", "HostNameConstraintError.Constraint",
	"HostNameConstraintError.Error", "HostNameOptions", "HostNameOptions.AllowIDN",
	"HostNameParser", "HostNameParser.Equal", "HostNameParser.MarshalText",
	"HostNameParser.Options", "HostNameParser.Parse", "HostNameParser.UnmarshalText",
	"HostNameParser.Valid", "HostNameParser.Violation", "HostOfAddr", "HostOfName",
	"HostSyntaxError", "HostSyntaxError.Error", "HostSyntaxError.Index", "HostSyntaxError.Reason",
	"HostPort", "HostPort.Host", "HostPort.MarshalText", "HostPort.Port", "HostPort.String",
	"HostPort.UnmarshalText", "HostPortConstraintError", "HostPortConstraintError.Constraint",
	"HostPortConstraintError.Error", "HostPortOptions", "HostPortOptions.AllowIDN",
	"HostPortOptions.AllowNoPort", "HostPortOptions.MaxPort", "HostPortOptions.MinPort",
	"HostPortSyntaxError", "HostPortSyntaxError.Error", "HostPortSyntaxError.Index",
	"HostPortSyntaxError.Reason", "HostPortSyntaxError.Unwrap", "HostPortParser",
	"HostPortParser.Equal", "HostPortParser.MarshalText", "HostPortParser.Options",
	"HostPortParser.Parse", "HostPortParser.UnmarshalText", "HostPortParser.Valid",
	"HostPortParser.Violation", "IDNABidiViolation", "IDNACharacterViolation", "IDNAHasRightToLeft",
	"IDNAProperty", "IDNAProperty.String", "IDNAPropertyOf", "IPv4NetworkParser",
	"IPv4NetworkParser.Equal", "IPv4NetworkParser.MarshalText", "IPv4NetworkParser.Options",
	"IPv4NetworkParser.Parse", "IPv4NetworkParser.UnmarshalText", "IPv4NetworkParser.Valid",
	"IPv4NetworkParser.Violation", "IPv4Parser", "IPv4Parser.Equal", "IPv4Parser.MarshalText",
	"IPv4Parser.Options", "IPv4Parser.Parse", "IPv4Parser.UnmarshalText", "IPv4Parser.Valid",
	"IPv4Parser.Violation", "IPv6NetworkParser", "IPv6NetworkParser.Equal",
	"IPv6NetworkParser.MarshalText", "IPv6NetworkParser.Options", "IPv6NetworkParser.Parse",
	"IPv6NetworkParser.UnmarshalText", "IPv6NetworkParser.Valid", "IPv6NetworkParser.Violation",
	"IPv6Parser", "IPv6Parser.Equal", "IPv6Parser.MarshalText", "IPv6Parser.Options",
	"IPv6Parser.Parse", "IPv6Parser.UnmarshalText", "IPv6Parser.Valid", "IPv6Parser.Violation",
	"IRI", "IRI.Fragment", "IRI.Host", "IRI.HostKind", "IRI.IsRelative", "IRI.MarshalText",
	"IRI.Path", "IRI.Port", "IRI.Query", "IRI.Scheme", "IRI.String", "IRI.UnmarshalText",
	"IRI.Userinfo", "IRIConstraintError", "IRIConstraintError.Constraint",
	"IRIConstraintError.Error", "IRIOptions", "IRIOptions.AllowFragment",
	"IRIOptions.AllowRelative", "IRIOptions.MaxLength", "IRIOptions.MinLength",
	"IRIOptions.Schemes", "IRISyntaxError", "IRISyntaxError.Error", "IRISyntaxError.Index",
	"IRISyntaxError.Reason", "IRIParser", "IRIParser.Equal", "IRIParser.MarshalText",
	"IRIParser.MaxLength", "IRIParser.Options", "IRIParser.Parse", "IRIParser.UnmarshalText",
	"IRIParser.Valid", "IRIParser.Violation", "ListValue", "Mailbox", "Mailbox.Domain",
	"Mailbox.LocalPart", "Mailbox.MarshalText", "Mailbox.String", "Mailbox.UnmarshalText",
	"MailboxConstraintError", "MailboxConstraintError.Constraint", "MailboxConstraintError.Error",
	"MailboxOptions", "MailboxOptions.AllowDotAtomDomain", "MailboxOptions.AllowInternationalized",
	"MailboxOptions.MaxLength", "MailboxOptions.MinLength", "MailboxSyntaxError",
	"MailboxSyntaxError.Error", "MailboxSyntaxError.Index", "MailboxSyntaxError.Reason",
	"MailboxParser", "MailboxParser.Equal", "MailboxParser.MarshalText", "MailboxParser.MaxLength",
	"MailboxParser.Options", "MailboxParser.Parse", "MailboxParser.UnmarshalText",
	"MailboxParser.Valid", "MailboxParser.Violation", "MaxPunycodeLength", "NetworkConstraintError",
	"NetworkConstraintError.Constraint", "NetworkConstraintError.Error", "NetworkContains", "NetworkHalves", "NetworkOptions",
	"NetworkOptions.Excluding", "NetworkOptions.MaxPrefix", "NetworkOptions.MinPrefix",
	"NetworkOptions.Within", "NetworkSyntaxError", "NetworkSyntaxError.Error",
	"NetworkSyntaxError.Index", "NetworkSyntaxError.Reason", "NetworkText", "NewHostNameParser",
	"NewHostNoPort", "NewHostPort", "NewHostPortParser", "NewIPv4NetworkParser", "NewIPv4Parser",
	"NewIPv6NetworkParser", "NewIPv6Parser", "NewIRIParser", "NewMailboxParser", "NewURIParser",
	"NewURITemplateParser", "OptionError", "OptionError.Error", "OptionError.Option", "IDNAPValid",
	"Pair", "Pair.Name", "Pair.Value", "PairsValue", "ParseEUI48", "ParseEUI64", "ParseHost",
	"ParseHostName", "ParseHostPort", "ParseIPv4", "ParseIPv4Network", "ParseIPv6",
	"ParseIPv6Network", "ParseIRI", "ParseMailbox", "ParseURI", "ParseURITemplate", "PunycodeSyntaxError",
	"PunycodeSyntaxError.Error", "PunycodeSyntaxError.Index", "PunycodeSyntaxError.Reason", "Reason", "ReasonAddress",
	"ReasonAfterIPLiteral", "ReasonBidiRule", "ReasonCharacter", "ReasonCharacterNotPermitted",
	"ReasonCodePoint", "ReasonColonInFirstSegment", "ReasonDigit", "ReasonDomain",
	"ReasonDomainTooLong", "ReasonEmpty", "ReasonEmptyAtom", "ReasonEmptyDomain",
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
	"ReasonUnexpectedEnd", "ReasonVariableName", "ReasonZoneIdentifier", "StringValue",
	"URITemplate", "URITemplate.Expand", "URITemplate.ExpandMap", "URITemplate.Level",
	"URITemplate.MarshalText", "URITemplate.String", "URITemplate.UnmarshalText",
	"URITemplate.Variables", "URITemplateConstraintError", "URITemplateConstraintError.Constraint",
	"URITemplateConstraintError.Error", "URITemplateOptions", "URITemplateOptions.MaxLength",
	"URITemplateOptions.MaxLevel", "URITemplateOptions.MinLength", "URITemplateSyntaxError",
	"URITemplateSyntaxError.Error", "URITemplateSyntaxError.Index", "URITemplateSyntaxError.Reason",
	"URITemplateParser", "URITemplateParser.Equal", "URITemplateParser.MarshalText",
	"URITemplateParser.MaxLength", "URITemplateParser.Options", "URITemplateParser.Parse",
	"URITemplateParser.UnmarshalText", "URITemplateParser.Valid", "URITemplateParser.Violation",
	"IDNAUnassigned", "UpperMailboxMaxLength", "UpperReferenceMaxLength", "UpperTemplateMaxLength",
	"ValidEUI48", "ValidEUI64", "ValidHost", "ValidHostName", "ValidHostPort", "ValidIPv4",
	"ValidIPv4Network", "ValidIPv6", "ValidIPv6Network", "ValidIRI", "ValidMailbox", "ValidURI",
	"ValidURITemplate", "Value", "Value.MarshalText", "Value.UnmarshalText",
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
