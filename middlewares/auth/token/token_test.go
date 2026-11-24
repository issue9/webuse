// SPDX-FileCopyrightText: 2024-2026 caixw
//
// SPDX-License-Identifier: MIT

package token

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/issue9/assert/v6"
	"github.com/issue9/mux/v10/header"
	"github.com/issue9/web"
	"github.com/issue9/web/problems"

	"github.com/issue9/webuse/v7/internal/testserver"
	"github.com/issue9/webuse/v7/middlewares/auth"
)

type v struct {
	ID string
}

var _ UserData = v{}

func (v v) GetUID() string { return v.ID }

var _ auth.Auth[v] = &Token[v]{}

func TestToken(t *testing.T) {
	a := assert.New(t, false)
	s, ts := testserver.New(a)

	token := New(s, NewCacheStore[v](s.Cache()), time.Second, 2*time.Second, problems.BadRequest, nil)
	a.NotNil(token)
	s.Routers()

	r := s.Routers().New("default", nil)
	r.Post("/login", func(ctx *web.Context) web.Responser {
		return token.New(ctx, v{ID: "5"}, http.StatusCreated)
	})

	r.Get("/info", func(ctx *web.Context) web.Responser {
		if info, ok := token.GetInfo(ctx); ok {
			return web.OK(info) // info == /login 中传递的值 v{ID:"5"}
		}
		panic("永远不可能达到此处")
	}, token)

	r.Post("/refresh", func(ctx *web.Context) web.Responser {
		return token.Refresh(ctx, http.StatusOK)
	}, token)

	defer s.Close(0)

	// 未登录
	ts.Get("/info").
		Do().
		Status(http.StatusUnauthorized)

	ts.Post("/login").
		Do().
		Status(http.StatusCreated).
		BodyFunc(func(a *assert.Assertion, body []byte) {
			resp := &Response{}
			a.NotError(json.Unmarshal(body, resp)).
				NotEmpty(resp.AccessToken).
				NotEmpty(resp.RefreshToken).
				Equal(1, resp.AccessExp).
				Equal(2, resp.RefreshExp)

			// 正常访问
			ts.Get("/info").
				Header(header.Authorization, auth.BearerToken(resp.AccessToken)).
				Do().
				Status(http.StatusOK).
				StringBody(`{"ID":"5"}`)

			// 刷新令牌
			ts.Post("/refresh").
				Header(header.Authorization, auth.BearerToken(resp.RefreshToken)).
				Do().
				Status(http.StatusOK).
				BodyFunc(func(a *assert.Assertion, body []byte) {
					resp2 := &Response{}
					a.NotError(json.Unmarshal(body, resp2)).
						NotEmpty(resp2.AccessToken).
						NotEmpty(resp2.RefreshToken).
						Equal(1, resp2.AccessExp).
						Equal(2, resp2.RefreshExp)

					// 旧的访问令牌已经不能访问
					ts.Get("/info").
						Header(header.Authorization, auth.BearerToken(resp.AccessToken)).
						Do().
						Status(http.StatusUnauthorized) // token 在 /refresh 中已经被删除

					// 旧的刷新令牌已经不能访问
					ts.Post("/refresh").
						Header(header.Authorization, auth.BearerToken(resp.RefreshToken)).
						Do().
						Status(http.StatusUnauthorized)

					// 采用新的令牌访问

					ts.Get("/info").
						Header(header.Authorization, auth.BearerToken(resp2.AccessToken)).
						Do().
						Status(http.StatusOK)

					ts.Post("/refresh").
						Header(header.Authorization, auth.BearerToken(resp2.RefreshToken)).
						Do().
						Status(http.StatusOK).
						BodyFunc(func(a *assert.Assertion, body []byte) {
							resp3 := &Response{}
							a.NotError(json.Unmarshal(body, resp3))

							// 删除了该用户的登录信息

							ts.Get("/info").
								Header(header.Authorization, auth.BearerToken(resp3.AccessToken)).
								Do().
								Status(http.StatusOK)

							token.Delete(v{ID: "5"})
							ts.Get("/info").
								Header(header.Authorization, auth.BearerToken(resp3.AccessToken)).
								Do().
								Status(http.StatusUnauthorized)
						})

				})
		})
}
