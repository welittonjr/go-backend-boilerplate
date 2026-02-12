package user

import (
	"skeleton-golang/internal/entity"
	userrepository "skeleton-golang/internal/repository/user"
	"skeleton-golang/pkg/logger"
)

type UserServiceInterface interface {
	Create(userDTO *entity.User) (*entity.User, error)
}

type service struct {
	userRepository userrepository.UserRepositoryInterface
}

func New(userRepository userrepository.UserRepositoryInterface) UserServiceInterface {
	return &service{
		userRepository: userRepository,
	}
}

func (service service) Create(user *entity.User) (*entity.User, error) {

	var (
		log = logger.New("SERVICE_CREATE_USER")
	)

	userEntity := &entity.User{
		Name:  user.Name,
		Email: user.Email,
	}

	id, err := service.userRepository.Create(userEntity)
	if err != nil {
		log.Error("erro ao inserir dados de usuário", user, err)
		return nil, err
	}

	userR, err := service.userRepository.GetByID(id)
	if err != nil {
		log.Error("erro ao buscar dados de usuário", user, err)
		return nil, err
	}

	return userR, nil
}
