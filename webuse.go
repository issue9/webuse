// SPDX-FileCopyrightText: 2015-2026 caixw
//
// SPDX-License-Identifier: MIT

//go:generate gomsgs extract -l=und -m -f=yaml ./
//go:generate gomsgs update -src=./locales/und.yaml -dest=./locales/zh.yaml

// Package webuse 适用 [web] 的中间件、插件和一些常用的路由函数
//
// [web]: https://github.com/issue9/web
package webuse
