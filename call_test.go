package internet_test

import (
	"fmt"
	"net/netip"
	"reflect"

	"ltr8.io/internet"
)

// The tests of every format by its methods' names, whose types differ by format, call them here.

// method calls a format's method by its name, and answers its two results.
func method(f any, name string, args ...any) (any, any) {
	m := reflect.ValueOf(f).MethodByName(name)
	if !m.IsValid() {
		panic(fmt.Sprintf("%T has no method %s", f, name))
	}
	in := make([]reflect.Value, len(args))
	for i, a := range args {
		in[i] = reflect.ValueOf(a)
	}
	out := m.Call(in)
	return out[0].Interface(), out[1].Interface()
}

// method1 calls a method of one result.
func method1(f any, name string, args ...any) (any, bool) {
	m := reflect.ValueOf(f).MethodByName(name)
	in := make([]reflect.Value, len(args))
	for i, a := range args {
		in[i] = reflect.ValueOf(a)
	}
	return m.Call(in)[0].Interface(), true
}

func asError(v any) error {
	err, _ := v.(error)
	return err
}

func hasMethod(f any, name string) bool { return reflect.ValueOf(f).MethodByName(name).IsValid() }

// asFields is a refusal's reason, index and constraint, read from its fields by their names.
func asFields(err error) (reason string, index int, constraint string, ok bool) {
	v := reflect.ValueOf(err)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return
	}
	v = v.Elem()
	if v.Kind() != reflect.Struct {
		return
	}
	index = -1
	if f := v.FieldByName("Reason"); f.IsValid() {
		reason = string(f.String())
		index = int(v.FieldByName("Index").Int())
	}
	if f := v.FieldByName("Limit"); f.IsValid() {
		reason = f.String()
		index = int(v.FieldByName("Index").Int())
	}
	if f := v.FieldByName("Constraint"); f.IsValid() {
		constraint = f.String()
	}
	return reason, index, constraint, true
}

func addrOf6(high, low uint64) netip.Addr {
	var o [16]byte
	for i := range 8 {
		o[i], o[8+i] = byte(high>>(56-8*i)), byte(low>>(56-8*i))
	}
	return netip.AddrFrom16(o)
}

// wideIRI reads every reference of either grammar that a format of no other option reads, of any
// length the library admits.
var wideIRI, _ = internet.NewIRIFormat(internet.IRIOptions{MaxLength: new(int64(internet.UpperReferenceMaxLength))})
