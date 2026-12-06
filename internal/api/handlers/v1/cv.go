package v1

import (
	"context"
	"log/slog"
	"net/http"
	"test/internal/domain"

	"github.com/gin-gonic/gin"
)

type CVGetter interface {
	GetCV(ctx context.Context, langCode string) (domain.CV, error)
}

type CVHandlerV1 struct {
	svc CVGetter
}

func NewCVHandlerV1(svc CVGetter) CVHandlerV1 {
	return CVHandlerV1{svc: svc}
}

func (h CVHandlerV1) GetCV(ctx *gin.Context) {
	langCode := ctx.DefaultQuery("language", "en")

	slog.InfoContext(ctx.Request.Context(), "CV requested",
		"language", langCode,
		"user_agent", ctx.Request.UserAgent(),
		"referer", ctx.Request.Referer(),
	)

	cv, err := h.svc.GetCV(ctx.Request.Context(), langCode)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, cv)
}

func (h CVHandlerV1) Default(ctx *gin.Context) {
	ctx.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "Not found"})
}
