package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
)

func TrimAllStrings(a any) {
	if a == nil {
		return
	}

	v := reflect.ValueOf(a)
	seen := make(map[uintptr]struct{}, 64)

	var walk func(reflect.Value)
	walk = func(x reflect.Value) {
		if !x.IsValid() {
			return
		}

		for x.Kind() == reflect.Interface {
			if x.IsNil() {
				return
			}
			x = x.Elem()
		}

		switch x.Kind() {
		case reflect.Ptr:
			if x.IsNil() {
				return
			}
			ptr := x.Pointer()
			if _, ok := seen[ptr]; ok {
				return
			}
			seen[ptr] = struct{}{}
			walk(x.Elem())

		case reflect.Struct:
			for i := 0; i < x.NumField(); i++ {
				f := x.Field(i)

				if f.Kind() == reflect.String {
					if f.CanSet() {
						f.SetString(strings.TrimSpace(f.String()))
					}
					continue
				}

				walk(f)
			}

		case reflect.Slice, reflect.Array:
			for i := 0; i < x.Len(); i++ {
				walk(x.Index(i))
			}

		case reflect.Map:
			for _, k := range x.MapKeys() {
				val := x.MapIndex(k)
				if !val.IsValid() {
					continue
				}

				if val.Kind() == reflect.String {
					x.SetMapIndex(k, reflect.ValueOf(strings.TrimSpace(val.String())))
					continue
				}

				tmp := reflect.New(val.Type()).Elem()
				tmp.Set(val)
				walk(tmp)
				x.SetMapIndex(k, tmp)
			}
		default:
			return
		}
	}

	walk(v)
}

func main() {
	type Person struct {
		Name string
		Age  int
		Next *Person
	}

	a := &Person{
		Name: " name ",
		Age:  20,
		Next: &Person{
			Name: " name2 ",
			Age:  21,
			Next: &Person{
				Name: " name3 ",
				Age:  22,
			},
		},
	}

	TrimAllStrings(&a)

	m, _ := json.Marshal(a)
	fmt.Println(string(m))

	a.Next = a

	TrimAllStrings(&a)

	fmt.Println(a.Next.Next.Name == "name")
}
