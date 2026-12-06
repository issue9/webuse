// SPDX-FileCopyrightText: 2022-2026 caixw
//
// SPDX-License-Identifier: MIT

package validators

import (
	"testing"

	"github.com/issue9/assert/v6"
)

func TestCNMobile(t *testing.T) {
	a := assert.New(t, false)

	a.True(CNMobile("15011111111")).
		True(CNMobile("015011111111")).
		True(CNMobile("8615011111111")).
		True(CNMobile("+8615011111111")).
		True(CNMobile("+8619911111111"))

	a.False(CNMobile("+86150111111112")). // 尾部多个2
						False(CNMobile("50111111112")).    // 开头少1
						False(CNMobile("+8650111111112")). // 开头少1
						False(CNMobile("8650111111112")).  // 开头少1
						False(CNMobile("154111111112")).   // 不存在的前缀154
						True(CNMobile("15411111111"))
}

func TestLanguageTag(t *testing.T) {
	a := assert.New(t, false)

	a.True(LanguageTag("zh-CN")).False(LanguageTag("xxxx"))
}
