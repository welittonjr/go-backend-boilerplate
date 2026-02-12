package user

import (
	"net/http"
	"skeleton-golang/internal/entity"
	userservice "skeleton-golang/internal/service/user"

	"github.com/gin-gonic/gin"
)

type UserHandlerInterface interface {
	Create(c *gin.Context)
}

type UserHandler struct {
	service userservice.UserServiceInterface
}

func New(service userservice.UserServiceInterface) UserHandlerInterface {
	return &UserHandler{
		service: service,
	}
}

// Create godoc
//
//	@Summary		Create an User
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Success		200	{object}	dto.UserInputDTO
//	@Failure		400	{object}	dto.UserOutPutDTO
//	@Router			/users/new [post]
func (u *UserHandler) Create(c *gin.Context) {
	var user entity.User

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Erro ao ler o corpo da requisição",
			"details": err.Error(),
		})
		return
	}

	createdUser, err := u.service.Create(&user)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Erro ao criar usuário",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Usuário criado com sucesso",
		"user":    createdUser,
	})
}
