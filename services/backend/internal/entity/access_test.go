package entity

import "testing"

func TestPermission_Allows(t *testing.T) {
	for _, tt := range []struct {
		name       string
		permission Permission
		uid        string
		want       bool
	}{
		{"public admits a stranger", Permission{Access: AccessPublic, OwnerID: "owner"}, "stranger", true},
		{"public admits nobody at all", Permission{Access: AccessPublic, OwnerID: "owner"}, "", true},
		{"private admits its owner", Permission{Access: AccessPrivate, OwnerID: "owner"}, "owner", true},
		{"private refuses a stranger", Permission{Access: AccessPrivate, OwnerID: "owner"}, "stranger", false},
		{"private refuses the anonymous caller", Permission{Access: AccessPrivate}, "", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.permission.Allows(tt.uid); got != tt.want {
				t.Errorf("Allows(%q) = %v, want %v", tt.uid, got, tt.want)
			}
		})
	}
}

func TestPermissionFor_UndeclaredPairsDenyEverybody(t *testing.T) {
	permission := PermissionFor(ResourceNote, Action("archive"))
	permission.OwnerID = "owner"

	if permission.Access != "" {
		t.Fatalf("Access = %q, want an undeclared pair to carry none", permission.Access)
	}
	for _, uid := range []string{"owner", "stranger", ""} {
		if permission.Allows(uid) {
			t.Errorf("Allows(%q) = true, want an undeclared pair to allow nobody", uid)
		}
	}

	if _, declared := policy[Resource("nothing")]; declared {
		t.Error("policy declares a resource that does not exist")
	}
	if PermissionFor(Resource("nothing"), ActionRead).Allows("owner") {
		t.Error("an unknown resource allows somebody, want nobody")
	}
}

func TestPolicyDeclaresValidAccess(t *testing.T) {
	for resource, actions := range policy {
		if len(actions) == 0 {
			t.Errorf("%q declares no actions", resource)
		}
		for action, access := range actions {
			if access != AccessPublic && access != AccessPrivate {
				t.Errorf("%q/%q is %q, which is not a mode", resource, action, access)
			}
		}
	}
}
