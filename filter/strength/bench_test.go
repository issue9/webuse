// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

package strength

import "testing"

func BenchmarkStrength_Valid(b *testing.B) {
	cases := []struct {
		name  string
		value Strength
		pass  string
	}{
		{
			name: "empty",
			pass: "123",
		},
		{
			name:  "length",
			value: Strength{Length: 16},
			pass:  "Password12345678",
		},
		{
			name:  "all",
			value: Strength{Length: 16, Upper: 2, Lower: 8, Punct: 2, Number: 4},
			pass:  "abcdefghEF1234!@",
		},
	}

	for _, tt := range cases {
		b.Run(tt.name, func(b *testing.B) {
			b.ReportAllocs()

			var rslt bool
			for b.Loop() {
				rslt = tt.value.Valid(tt.pass)
			}
			if !rslt {
				b.Fail()
			}
		})
	}
}
