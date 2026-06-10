// Package protoenum parses and formats protobuf enum values using their
// short names: the conventional "ENUM_NAME_" prefix (the SCREAMING_SNAKE
// form of the enum's type name) is trimmed when present, so for example
// google.spanner.v1.RequestOptions.Priority PRIORITY_HIGH formats as "HIGH"
// and parses from "HIGH", "high", or "PRIORITY_HIGH".
//
// Enums whose values are not prefixed (for example
// google.spanner.v1.ExecuteSqlRequest.QueryMode's PLAN/PROFILE/NORMAL) work
// unchanged: trimming only applies to values that actually carry the
// prefix, which also handles mixed enums where only the UNSPECIFIED value
// is prefixed.
//
// The intended use is CLI flags and interactive commands that expose proto
// enum choices to humans.
package protoenum

import (
	"fmt"
	"reflect"
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"
)

// prefixOf returns the conventional value-name prefix for an enum
// descriptor: the SCREAMING_SNAKE form of its name followed by "_".
func prefixOf(d protoreflect.EnumDescriptor) string {
	return screamingSnake(string(d.Name())) + "_"
}

// screamingSnake converts a CamelCase identifier to SCREAMING_SNAKE_CASE,
// inserting an underscore before each upper-case letter that follows a
// lower-case letter or digit (QueryMode → QUERY_MODE, TypeCode → TYPE_CODE).
func screamingSnake(name string) string {
	var sb strings.Builder
	for i, r := range name {
		if i > 0 && r >= 'A' && r <= 'Z' {
			prev := name[i-1]
			if prev >= 'a' && prev <= 'z' || prev >= '0' && prev <= '9' {
				sb.WriteByte('_')
			}
		}
		sb.WriteRune(r)
	}
	return strings.ToUpper(sb.String())
}

// shortName trims the conventional prefix from a value name when present.
func shortName(prefix string, v protoreflect.EnumValueDescriptor) string {
	return strings.TrimPrefix(string(v.Name()), prefix)
}

// descriptorFor returns the enum descriptor of E via its zero value.
func descriptorFor[E protoreflect.Enum]() protoreflect.EnumDescriptor {
	var zero E
	return zero.Descriptor()
}

// Format returns the short name of e: the value name with the conventional
// enum-name prefix trimmed when present. Unknown numbers format as the
// decimal number, matching protobuf text conventions.
func Format[E protoreflect.Enum](e E) string {
	v := e.Descriptor().Values().ByNumber(e.Number())
	if v == nil {
		return fmt.Sprintf("%d", e.Number())
	}
	return shortName(prefixOf(e.Descriptor()), v)
}

// Parse returns the value of E whose short or full name matches s
// case-insensitively.
func Parse[E protoreflect.Enum](s string) (E, error) {
	var zero E
	d := descriptorFor[E]()
	prefix := prefixOf(d)
	values := d.Values()
	for i := 0; i < values.Len(); i++ {
		v := values.Get(i)
		if strings.EqualFold(s, string(v.Name())) || strings.EqualFold(s, shortName(prefix, v)) {
			return fromNumber[E](v.Number())
		}
	}
	return zero, fmt.Errorf("protoenum: %q is not a value of %s (valid: %s)", s, d.FullName(), strings.Join(Names[E](), ", "))
}

// Names returns the short names of E's values in declaration order.
func Names[E protoreflect.Enum]() []string {
	d := descriptorFor[E]()
	prefix := prefixOf(d)
	values := d.Values()
	names := make([]string, values.Len())
	for i := 0; i < values.Len(); i++ {
		names[i] = shortName(prefix, values.Get(i))
	}
	return names
}

// fromNumber converts an enum number to the concrete enum type E.
// Generated Go enums are int32-based; protoreflect.Enum implementations
// with a different underlying kind are unsupported.
func fromNumber[E protoreflect.Enum](n protoreflect.EnumNumber) (E, error) {
	var out E
	rv := reflect.ValueOf(&out).Elem()
	if rv.Kind() != reflect.Int32 {
		return out, fmt.Errorf("protoenum: unsupported enum representation %T (kind %s)", out, rv.Kind())
	}
	rv.SetInt(int64(n))
	return out, nil
}
