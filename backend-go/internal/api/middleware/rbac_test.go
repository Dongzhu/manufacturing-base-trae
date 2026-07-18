package middleware

import (
	"testing"
)

func TestHasPermission_AdminRole(t *testing.T) {
	perms := []string{"system:admin"}
	result := hasPermission(perms, "any:permission")
	if !result {
		t.Error("hasPermission should return true for system:admin permission")
	}
}

func TestHasPermission_HasExactPermission(t *testing.T) {
	perms := []string{"purchase:read", "purchase:write"}
	result := hasPermission(perms, "purchase:read")
	if !result {
		t.Error("hasPermission should return true when permission exists")
	}
}

func TestHasPermission_NoPermission(t *testing.T) {
	perms := []string{"purchase:read"}
	result := hasPermission(perms, "purchase:write")
	if result {
		t.Error("hasPermission should return false when permission doesn't exist")
	}
}

func TestHasPermission_EmptyPermissions(t *testing.T) {
	perms := []string{}
	result := hasPermission(perms, "purchase:read")
	if result {
		t.Error("hasPermission should return false for empty permissions")
	}
}

func TestHasPermission_NilPermissions(t *testing.T) {
	var perms []string
	result := hasPermission(perms, "purchase:read")
	if result {
		t.Error("hasPermission should return false for nil permissions")
	}
}

func TestHasPermission_ManagePermission(t *testing.T) {
	perms := []string{"purchase:manage"}
	cases := []struct {
		name     string
		required string
		want     bool
	}{
		{"manage matches read", "purchase:read", true},
		{"manage matches write", "purchase:write", true},
		{"manage matches approve", "purchase:approve", true},
		{"manage doesn't match other", "production:read", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := hasPermission(perms, tc.required)
			if result != tc.want {
				t.Errorf("hasPermission(%v, %q) = %v, want %v", perms, tc.required, result, tc.want)
			}
		})
	}
}

func TestIsAdminRole_Admin(t *testing.T) {
	roles := []string{"admin"}
	if !isAdminRole(roles) {
		t.Error("isAdminRole should return true for admin")
	}
}

func TestIsAdminRole_SuperAdmin(t *testing.T) {
	roles := []string{"super_admin"}
	if !isAdminRole(roles) {
		t.Error("isAdminRole should return true for super_admin")
	}
}

func TestIsAdminRole_CaseInsensitive(t *testing.T) {
	cases := []string{"Admin", "ADMIN", "Super_Admin", "SUPER_ADMIN"}
	for _, role := range cases {
		t.Run(role, func(t *testing.T) {
			if !isAdminRole([]string{role}) {
				t.Errorf("isAdminRole should return true for %q", role)
			}
		})
	}
}

func TestIsAdminRole_User(t *testing.T) {
	roles := []string{"user"}
	if isAdminRole(roles) {
		t.Error("isAdminRole should return false for user")
	}
}

func TestIsAdminRole_Empty(t *testing.T) {
	roles := []string{}
	if isAdminRole(roles) {
		t.Error("isAdminRole should return false for empty roles")
	}
}

func TestIsAdminRole_Nil(t *testing.T) {
	var roles []string
	if isAdminRole(roles) {
		t.Error("isAdminRole should return false for nil roles")
	}
}

func TestIsAdminRole_Mixed(t *testing.T) {
	roles := []string{"user", "admin", "manager"}
	if !isAdminRole(roles) {
		t.Error("isAdminRole should return true when admin is in roles")
	}
}

func TestToManagePerm_Read(t *testing.T) {
	result := toManagePerm("purchase:read")
	if result != "purchase:manage" {
		t.Errorf("toManagePerm(%q) = %q, want %q", "purchase:read", result, "purchase:manage")
	}
}

func TestToManagePerm_Write(t *testing.T) {
	result := toManagePerm("purchase:write")
	if result != "purchase:manage" {
		t.Errorf("toManagePerm(%q) = %q, want %q", "purchase:write", result, "purchase:manage")
	}
}

func TestToManagePerm_Approve(t *testing.T) {
	result := toManagePerm("purchase:approve")
	if result != "purchase:manage" {
		t.Errorf("toManagePerm(%q) = %q, want %q", "purchase:approve", result, "purchase:manage")
	}
}

func TestToManagePerm_Invalid(t *testing.T) {
	cases := []string{"purchase", "manage", "admin", ""}
	for _, input := range cases {
		t.Run(input, func(t *testing.T) {
			result := toManagePerm(input)
			if result != "" {
				t.Errorf("toManagePerm(%q) = %q, want empty string", input, result)
			}
		})
	}
}

func TestCheckWorkflowPermission_ApproveAction(t *testing.T) {
	mp := ModulePerm{Read: "purchase:read", Write: "purchase:write", Approve: "purchase:approve"}
	
	cases := []struct {
		name     string
		perms    []string
		action   string
		want     bool
	}{
		{"has approve", []string{"purchase:approve"}, "approve", true},
		{"has write but needs approve", []string{"purchase:write"}, "approve", false},
		{"has admin", []string{"system:admin"}, "approve", true},
		{"has manage", []string{"purchase:manage"}, "approve", true},
		{"reject needs approve", []string{"purchase:write"}, "reject", false},
		{"reject has approve", []string{"purchase:approve"}, "reject", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := checkWorkflowPermission(tc.perms, mp, tc.action)
			if result != tc.want {
				t.Errorf("checkWorkflowPermission(%v, %v, %q) = %v, want %v", tc.perms, mp, tc.action, result, tc.want)
			}
		})
	}
}

func TestCheckWorkflowPermission_WriteAction(t *testing.T) {
	mp := ModulePerm{Read: "purchase:read", Write: "purchase:write", Approve: "purchase:approve"}
	
	cases := []struct {
		name     string
		perms    []string
		action   string
		want     bool
	}{
		{"has write", []string{"purchase:write"}, "submit", true},
		{"has approve", []string{"purchase:approve"}, "submit", true},
		{"has read only", []string{"purchase:read"}, "submit", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := checkWorkflowPermission(tc.perms, mp, tc.action)
			if result != tc.want {
				t.Errorf("checkWorkflowPermission(%v, %v, %q) = %v, want %v", tc.perms, mp, tc.action, result, tc.want)
			}
		})
	}
}

func TestCheckWorkflowPermission_NoApprove(t *testing.T) {
	mp := ModulePerm{Read: "purchase:read", Write: "purchase:write"}
	
	result := checkWorkflowPermission([]string{"purchase:write"}, mp, "approve")
	if !result {
		t.Error("checkWorkflowPermission should return true when module has no approve permission but user has write permission")
	}
	
	result = checkWorkflowPermission([]string{}, mp, "approve")
	if result {
		t.Error("checkWorkflowPermission should return false when module has no approve permission and user has no permissions")
	}
	
	result = checkWorkflowPermission([]string{"purchase:read"}, mp, "approve")
	if result {
		t.Error("checkWorkflowPermission should return false when module has no approve permission and user only has read permission")
	}
}

func TestModuleWritePerm_HasWrite(t *testing.T) {
	mp := ModulePerm{Read: "purchase:read", Write: "purchase:write"}
	result := moduleWritePerm(mp)
	if result != "purchase:write" {
		t.Errorf("moduleWritePerm(%v) = %q, want %q", mp, result, "purchase:write")
	}
}

func TestModuleWritePerm_NoWrite(t *testing.T) {
	mp := ModulePerm{Read: "purchase:read"}
	result := moduleWritePerm(mp)
	if result != "purchase:read" {
		t.Errorf("moduleWritePerm(%v) = %q, want %q", mp, result, "purchase:read")
	}
}

func TestModulePermissions_Defined(t *testing.T) {
	modules := []string{"purchase", "production", "quality", "warehouse", "field", "logistics", "finance", "projects", "templates"}
	
	for _, module := range modules {
		t.Run(module, func(t *testing.T) {
			mp, ok := ModulePermissions[module]
			if !ok {
				t.Errorf("ModulePermissions[%q] not found", module)
			}
			if mp.Read == "" {
				t.Errorf("ModulePermissions[%q].Read is empty", module)
			}
		})
	}
}

func TestStrictApproveActions(t *testing.T) {
	cases := []struct {
		action string
		want   bool
	}{
		{"approve", true},
		{"reject", true},
		{"submit", false},
		{"cancel", false},
		{"APPROVE", false},
		{"Reject", false},
	}

	for _, tc := range cases {
		t.Run(tc.action, func(t *testing.T) {
			result := strictApproveActions[tc.action]
			if result != tc.want {
				t.Errorf("strictApproveActions[%q] = %v, want %v", tc.action, result, tc.want)
			}
		})
	}
}