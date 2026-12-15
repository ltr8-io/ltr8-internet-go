package internet_test

import (
	"reflect"

	internet "github.com/ltr8-io/ltr8-internet-go"
)

func init() {
	register("mailbox", impl{
		syntax:     reflect.TypeOf((*internet.MailboxParseError)(nil)),
		constraint: reflect.TypeOf((*internet.MailboxConstraintError)(nil)),
		readers: func(c suiteCase) ([]reader, bool, error) {
			if len(c.options) == 0 {
				p, _ := internet.NewMailboxParser(internet.MailboxOptions{})
				return []reader{
					{name: "plain", read: func(s string) (any, error) { return internet.ParseMailbox(s) }, valid: internet.ValidMailbox},
					{name: "parser", read: func(s string) (any, error) { return p.Parse(s) }, valid: p.Valid},
				}, false, nil
			}
			var o internet.MailboxOptions
			var err error
			if o.AllowDotAtomDomain, err = optBool(c, "allow_dot_atom_domain"); err != nil {
				return nil, false, err
			}
			if o.AllowInternationalized, err = optBool(c, "allow_internationalized"); err != nil {
				return nil, false, err
			}
			if o.MinLength, err = optInt(c, "min_length"); err != nil {
				return nil, false, err
			}
			if o.MaxLength, err = optInt(c, "max_length"); err != nil {
				return nil, false, err
			}
			p, err := internet.NewMailboxParser(o)
			if err != nil {
				return nil, true, nil
			}
			return []reader{{name: "parser", parser: true, read: func(s string) (any, error) { return p.Parse(s) }, valid: p.Valid}}, false, nil
		},
		shape: func(v any) any {
			m := v.(internet.Mailbox)
			return map[string]any{"local_part": m.LocalPart(), "domain": m.Domain()}
		},
	})
}
