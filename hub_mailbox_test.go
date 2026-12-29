package internet_test

import (
	"reflect"

	internet "ltr8.io/internet"
)

func init() {
	register("mailbox", impl{
		syntax:     reflect.TypeOf((*internet.MailboxSyntaxError)(nil)),
		constraint: reflect.TypeOf((*internet.MailboxConstraintError)(nil)),
		readers: func(c suiteCase) ([]reader, bool, error) {
			var o internet.MailboxOptions
			for key, dst := range map[string]*bool{"allow_dot_atom_domain": &o.AllowDotAtomDomain,
				"allow_internationalized": &o.AllowInternationalized} {
				b, err := optBool(c, key)
				if err != nil {
					return nil, false, err
				}
				*dst = b != nil && *b
			}
			var err error
			if o.MinLength, err = optInt64(c, "min_length"); err != nil {
				return nil, false, err
			}
			if o.MaxLength, err = optInt64(c, "max_length"); err != nil {
				return nil, false, err
			}
			parsed := len(c.options) > 0
			f := internet.StandardMailbox
			if parsed {
				if f, err = internet.NewMailboxFormat(o); err != nil {
					return nil, true, nil
				}
			}
			return valueFunctionReadsParts(formatReaders(f, parsed, func(s string) (any, error) {
				return internet.ParseMailboxValue(f, s, func(mailbox string, at int) any {
					m, err := f.Parse(mailbox)
					if err != nil || len(m.LocalPart()) != at {
						return errParts
					}
					return m
				})
			})), false, nil
		},
		shape: func(v any) any {
			m := v.(internet.Mailbox)
			return map[string]any{"local_part": m.LocalPart(), "domain": m.Domain()}
		},
	})
}
