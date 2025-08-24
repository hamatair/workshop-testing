package rest

import (
	"net/http"
	"ws-testing/integration-test/pkg/model"

	"github.com/gin-gonic/gin"
)

func (r *Rest) CreateUser(c *gin.Context) {
	var req model.NewUser

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	err := r.Service.UserService.CreateUser(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
		return 
	}
}