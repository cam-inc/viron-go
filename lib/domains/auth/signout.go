package auth

import (
	"context"
	"time"

	"github.com/cam-inc/viron-go/lib/repositories"

	"github.com/cam-inc/viron-go/lib/repositories/container"
)

func SignOut(ctx context.Context, token string) bool {
	if token == "" {
		return false
	}

	// 署名と有効期限が正しいトークンだけを無効化の対象にする
	if jwt == nil {
		return false
	}
	if _, err := VerifyToken(token); err != nil {
		return false
	}

	// 無効化済みのトークンは登録しなおさない
	if IsSignedOut(ctx, token) {
		return true
	}

	repo := container.GetRevokedTokensRepository()
	revokedToken := &repositories.RevokedTokenEntity{
		Token:     token,
		RevokedAt: time.Now(),
	}

	if _, err := repo.CreateOne(ctx, revokedToken); err != nil {
		return false
	}

	return true

}

func IsSignedOut(ctx context.Context, token string) bool {
	// tokenが空の場合はsingoutされていないと判断
	if token == "" {
		return false
	}
	repo := container.GetRevokedTokensRepository()
	entity, err := repo.FindOne(ctx, token)
	if err != nil {
		return false
	}
	revoked := &repositories.RevokedTokenEntity{}
	if err := entity.Bind(revoked); err != nil {
		return false
	}
	return true
}
