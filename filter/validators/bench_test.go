// SPDX-FileCopyrightText: 2022-2026 caixw
//
// SPDX-License-Identifier: MIT

package validators

import (
	"testing"

	"github.com/issue9/assert/v6"
)

func BenchmarkCNMobile(b *testing.B) {
	a := assert.New(b, false)
	b.ReportAllocs()

	var rslt bool
	for b.Loop() {
		rslt = CNMobile("15011111111")
	}
	a.True(rslt)
}
