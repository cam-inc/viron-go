package auth

import (
	"context"
	"fmt"
	"net/http/httptest"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cam-inc/viron-go/lib/configs"
	"github.com/cam-inc/viron-go/lib/constant"
	"github.com/cam-inc/viron-go/lib/domains"
	"github.com/cam-inc/viron-go/lib/logging"
	"github.com/cam-inc/viron-go/lib/repositories"
	"github.com/cam-inc/viron-go/lib/repositories/container"
	"github.com/cam-inc/viron-go/lib/repositories/mock"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/stretchr/testify/assert"
	"golang.org/x/oauth2"
)

// MockOIDCProviderFactory モックのOIDCプロバイダファクトリ
type MockOIDCProviderFactory struct{}

func (m *MockOIDCProviderFactory) NewProvider(ctx context.Context, issuer string) *oidc.Provider {
	return &oidc.Provider{}
}

// MockOIDCProvider モックのOIDCプロバイダ
type MockOIDCProvider struct{}

func (m *MockOIDCProvider) Verifier(config *oidc.Config) *oidc.IDTokenVerifier {
	return &oidc.IDTokenVerifier{}
}

func (m *MockOIDCProvider) Endpoint() oauth2.Endpoint {
	return oauth2.Endpoint{}
}

// MockOAuthProvider モックのOAuthプロバイダ
type MockOAuthProvider struct{}

func (m *MockOAuthProvider) AuthCodeURL(state string, opts ...oauth2.AuthCodeOption) string {
	return "http://example.com/auth"
}

func (m *MockOAuthProvider) Exchange(ctx context.Context, code string, opts ...oauth2.AuthCodeOption) (*oauth2.Token, error) {
	return &oauth2.Token{}, nil
}

func (m *MockOAuthProvider) TokenSource(ctx context.Context, token *oauth2.Token) oauth2.TokenSource {
	return oauth2.StaticTokenSource(token)
}

// AdminUserSSOTokenが見つかる場合のモック
func mockAdminUserSSOTokenFind(userID string) {
	ssoTokenEntiry := &repositories.AdminUserSSOTokenEntity{
		ID:           "0",
		UserID:       userID,
		Provider:     "provider",
		ClientID:     "client-id",
		AuthType:     constant.AUTH_TYPE_OIDC,
		IdToken:      "id-token",
		AccessToken:  "access-token",
		RefreshToken: nil,
		ExpiryDate:   0,
		TokenType:    "token-type",
		CreatedAt:    time.Time{},
		UpdatedAt:    time.Time{},
	}
	f := mock.MockFunc{
		Find: func(context.Context, repositories.Conditions) (repositories.EntitySlice, error) {
			fmt.Printf("find ssoTokenEntiry: %v\n", ssoTokenEntiry)
			return repositories.EntitySlice{ssoTokenEntiry}, nil
		},
	}
	if err := container.SetUpMock(map[string]mock.MockFunc{
		"adminuserssotokens": f,
	}); err != nil {
		panic(err)
	}
}

func TestNewAuth(t *testing.T) {
	multipleAuthUser := true
	googleConfig := &configs.GoogleOAuth2{
		ClientID:     "google-client-id",
		ClientSecret: "google-client-secret",
		IssuerURL:    "https://accounts.google.com",
	}
	oidcConfig := &configs.OIDC{
		ClientID:     "oidc-client-id",
		ClientSecret: "oidc-client-secret",
		IssuerURL:    "https://oidc-provider.com",
	}

	providerFactory := &MockOIDCProviderFactory{}
	auth := New(&multipleAuthUser, googleConfig, oidcConfig, providerFactory)
	assert.NotNil(t, auth)
	assert.True(t, auth.multipleAuthUser)
	assert.NotNil(t, auth.authGoogleOAuth2)
	assert.NotNil(t, auth.authOIDC)
}

func TestGenGoogleOAuth2CodeVerifier(t *testing.T) {
	googleConfig := &configs.GoogleOAuth2{
		ClientID:     "google-client-id",
		ClientSecret: "google-client-secret",
		IssuerURL:    "https://accounts.google.com",
	}
	providerFactory := &MockOIDCProviderFactory{}
	auth := New(nil, googleConfig, nil, providerFactory)

	codeVerifier := auth.GenGoogleOAuth2CodeVerifier("google-client-id")
	assert.NotEmpty(t, codeVerifier)
}

func TestGenGoogleOAuth2AuthorizationUrl(t *testing.T) {
	googleConfig := &configs.GoogleOAuth2{
		ClientID:     "google-client-id",
		ClientSecret: "google-client-secret",
		IssuerURL:    "https://accounts.google.com",
		RedirectURL:  "https://redirect.url",
	}
	providerFactory := &MockOIDCProviderFactory{}
	auth := New(nil, googleConfig, nil, providerFactory)

	url := auth.GenGoogleOAuth2AuthorizationUrl("google-client-id", "https://redirect.url", "code-verifier", "state")
	assert.NotEmpty(t, url)
}

func TestSigninGoogleOAuth2(t *testing.T) {
	googleConfig := &configs.GoogleOAuth2{
		ClientID:     "google-client-id",
		ClientSecret: "google-client-secret",
		IssuerURL:    "https://accounts.google.com",
	}
	providerFactory := &MockOIDCProviderFactory{}
	auth := New(nil, googleConfig, nil, providerFactory)

	req := httptest.NewRequest("POST", "/", nil)
	token, err := auth.SigninGoogleOAuth2(req, "google-client-id", "https://redirect.url", "code", "state", "code-verifier")
	assert.Empty(t, token)
	assert.NotNil(t, err)
}

func TestGenOIDCCodeVerifier(t *testing.T) {
	oidcConfig := &configs.OIDC{
		ClientID:     "oidc-client-id",
		ClientSecret: "oidc-client-secret",
		IssuerURL:    "https://oidc-provider.com",
	}
	providerFactory := &MockOIDCProviderFactory{}
	auth := New(nil, nil, oidcConfig, providerFactory)

	codeVerifier := auth.GenOIDCCodeVerifier("oidc-client-id")
	assert.NotEmpty(t, codeVerifier)
}

func TestGenOIDCAuthorizationUrl(t *testing.T) {
	oidcConfig := &configs.OIDC{
		ClientID:     "oidc-client-id",
		ClientSecret: "oidc-client-secret",
		IssuerURL:    "https://oidc-provider.com",
		RedirectURL:  "https://redirect.url",
	}
	providerFactory := &MockOIDCProviderFactory{}
	auth := New(nil, nil, oidcConfig, providerFactory)

	url := auth.GenOIDCAuthorizationUrl("oidc-client-id", "https://redirect.url", "code-verifier", "state")
	assert.NotEmpty(t, url)
}

func TestSigninOIDC(t *testing.T) {
	oidcConfig := &configs.OIDC{
		ClientID:     "oidc-client-id",
		ClientSecret: "oidc-client-secret",
		IssuerURL:    "https://oidc-provider.com",
	}
	providerFactory := &MockOIDCProviderFactory{}
	auth := New(nil, nil, oidcConfig, providerFactory)

	req := httptest.NewRequest("POST", "/", nil)
	token, err := auth.SigninOIDC(req, "oidc-client-id", "https://redirect.url", "code", "state", "code-verifier")
	assert.Empty(t, token)
	assert.NotNil(t, err)
}

func TestVerifyAccessToken(t *testing.T) {
	oidcConfig := &configs.OIDC{
		ClientID:     "oidc-client-id",
		ClientSecret: "oidc-client-secret",
		IssuerURL:    "https://oidc-provider.com",
	}
	providerFactory := &MockOIDCProviderFactory{}
	auth := New(nil, nil, oidcConfig, providerFactory)

	req := httptest.NewRequest("GET", "/", nil)
	user := domains.AdminUser{ID: "user-id"}

	// mock
	mockAdminUserSSOTokenFind(user.ID)

	valid := auth.VerifyAccessToken(req, "oidc-client-id", "user-id", user)
	assert.False(t, valid)
}

// ロールの割り当てがテストをまたいで残るため、ユーザーIDはテスト全体で一意にする
var fakeAdminUserSeq atomic.Int64

// fakeAdminUserStore 作成順を保持するadminUserのインメモリストア
type fakeAdminUserStore struct {
	mu    sync.Mutex
	users []*repositories.AdminUserEntity
	count func() int
	// findErr trueの場合はFindが常にエラーを返す
	findErr bool
}

func (s *fakeAdminUserStore) add(email string) *repositories.AdminUserEntity {
	id := strconv.FormatInt(fakeAdminUserSeq.Add(1), 10)
	u := &repositories.AdminUserEntity{ID: "fake-" + id, Email: email}
	s.users = append(s.users, u)
	return u
}

func (s *fakeAdminUserStore) setUp(t *testing.T) {
	t.Helper()
	log = logging.GetDefaultLogger()
	if err := domains.NewFile("../testdata/casbin.conf", "../testdata/casbin.csv"); err != nil {
		t.Fatal(err)
	}
	adminUsers := mock.MockFunc{
		Count: func(ctx context.Context, conditions repositories.Conditions) int {
			s.mu.Lock()
			defer s.mu.Unlock()
			if s.count != nil {
				return s.count()
			}
			return len(s.users)
		},
		CreateOne: func(ctx context.Context, entity repositories.Entity) (repositories.Entity, error) {
			payload := &repositories.AdminUserEntity{}
			if err := entity.Bind(payload); err != nil {
				return nil, err
			}
			s.mu.Lock()
			defer s.mu.Unlock()
			u := s.add(payload.Email)
			created := *u
			return &created, nil
		},
		Find: func(ctx context.Context, conditions repositories.Conditions) (repositories.EntitySlice, error) {
			c := conditions.(*repositories.AdminUserConditions)
			s.mu.Lock()
			defer s.mu.Unlock()
			if s.findErr && c.ID == "" {
				return nil, fmt.Errorf("find failed")
			}
			// 作成順に保持しているので先頭が最も古いユーザー
			for _, u := range s.users {
				if c.ID == "" || c.ID == u.ID {
					found := *u
					return repositories.EntitySlice{&found}, nil
				}
			}
			return nil, nil
		},
		RemoveByID: func(ctx context.Context, id string) error {
			s.mu.Lock()
			defer s.mu.Unlock()
			for i, u := range s.users {
				if u.ID == id {
					s.users = append(s.users[:i], s.users[i+1:]...)
					break
				}
			}
			return nil
		},
	}
	adminUserSSOTokens := mock.MockFunc{
		RemoveByID: func(ctx context.Context, id string) error {
			return nil
		},
	}
	if err := container.SetUpMock(map[string]mock.MockFunc{
		"adminusers":         adminUsers,
		"adminuserssotokens": adminUserSSOTokens,
	}); err != nil {
		t.Fatal(err)
	}
}

func newEmailAdminUser(email string) *domains.AdminUser {
	password := "password"
	return &domains.AdminUser{Email: email, Password: &password}
}

func TestCreateFirstAdminUser(t *testing.T) {
	ctx := context.Background()

	t.Run("管理者ユーザーがいない場合は作成する", func(t *testing.T) {
		store := &fakeAdminUserStore{}
		store.setUp(t)

		user, _, err := createFirstAdminUser(ctx, newEmailAdminUser("first@example.com"), nil, constant.AUTH_TYPE_EMAIL)
		assert.NoError(t, err)
		assert.NotNil(t, user)
		assert.Len(t, store.users, 1)
		assert.Equal(t, store.users[0].ID, user.ID)
	})

	t.Run("管理者ユーザーがいる場合は作成しない", func(t *testing.T) {
		store := &fakeAdminUserStore{}
		store.add("existing@example.com")
		store.setUp(t)

		user, _, err := createFirstAdminUser(ctx, newEmailAdminUser("second@example.com"), nil, constant.AUTH_TYPE_EMAIL)
		assert.NoError(t, err)
		assert.Nil(t, user)
		assert.Len(t, store.users, 1)
	})

	t.Run("先に別のユーザーが作成されていた場合は作成したユーザーを削除する", func(t *testing.T) {
		store := &fakeAdminUserStore{}
		store.add("other@example.com")
		// 件数の確認後に別のプロセスでユーザーが作成された状態を再現する
		store.count = func() int { return 0 }
		store.setUp(t)

		user, _, err := createFirstAdminUser(ctx, newEmailAdminUser("late@example.com"), nil, constant.AUTH_TYPE_EMAIL)
		assert.NoError(t, err)
		assert.Nil(t, user)
		assert.Len(t, store.users, 1)
		assert.Equal(t, "other@example.com", store.users[0].Email)
	})

	t.Run("最も古いユーザーを取得できない場合は作成したユーザーを削除してエラーを返す", func(t *testing.T) {
		store := &fakeAdminUserStore{findErr: true}
		store.setUp(t)

		user, _, err := createFirstAdminUser(ctx, newEmailAdminUser("first@example.com"), nil, constant.AUTH_TYPE_EMAIL)
		assert.Error(t, err)
		assert.Nil(t, user)
		assert.Empty(t, store.users)
	})

	t.Run("同時に呼ばれても作成されるのは1人だけ", func(t *testing.T) {
		store := &fakeAdminUserStore{}
		store.setUp(t)

		const n = 10
		var wg sync.WaitGroup
		users := make([]*domains.AdminUser, n)
		errs := make([]error, n)
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				users[i], _, errs[i] = createFirstAdminUser(ctx, newEmailAdminUser(fmt.Sprintf("user%d@example.com", i)), nil, constant.AUTH_TYPE_EMAIL)
			}(i)
		}
		wg.Wait()

		created := 0
		for i := 0; i < n; i++ {
			assert.NoError(t, errs[i])
			if users[i] != nil {
				created++
			}
		}
		assert.Equal(t, 1, created)
		assert.Len(t, store.users, 1)
	})
}
