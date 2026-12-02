package entity

type Resource string

type Action string

const (
	ActionRead   Action = "read"
	ActionCreate Action = "create"
	ActionUpdate Action = "update"
	ActionDelete Action = "delete"
)

type Access string

const (
	AccessPublic Access = "public"
	AccessOwner  Access = "owner"
)

type Permission struct {
	Resource Resource
	Action   Action
	Access   Access
	OwnerID  string
}

func PermissionFor(resource Resource, action Action) Permission {
	return Permission{Resource: resource, Action: action, Access: policy[resource][action]}
}

func (p Permission) Allows(uid string) bool {
	switch p.Access {
	case AccessPublic:
		return true
	case AccessOwner:
		return uid != "" && uid == p.OwnerID
	default:
		return false
	}
}
