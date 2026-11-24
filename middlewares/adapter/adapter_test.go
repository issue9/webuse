// SPDX-FileCopyrightText: 2024-2026 caixw
//
// SPDX-License-Identifier: MIT

package adapter

import (
	"net/http"
	"testing"

	"github.com/issue9/assert/v6"

	"github.com/issue9/webuse/v7/internal/testserver"
)

func TestAdapter(t *testing.T) {
	a := assert.New(t, false)
	s, ts := testserver.New(a)

	r := s.Routers().New("def", nil)
	r.Get("/get", HTTPHandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
	}))

	defer s.Close(0)

	ts.Get("/get").Do().Status(http.StatusAccepted)
}
