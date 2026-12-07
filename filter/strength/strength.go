// SPDX-FileCopyrightText: 2022-2026 caixw
//
// SPDX-License-Identifier: MIT

// Package strength 提供密码强度的生成和验证
package strength

import (
	"math"
	"math/rand/v2"
	"slices"

	"github.com/issue9/rands/v3"
)

var (
	// 这并不是完全的英文字母，剔除了相似的字符。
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
//
// NOTE: 一旦调用了相关函数，就不应该再修改字段的值。
type Strength struct {
	Length uint8 // ascii 长度不能小于此值
	Upper  uint8 // 大写 ascii 字母的数量不能小于此值
	Lower  uint8 // 小写 ascii 字母的数量不能小于此值
	Punct  uint8 // ascii 符号的数量不能小于此值
	Number uint8 // ascii 数值的数量不能小于此值

	realLen int // 计算之后的实际长度，该字段对 Valid 无效。
}

// Len 获取需要生成的密码实际长度
func (s *Strength) Len() int {
	if s.realLen == 0 {
		req := s.check()
		s.realLen = max(int(s.Length), req)
	}
	return s.realLen
}

// Append 将生成的密码存入 bs 中并返回
func (s *Strength) Append(bs []byte) []byte {
	start := len(bs)
	l := s.Len() + start

	appendRandom := func(count int, alphabet []byte) {
		if count > 0 {
			bs = append(bs, rands.Bytes(count, count+1, alphabet)...)
		}
	}

	appendRandom(int(s.Upper), upper)
	appendRandom(int(s.Lower), lower)
	appendRandom(int(s.Punct), punct)
	appendRandom(int(s.Number), num)
	appendRandom(l-len(bs), chars)

	rand.Shuffle(len(bs)-start, func(i, j int) {
		i += start
		j += start
		bs[i], bs[j] = bs[j], bs[i]
	})

	return bs
}

func (s *Strength) check() int {
	if s.Length == math.MaxUint8 {
		panic("s.Length 要小于 math.MaxUint8")
	}

	required := int(s.Upper) + int(s.Lower) + int(s.Punct) + int(s.Number)
	if required >= math.MaxUint8 {
		panic("其它类型的数量之和要小于 math.MaxUint8")
	}

	return required
}

// Gen 生成符合要求的随机密码
func (s *Strength) Gen() []byte { return s.Append(make([]byte, 0, s.Len())) }

// Valid 验证密码是否符合要求
func (s *Strength) Valid(pass string) bool {
	s.check()

	bs := []byte(pass)
	if len(bs) >= math.MaxUint8 {
		panic("密码长度不能大于 math.MathUint8")
	}

	if s.Length == 0 && s.Upper == 0 && s.Lower == 0 && s.Punct == 0 && s.Number == 0 {
		return true
	}

	cnt := Strength{}
	for _, r := range bs {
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
