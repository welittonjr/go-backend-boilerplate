package router

import (
	"fmt"
	"net/http"
	"skeleton-golang/internal/container"
	"skeleton-golang/internal/http/handlers"

	"github.com/gin-gonic/gin"
	httpSwagger "github.com/swaggo/http-swagger"
)

func SetupRouter(container *container.Container) *gin.Engine {

	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	r.GET("/", handlers.RedirectToAlive)
	r.GET("/health-check/alive", handlers.Index)

	r.Handle(http.MethodGet, "/swagger/*any", gin.WrapH(httpSwagger.Handler()))

	v1 := r.Group("/api/v1")
	{
		user := v1.Group("/users")
		{
			user.POST("/create", container.UserHandler.Create)
		}

	}

	return r
}

func RunServer(router *gin.Engine, addr string) {
	fmt.Printf("Servidor rodando em http://localhost:%s\n", addr)
	err := router.Run(addr)
	if err != nil {
		fmt.Println("Erro ao iniciar o servidor:", err)
	}
}
