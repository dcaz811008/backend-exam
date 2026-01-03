package main

import (
	"fmt"
	"reflect"
)

func swap[T any](a, b T) {
	va := reflect.ValueOf(a)
	vb := reflect.ValueOf(b)

	if va.Kind() != reflect.Ptr || vb.Kind() != reflect.Ptr {
		panic("swap expects pointers")
	}
	if va.IsNil() || vb.IsNil() {
		panic("swap got nil pointer")
	}

	ea := va.Elem()
	eb := vb.Elem()

	if !ea.CanSet() || !eb.CanSet() {
		panic("swap: value is not settable")
	}
	if ea.Type() != eb.Type() {
		panic("swap: different pointed types")
	}

	tmp := ea.Interface()
	ea.Set(eb)
	eb.Set(reflect.ValueOf(tmp))
}

func main() {
	a := 10
	b := 20

	fmt.Printf("a = %d, &a = %p\n", a, &a)
	fmt.Printf("b = %d, &b = %p\n", b, &b)

	swap(&a, &b)

	fmt.Printf("a = %d, &a = %p\n", a, &a)
	fmt.Printf("b = %d, &b = %p\n", b, &b)
}
