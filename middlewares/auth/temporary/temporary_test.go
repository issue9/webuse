// SPDX-FileCopyrightText: 2024-2026 caixw
//
// SPDX-License-Identifier: MIT

package temporary

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/issue9/assert/v6"
	"github.com/issue9/mux/v10/header"
	"github.com/issue9/web"
	"github.com/issue9/web/openapi"
	"github.com/issue9/web/problems"

	"github.com/issue9/webuse/v7/internal/testserver"
	"github.com/issue9/webuse/v7/middlewares/auth"
)

var _ auth.Auth[string] = &Temporary[string]{}

func TestTemporary_header(t *testing.T) {
	a := assert.New(t, false)
	s, ts := testserver.New(a)

	temp := New[string](s, 3*time.Second, false, "", problems.Forbidden, problems.BadRequest)
	a.NotNil(temp)
	s.Routers()

	r := s.Routers().New("default", nil)
	r.Post("/login", func(ctx *web.Context) web.Responser {
		return temp.New(ctx, "5", http.StatusCreated)
	})

	r.Get("/info", func(ctx *web.Context) web.Responser {
		if info, ok := temp.GetInfo(ctx); ok {
			return web.OK(info) // info == /login 中传递的值 "5"
		}
		panic("永远不可能达到此处")
	}, temp)

	r.Delete("/login", func(ctx *web.Context) web.Responser {
		if err := temp.Logout(ctx); err != nil {
			return ctx.Log(err, problems.Empty)
		}
		return web.NoContent()
	}, temp)

	defer s.Close(0)

	// 未登录
	ts.Get("/info").
		Do().
		Status(http.StatusForbidden)

	ts.Post("/login").
		Do().
		Status(http.StatusCreated).
		BodyFunc(func(a *assert.Assertion, body []byte) {
			resp := &Response{}
			a.NotError(json.Unmarshal(body, resp)).
				NotEmpty(resp.Token).
				Equal(3, resp.Expire)

			// 正常访问
			ts.Get("/info").
				Header(header.Authorization, auth.BearerToken(resp.Token)).
				Do().
				Status(http.StatusOK).
				StringBody(`"5"`)

			// 可多次访问
			ts.Get("/info").
				Header(header.Authorization, auth.BearerToken(resp.Token)).
				Do().
				Status(http.StatusOK).
				StringBody(`"5"`)

			// 删除令牌
			ts.Delete("/login").
				Header(header.Authorization, auth.BearerToken(resp.Token)).
				Do().
				Status(http.StatusNoContent)

			// 不可再次使用
			ts.Get("/info").
				Header(header.Authorization, auth.BearerToken(resp.Token)).
				Do().
				Status(http.StatusForbidden)
		})
}

func TestTemporary_query(t *testing.T) {
	a := assert.New(t, false)
	s, ts := testserver.New(a)

	temp := New[string](s, time.Second, true, "token", problems.Forbidden, problems.BadRequest)
	a.NotNil(temp)
	s.Routers()

	r := s.Routers().New("default", nil)
	r.Post("/login", func(ctx *web.Context) web.Responser {
		return temp.New(ctx, "5", http.StatusCreated)
	})

	r.Get("/info", func(ctx *web.Context) web.Responser {
		if info, ok := temp.GetInfo(ctx); ok {
			return web.OK(info) // info == /login 中传递的值 "5"
		}
		panic("永远不可能达到此处")
	}, temp)

	defer s.Close(0)

	// 未登录
	ts.Get("/info").
		Do().
		Status(http.StatusForbidden)

	ts.Post("/login").
		Do().
		Status(http.StatusCreated).
		BodyFunc(func(a *assert.Assertion, body []byte) {
			resp := &Response{}
			a.NotError(json.Unmarshal(body, resp)).
				NotEmpty(resp.Token).
				Equal(1, resp.Expire)

			// 非查询参数方式，无法通过验证。
			ts.Get("/info").
				Header(header.Authorization, auth.BearerToken(resp.Token)).
				Do().
				Status(http.StatusForbidden)

			// 正常访问
			ts.Get("/info?token=" + resp.Token).
				Do().
				Status(http.StatusOK).
				StringBody(`"5"`)

			// 再次访问，令牌失效
			ts.Get("/info?token=" + resp.Token).
				Do().
				Status(http.StatusForbidden)
		})
}

func TestTemporary_SecurityScheme(t *testing.T) {
	a := assert.New(t, false)
	s, _ := testserver.New(a)

	temp := New[string](s, time.Second, true, "", problems.Forbidden, problems.BadRequest)
	ss := temp.SecurityScheme("id", web.Phrase("ss"))
	a.Equal(ss.Type, openapi.SecuritySchemeTypeHTTP)

	temp = New[string](s, time.Second, true, "token", problems.Forbidden, problems.BadRequest)
	ss = temp.SecurityScheme("id", web.Phrase("ss"))
	a.Equal(ss.Type, openapi.SecuritySchemeTypeAPIKey).
		Equal(ss.In, openapi.InQuery).
		Equal(ss.Name, temp.QueryName())
}
