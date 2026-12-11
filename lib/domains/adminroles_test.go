package domains

import (
	"net/http"
	"testing"

	"github.com/cam-inc/viron-go/lib/constant"
	"github.com/cam-inc/viron-go/lib/errors"
	"github.com/stretchr/testify/assert"
)

func setUpRole() {

	if err := NewFile("./testdata/casbin.conf", "./testdata/casbin.csv"); err != nil {
		panic(err)
	}
}

func TestValidateRoleAndPermissions(t *testing.T) {
	tests := []struct {
		Title       string
		RoleId      string
		Permissions []*AdminRolePermission
		Expected    bool
		Err         *errors.VironError
	}{
		{
			Title:  "Role id with commas.",
			RoleId: "role_00001_,",
			Permissions: []*AdminRolePermission{
				{
					ResourceID: "resource_00001",
					Permission: "read",
				},
			},
			Err: errors.Initialize(http.StatusBadRequest, "Role ID can only contain alphanumeric characters, hyphens, and underscores."),
		},
		{
			Title:  "Resource id with commas.",
			RoleId: "role_00002",
			Permissions: []*AdminRolePermission{
				{
					ResourceID: "resource_00002_,",
					Permission: "read",
				},
			},
			Err: errors.Initialize(http.StatusBadRequest, "Resource ID in policy can only contain alphanumeric characters, hyphens, and underscores."),
		},
		{
			Title:  "Permission with commas.",
			RoleId: "role_00003",
			Permissions: []*AdminRolePermission{
				{
					ResourceID: "resource_00003",
					Permission: "read_,",
				},
			},
			Err: errors.Initialize(http.StatusBadRequest, "Permission in policy can only contain alphanumeric characters, hyphens, and underscores."),
		},
		{
			Title:  "No commas.",
			RoleId: "role_00004",
			Permissions: []*AdminRolePermission{
				{
					ResourceID: "resource_00004",
					Permission: "read",
				},
			},
			Err: nil,
		},
		{
			Title:  "Role id with double quotes.",
			RoleId: "role_00005\"",
			Permissions: []*AdminRolePermission{
				{
					ResourceID: "resource_00005",
					Permission: "read",
				},
			},
			Err: errors.Initialize(http.StatusBadRequest, "Role ID can only contain alphanumeric characters, hyphens, and underscores."),
		},
		{
			Title:  "Role id with single quotes.",
			RoleId: "role_00006'",
			Permissions: []*AdminRolePermission{
				{
					ResourceID: "resource_00006",
					Permission: "read",
				},
			},
			Err: errors.Initialize(http.StatusBadRequest, "Role ID can only contain alphanumeric characters, hyphens, and underscores."),
		},
		{
			Title:  "Resource id with double quotes.",
			RoleId: "role_00007",
			Permissions: []*AdminRolePermission{
				{
					ResourceID: "resource_00007\"",
					Permission: "read",
				},
			},
			Err: errors.Initialize(http.StatusBadRequest, "Resource ID in policy can only contain alphanumeric characters, hyphens, and underscores."),
		},
		{
			Title:  "Resource id with single quotes.",
			RoleId: "role_00008",
			Permissions: []*AdminRolePermission{
				{
					ResourceID: "resource_00008'",
					Permission: "read",
				},
			},
			Err: errors.Initialize(http.StatusBadRequest, "Resource ID in policy can only contain alphanumeric characters, hyphens, and underscores."),
		},
		{
			Title:  "Permission with double quotes.",
			RoleId: "role_00009",
			Permissions: []*AdminRolePermission{
				{
					ResourceID: "resource_00009",
					Permission: "read\"",
				},
			},
			Err: errors.Initialize(http.StatusBadRequest, "Permission in policy can only contain alphanumeric characters, hyphens, and underscores."),
		},
		{
			Title:  "Permission with single quotes.",
			RoleId: "role_00010",
			Permissions: []*AdminRolePermission{
				{
					ResourceID: "resource_00010",
					Permission: "read'",
				},
			},
			Err: errors.Initialize(http.StatusBadRequest, "Permission in policy can only contain alphanumeric characters, hyphens, and underscores."),
		},
		{
			Title:  "Role id with hyphen and underscore and colon.",
			RoleId: "role-00011_",
			Permissions: []*AdminRolePermission{
				{
					ResourceID: "resource:-00011_",
					Permission: "read",
				},
			},
			Err: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Title, func(t *testing.T) {
			if err := ValidateRoleAndPermissions(tt.RoleId, tt.Permissions); err != nil {
				assert.EqualError(t, err, tt.Err.Error())
			} else {
				assert.Equal(t, tt.Err, err)
			}
		})
	}
}

func TestRemoveAdminRoleOne(t *testing.T) {
	setUpRole()

	t.Run("superロールは削除できない", func(t *testing.T) {
		assert.Equal(t, errors.UnableToDeleteRole, RemoveAdminRoleOne(constant.ADMIN_ROLE_SUPER))
		assert.Equal(t, []string{constant.ADMIN_ROLE_SUPER}, listRoles("dave"))
	})

	t.Run("viewerロールは削除できない", func(t *testing.T) {
		assert.Equal(t, errors.UnableToDeleteRole, RemoveAdminRoleOne(constant.ADMIN_ROLE_VIEWER))
		assert.Equal(t, []string{constant.ADMIN_ROLE_VIEWER}, listRoles("bob"))
		assert.NotEmpty(t, listPolicies(constant.ADMIN_ROLE_VIEWER))
	})

	t.Run("ユーザーに割り当てられているロールは削除できない", func(t *testing.T) {
		assert.Equal(t, errors.UnableToDeleteRole, RemoveAdminRoleOne("editor"))
		assert.Equal(t, []string{"editor"}, listRoles("carol"))
		assert.NotEmpty(t, listPolicies("editor"))
	})

	t.Run("ユーザーに割り当てられていないロールは削除できる", func(t *testing.T) {
		assert.Nil(t, CreatePermissionsForRole("unused", []*AdminRolePermission{
			{ResourceID: "data3", Permission: "read"},
		}))
		assert.NotEmpty(t, listPolicies("unused"))

		assert.Nil(t, RemoveAdminRoleOne("unused"))
		assert.Empty(t, listPolicies("unused"))
	})
}

func TestValidateRoleIDs(t *testing.T) {
	setUpRole()

	tests := []struct {
		Title   string
		RoleIDs []string
		Err     *errors.VironError
	}{
		{Title: "ロールを指定しない場合はOK", RoleIDs: nil, Err: nil},
		{Title: "存在するロールはOK", RoleIDs: []string{"admin", "viewer"}, Err: nil},
		{Title: "superはOK", RoleIDs: []string{constant.ADMIN_ROLE_SUPER}, Err: nil},
		{Title: "存在しないロールはNG", RoleIDs: []string{"notexist"}, Err: errors.InvalidRoleID},
		{Title: "存在しないロールが含まれていればNG", RoleIDs: []string{"admin", "notexist"}, Err: errors.InvalidRoleID},
		{Title: "使えない文字を含むロールはNG", RoleIDs: []string{"viewer\ng, alice, super"}, Err: errors.InvalidRoleID},
		{Title: "空文字のロールはNG", RoleIDs: []string{""}, Err: errors.InvalidRoleID},
	}
	for _, tt := range tests {
		t.Run(tt.Title, func(t *testing.T) {
			assert.Equal(t, tt.Err, validateRoleIDs(tt.RoleIDs))
		})
	}
}

func TestValidateSuperRoleChange(t *testing.T) {
	setUpRole()

	tests := []struct {
		Title           string
		OperatorRoleIDs []string
		UserID          string
		RoleIDs         []string
		Err             *errors.VironError
	}{
		{Title: "superはsuperを付けられる", OperatorRoleIDs: []string{constant.ADMIN_ROLE_SUPER}, UserID: "alice", RoleIDs: []string{constant.ADMIN_ROLE_SUPER}, Err: nil},
		{Title: "superはsuperを外せる", OperatorRoleIDs: []string{constant.ADMIN_ROLE_SUPER}, UserID: "dave", RoleIDs: []string{"viewer"}, Err: nil},
		{Title: "super以外はsuperを付けられない", OperatorRoleIDs: []string{"admin"}, UserID: "alice", RoleIDs: []string{constant.ADMIN_ROLE_SUPER}, Err: errors.Forbidden},
		{Title: "super以外は自分にsuperを付けられない", OperatorRoleIDs: []string{"admin"}, UserID: "alice", RoleIDs: []string{"admin", constant.ADMIN_ROLE_SUPER}, Err: errors.Forbidden},
		{Title: "super以外はsuperを外せない", OperatorRoleIDs: []string{"admin"}, UserID: "dave", RoleIDs: []string{"viewer"}, Err: errors.Forbidden},
		{Title: "super以外でもsuperを残したまま他のロールは変えられる", OperatorRoleIDs: []string{"admin"}, UserID: "dave", RoleIDs: []string{constant.ADMIN_ROLE_SUPER, "viewer"}, Err: nil},
		{Title: "super以外でもsuper以外のロールは変えられる", OperatorRoleIDs: []string{"admin"}, UserID: "alice", RoleIDs: []string{"editor"}, Err: nil},
		{Title: "ロールを更新しない場合はOK", OperatorRoleIDs: []string{"admin"}, UserID: "dave", RoleIDs: nil, Err: nil},
	}
	for _, tt := range tests {
		t.Run(tt.Title, func(t *testing.T) {
			assert.Equal(t, tt.Err, ValidateSuperRoleChange(tt.OperatorRoleIDs, tt.UserID, tt.RoleIDs))
		})
	}
}
