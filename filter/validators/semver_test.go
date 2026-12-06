// SPDX-FileCopyrightText: 2024-2026 caixw
//
// SPDX-License-Identifier: MIT

package validators

import (
	"testing"

	"github.com/issue9/assert/v6"
	"github.com/issue9/web/filter/validators"
)

func TestSemver(t *testing.T) {
	a := assert.New(t, false)
	a.True(Semver("1.0.0")).
		False(validators.Not(Semver)("1.0.0"))
}

func TestSemverCompatible(t *testing.T) {
	a := assert.New(t, false)

	v := SemverCompatible("1.0.0")
	a.True(v("1.1.1")).False(v("2.0.1"))
}

func TestSemverGreat(t *testing.T) {
	a := assert.New(t, false)

	v := SemverGreat("1.0.0")
	a.True(v("1.1.1")).False(v("1.0.0"))

	v = SemverGreatEqual("1.0.0")
	a.True(v("1.1.1")).True(v("1.0.0"))
}

func TestSemverLess(t *testing.T) {
	a := assert.New(t, false)

	v := SemverLess("2.0.0")
	a.True(v("1.1.1")).False(v("2.0.0"))

	v = SemverLessEqual("2.0.0")
	a.True(v("1.1.1")).True(v("2.0.0"))
}
