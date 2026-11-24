// SPDX-FileCopyrightText: 2024-2026 caixw
//
// SPDX-License-Identifier: MIT

package rbac_test

import (
	"testing"

	"github.com/issue9/assert/v6"

	"github.com/issue9/webuse/v7/internal/testserver"
	"github.com/issue9/webuse/v7/middlewares/acl/rbac"
	"github.com/issue9/webuse/v7/middlewares/acl/rbac/rbactest"
)

func TestCacheStore(t *testing.T) {
	a := assert.New(t, false)
	s, _ := testserver.New(a)

	rbactest.Test(a, rbac.NewCacheStore[int64](s, "int64_"))
	rbactest.Test(a, rbac.NewCacheStore[string](s, "string_"))
}
