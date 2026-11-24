// SPDX-FileCopyrightText: 2024-2026 caixw
//
// SPDX-License-Identifier: MIT

package skip

import (
	"net/http"
	"testing"

	"github.com/issue9/assert/v6"
	"github.com/issue9/mux/v10/header"
	"github.com/issue9/web"
	"github.com/issue9/web/problems"

	"github.com/issue9/webuse/v7/internal/testserver"
)

func TestSkip(t *testing.T) {
	a := assert.New(t, false)
	s, ts := testserver.New(a)

	next := func(ctx *web.Context) web.Responser {
		return web.Created(nil, "")
	}

	router := s.Routers().New("def", nil)
	cond := func(ctx *web.Context) bool { return ctx.Request().Method != http.MethodHead }
	router.Any("/test", next, New(cond, problems.BadRequest))

	defer s.Close(0)

	ts.Get("/test").
		Header(header.XForwardedFor, "192.168.1.1").
		Do().
		Status(http.StatusCreated)

	ts.NewRequest(http.MethodHead, "/test").
		Header(header.XForwardedFor, "192.168.1.1").
		Do().
		Status(http.StatusBadRequest)
}
