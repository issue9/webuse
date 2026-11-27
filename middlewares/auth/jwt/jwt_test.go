// SPDX-FileCopyrightText: 2015-2026 caixw
//
// SPDX-License-Identifier: MIT

package jwt

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io/fs"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/issue9/assert/v6"
	"github.com/issue9/mux/v10/header"
	"github.com/issue9/web"
	"github.com/issue9/web/negotiation/codecs"
	"github.com/issue9/web/problems"
	"github.com/issue9/web/startuptest"

	"github.com/issue9/webuse/v7/internal/testserver"
	"github.com/issue9/webuse/v7/middlewares/auth"
	"github.com/issue9/webuse/v7/middlewares/auth/token"
)

var _ auth.Auth[*testClaims] = &JWT[*testClaims]{}

func newJWT(a *assert.Assertion, expired, refresh time.Duration) (*web.Server, startuptest.Startup, *JWT[*testClaims]) {
	s, ts := testserver.New(a)
	a.NotError(s.Cache().Clean())

	m := NewCacheBlocker[*testClaims](web.NewCache("test_", s.Cache()), expired, refresh)
	b := func() *testClaims { return &testClaims{} }
	j := New(m, b, expired, refresh, nil)
	a.NotNil(j)

	return s, ts, j
}

func TestJWT_Middleware(t *testing.T) {
	a := assert.New(t, false)
	fsys := os.DirFS("./testdata")

	s, ts, j := newJWT(a, time.Hour, time.Hour*2)
	j.Add("hmac-secret", jwt.SigningMethodHS256, []byte("secret"), []byte("secret"))
	verifierMiddleware(a, s, ts, j)

	a.PanicString(func() {
		j.AddHMAC("hmac-secret", jwt.SigningMethodHS256, []byte("secret"))
	}, "存在同名的签名方法 hmac-secret")

	a.PanicString(func() {
		j.s.AddHMAC("hmac-secret", jwt.SigningMethodHS256, []byte("secret"))
	}, "存在同名的签名方法 hmac-secret")

	pub, pvt := readFile(a, fsys, "rsa-public.pem", "rsa-private.pem")
	s, ts, j = newJWT(a, time.Hour, time.Hour*2)
	j.Add("rsa", jwt.SigningMethodRS256, pub, pvt)
	verifierMiddleware(a, s, ts, j)
	s, ts, j = newJWT(a, time.Hour, time.Hour*2)
	j.AddRSA("rsa-2", jwt.SigningMethodRS256, pub, pvt)
	verifierMiddleware(a, s, ts, j)

	pub, pvt = readFile(a, fsys, "rsa-public.pem", "rsa-private.pem")
	s, ts, j = newJWT(a, time.Hour, time.Hour*2)
	j.Add("rsa-pss", jwt.SigningMethodPS256, pub, pvt)
	verifierMiddleware(a, s, ts, j)
	s, ts, j = newJWT(a, time.Hour, time.Hour*2)
	j.AddRSAPSS("rsa-pss-2", jwt.SigningMethodPS256, pub, pvt)
	verifierMiddleware(a, s, ts, j)

	pub, pvt = readFile(a, fsys, "ec256-public.pem", "ec256-private.pem")
	s, ts, j = newJWT(a, time.Hour, time.Hour*2)
	j.Add("ecdsa", jwt.SigningMethodES256, pub, pvt)
	verifierMiddleware(a, s, ts, j)
	s, ts, j = newJWT(a, time.Hour, time.Hour*2)
	j.AddECDSA("ecdsa-2", jwt.SigningMethodES256, pub, pvt)
	verifierMiddleware(a, s, ts, j)

	pub, pvt = readFile(a, fsys, "ed25519-public.pem", "ed25519-private.pem")
	s, ts, j = newJWT(a, time.Hour, time.Hour*2)
	j.Add("ed25519", jwt.SigningMethodEdDSA, pub, pvt)
	verifierMiddleware(a, s, ts, j)
	s, ts, j = newJWT(a, time.Hour, time.Hour*2)
	j.AddEd25519("ed25519-2", jwt.SigningMethodEdDSA, pub, pvt)
	verifierMiddleware(a, s, ts, j)

	// 一次性加载多个
	s, ts, j = newJWT(a, time.Hour, time.Hour*2)
	j.AddFromFS("ed25519", jwt.SigningMethodEdDSA, fsys, "ed25519-public.pem", "ed25519-private.pem")
	j.AddFromFS("ecdsa", jwt.SigningMethodES256, fsys, "ec256-public.pem", "ec256-private.pem")
	j.AddFromFS("rsa-pss", jwt.SigningMethodPS256, fsys, "rsa-public.pem", "rsa-private.pem")
	j.AddFromFS("rsa", jwt.SigningMethodRS256, fsys, "rsa-public.pem", "rsa-private.pem")
	verifierMiddleware(a, s, ts, j)
}

func TestJWT_nilBlocker(t *testing.T) {
	a := assert.New(t, false)
	s, ts := testserver.New(a)

	j := New[*testClaims](nil, func() *testClaims { return &testClaims{} }, time.Hour, 2*time.Hour, nil)
	j.AddHMAC("hmac", jwt.SigningMethodHS256, []byte("secret"))

	r := s.Routers().New("default", nil)
	r.Post("/login", func(ctx *web.Context) web.Responser {
		return j.Render(ctx, http.StatusCreated, &testClaims{ID: 1, Created: ctx.Begin()})
	})
	r.Get("/info", func(ctx *web.Context) web.Responser {
		claims, found := j.GetInfo(ctx)
		if !found {
			return ctx.Problem(problems.Unauthorized)
		}
		return web.OK(claims.ID)
	}, j)
	r.Delete("/logout", func(ctx *web.Context) web.Responser {
		if err := j.Logout(ctx); err != nil {
			return ctx.Log(err, problems.InternalServerError)
		}
		return web.NoContent()
	}, j)

	defer s.Close(0)

	var tokens token.Response
	ts.Post("/login").
		Do().
		Status(http.StatusCreated).
		BodyFunc(func(a *assert.Assertion, body []byte) {
			a.NotError(json.Unmarshal(body, &tokens)).
				NotEmpty(tokens.AccessToken).
				NotEmpty(tokens.RefreshToken)
		})

	ts.Get("/info").
		Header(header.Authorization, auth.BearerToken(tokens.AccessToken)).
		Do().
		Status(http.StatusOK)

	ts.Delete("/logout").
		Header(header.Authorization, auth.BearerToken(tokens.AccessToken)).
		Do().
		Status(http.StatusNoContent)

	// With a nil blocker, logout is a no-op as documented.
	ts.Get("/info").
		Header(header.Authorization, auth.BearerToken(tokens.AccessToken)).
		Do().
		Status(http.StatusOK)

	// Refresh tokens are not revoked when blocking is disabled.
	for range 2 {
		ts.Get("/info").
			Header(header.Authorization, auth.BearerToken(tokens.RefreshToken)).
			Do().
			Status(http.StatusOK)
	}

	ts.Delete("/logout").
		Header(header.Authorization, auth.BearerToken(tokens.RefreshToken)).
		Do().
		Status(http.StatusNoContent)
}

func readFile(a *assert.Assertion, fsys fs.FS, public, private string) ([]byte, []byte) {
	pub, err := fs.ReadFile(fsys, public)
	a.NotError(err).NotEmpty(pub)

	pvt, err := fs.ReadFile(fsys, private)
	a.NotError(err).NotEmpty(pvt)

	return pub, pvt
}

func verifierMiddleware(a *assert.Assertion, s *web.Server, ts startuptest.Startup, j *JWT[*testClaims]) {
	a.TB().Helper()

	const id = 1

	r := s.Routers().New("def", nil)
	r.Post("/login", func(ctx *web.Context) web.Responser {
		return j.Render(ctx, http.StatusCreated, &testClaims{
			ID:      id,
			Created: time.Now(),
		})
	})

	r.Post("/refresh", func(ctx *web.Context) web.Responser {
		a.TB().Helper()

		if claims, ok := j.GetInfo(ctx); ok && claims.BaseToken() != "" {
			return j.Render(ctx, http.StatusCreated, &testClaims{ID: claims.ID, Created: ctx.Begin()})
		}
		return ctx.Problem(problems.Unauthorized)
	}, j)

	r.Get("/info", func(ctx *web.Context) web.Responser {
		a.TB().Helper()

		val, found := j.GetInfo(ctx)
		if !found {
			return web.Status(http.StatusNotFound)
		}

		if val.ID != id {
			return web.Status(http.StatusUnauthorized)
		}

		return web.OK(nil)
	}, j)

	r.Delete("/login", func(ctx *web.Context) web.Responser {
		a.TB().Helper()
		if err := j.Logout(ctx); err != nil {
			return ctx.Log(err, problems.InternalServerError)
		}
		return web.NoContent()
	}, j)

	defer s.Close(0)

	ts.Post("/login").
		Do().
		Status(http.StatusCreated).BodyFunc(func(a *assert.Assertion, body []byte) {
		//a.TB().Helper()

		resp := &token.Response{}
		a.NotError(codecs.NewJSON().Unmarshal(bytes.NewBuffer(body), resp))
		a.NotEmpty(resp).
			NotEmpty(resp.AccessToken).
			NotEmpty(resp.RefreshToken)

		ts.Get("/info").
			Header(header.Authorization, auth.BearerToken(resp.AccessToken)).
			Do().
			Status(http.StatusOK)

		resp2 := &token.Response{}
		ts.Post("/refresh").
			Header(header.Authorization, auth.BearerToken(resp.RefreshToken)).
			Do().
			Status(http.StatusCreated).
			BodyFunc(func(a *assert.Assertion, body []byte) {
				a.NotError(codecs.NewJSON().Unmarshal(bytes.NewBuffer(body), resp2)).
					NotEmpty(resp2).
					NotEmpty(resp2.AccessToken).
					NotEmpty(resp2.RefreshToken)
			})

		a.True(j.v.blocker.TokenIsBlocked(resp.AccessToken)).
			True(j.v.blocker.TokenIsBlocked(resp.RefreshToken)).
			False(j.v.blocker.TokenIsBlocked(resp2.AccessToken)).
			False(j.v.blocker.TokenIsBlocked(resp2.RefreshToken))

		// 旧令牌已经无法访问
		ts.Get("/info").
			Header(header.Authorization, auth.BearerToken(resp.AccessToken)).
			Do().
			Status(http.StatusUnauthorized)

		// 新令牌可以访问
		ts.Get("/info").
			Header(header.Authorization, auth.BearerToken(resp2.AccessToken)).
			Do().
			Status(http.StatusOK)

		ts.Delete("/login").
			Header(header.Authorization, auth.BearerToken(resp2.AccessToken)).
			Do().
			Status(http.StatusNoContent)

		// token 已经在 delete /login 中被弃用
		ts.Get("/info").
			Header(header.Authorization, auth.BearerToken(resp2.AccessToken)).
			Do().
			Status(http.StatusUnauthorized)
	})
}

func TestVerifier_client(t *testing.T) {
	a := assert.New(t, false)
	s, ts, j := newJWT(a, time.Hour, 2*time.Hour)
	j.AddRSAFromFS("rsa", jwt.SigningMethodRS256, os.DirFS("./testdata"), "rsa-public.pem", "rsa-private.pem")

	claims := &testClaims{
		ID: 1,
	}

	r := s.Routers().New("def", nil)
	r.Post("/login", func(ctx *web.Context) web.Responser {
		return j.Render(ctx, http.StatusCreated, claims)
	})

	r.Get("/info", func(ctx *web.Context) web.Responser {
		val, found := j.GetInfo(ctx)
		if !found {
			return web.Status(http.StatusNotFound)
		}

		if val.ID != claims.ID {
			return web.Status(http.StatusUnauthorized)
		}

		return web.OK(nil)
	}, j)

	defer s.Close(0)

	ts.Post("/login").
		Do().
		Status(http.StatusCreated).BodyFunc(func(a *assert.Assertion, body []byte) {
		m := &token.Response{}
		a.NotError(json.Unmarshal(body, &m))
		a.NotEmpty(m).
			NotEmpty(m.AccessToken).
			NotEmpty(m.RefreshToken)

		token, parts, err := jwt.NewParser().ParseUnverified(m.AccessToken, &jwt.RegisteredClaims{})
		a.NotError(err).Equal(3, len(parts)).NotNil(token)
		headers := decodeHeader(a, parts[0])
		a.Equal(headers["alg"], "none").NotEmpty(headers["kid"])

		// 改变 alg，影响
		headers["alg"] = "ES256"
		parts[0] = encodeHeader(a, headers)
		ts.Get("/info").
			Header(header.Authorization, auth.BearerToken(strings.Join(parts, "."))).
			Do().
			Status(http.StatusUnauthorized)

		// 改变 kid(kid 存在)，影响
		j.AddECDSAFromFS("ecdsa", jwt.SigningMethodES256, os.DirFS("./testdata"), "ec256-public.pem", "ec256-private.pem")
		headers["kid"] = "ecdsa"
		headers["alg"] = "none"
		parts[0] = encodeHeader(a, headers)
		ts.Get("/info").
			Header(header.Authorization, auth.BearerToken(strings.Join(parts, "."))).
			Do().
			Status(http.StatusUnauthorized)

		// 改变 kid(kid 不存在)，影响
		headers["kid"] = "not-exists"
		headers["alg"] = "none"
		parts[0] = encodeHeader(a, headers)
		ts.Get("/info").
			Header(header.Authorization, auth.BearerToken(strings.Join(parts, "."))).
			Do().
			Status(http.StatusUnauthorized)
	})

	s.Close(0)
}

func encodeHeader(a *assert.Assertion, header map[string]any) string {
	a.TB().Helper()

	data, err := json.Marshal(header)
	a.NotError(err).NotNil(data)

	return base64.RawURLEncoding.EncodeToString(data)
}

func decodeHeader(a *assert.Assertion, seg string) map[string]any {
	a.TB().Helper()

	data, err := base64.RawURLEncoding.DecodeString(seg)
	a.NotError(err).NotNil(data)

	header := make(map[string]any, 3)
	err = json.Unmarshal(data, &header)
	a.NotError(err)

	return header
}
