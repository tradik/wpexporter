package api

// Asking for the fields the export reads, and no others (#92).
//
// A full REST object carries whatever every plugin on the site adds to it —
// SEO blocks, schema graphs, related posts — on every record of every page. The
// export decodes a fixed set of fields and drops the rest, so it names that set
// in `_fields`: the responses are smaller, and WordPress does not compute the
// fields nobody asked for. A WordPress older than `_fields` ignores the
// parameter and answers in full, which decodes exactly as before.
//
// The list is read from the type that decodes the response, so the two cannot
// drift apart.

import (
	"reflect"
	"slices"
	"strings"
)

// fieldNames lists the top-level JSON fields T decodes, in declaration order.
func fieldNames[T any]() []string {
	kind := reflect.TypeFor[T]()
	names := make([]string, 0, kind.NumField())

	for i := range kind.NumField() {
		name, _, _ := strings.Cut(kind.Field(i).Tag.Get("json"), ",")
		if name != "" && name != "-" {
			names = append(names, name)
		}
	}

	return names
}

// fieldsParam is the `_fields=` query parameter for a list of field names,
// leaving out the ones named in without.
func fieldsParam(names []string, without ...string) string {
	kept := make([]string, 0, len(names))
	for _, name := range names {
		if !slices.Contains(without, name) {
			kept = append(kept, name)
		}
	}

	return "_fields=" + strings.Join(kept, ",")
}

// fieldsOf is the `_fields=` parameter naming everything T decodes.
func fieldsOf[T any]() string {
	return fieldsParam(fieldNames[T]())
}
