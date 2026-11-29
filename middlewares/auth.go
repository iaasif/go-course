package middlewares

import (
	"app/utils"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Authenticate(context *gin.Context) {
	ctx := context.Request.Context()

	token := context.Request.Header.Get("Authorization")
	if token == "" {
		slog.DebugContext(ctx, "auth header missing",
			"path", context.FullPath(), "ip", context.ClientIP())
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Not Authorized"})
		return
	}

	userId, err := utils.VerifyToken(token)
	if err != nil {
		slog.WarnContext(ctx, "token verification failed",
			"path", context.FullPath(), "ip", context.ClientIP())
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Invalid token"})
		return
	}

	context.Set("userId", userId)
	context.Next()
}
