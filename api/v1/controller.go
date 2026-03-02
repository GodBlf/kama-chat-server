package v1

import (
	"kama-chat-server/pkg/constants"
	"net/http"

	"github.com/gin-gonic/gin"
)

// controller.go
func JsonBack(c *gin.Context, message string, ret int, data interface{}) {
	if ret == constants.JsonBackRetSuccess {
		if data != nil {
			c.JSON(http.StatusOK, gin.H{
				"code":    200,
				"message": message,
				"data":    data,
			})
		} else {
			c.JSON(http.StatusOK, gin.H{
				"code":    200,
				"message": message,
			})
		}
	} else if ret == constants.JsonBackRetBadRequest {
		c.JSON(http.StatusOK, gin.H{
			"code":    400,
			"message": message,
		})
	} else if ret == constants.JsonBackRetFailure {
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": message,
		})
	}
}
