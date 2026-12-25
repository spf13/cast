// Copyright © 2014 Steve Francia <spf@spf13.com>.
//
// Use of this source code is governed by an MIT-style
// license that can be found in the LICENSE file.

package cast_test

import (
	"net/http"
	"testing"

	qt "github.com/frankban/quicktest"

	"github.com/spf13/cast"
)

type (
	headerMap  map[string]string
	anyMap     map[string]any
	headerKey  string
	headerVal  string
	keyedMap   map[headerKey]headerVal
	sliceMap   map[string][]string
	namedSlice []string
	namedSlMap map[string]namedSlice
)

func TestNamedMapTypes(t *testing.T) {
	c := qt.New(t)

	got, err := cast.ToStringMapStringE(headerMap{"X-Test": "a"})
	c.Assert(err, qt.IsNil)
	c.Assert(got, qt.DeepEquals, map[string]string{"X-Test": "a"})

	got, err = cast.ToStringMapStringE(keyedMap{"a": "b"})
	c.Assert(err, qt.IsNil)
	c.Assert(got, qt.DeepEquals, map[string]string{"a": "b"})

	m, err := cast.ToStringMapE(anyMap{"a": 1})
	c.Assert(err, qt.IsNil)
	c.Assert(m, qt.DeepEquals, map[string]any{"a": 1})

	b, err := cast.ToStringMapBoolE(anyMap{"a": "true"})
	c.Assert(err, qt.IsNil)
	c.Assert(b, qt.DeepEquals, map[string]bool{"a": true})

	i, err := cast.ToStringMapIntE(keyedMap{"a": "3"})
	c.Assert(err, qt.IsNil)
	c.Assert(i, qt.DeepEquals, map[string]int{"a": 3})

	i64, err := cast.ToStringMapInt64E(headerMap{"a": "4"})
	c.Assert(err, qt.IsNil)
	c.Assert(i64, qt.DeepEquals, map[string]int64{"a": 4})

	ss, err := cast.ToStringMapStringSliceE(sliceMap{"a": {"x", "y"}})
	c.Assert(err, qt.IsNil)
	c.Assert(ss, qt.DeepEquals, map[string][]string{"a": {"x", "y"}})

	ss, err = cast.ToStringMapStringSliceE(namedSlMap{"a": {"x", "y"}})
	c.Assert(err, qt.IsNil)
	c.Assert(ss, qt.DeepEquals, map[string][]string{"a": {"x", "y"}})

	ss, err = cast.ToStringMapStringSliceE(http.Header{"X-Test": {"a", "b"}})
	c.Assert(err, qt.IsNil)
	c.Assert(ss, qt.DeepEquals, map[string][]string{"X-Test": {"a", "b"}})
}

func TestNamedNilMap(t *testing.T) {
	c := qt.New(t)

	var h headerMap

	got, err := cast.ToStringMapStringE(h)
	c.Assert(err, qt.IsNil)
	c.Assert(got, qt.IsNil)

	var k keyedMap

	got, err = cast.ToStringMapStringE(k)
	c.Assert(err, qt.IsNil)
	c.Assert(got, qt.IsNil)
}
