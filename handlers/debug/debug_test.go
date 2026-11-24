// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package debug

import (
	"net/http"
	"testing"

	"github.com/issue9/assert/v6"

	"github.com/issue9/webuse/v7/internal/testserver"
)

func TestRegister(t *testing.T) {
	a := assert.New(t, false)
	s, ts := testserver.New(a)
	//s.Routers().New("def", nil).Any("/debug{path}", New("path", web.ProblemNotAcceptable))
	Register(s.Routers().New("def", nil), "/debug")

	defer s.Close(0)

	ts.Get("/debug/vars").Query("seconds", "10").
		Do().Status(http.StatusOK).BodyNotEmpty()

	ts.Get("/debug/pprof/cmdline").Query("seconds", "10").
		Do().Status(http.StatusOK).BodyNotEmpty()

	//w = httptest.NewRecorder()
	//r = rest.Get(a, "/pprof/profile").Query("seconds", "10").Request()
	//h(s.NewContext(w, r, types.NewContext()))
	//a.Equal(w.Code, http.StatusOK).NotEmpty(w.Body.String())

	ts.Get("/debug/pprof/symbol").Query("seconds", "10").
		Do().Status(http.StatusOK).BodyNotEmpty()

	ts.Get("/debug/pprof/trace").Query("seconds", "10").
		Do().Status(http.StatusOK).BodyNotEmpty()

	// pprof.Index
	ts.Get("/debug/pprof/heap").Query("seconds", "10").
		Do().Status(http.StatusOK).BodyNotEmpty()

	ts.Get("/debug/").Query("seconds", "10").
		Do().Status(http.StatusOK).BodyFunc(func(a *assert.Assertion, body []byte) {
		a.Contains(body, debugHtml)
	})

	ts.Get("//not-exits").Query("seconds", "10").
		Do().Status(http.StatusNotFound)
}
