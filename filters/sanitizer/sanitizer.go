// SPDX-FileCopyrightText: 2022-2026 caixw
//
// SPDX-License-Identifier: MIT

// Package sanitizer 内容修正工具
package sanitizer

import (
	"crypto/md5"
	"encoding/hex"

	"github.com/issue9/web/filter"
	"github.com/issue9/web/filter/sanitizers"
)

// S 同 [filter.S2R]
func S[T any](f ...func(*T)) filter.Rule[T] { return filter.S2R(f...) }

// Sanitizers 将多个修正函数合并为一个
func Sanitizers[T any](f ...func(*T)) func(*T) { return sanitizers.Sanitizers(f...) }

func MD5(v *string) {
	h := md5.New()
	h.Write([]byte(*v))
	*v = hex.EncodeToString(h.Sum(nil))
}
