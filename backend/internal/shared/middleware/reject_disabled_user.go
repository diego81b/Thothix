package middleware

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"thothix-backend/internal/shared/dto"
)

func RejectDisabledUser(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var disabled int64
		err := db.WithContext(c.Request.Context()).Table("users").
			Where("clerk_id = ? AND disabled_at IS NOT NULL", c.GetString("clerk_user_id")).
			Count(&disabled).Error
		if err != nil {
			log.Printf("Failed to verify user status: %v", err)
			c.AbortWithStatusJSON(http.StatusInternalServerError, dto.ErrorViewModel{
				Error:   "internal_server_error",
				Message: "Failed to verify user status",
			})
			return
		}
		if disabled > 0 {
			c.AbortWithStatusJSON(http.StatusForbidden, dto.ErrorViewModel{
				Error:   "forbidden",
				Message: "User is disabled",
			})
			return
		}
		c.Next()
	}
}
