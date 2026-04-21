package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHasPermission(t *testing.T) {
	tests := []struct {
		name        string
		permissions []string
		required    string
		want        bool
	}{
		// ── global wildcard ──────────────────────────────────────────────────
		{
			name:        "global wildcard matches any permission",
			permissions: []string{"*"},
			required:    "orders.refund",
			want:        true,
		},
		{
			name:        "global wildcard matches admin_users.create",
			permissions: []string{"*"},
			required:    "admin_users.create",
			want:        true,
		},
		{
			name:        "global wildcard matches dashboard.view",
			permissions: []string{"*"},
			required:    "dashboard.view",
			want:        true,
		},

		// ── exact match ──────────────────────────────────────────────────────
		{
			name:        "exact match returns true",
			permissions: []string{"reports.view", "orders.view"},
			required:    "reports.view",
			want:        true,
		},
		{
			name:        "exact match is case-sensitive",
			permissions: []string{"Reports.View"},
			required:    "reports.view",
			want:        false,
		},
		{
			name:        "exact match does not grant broader permission",
			permissions: []string{"orders.view"},
			required:    "orders.refund",
			want:        false,
		},

		// ── prefix wildcard ──────────────────────────────────────────────────
		{
			name:        "orders.* matches orders.view",
			permissions: []string{"orders.*"},
			required:    "orders.view",
			want:        true,
		},
		{
			name:        "orders.* matches orders.refund",
			permissions: []string{"orders.*"},
			required:    "orders.refund",
			want:        true,
		},
		{
			name:        "orders.* matches orders.update",
			permissions: []string{"orders.*"},
			required:    "orders.update",
			want:        true,
		},
		{
			name:        "orders.* does not match users.view",
			permissions: []string{"orders.*"},
			required:    "users.view",
			want:        false,
		},
		{
			name:        "reports.* matches reports.financial",
			permissions: []string{"reports.*"},
			required:    "reports.financial",
			want:        true,
		},
		{
			name:        "admin_users.* matches admin_users.view",
			permissions: []string{"admin_users.*"},
			required:    "admin_users.view",
			want:        true,
		},
		{
			name:        "admin_users.* matches admin_users.create",
			permissions: []string{"admin_users.*"},
			required:    "admin_users.create",
			want:        true,
		},

		// ── multiple permissions ─────────────────────────────────────────────
		{
			name:        "first permission matches",
			permissions: []string{"orders.view", "users.*", "reports.view"},
			required:    "orders.view",
			want:        true,
		},
		{
			name:        "middle permission (wildcard) matches",
			permissions: []string{"orders.view", "users.*", "reports.view"},
			required:    "users.ban",
			want:        true,
		},
		{
			name:        "none of the permissions match",
			permissions: []string{"orders.view", "users.view", "reports.view"},
			required:    "vendors.approve",
			want:        false,
		},

		// ── empty / nil permissions ───────────────────────────────────────────
		{
			name:        "empty permissions returns false",
			permissions: []string{},
			required:    "orders.view",
			want:        false,
		},
		{
			name:        "nil permissions returns false",
			permissions: nil,
			required:    "orders.view",
			want:        false,
		},

		// ── role permission matrix from task spec ────────────────────────────
		{
			name:        "moderator vendors.verify granted",
			permissions: []string{"vendors.view", "vendors.verify", "products.view", "products.moderate", "orders.view", "reports.view", "dashboard.view"},
			required:    "vendors.verify",
			want:        true,
		},
		{
			name:        "moderator admin_users.view denied",
			permissions: []string{"vendors.view", "vendors.verify", "products.view", "products.moderate", "orders.view", "reports.view", "dashboard.view"},
			required:    "admin_users.view",
			want:        false,
		},
		{
			name:        "finance reports.* matches reports.financial",
			permissions: []string{"orders.view", "reports.*", "payouts.*", "dashboard.view"},
			required:    "reports.financial",
			want:        true,
		},
		{
			name:        "finance payouts.* matches payouts.process",
			permissions: []string{"orders.view", "reports.*", "payouts.*", "dashboard.view"},
			required:    "payouts.process",
			want:        true,
		},
		{
			name:        "support disputes.* matches disputes.resolve",
			permissions: []string{"users.view", "orders.view", "orders.update", "disputes.*", "reports.view", "dashboard.view"},
			required:    "disputes.resolve",
			want:        true,
		},
		{
			name:        "support cannot view vendors",
			permissions: []string{"users.view", "orders.view", "orders.update", "disputes.*", "reports.view", "dashboard.view"},
			required:    "vendors.view",
			want:        false,
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			role := AdminRole{
				Name:        "test_role",
				Permissions: StringSlice(tc.permissions),
			}
			got := HasPermission(role, tc.required)
			assert.Equal(t, tc.want, got, "HasPermission(%v, %q)", tc.permissions, tc.required)
		})
	}
}
