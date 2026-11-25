// SPDX-FileCopyrightText: 2018-2026 caixw
//
// SPDX-License-Identifier: MIT

package static

import (
	"bytes"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/issue9/assert/v6"
	"github.com/issue9/mux/v10/header"

	"github.com/issue9/webuse/v7/internal/testserver"
)

func TestServeFileHandler(t *testing.T) {
	a := assert.New(t, false)
	srv, ts := testserver.New(a)
	router := srv.Routers().New("def", nil)

	defer srv.Close(0)

	router.Get("/def/{path}", ServeFileHandler(os.DirFS("./testdata"), "path", "default.html"))
	router.Get("/not/{path}", ServeFileHandler(os.DirFS("./testdata"), "path", "not-exists.html"))

	ts.Get("/def/file.txt").
		Do().
		Status(http.StatusOK).
		BodyFunc(func(a *assert.Assertion, body []byte) {
			a.Equal("file", strings.TrimSpace(string(body)))
		})

	ts.Get("/def/").
		Do().
		Status(http.StatusOK).
		BodyFunc(func(a *assert.Assertion, body []byte) {
			a.Equal("default.html", strings.TrimSpace(string(body)))
		})

	ts.Get("/def").
		Do().
		Status(http.StatusNotFound)

	ts.Get("/not/").
		Do().
		Status(http.StatusOK).
		StringBody(`<!doctype html>
<meta name="viewport" content="width=device-width">
<pre>
<a href="default.html">default.html</a>
<a href="file.txt">file.txt</a>
<a href="index.html">index.html</a>
</pre>
`)
}

func TestAttachmentFileHandler(t *testing.T) {
	a := assert.New(t, false)
	srv, ts := testserver.New(a)
	router := srv.Routers().New("def", nil)

	defer srv.Close(0)

	a.PanicString(func() {
		AttachmentFileHandler(nil, "path", "filename", true)
	}, "参数 fsys 不能为空")

	a.PanicString(func() {
		AttachmentFileHandler(os.DirFS("./testdata"), "", "filename", true)
	}, "参数 name 不能为空")

	router.Get("/attach/{path}", AttachmentFileHandler(os.DirFS("./testdata"), "path", "中文", true))

	ts.Get("/attach/file.txt").
		Do().
		Status(http.StatusOK).
		Header(header.ContentDisposition, "inline; filename*=utf-8''"+url.QueryEscape("中文"))
}

func TestAttachmentReaderHandler(t *testing.T) {
	a := assert.New(t, false)
	srv, ts := testserver.New(a)
	router := srv.Routers().New("def", nil)

	defer srv.Close(0)

	reader := bytes.NewReader([]byte("abc"))
	router.Get("/attach/path", AttachmentReaderHandler("中文", true, time.Now(), reader))

	ts.Get("/attach/path").
		Do().
		Status(http.StatusOK).
		Header(header.ContentDisposition, "inline; filename*=utf-8''"+url.QueryEscape("中文"))
}
