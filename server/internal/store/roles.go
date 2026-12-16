package store



const (
	RoleOwner    = "owner"
	RoleAdmin    = "admin"
	RoleOperator = "operator"
	RoleViewer   = "viewer"
)


var MemberRoles = []string{RoleAdmin, RoleOperator, RoleViewer}


func ValidMemberRole(role string) bool {
	switch role {
	case RoleAdmin, RoleOperator, RoleViewer:
		return true
	}
	return false
}



func CanManageSettings(role string) bool {
	return role == RoleOwner || role == RoleAdmin
}



func CanReviewPayments(role string) bool {
	return role == RoleOwner || role == RoleAdmin || role == RoleOperator
}



func CanRead(role string) bool {
	switch role {
	case RoleOwner, RoleAdmin, RoleOperator, RoleViewer:
		return true
	}
	return false
}
