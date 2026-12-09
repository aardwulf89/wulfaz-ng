package sim

import (
	"reflect"
	"sort"

	"wulfaz/internal/tea"
)

type fieldPath struct {
	name  string
	index []int
}

var modelFields = leafFields(reflect.TypeOf(tea.Model{}), "", nil)

// leafFields lists t's leaf fields, recursing into struct fields only.
func leafFields(t reflect.Type, prefix string, index []int) []fieldPath {
	var out []fieldPath
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		name := prefix + f.Name
		idx := append(append([]int(nil), index...), i)
		if f.Type.Kind() == reflect.Struct {
			out = append(out, leafFields(f.Type, name+".", idx)...)
			continue
		}
		out = append(out, fieldPath{name, idx})
	}
	return out
}

// FieldPaths lists the leaf paths of tea.Model ("Combat.RolledDice"),
// recursing into struct fields only, sorted.
func FieldPaths() []string {
	out := make([]string, len(modelFields))
	for i, f := range modelFields {
		out[i] = f.name
	}
	sort.Strings(out)
	return out
}

// ChangedFields returns the leaf paths whose values differ between a and b,
// sorted.
func ChangedFields(a, b tea.Model) []string {
	va, vb := reflect.ValueOf(a), reflect.ValueOf(b)
	var out []string
	for _, f := range modelFields {
		if !reflect.DeepEqual(va.FieldByIndex(f.index).Interface(), vb.FieldByIndex(f.index).Interface()) {
			out = append(out, f.name)
		}
	}
	sort.Strings(out)
	return out
}
