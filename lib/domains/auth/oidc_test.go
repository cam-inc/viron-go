package auth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/cam-inc/viron-go/lib/configs"
	"github.com/cam-inc/viron-go/lib/constant"
	"github.com/cam-inc/viron-go/lib/domains"
	pkgErrors "github.com/cam-inc/viron-go/lib/errors"
	"github.com/cam-inc/viron-go/lib/logging"
	"github.com/cam-inc/viron-go/lib/repositories"
	"github.com/cam-inc/viron-go/lib/repositories/container"
	"github.com/cam-inc/viron-go/lib/repositories/mock"
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/stretchr/testify/assert"
	"golang.org/x/oauth2"
)

const (
	testOIDCIssuer   = "https://issuer.example.com"
	testOIDCClientID = "oidc-client-id"
)

// testIDToken 署名検証を行わないVerifierで検証できるIDトークンを生成する
func testIDToken(t *testing.T, email string, expiry time.Time) string {
	t.Helper()
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none"}`))
	payload, err := json.Marshal(map[string]interface{}{
		"iss":   testOIDCIssuer,
		"aud":   testOIDCClientID,
		"sub":   "subject",
		"email": email,
		"iat":   time.Now().Unix(),
		"exp":   expiry.Unix(),
	})
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("%s.%s.", header, base64.RawURLEncoding.EncodeToString(payload))
}

// testOIDCProvider 署名検証を行わないVerifierを返すOIDCプロバイダ
type testOIDCProvider struct{}

func (p *testOIDCProvider) Verifier(config *oidc.Config) *oidc.IDTokenVerifier {
	return oidc.NewVerifier(testOIDCIssuer, nil, &oidc.Config{
		ClientID:                   config.ClientID,
		InsecureSkipSignatureCheck: true,
	})
}

func (p *testOIDCProvider) Endpoint() oauth2.Endpoint {
	return oauth2.Endpoint{}
}

// testOAuthProvider Exchangeで指定したIDトークンを返すOAuthプロバイダ
type testOAuthProvider struct {
	MockOAuthProvider
	idToken string
}

func (p *testOAuthProvider) Exchange(ctx context.Context, code string, opts ...oauth2.AuthCodeOption) (*oauth2.Token, error) {
	token := &oauth2.Token{AccessToken: "access-token", TokenType: "Bearer", Expiry: time.Now().Add(time.Hour)}
	return token.WithExtra(map[string]interface{}{"id_token": p.idToken}), nil
}

func newTestAuthOIDC(idToken string) *AuthOIDC {
	return newOIDC(configs.OIDC{ClientID: testOIDCClientID, IssuerURL: testOIDCIssuer}, &testOIDCProvider{}, &testOAuthProvider{idToken: idToken})
}

func TestSignin_CreateViewerFailed(t *testing.T) {
	log = logging.GetDefaultLogger()
	if err := domains.NewFile("../testdata/casbin.conf", "../testdata/casbin.csv"); err != nil {
		t.Fatal(err)
	}
	created := 0
	if err := container.SetUpMock(map[string]mock.MockFunc{
		"adminusers": {
			// メールアドレスに一致するユーザーはいない
			Find: func(ctx context.Context, conditions repositories.Conditions) (repositories.EntitySlice, error) {
				return nil, nil
			},
			// 管理者ユーザーはすでに存在する
			Count: func(ctx context.Context, conditions repositories.Conditions) int {
				return 1
			},
			CreateOne: func(ctx context.Context, entity repositories.Entity) (repositories.Entity, error) {
				created++
				return nil, fmt.Errorf("create failed")
			},
		},
	}); err != nil {
		t.Fatal(err)
	}

	ao := newTestAuthOIDC(testIDToken(t, "viewer@example.com", time.Now().Add(time.Hour)))
	req := httptest.NewRequest("POST", "/oidc/callback", nil)

	var token string
	var err *pkgErrors.VironError
	assert.NotPanics(t, func() {
		token, err = ao.signin(req, "code", "state", "code-verifier", false)
	})
	assert.Empty(t, token)
	assert.Equal(t, pkgErrors.SigninFailed, err)
	assert.Equal(t, 1, created)
}

func TestVerifyAccessToken_NoRefreshToken(t *testing.T) {
	log = logging.GetDefaultLogger()
	req := httptest.NewRequest("GET", "/", nil)

	t.Run("有効期限が近くてもリフレッシュトークンがなければ有効期限内は有効", func(t *testing.T) {
		// リフレッシュの閾値より短い残り時間
		idToken := testIDToken(t, "user@example.com", time.Now().Add(constant.OIDC_REFRESH_THRESHOLD/2))
		ao := newTestAuthOIDC(idToken)

		var valid bool
		assert.NotPanics(t, func() {
			valid = ao.verifyAccessToken(req, "user-id", domains.AdminUserSSOToken{IdToken: idToken})
		})
		assert.True(t, valid)
	})

	t.Run("有効期限切れでリフレッシュトークンがなければ無効", func(t *testing.T) {
		idToken := testIDToken(t, "user@example.com", time.Now().Add(-time.Minute))
		ao := newTestAuthOIDC(idToken)

		assert.False(t, ao.verifyAccessToken(req, "user-id", domains.AdminUserSSOToken{IdToken: idToken}))
	})
}

func TestVerifyAccessToken_ProviderNotConfigured(t *testing.T) {
	cases := []struct {
		name     string
		provider string
	}{
		{name: "OIDCが未設定", provider: constant.AUTH_SSO_IDPROVIDER_CUSTOM},
		{name: "GoogleOAuth2が未設定", provider: constant.AUTH_SSO_IDPROVIDER_GOOGLE},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := container.SetUpMock(map[string]mock.MockFunc{
				"adminuserssotokens": {
					Find: func(context.Context, repositories.Conditions) (repositories.EntitySlice, error) {
						return repositories.EntitySlice{&repositories.AdminUserSSOTokenEntity{
							ID:       "0",
							UserID:   "user-id",
							Provider: c.provider,
							ClientID: "client-id",
							AuthType: constant.AUTH_TYPE_OIDC,
						}}, nil
					},
				},
			}); err != nil {
				t.Fatal(err)
			}

			auth := New(nil, nil, nil, &MockOIDCProviderFactory{})
			req := httptest.NewRequest("GET", "/", nil)

			var valid bool
			assert.NotPanics(t, func() {
				valid = auth.VerifyAccessToken(req, "client-id", "user-id", domains.AdminUser{ID: "user-id"})
			})
			assert.False(t, valid)
		})
	}
}
