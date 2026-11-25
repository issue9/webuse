// SPDX-FileCopyrightText: 2022-2026 caixw
//
// SPDX-License-Identifier: MIT

package strength

import (
	"slices"

	"github.com/issue9/rands/v3"
)

var (
	chars = []byte("abcdefghijkmnprstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ1234567890!@#$%^&*()_+[]{};':\",./<>?")
	lower = chars[0:23]
	upper = chars[23:47]
	num   = chars[47:57]
	punct = chars[57:]
)

func isLower(b byte) bool { return b >= 'a' && b <= 'z' }
func isUpper(b byte) bool { return b >= 'A' && b <= 'Z' }
func isNum(b byte) bool   { return b >= '0' && b <= '9' }
func isPunct(b byte) bool { return slices.Contains(punct, b) }

// Strength 密码强度管理
type Strength struct {
	Length uint8 // 长度不能小于此值
	Upper  uint8 // 大写字母的数量不能小于此值
	Lower  uint8 // 小写字母的数量不能小于此值
	Punct  uint8 // 符号的数量不能小于此值
	Number uint8 // 数值的数量不能小于此值
}

// Gen 生成符合要求的随机密码
func (s *Strength) Gen() []byte {
	bs := rands.Bytes(int(s.Length), int(s.Length+1), chars)
	cnt := Strength{}
	for _, r := range bs {
		switch {
		case isUpper(r):
			cnt.Upper++
		case isLower(r):
			cnt.Lower++
		case isNum(r):
			cnt.Number++
		case isPunct(r):
			cnt.Punct++
		}
	}

	if size := int(s.Punct) - int(cnt.Punct); size > 0 {
		bs = append(bs, rands.Bytes(size, size+3, punct)...)
	}

	if size := int(s.Upper) - int(cnt.Upper); size > 0 {
		bs = append(bs, rands.Bytes(size, size+3, upper)...)
	}

	if size := int(s.Lower) - int(cnt.Lower); size > 0 {
		bs = append(bs, rands.Bytes(size, size+3, lower)...)
	}

	if size := int(s.Number) - int(cnt.Number); size > 0 {
		bs = append(bs, rands.Bytes(size, size+3, num)...)
	}

	return bs
}

// Valid 验证密码是否符合要求
func (s *Strength) Valid(pass string) bool {
	if s.Length == 0 && s.Upper == 0 && s.Lower == 0 && s.Punct == 0 {
		return true
	}

	cnt := Strength{}
	for _, r := range []byte(pass) {
		switch {
		case isUpper(r):
			cnt.Upper++
		case isLower(r):
			cnt.Lower++
		case isNum(r):
			cnt.Number++
		case isPunct(r): // isPunct 性能最差，放在最后比较。
			cnt.Punct++
		}
		cnt.Length++
	}

	ok := true
	if s.Length > 0 {
		ok = cnt.Length >= s.Length
	}
	if ok && s.Lower > 0 {
		ok = cnt.Lower >= s.Lower
	}
	if ok && s.Upper > 0 {
		ok = cnt.Upper >= s.Upper
	}
	if ok && s.Punct > 0 {
		ok = cnt.Punct >= s.Punct
	}
	if ok && s.Number > 0 {
		ok = cnt.Number >= s.Number
	}
	return ok
}
