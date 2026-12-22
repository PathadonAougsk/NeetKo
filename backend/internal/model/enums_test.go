package model

import "testing"

func TestRoleAtLeast(t *testing.T) {
	tests := []struct {
		r, min Role
		want   bool
	}{
		{RoleUser, RoleUser, true},
		{RoleUser, RoleModerator, false},
		{RoleModerator, RoleModerator, true},
		{RoleCommunityManager, RoleModerator, true},
		{RoleOwner, RoleCommunityManager, true},
		{RoleModerator, RoleOwner, false},
		{Role("hacker"), RoleUser, false},
		{RoleOwner, Role("typo"), false},
	}
	for _, tt := range tests {
		if got := tt.r.AtLeast(tt.min); got != tt.want {
			t.Errorf("%q.AtLeast(%q) = %v, want %v", tt.r, tt.min, got, tt.want)
		}
	}
}
