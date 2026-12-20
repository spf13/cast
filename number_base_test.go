// Copyright © 2014 Steve Francia <spf@spf13.com>.
//
// Use of this source code is governed by an MIT-style
// license that can be found in the LICENSE file.

package cast_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"testing"

	qt "github.com/frankban/quicktest"

	"github.com/spf13/cast"
)

func ExampleToInt_zeroPadded() {
	fmt.Println(cast.ToInt("010"))
	fmt.Println(cast.ToIntegerBase[int]("010", 10))
	fmt.Println(cast.ToIntegerBase[int]("08", 10))
	// Output:
	// 8
	// 10
	// 8
}

func ExampleToIntegerBase() {
	fmt.Println(cast.ToIntegerBase[int]("-101", 2))
	fmt.Println(cast.ToIntegerBase[uint8]("ff", 16))
	fmt.Println(cast.ToIntegerBase[uint8]("0xff", 0))
	// Output:
	// -5
	// 255
	// 255
}

func checkIntegerBase[T cast.Integer](t *testing.T, input any, base int, want T, wantErr error) {
	t.Helper()

	c := qt.New(t)
	comment := qt.Commentf("target: %T, input: %#v (%T), base: %d", want, input, input, base)
	got, err := cast.ToIntegerBaseE[T](input, base)
	if wantErr != nil {
		c.Assert(err, qt.ErrorIs, wantErr, comment)
	} else {
		c.Assert(err, qt.IsNil, comment)
	}

	c.Assert(got, qt.Equals, want, comment)
	c.Assert(cast.ToIntegerBase[T](input, base), qt.Equals, want, comment)
}

func TestIntegerBase(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		input any
		base  int
		want  int
		err   error
	}{
		{"08", 0, 0, strconv.ErrSyntax},
		{"08", 10, 8, nil},
		{"00100", 0, 64, nil},
		{"00100", 10, 100, nil},
		{"010", 8, 8, nil},
		{"0b101", 0, 5, nil},
		{"0o17", 0, 15, nil},
		{"0xff", 0, 255, nil},
		{"0xff", 16, 0, strconv.ErrSyntax},
		{"1_000", 0, 1000, nil},
		{"1_000", 10, 0, strconv.ErrSyntax},
		{"-101", 2, -5, nil},
		{"+ff", 16, 255, nil},
		{"zz", 36, 1295, nil},
		{"-08.9", 10, -8, nil},
		{"10.9", 2, 0, strconv.ErrSyntax},
		{"ff.0", 16, 0, strconv.ErrSyntax},
		{MyString("ff"), 16, 255, nil},
		{json.Number("10"), 16, 10, nil},
		{MyInt(10), 16, 10, nil},
		{10.5, 2, 10, nil},
		{true, 2, 1, nil},
		{nil, 2, 0, nil},
		{"", 2, 0, nil},
	} {
		checkIntegerBase(t, tc.input, tc.base, tc.want, tc.err)
		checkIntegerBase(t, &tc.input, tc.base, tc.want, tc.err)
	}
}

func TestIntegerBaseBounds(t *testing.T) {
	t.Parallel()

	checkIntegerBase(t, "-80", 16, int8(math.MinInt8), nil)
	checkIntegerBase(t, "80", 16, int8(0), strconv.ErrRange)
	checkIntegerBase(t, "7fff", 16, int16(math.MaxInt16), nil)
	checkIntegerBase(t, "7fffffff", 16, int32(math.MaxInt32), nil)
	checkIntegerBase(t, "7fffffffffffffff", 16, int64(math.MaxInt64), nil)
	checkIntegerBase(t, "+ff", 16, uint8(math.MaxUint8), nil)
	checkIntegerBase(t, "100", 16, uint8(0), strconv.ErrRange)
	checkIntegerBase(t, "-1", 10, uint8(0), strconv.ErrSyntax)
	checkIntegerBase(t, "ffff", 16, uint16(math.MaxUint16), nil)
	checkIntegerBase(t, "0134444", 10, uint32(134444), nil)
	checkIntegerBase(t, "ffffffffffffffff", 16, uint64(math.MaxUint64), nil)
	checkIntegerBase(t, strconv.FormatUint(math.MaxUint, 16), 16, uint(math.MaxUint), nil)
}

func TestIntegerBaseInvalid(t *testing.T) {
	t.Parallel()

	c := qt.New(t)
	for _, base := range []int{-1, 1, 37} {
		got, err := cast.ToIntegerBaseE[int]("10", base)
		var numErr *strconv.NumError
		c.Assert(errors.As(err, &numErr), qt.IsTrue)
		c.Assert(got, qt.Equals, 0)
		c.Assert(cast.ToIntegerBase[uint]("10", base), qt.Equals, uint(0))

		checkIntegerBase(t, 10, base, 10, nil)
		checkIntegerBase(t, "", base, 0, nil)
	}
}
