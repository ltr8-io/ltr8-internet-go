package internet_test

import (
	"fmt"

	internet "ltr8.io/internet"
)

func ExampleIPv6AddressFormat_Parse() {
	a, err := internet.StandardIPv6Address.Parse("2001:DB8:0:0:0:0:0:1")
	fmt.Println(a, err)
	_, err = internet.StandardIPv6Address.Parse("1::2::3")
	fmt.Println(err)
	// Output:
	// 2001:db8::1 <nil>
	// internet: address: SECOND_COMPRESSION at byte 5
}

func ExampleHostNameFormat_Parse() {
	n, err := internet.StandardHostName.Parse("B\u00fccher.Example")
	fmt.Println(n.Unicode(), n.ASCII(), err)
	_, err = internet.StandardHostName.Parse("a_b.example")
	fmt.Println(err)
	// Output:
	// bücher.example xn--bcher-kva.example <nil>
	// internet: host: LABEL_CHARACTER at byte 1
}

func ExampleHostPortFormat_Parse() {
	h, err := internet.StandardHostPort.Parse("[::1]:8080")
	port, _ := h.Port()
	fmt.Println(h, port, err)
	// Output:
	// [::1]:8080 8080 <nil>
}

func ExampleURITemplateFormat_Parse() {
	t, err := internet.StandardURITemplate.Parse("/users{/id}{?q,page}")
	fmt.Println(t.Level(), t.Variables(), err)
	out, _ := t.ExpandMap(map[string]internet.Value{
		"id": internet.StringValue("a b"), "q": internet.ListValue("x", "y"), "page": internet.StringValue("2"),
	})
	fmt.Println(out)
	// Output:
	// 3 [id q page] <nil>
	// /users/a%20b?q=x,y&page=2
}

func ExampleIRIFormat_Parse() {
	r, err := internet.StandardIRI.Parse("https://user@example.org:8443/a/b?c#d")
	scheme, _ := r.Scheme()
	host, _ := r.Host()
	port, _ := r.Port()
	fmt.Println(scheme, host, port, r.Path(), err)
	// Output:
	// https example.org 8443 /a/b <nil>
}

func ExampleMailboxFormat_Parse() {
	m, err := internet.StandardMailbox.Parse("user.name@example.com")
	fmt.Println(m.LocalPart(), m.Domain(), err)
	// Output:
	// user.name example.com <nil>
}
