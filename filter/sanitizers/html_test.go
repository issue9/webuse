// SPDX-FileCopyrightText: 2024-2026 caixw
//
// SPDX-License-Identifier: MIT

package sanitizers

import (
	"testing"

	"github.com/issue9/assert/v6"
)

func TestNL2BR(t *testing.T) {
	a := assert.New(t, false)

	v := "abc\nd"
	NL2BR(&v)
	a.Equal(v, "abc<br />d")

	v = "abc\r\nd\ne"
	NL2BR(&v)
	a.Equal(v, "abc<br />d<br />e")

	v = "abc\r\n\nd\ne"
	NL2BR(&v)
	a.Equal(v, "abc<br /><br />d<br />e")

	v = "ab<br />c\r\nd\ne"
	NL2BR(&v)
	a.Equal(v, "ab<br />c<br />d<br />e")
}

func TestBR2NL(t *testing.T) {
	a := assert.New(t, false)

	v := "abc\nd"
	BR2NL(&v)
	a.Equal(v, "abc\nd")

	v = "abc<br>d"
	BR2NL(&v)
	a.Equal(v, "abc\nd")

	v = "abc<br/>d"
	BR2NL(&v)
	a.Equal(v, "abc\nd")

	v = "abc<BR\t/>d"
	BR2NL(&v)
	a.Equal(v, "abc\nd")

	v = "abc<BR\t  \t>d"
	BR2NL(&v)
	a.Equal(v, "abc\nd")

	v = "abc<BR\t  \t><br />d<br>e"
	BR2NL(&v)
	a.Equal(v, "abc\n\nd\ne")

	v = "<h1>abc<BR\t  \t><br />d<br>e</h1>"
	BR2NL(&v)
	a.Equal(v, "<h1>abc\n\nd\ne</h1>")

	v = "<h1>abc<BR1\t  \t><br />d<br>e</h1>"
	BR2NL(&v)
	a.Equal(v, "<h1>abc<BR1\t  \t>\nd\ne</h1>")
}

func TestNL2P(t *testing.T) {
	a := assert.New(t, false)

	v := "l1"
	NL2P(&v)
	a.Equal(v, "<p>l1</p>")

	v = "l1\r\n"
	NL2P(&v)
	a.Equal(v, "<p>l1</p>")

	v = "\nl1\n"
	NL2P(&v)
	a.Equal(v, "<p></p><p>l1</p>")

	v = "\nl1\n\nl2"
	NL2P(&v)
	a.Equal(v, "<p></p><p>l1</p><p></p><p>l2</p>")
}

func TestP2NL(t *testing.T) {
	a := assert.New(t, false)

	v := "l1"
	P2NL(&v)
	a.Equal(v, "l1")

	v = "<p>l1</P>"
	P2NL(&v)
	a.Equal(v, "l1\n")
}

func TestEscapeScript(t *testing.T) {
	a := assert.New(t, false)

	cases := []struct {
		input string
		want  string
	}{
		{
			input: "<p>123</p>",
			want:  "<p>123</p>",
		},
		{
			input: "<p>123</p><script>var x = 5</script>",
			want:  "<p>123</p><pre>&lt;script&gt;var x = 5&lt;/script&gt;</pre>",
		},
		{
			input: "<SCRIPT>alert(1)</SCRIPT>",
			want:  "<pre>&lt;SCRIPT&gt;alert(1)&lt;/SCRIPT&gt;</pre>",
		},
		{
			input: `<script src="/x">alert(1)</script><p>end</p>`,
			want:  `<pre>&lt;script src=&#34;/x&#34;&gt;alert(1)&lt;/script&gt;</pre><p>end</p>`,
		},
		{
			input: "<script>var x = 1",
			want:  "<pre>&lt;script&gt;var x = 1</pre>",
		},
	}

	for _, tt := range cases {
		v := tt.input
		EscapeScript(&v)
		a.Equal(v, tt.want)
	}
}
