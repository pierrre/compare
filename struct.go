package compare

import (
	"reflect"

	"github.com/pierrre/go-libs/reflectutil"
)

// StructComparator is a [ValuesComparator] for struct values.
//
// It should be created with [NewStructComparator].
type StructComparator struct {
	ValuesComparator
}

// NewStructComparator creates a new [StructComparator].
func NewStructComparator(vc ValuesComparator) *StructComparator {
	return &StructComparator{
		ValuesComparator: vc,
	}
}

// CompareValues implements [ValuesComparator].
func (vc *StructComparator) CompareValues(st *State, v1, v2 reflect.Value) (res Result, handled bool) {
	if v1.Kind() != reflect.Struct {
		return nil, false
	}
	v1 = addressableValue(v1)
	v2 = addressableValue(v2)
	sfs := reflectutil.GetStructFields(v1.Type())
	for i, sf := range sfs.Range {
		r := vc.compareField(st, v1, v2, i, sf)
		if len(r) > 0 {
			res = append(res, r...)
		}
	}
	return res, true
}

// Supports implements [SupportChecker].
func (vc *StructComparator) Supports(typ reflect.Type) ValuesComparator {
	var res ValuesComparator
	if typ.Kind() == reflect.Struct {
		res = vc
	}
	return res
}

// addressableValue returns an addressable copy of v when v is not addressable
// and contains a [reflect.Value] field, so that
// [reflectutil.ConvertValueCanInterface] can make unexported [reflect.Value]
// fields interfaceable (see ReflectValueComparator). Values that are already
// addressable, cannot be interfaced, or do not contain a [reflect.Value] are
// returned unchanged, preserving the existing handling of other unexported
// fields (e.g. custom Equal/Compare methods taking precedence).
func addressableValue(v reflect.Value) reflect.Value {
	if v.CanAddr() || !v.CanInterface() || !containsReflectValue(v.Type(), make(map[reflect.Type]bool)) {
		return v
	}
	dst := reflect.New(v.Type()).Elem()
	dst.Set(v)
	return dst
}

func containsReflectValue(t reflect.Type, seen map[reflect.Type]bool) bool {
	if t == reflectValueType {
		return true
	}
	if seen[t] {
		return false
	}
	seen[t] = true
	switch t.Kind() {
	case reflect.Struct:
		for i := 0; i < t.NumField(); i++ {
			if containsReflectValue(t.Field(i).Type, seen) {
				return true
			}
		}
	case reflect.Slice, reflect.Array, reflect.Pointer:
		return containsReflectValue(t.Elem(), seen)
	}
	return false
}

func (vc *StructComparator) compareField(st *State, v1, v2 reflect.Value, i int, sf reflect.StructField) Result { //nolint:gocritic // StructField is large.
	res, _ := vc.ValuesComparator.CompareValues(st, v1.Field(i), v2.Field(i))
	if len(res) != 0 {
		res.AppendPathElem(PathElem{
			Name: new(sf.Name),
		})
	}
	return res
}
