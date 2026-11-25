// SPDX-FileCopyrightText: 2015-2026 caixw
//
// SPDX-License-Identifier: MIT

package access

import (
	"bytes"
	"net/http"
	"testing"

	"github.com/issue9/assert/v6"
	"github.com/issue9/web"

	"github.com/issue9/webuse/v7/internal/testserver"
)

func TestAccess(t *testing.T) {
	a := assert.New(t, false)
	srv, ts := testserver.New(a)
	defer srv.Close(0)

	w := bytes.Buffer{}
	r := srv.Routers().New("def", nil)
	m := New(func(s string) { w.WriteString(s) }, "")
	a.NotNil(m)
	srv.Use(m)

	wait := make(chan bool, 1)
	r.Get("/test", func(ctx *web.Context) web.Responser {
		wait <- true
		return web.Created(nil, "")
	})

	a.Zero(w.Len())
	ts.Get("/test").Query("token", "secret").Do().Status(http.StatusCreated)
	a.Equal("[201] GET\t/test\n", w.String())
	a.False(bytes.Contains(w.Bytes(), []byte("secret")))
	<-wait
}
