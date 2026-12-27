package internet_test

import (
	"errors"
	"strings"
	"testing"

	internet "ltr8.io/internet"
)

// Each family's refusals share an interface that errors.As finds, and the length constraints state
// their figure as Bound, and every other constraint -1.
func TestRefusalsAreParserErrorsAndHaveBounds(t *testing.T) {
	var a internet.AddressParserError
	_, err := internet.StandardIPv4Address.Parse("1.2.3")
	if !errors.As(err, &a) {
		t.Errorf("an address refusal is no AddressParserError: %v", err)
	}
	var n internet.NetworkParserError
	_, err = internet.ParseIPv4Network("1.2.3.4/33")
	if !errors.As(err, &n) {
		t.Errorf("a network refusal is no NetworkParserError: %v", err)
	}
	var h internet.HostParserError
	_, err = internet.StandardHostName.Parse("a..b")
	if !errors.As(err, &h) {
		t.Errorf("a host refusal is no HostParserError: %v", err)
	}
	var hp internet.HostPortParserError
	_, err = internet.StandardHostPort.Parse("a:99999")
	if !errors.As(err, &hp) {
		t.Errorf("a host and port refusal is no HostPortParserError: %v", err)
	}
	var ir internet.IRIParserError
	_, err = internet.StandardIRI.Parse("a b")
	if !errors.As(err, &ir) {
		t.Errorf("a reference refusal is no IRIParserError: %v", err)
	}
	var m internet.MailboxParserError
	_, err = internet.StandardMailbox.Parse("nobody")
	if !errors.As(err, &m) {
		t.Errorf("a mailbox refusal is no MailboxParserError: %v", err)
	}
	var tp internet.URITemplateParserError
	_, err = internet.StandardURITemplate.Parse("{")
	if !errors.As(err, &tp) {
		t.Errorf("a template refusal is no URITemplateParserError: %v", err)
	}
	// An expansion's refusal and an option's are none of them.
	_, err = internet.NewIRIFormat(internet.IRIOptions{MinLength: new(int64(-1))})
	if errors.As(err, &ir) {
		t.Errorf("an OptionError is an IRIParserError: %v", err)
	}

	iri, _ := internet.NewIRIFormat(internet.IRIOptions{MaxLength: new(int64(3))})
	_, err = iri.Parse("http://a")
	var ic *internet.IRIConstraintError
	if !errors.As(err, &ic) || ic.Bound != 3 || ic.Count != 8 {
		t.Errorf("a length refusal states no bound: %v", err)
	}
	long := strings.Repeat("a", 8193)
	_, err = internet.StandardURI.Parse("http://x/" + long)
	if !errors.As(err, &ic) || ic.Constraint != internet.ConstraintMaxLength || ic.Bound != 8192 || ic.Count != 8202 {
		t.Errorf("the default length: %#v", err)
	}
	schemes, _ := internet.NewIRIFormat(internet.IRIOptions{Schemes: []string{"ftp"}})
	_, err = schemes.Parse("http://a")
	if !errors.As(err, &ic) || ic.Constraint != internet.ConstraintSchemes || ic.Bound != -1 || ic.Count != -1 {
		t.Errorf("a scheme refusal: %#v", err)
	}
}

// Punycode past 256 code points is a limit, read or written, and the two Punycode errors share an
// interface.
func TestPunycodeLimitIsALimitError(t *testing.T) {
	var p internet.PunycodeError
	_, err := internet.DecodePunycode(strings.Repeat("a", 257))
	var l *internet.PunycodeLimitError
	if !errors.As(err, &p) || !errors.As(err, &l) || l.Limit != internet.LimitTooLong || l.Bound != 256 || l.Index != 0 {
		t.Errorf("read: %#v", err)
	}
	_, err = internet.EncodePunycode(strings.Repeat("é", 257))
	if !errors.As(err, &p) || !errors.As(err, &l) || l.Index != -1 {
		t.Errorf("written: %#v", err)
	}
	_, err = internet.DecodePunycode("!")
	var s *internet.PunycodeSyntaxError
	if !errors.As(err, &p) || !errors.As(err, &s) {
		t.Errorf("syntax: %#v", err)
	}
}

// A Bound of 0 is a figure and -1 is none.
func TestABoundOfZeroIsAFigure(t *testing.T) {
	p, err := internet.NewIRIFormat(internet.IRIOptions{MaxLength: new(int64(0))})
	if err != nil {
		t.Fatal(err)
	}
	_, err = p.Parse("a")
	if want := "internet: reference: MAX_LENGTH, more than 0 code points"; err == nil || err.Error() != want {
		t.Errorf("got %v, want %s", err, want)
	}
	if got := (&internet.IRIConstraintError{Constraint: internet.ConstraintMaxLength, Bound: -1}).Error(); got != "internet: reference: MAX_LENGTH" {
		t.Errorf("none: %s", got)
	}
}
