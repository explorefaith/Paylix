package store

import "testing"

// The role table is the whole authorization model for the dashboard, so it is
// asserted directly rather than only through handlers.
func TestRolePermissions(t *testing.T) {
	cases := []struct {
		role          string
		settings      bool
		reviewPayment bool
		read          bool
	}{
		{RoleOwner, true, true, true},
		{RoleAdmin, true, true, true},
		{RoleOperator, false, true, true},
		{RoleViewer, false, false, true},
		{"", false, false, false},
		{"superuser", false, false, false},
	}
	for _, tc := range cases {
		if got := CanManageSettings(tc.role); got != tc.settings {
			t.Errorf("CanManageSettings(%q) = %v, want %v", tc.role, got, tc.settings)
		}
		if got := CanReviewPayments(tc.role); got != tc.reviewPayment {
			t.Errorf("CanReviewPayments(%q) = %v, want %v", tc.role, got, tc.reviewPayment)
		}
		if got := CanRead(tc.role); got != tc.read {
			t.Errorf("CanRead(%q) = %v, want %v", tc.role, got, tc.read)
		}
	}
}

// The owner is stored on the merchant row, so it must never be assignable to a
// member through an invitation.
func TestOwnerIsNotAnInviteableRole(t *testing.T) {
	if ValidMemberRole(RoleOwner) {
		t.Fatal("the owner role must not be inviteable")
	}
	for _, role := range MemberRoles {
		if !ValidMemberRole(role) {
			t.Fatalf("MemberRoles lists %q but ValidMemberRole rejects it", role)
		}
	}
	if ValidMemberRole("") || ValidMemberRole("root") {
		t.Fatal("an unknown role was accepted")
	}
}
