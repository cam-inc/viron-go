package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cam-inc/viron-go/lib/constant"
	domainAuth "github.com/cam-inc/viron-go/lib/domains/auth"
	"github.com/cam-inc/viron-go/lib/repositories"
	"github.com/cam-inc/viron-go/lib/repositories/container"
	"github.com/cam-inc/viron-go/lib/repositories/mock"
	"github.com/stretchr/testify/assert"
)

func TestSignout(t *testing.T) {
	if err := domainAuth.SetUpJWT("secret-key", func(r *http.Request) (string, []string, error) {
		return "test-issuer", []string{"test-audience"}, nil
	}, 3600); err != nil {
		t.Fatal(err)
	}

	setUpMock := func(t *testing.T) *int {
		t.Helper()
		created := 0
		if err := container.SetUpMock(map[string]mock.MockFunc{
			"revokedtokens": {
				FindOne: func(ctx context.Context, s string) (repositories.Entity, error) {
					return nil, errors.New("not found")
				},
				CreateOne: func(ctx context.Context, entity repositories.Entity) (repositories.Entity, error) {
					created++
					return entity, nil
				},
			},
		}); err != nil {
			t.Fatal(err)
		}
		return &created
	}

	authCookie := func(res *http.Response) *http.Cookie {
		for _, c := range res.Cookies() {
			if c.Name == constant.COOKIE_KEY_VIRON_AUTHORIZATION {
				return c
			}
		}
		return nil
	}

	cases := []struct {
		name        string
		cookie      func(t *testing.T) string
		wantCreated int
	}{
		{
			name:        "cookieがない",
			cookie:      func(t *testing.T) string { return "" },
			wantCreated: 0,
		},
		{
			name:        "JWTとして不正な値",
			cookie:      func(t *testing.T) string { return constant.AUTH_SCHEME + " not-a-jwt" },
			wantCreated: 0,
		},
		{
			name: "有効なトークン",
			cookie: func(t *testing.T) string {
				token, err := domainAuth.Sign(httptest.NewRequest(http.MethodPost, "/signout", nil), "test-subject")
				if err != nil {
					t.Fatal(err)
				}
				return token
			},
			wantCreated: 1,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			created := setUpMock(t)
			req := httptest.NewRequest(http.MethodPost, "/signout", nil)
			if v := c.cookie(t); v != "" {
				req.AddCookie(&http.Cookie{Name: constant.COOKIE_KEY_VIRON_AUTHORIZATION, Value: v})
			}
			rec := httptest.NewRecorder()

			(&authInstance{}).Signout(rec, req)

			res := rec.Result()
			assert.Equal(t, http.StatusNoContent, res.StatusCode)
			cookie := authCookie(res)
			if assert.NotNil(t, cookie) {
				assert.Equal(t, "", cookie.Value)
				assert.True(t, cookie.MaxAge < 0)
			}
			assert.Equal(t, c.wantCreated, *created)
		})
	}
}
