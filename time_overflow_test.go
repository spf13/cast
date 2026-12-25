// Copyright © 2014 Steve Francia <spf@spf13.com>.
//
// Use of this source code is governed by an MIT-style
// license that can be found in the LICENSE file.

package cast_test

import (
	"math"
	"strconv"
	"testing"
	"time"

	qt "github.com/frankban/quicktest"

	"github.com/spf13/cast"
)

// A uint64 Unix timestamp above MaxInt64 must error instead of wrapping
// to a negative (pre-1970) time.
func TestTimeUintOverflow(t *testing.T) {
	c := qt.New(t)

	for _, v := range []any{uint64(math.MaxInt64) + 1, uint64(math.MaxUint64)} {
		got, err := cast.ToTimeE(v)
		c.Assert(err, qt.IsNotNil)
		c.Assert(got, qt.Equals, time.Time{})
	}

	if strconv.IntSize == 64 {
		_, err := cast.ToTimeE(uint(uint64(math.MaxInt64) + 1))
		c.Assert(err, qt.IsNotNil)
	}

	// The largest representable value still converts.
	got, err := cast.ToTimeE(uint64(math.MaxInt64))
	c.Assert(err, qt.IsNil)
	c.Assert(got.Unix(), qt.Equals, int64(math.MaxInt64))
}
