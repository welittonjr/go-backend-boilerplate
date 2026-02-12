package container

import (
	"context"

	"skeleton-golang/configs"
	userhandler "skeleton-golang/internal/http/handlers/user"
	userrepository "skeleton-golang/internal/repository/user"
	userservice "skeleton-golang/internal/service/user"
)

type Container struct {
    UserHandler userhandler.UserHandlerInterface
	UserRepo userrepository.UserRepositoryInterface
	UserService userservice.UserServiceInterface
}

func New(ctx context.Context) (*Container, error) {
	config := &configs.AppConfig{}
	config.Bootstrap(ctx)

	db, err := config.Mysql.Connect()
	if err != nil {
		return nil, err
	}

	container := &Container{}

	container.UserRepo = userrepository.New(ctx, db)
	container.UserService = userservice.New(container.UserRepo)
    container.UserHandler = userhandler.New(container.UserService)

	return container, nil
}
