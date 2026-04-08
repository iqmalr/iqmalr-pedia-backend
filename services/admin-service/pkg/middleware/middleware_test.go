package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// -----------------------------------------------------------------------
// Helper: build a gin engine with a middleware under test followed by a
// sentinel handler that marks the request as "reached".
// -----------------------------------------------------------------------

func engineWithMiddleware(mw gin.HandlerFunc) (*gin.Engine, *bool) {
	reached := false
	r := gin.New()
	r.GET("/test", mw, func(c *gin.Context) {
		reached = true
		c.Status(http.StatusOK)
	})
	return r, &reached
}

func serveTest(r *gin.Engine) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// -----------------------------------------------------------------------
// RequireRole
// -----------------------------------------------------------------------

func TestRequireRole_MatchingRole_Passes(t *testing.T) {
	r, reached := engineWithMiddleware(func(c *gin.Context) {
		c.Set(CtxAdminRole, "super_admin")
		c.Next()
	})
	// Add the RequireRole middleware AFTER the context injector.
	r.GET("/role-test", func(c *gin.Context) {
		c.Set(CtxAdminRole, "super_admin")
		c.Next()
	}, RequireRole("super_admin"), func(c *gin.Context) {
		*reached = true
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/role-test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.True(t, *reached)
}

func TestRequireRole_WrongRole_Returns403(t *testing.T) {
	r := gin.New()
	r.GET("/role-test", func(c *gin.Context) {
		c.Set(CtxAdminRole, "moderator") // not super_admin
		c.Next()
	}, RequireRole("super_admin"), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/role-test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.Contains(t, w.Body.String(), "FORBIDDEN")
	assert.Contains(t, w.Body.String(), "super_admin")
}

func TestRequireRole_MissingRoleInContext_Returns403(t *testing.T) {
	r := gin.New()
	// No CtxAdminRole set in context.
	r.GET("/role-test", RequireRole("super_admin"), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/role-test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestRequireRole_AllBuiltinRoles(t *testing.T) {
	roles := []string{"admin", "moderator", "finance", "support"}
	for _, role := range roles {
		role := role
		t.Run(role+"_not_super_admin", func(t *testing.T) {
			r := gin.New()
			r.GET("/test", func(c *gin.Context) {
				c.Set(CtxAdminRole, role)
				c.Next()
			}, RequireRole("super_admin"), func(c *gin.Context) {
				c.Status(http.StatusOK)
			})

			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			assert.Equal(t, http.StatusForbidden, w.Code, "role %q must be denied super_admin endpoints", role)
		})
	}
}

// -----------------------------------------------------------------------
// RequirePermission
// -----------------------------------------------------------------------

func requirePermissionRouter(permissions []string, requiredPerm string) *gin.Engine {
	r := gin.New()
	r.GET("/perm-test", func(c *gin.Context) {
		c.Set(CtxAdminPermissions, permissions)
		c.Next()
	}, RequirePermission(requiredPerm), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	return r
}

func TestRequirePermission_GlobalWildcard_Passes(t *testing.T) {
	r := requirePermissionRouter([]string{"*"}, "admin_users.create")

	req := httptest.NewRequest(http.MethodGet, "/perm-test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRequirePermission_ExactMatch_Passes(t *testing.T) {
	r := requirePermissionRouter([]string{"admin_users.view", "reports.view"}, "admin_users.view")

	req := httptest.NewRequest(http.MethodGet, "/perm-test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRequirePermission_PrefixWildcard_Passes(t *testing.T) {
	r := requirePermissionRouter([]string{"admin_users.*"}, "admin_users.update")

	req := httptest.NewRequest(http.MethodGet, "/perm-test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRequirePermission_NoMatchingPermission_Returns403(t *testing.T) {
	r := requirePermissionRouter([]string{"reports.view", "dashboard.view"}, "admin_users.create")

	req := httptest.NewRequest(http.MethodGet, "/perm-test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.Contains(t, w.Body.String(), "FORBIDDEN")
	assert.Contains(t, w.Body.String(), "admin_users.create")
}

func TestRequirePermission_EmptyPermissions_Returns403(t *testing.T) {
	r := requirePermissionRouter([]string{}, "orders.view")

	req := httptest.NewRequest(http.MethodGet, "/perm-test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestRequirePermission_MissingPermissionsInContext_Returns403(t *testing.T) {
	r := gin.New()
	// CtxAdminPermissions not set.
	r.GET("/perm-test", RequirePermission("orders.view"), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/perm-test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestRequirePermission_WrongTypeInContext_Returns403(t *testing.T) {
	r := gin.New()
	r.GET("/perm-test", func(c *gin.Context) {
		// Store string instead of []string — wrong type.
		c.Set(CtxAdminPermissions, "orders.view")
		c.Next()
	}, RequirePermission("orders.view"), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/perm-test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

// -----------------------------------------------------------------------
// hasPermission (package-internal function) — table-driven
// -----------------------------------------------------------------------

func TestHasPermission_Middleware(t *testing.T) {
	tests := []struct {
		name        string
		permissions []string
		required    string
		want        bool
	}{
		{"wildcard matches everything", []string{"*"}, "admin_users.view", true},
		{"exact match", []string{"admin_users.view"}, "admin_users.view", true},
		{"prefix wildcard", []string{"admin_users.*"}, "admin_users.update", true},
		{"prefix wildcard no match", []string{"admin_users.*"}, "orders.view", false},
		{"no permissions", []string{}, "orders.view", false},
		{"nil permissions", nil, "orders.view", false},
		{"unrelated permission", []string{"reports.view"}, "admin_users.create", false},
		// Role permission matrix spot-checks
		{"super_admin wildcard grants admin_users.create", []string{"*"}, "admin_users.create", true},
		{"admin users.* grants users.ban", []string{"users.*", "vendors.*"}, "users.ban", true},
		{"moderator cannot create admin users", []string{"vendors.view", "vendors.verify", "products.view", "products.moderate", "orders.view", "reports.view", "dashboard.view"}, "admin_users.create", false},
		{"finance reports.* grants reports.financial", []string{"orders.view", "reports.*", "payouts.*", "dashboard.view"}, "reports.financial", true},
		{"support disputes.* grants disputes.resolve", []string{"disputes.*"}, "disputes.resolve", true},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			got := hasPermission(tc.permissions, tc.required)
			assert.Equal(t, tc.want, got)
		})
	}
}

// -----------------------------------------------------------------------
// Permission gate combination: RequireRole + RequirePermission both pass
// -----------------------------------------------------------------------

func TestRequireRoleAndPermission_SuperAdmin_BothPass(t *testing.T) {
	reached := false
	r := gin.New()
	r.GET("/combined", func(c *gin.Context) {
		c.Set(CtxAdminRole, "super_admin")
		c.Set(CtxAdminPermissions, []string{"*"})
		c.Next()
	}, RequireRole("super_admin"), RequirePermission("admin_users.view"), func(c *gin.Context) {
		reached = true
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/combined", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	assert.True(t, reached)
}

func TestRequireRoleAndPermission_RoleFails_PermNotReached(t *testing.T) {
	r := gin.New()
	r.GET("/combined", func(c *gin.Context) {
		c.Set(CtxAdminRole, "admin") // not super_admin
		c.Set(CtxAdminPermissions, []string{"*"})
		c.Next()
	}, RequireRole("super_admin"), RequirePermission("admin_users.view"), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/combined", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}
