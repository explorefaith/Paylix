package store

// Workspace roles. The merchant row itself is the owner, so "owner" never
// appears on a member row and is not inviteable.
const (
	RoleOwner    = "owner"
	RoleAdmin    = "admin"
	RoleOperator = "operator"
	RoleViewer   = "viewer"
)

// MemberRoles is every role an invitation or a member row may hold.
var MemberRoles = []string{RoleAdmin, RoleOperator, RoleViewer}

// ValidMemberRole reports whether role may be given to a member.
func ValidMemberRole(role string) bool {
	switch role {
	case RoleAdmin, RoleOperator, RoleViewer:
		return true
	}
	return false
}

// CanManageSettings covers the merchant profile, API keys, the webhook and the
// team itself.
func CanManageSettings(role string) bool {
	return role == RoleOwner || role == RoleAdmin
}

// CanReviewPayments covers approving or rejecting an order, resolving a fraud
// event and lifting a restricted identifier.
func CanReviewPayments(role string) bool {
	return role == RoleOwner || role == RoleAdmin || role == RoleOperator
}

// CanRead is true for every role. It exists so that "any signed-in role" is
// stated explicitly instead of being implied by the absence of a check.
func CanRead(role string) bool {
	switch role {
	case RoleOwner, RoleAdmin, RoleOperator, RoleViewer:
		return true
	}
	return false
}
