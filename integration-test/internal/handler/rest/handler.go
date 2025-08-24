package rest

import (
	"github.com/gin-gonic/gin"
	"ws-testing/integration-test/internal/service"
)

type Rest struct {
	Router *gin.Engine
	Service *service.Service
}

func NewRest(service *service.Service) *Rest {
	return &Rest{
		Router: gin.Default(),
		Service: service,
	}
}

func (r *Rest) Mount() {
	// routerGroup := r.router.Group("api/v1")
	r.Router.POST("/users", r.CreateUser)
}