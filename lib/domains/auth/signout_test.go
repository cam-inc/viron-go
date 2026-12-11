package auth

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"

	"github.com/cam-inc/viron-go/lib/constant"
	"github.com/cam-inc/viron-go/lib/repositories"
	"github.com/cam-inc/viron-go/lib/repositories/container"
	"github.com/cam-inc/viron-go/lib/repositories/mock"
	"github.com/stretchr/testify/assert"
)

// setUpRevokedTokensMock revokedtokensリポジトリのモックを設定し、CreateOneの呼び出し回数を返す
func setUpRevokedTokensMock(t *testing.T, revoked bool) *int {
	t.Helper()
	created := 0
	f := mock.MockFunc{
		FindOne: func(ctx context.Context, s string) (repositories.Entity, error) {
			if revoked {
				return &repositories.RevokedTokenEntity{ID: "0", Token: s}, nil
			}
			return nil, errors.New("not found")
		},
		CreateOne: func(ctx context.Context, entity repositories.Entity) (repositories.Entity, error) {
			created++
			return entity, nil
		},
	}
	if err := container.SetUpMock(map[string]mock.MockFunc{
		"revokedtokens": f,
	}); err != nil {
		t.Fatal(err)
	}
	return &created
}

// signedToken テスト用のトークンを発行する
func signedToken(t *testing.T, secret string, expiration int) string {
	t.Helper()
	if err := SetUpJWT(secret, mockProvider, expiration); err != nil {
		t.Fatal(err)
	}
	token, err := Sign(httptest.NewRequest("GET", "/", nil), "test-subject")
	if err != nil {
		t.Fatal(err)
	}
	return token[len(constant.AUTH_SCHEME)+1:]
}

func TestSignOut(t *testing.T) {
	t.Run("有効なトークンは無効化される", func(t *testing.T) {
		token := signedToken(t, "secret-key", 3600)
		created := setUpRevokedTokensMock(t, false)

		assert.True(t, SignOut(context.Background(), token))
		assert.Equal(t, 1, *created)
	})

	t.Run("無効化済みのトークンは登録しなおさない", func(t *testing.T) {
		token := signedToken(t, "secret-key", 3600)
		created := setUpRevokedTokensMock(t, true)

		assert.True(t, SignOut(context.Background(), token))
		assert.Equal(t, 0, *created)
	})

	t.Run("空のトークンは無効化しない", func(t *testing.T) {
		signedToken(t, "secret-key", 3600)
		created := setUpRevokedTokensMock(t, false)

		assert.False(t, SignOut(context.Background(), ""))
		assert.Equal(t, 0, *created)
	})

	t.Run("JWTとして不正な文字列は無効化しない", func(t *testing.T) {
		signedToken(t, "secret-key", 3600)
		created := setUpRevokedTokensMock(t, false)

		assert.False(t, SignOut(context.Background(), "not-a-jwt"))
		assert.Equal(t, 0, *created)
	})

	t.Run("署名が一致しないトークンは無効化しない", func(t *testing.T) {
		token := signedToken(t, "other-secret", 3600)
		signedToken(t, "secret-key", 3600)
		created := setUpRevokedTokensMock(t, false)

		assert.False(t, SignOut(context.Background(), token))
		assert.Equal(t, 0, *created)
	})

	t.Run("有効期限切れのトークンは無効化しない", func(t *testing.T) {
		token := signedToken(t, "secret-key", -1)
		created := setUpRevokedTokensMock(t, false)

		assert.False(t, SignOut(context.Background(), token))
		assert.Equal(t, 0, *created)
	})

	t.Run("JWTが未設定の場合は無効化しない", func(t *testing.T) {
		token := signedToken(t, "secret-key", 3600)
		created := setUpRevokedTokensMock(t, false)
		saved := jwt
		jwt = nil
		t.Cleanup(func() { jwt = saved })

		assert.False(t, SignOut(context.Background(), token))
		assert.Equal(t, 0, *created)
	})
}
