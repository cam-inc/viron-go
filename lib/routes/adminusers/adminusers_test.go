package adminusers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cam-inc/viron-go/lib/constant"
	"github.com/cam-inc/viron-go/lib/domains"
	externalRef0 "github.com/cam-inc/viron-go/lib/routes/components"
	"github.com/stretchr/testify/assert"
)

func TestUpdateVironAdminUser_SuperRole(t *testing.T) {
	if err := domains.NewFile("../../domains/testdata/casbin.conf", "../../domains/testdata/casbin.csv"); err != nil {
		t.Fatal(err)
	}

	update := func(operator *domains.AdminUser, id, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPut, "/viron/adminusers/"+id, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if operator != nil {
			r = r.WithContext(context.WithValue(r.Context(), constant.CTX_KEY_ADMINUSER, operator))
		}
		w := httptest.NewRecorder()
		New().UpdateVironAdminUser(w, r, externalRef0.VironIdPathParam(id))
		return w
	}

	t.Run("super以外は自分にsuperを付けられない", func(t *testing.T) {
		operator := &domains.AdminUser{ID: "alice", RoleIDs: []string{"admin"}}
		w := update(operator, "alice", `{"roleIds":["super"]}`)
		assert.Equal(t, http.StatusForbidden, w.Code)
	})

	t.Run("super以外はsuperを外せない", func(t *testing.T) {
		operator := &domains.AdminUser{ID: "alice", RoleIDs: []string{"admin"}}
		w := update(operator, "dave", `{"roleIds":["viewer"]}`)
		assert.Equal(t, http.StatusForbidden, w.Code)
	})

	t.Run("操作するユーザーが取得できない場合はエラー", func(t *testing.T) {
		w := update(nil, "alice", `{"roleIds":["viewer"]}`)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}
