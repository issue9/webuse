// SPDX-FileCopyrightText: 2025-2026 caixw
//
// SPDX-License-Identifier: MIT

package mediatype

import (
	"net/http"
	"testing"

	"github.com/issue9/assert/v6"
	"github.com/issue9/mux/v10/header"
	"github.com/issue9/web"

	"github.com/issue9/webuse/v7/internal/testserver"
)

func TestMediaType(t *testing.T) {
	a := assert.New(t, false)
	s, ts := testserver.New(a)

	next := func(ctx *web.Context) web.Responser {
		return web.Created(nil, "")
	}

	router := s.Routers().New("def", nil)
	router.Any("/test", next, New("application/json", "application/cbor"))

	defer s.Close(0)

	ts.Get("/test").
		Header(header.Accept, header.JSON).
		Do().
		Status(http.StatusCreated)

	ts.Post("/test").
		Header(header.Accept, header.JSON+";charset=utf-8").
		Do().
		Status(http.StatusCreated)

	ts.Patch("/test").
		Header(header.Accept, header.Javascript+";charset=utf-8").
		Do().
		Status(http.StatusNotAcceptable)

	ts.NewRequest(http.MethodOptions, "/test").
		Header(header.Accept, header.JSON+";charset=utf-8").
		Do().
		Status(http.StatusOK).
		Header(header.Accept, header.JSON)
}
