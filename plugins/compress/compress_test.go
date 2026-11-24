// SPDX-FileCopyrightText: 2024-2026 caixw
//
// SPDX-License-Identifier: MIT

package compress

import (
	"testing"
	"time"

	"github.com/issue9/assert/v6"

	"github.com/issue9/webuse/v7/internal/testserver"
)

func TestNew(t *testing.T) {
	a := assert.New(t, false)

	a.PanicString(func() {
		New(time.Microsecond, time.Millisecond, 80)
	}, "dur 必须大于 interval")

	a.PanicString(func() {
		New(time.Millisecond, time.Microsecond, -1)
	}, "percent 必须介于 [0,100]")

	a.PanicString(func() {
		New(time.Millisecond, time.Microsecond, 101)
	}, "percent 必须介于 [0,100]")

	s, _ := testserver.New(a)
	s.Negotiation().SetCompress(false)

	a.False(s.Negotiation().CanCompress())
	s.Use(New(time.Second, time.Microsecond, 80))
	time.Sleep(time.Second * 2)
	a.True(s.Negotiation().CanCompress())
}
