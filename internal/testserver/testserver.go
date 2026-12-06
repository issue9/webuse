// SPDX-FileCopyrightText: 2025-2026 caixw
//
// SPDX-License-Identifier: MIT

// Package testserver 提供测试用的 [web.Server] 对象
package testserver

import (
	"os"

	"github.com/issue9/assert/v6"
	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/handlers"
	"github.com/issue9/mux/v10/header"
	"github.com/issue9/web"
	"github.com/issue9/web/negotiation"
	"github.com/issue9/web/negotiation/codecs"
	"github.com/issue9/web/server"
	"github.com/issue9/web/startuptest"
	"golang.org/x/text/language"
)

func New(a *assert.Assertion) (*web.Server, startuptest.Startup) {
	ts := startuptest.NewTestServerStartup(a)
	s, err := server.NewHTTP("test", "1.0.0", &server.Options{
		Startup: ts,
		Negotiation: negotiation.New[*web.Context](language.SimplifiedChinese, nil).
			AddCodec(codecs.NewJSON(), header.JSON, "application/problem+json", "", negotiation.PatchKindNone),
		Logs: logs.New(handlers.NewTerm(os.Stderr, nil, "")),
	})
	a.NotError(err).NotNil(s)

	return s, ts
}
