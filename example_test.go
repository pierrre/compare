package compare_test

import (
	"fmt"
	"reflect"
	"time"

	. "github.com/pierrre/compare"
)

func Example() {
	type T struct {
		String string
		Int    int
		Map    map[string]any
		Slice  []int
	}
	v1 := T{
		String: "aaa",
		Int:    1,
		Map: map[string]any{
			"a": "a",
			"b": "b",
			"c": "c",
		},
		Slice: []int{1, 2, 3},
	}
	v2 := T{
		String: "bbb",
		Int:    2,
		Map: map[string]any{
			"a": "z",
			"b": 5,
			"d": "c",
		},
		Slice: []int{1, 2, 4},
	}
	diff := Compare(v1, v2)
	if len(diff) != 0 {
		fmt.Print(diff)
	}
	// Output:
	// .String: string not equal
	// v1 = aaa
	// v2 = bbb
	// .Int: int not equal
	// v1 = 1
	// v2 = 2
	// .Map[a]: string not equal
	// v1 = a
	// v2 = z
	// .Map[b]: type not equal
	// v1 = string
	// v2 = int
	// .Map[c]: map key not defined
	// v1 = true
	// v2 = false
	// .Map[d]: map key not defined
	// v1 = false
	// v2 = true
	// .Slice[2]: int not equal
	// v1 = 3
	// v2 = 4
}

// Compare database records while ignoring retrieval time and matching the
// microsecond precision of the stored timestamp.
func ExampleCommonComparator() {
	type Record struct {
		Name        string
		UpdatedAt   time.Time
		RetrievedAt time.Time
	}

	normalize := func(v reflect.Value) reflect.Value {
		r, _ := reflect.TypeAssert[Record](v) // ByType selects only Record values.
		r.UpdatedAt = r.UpdatedAt.Truncate(time.Microsecond)
		r.RetrievedAt = time.Time{}
		return reflect.ValueOf(r)
	}
	vc := NewCommonComparator()
	vc.ByType[reflect.TypeFor[Record]()] = ValuesComparatorFunc(func(st *State, v1, v2 reflect.Value) (Result, bool) {
		// Delegate directly to the struct comparator to avoid calling this
		// function again for the same record. Fields use the usual rules.
		return vc.Kind.Struct.CompareValues(st, normalize(v1), normalize(v2))
	})
	c := NewComparator(vc)

	t := time.Unix(0, 123456789).UTC()
	original := Record{Name: "Alice", UpdatedAt: t}
	stored := Record{Name: "Alice", UpdatedAt: t.Truncate(time.Microsecond), RetrievedAt: t.Add(time.Hour)}
	fmt.Println(len(c.Compare(original, stored)))

	stored.Name = "Bob"
	stored.UpdatedAt = stored.UpdatedAt.Add(time.Microsecond)
	for _, diff := range c.Compare(original, stored) {
		fmt.Println(diff.Path)
	}
	// Output:
	// 0
	// .Name
	// .UpdatedAt
}
