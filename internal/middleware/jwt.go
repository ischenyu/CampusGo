package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
	v1 "github.com/ischenyu/campus-go/api/v1"
	"github.com/ischenyu/campus-go/internal/repository"
	"github.com/ischenyu/campus-go/pkg/jwt"
	"github.com/ischenyu/campus-go/pkg/log"
)

// StrictAuth 支持两种认证方式：
//  1. Authorization: <JWT>
//  2. X-API-Key: <个人 API 密钥>（以密钥所属账号身份访问，权限仍受 RBAC 限制）
func StrictAuth(j *jwt.JWT, logger *log.Logger, apiKeyRepository repository.ApiKeyRepository) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		tokenString := ctx.Request.Header.Get("Authorization")
		if tokenString == "" {
			if apiKey := strings.TrimSpace(ctx.Request.Header.Get("X-API-Key")); apiKey != "" {
				claims, err := claimsFromApiKey(ctx, apiKeyRepository, apiKey)
				if err == nil {
					ctx.Set("claims", claims)
					recoveryLoggerFunc(ctx, logger)
					ctx.Next()
					return
				}
				logger.WithContext(ctx).Warn("API key error", zap.Any("data", map[string]interface{}{
					"url":    ctx.Request.URL,
					"params": ctx.Params,
				}), zap.Error(err))
				v1.HandleError(ctx, http.StatusUnauthorized, v1.ErrUnauthorized, nil)
				ctx.Abort()
				return
			}
			logger.WithContext(ctx).Warn("No token", zap.Any("data", map[string]interface{}{
				"url":    ctx.Request.URL,
				"params": ctx.Params,
			}))
			v1.HandleError(ctx, http.StatusUnauthorized, v1.ErrUnauthorized, nil)
			ctx.Abort()
			return
		}

		claims, err := j.ParseToken(tokenString)
		if err != nil || claims.Subject == jwt.MFAPendingSubject {
			logger.WithContext(ctx).Error("token error", zap.Any("data", map[string]interface{}{
				"url":    ctx.Request.URL,
				"params": ctx.Params,
			}), zap.Error(err))
			v1.HandleError(ctx, http.StatusUnauthorized, v1.ErrUnauthorized, nil)
			ctx.Abort()
			return
		}

		ctx.Set("claims", claims)
		recoveryLoggerFunc(ctx, logger)
		ctx.Next()
	}
}

func claimsFromApiKey(ctx *gin.Context, repo repository.ApiKeyRepository, rawKey string) (*jwt.MyCustomClaims, error) {
	if repo == nil {
		return nil, errors.New("api key repository is nil")
	}
	key, err := repo.GetApiKeyByHash(ctx, repository.HashApiKey(rawKey))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("api key not found")
		}
		return nil, err
	}
	if key.ExpiresAt != nil && key.ExpiresAt.Before(time.Now()) {
		return nil, errors.New("api key expired")
	}
	keyID := key.ID
	userID := key.AdminUserID
	// 异步刷新最近使用时间，避免影响请求耗时。
	go func() {
		bg, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = repo.TouchApiKey(bg, keyID)
	}()
	return &jwt.MyCustomClaims{UserId: userID}, nil
}

func NoStrictAuth(j *jwt.JWT, logger *log.Logger) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		tokenString := ctx.Request.Header.Get("Authorization")
		if tokenString == "" {
			tokenString, _ = ctx.Cookie("accessToken")
		}
		if tokenString == "" {
			tokenString = ctx.Query("accessToken")
		}
		if tokenString == "" {
			ctx.Next()
			return
		}

		claims, err := j.ParseToken(tokenString)
		if err != nil {
			ctx.Next()
			return
		}

		ctx.Set("claims", claims)
		recoveryLoggerFunc(ctx, logger)
		ctx.Next()
	}
}

func recoveryLoggerFunc(ctx *gin.Context, logger *log.Logger) {
	if userInfo, ok := ctx.MustGet("claims").(*jwt.MyCustomClaims); ok {
		logger.WithValue(ctx, zap.Any("UserId", userInfo.UserId))
	}
}
