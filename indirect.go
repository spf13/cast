// Copyright © 2014 Steve Francia <spf@spf13.com>.
//
// Use of this source code is governed by an MIT-style
// license that can be found in the LICENSE file.

package cast

import (
	"reflect"
)

// From html/template/content.go
// Copyright 2011 The Go Authors. All rights reserved.
// indirect returns the value, after dereferencing as many times
// as necessary to reach the base type (or nil).
func indirect(i any) (any, bool) {
	if i == nil {
		return nil, false
	}

	if t := reflect.TypeOf(i); t.Kind() != reflect.Pointer {
		// Avoid creating a reflect.Value if it's not a pointer.
		return i, false
	}

	v := reflect.ValueOf(i)
	type pointerVisit struct {
		typ  reflect.Type
		addr uintptr
	}
	seen := make(map[pointerVisit]struct{})

	for v.Kind() == reflect.Pointer || (v.Kind() == reflect.Interface && v.Elem().Kind() == reflect.Pointer) {
		if v.IsNil() {
			return nil, true
		}

		if v.Kind() == reflect.Pointer {
			visit := pointerVisit{typ: v.Type(), addr: v.Pointer()}
			if _, ok := seen[visit]; ok {
				return i, false
			}
			seen[visit] = struct{}{}
		}

		v = v.Elem()
	}

	return v.Interface(), true
}
