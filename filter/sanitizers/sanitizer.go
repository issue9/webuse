// SPDX-FileCopyrightText: 2022-2026 caixw
//
// SPDX-License-Identifier: MIT

// Package sanitizers 提供不怎么常用的修正函数
package sanitizers

import (
	"crypto/md5"
	"encoding/hex"
)

func MD5(v *string) {
	h := md5.New()
	h.Write([]byte(*v))
	*v = hex.EncodeToString(h.Sum(nil))
}
