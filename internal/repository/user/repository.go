package userrepository

import (
	"context"
	"database/sql"
	"skeleton-golang/internal/entity"
)

type UserRepositoryInterface interface {
	Create(user *entity.User) (int, error)
	Update(id int, user *entity.User) error
	Delete(id int) error
	GetByID(user int) (*entity.User, error)
}

type repository struct {
	DB  *sql.DB
	ctx context.Context
}

func New(ctx context.Context, DB *sql.DB) UserRepositoryInterface {
	return &repository{
		DB:  DB,
		ctx: ctx,
	}
}

func (r *repository) Create(user *entity.User) (int, error) {
	query := `
		INSERT INTO users
		(
			name,
			email
		)
		VALUES (?, ?)
	`
	result, err := r.DB.ExecContext(r.ctx, query,
		user.Name,
		user.Email,
	)

	if err != nil {
		return 0, err
	}

	lastInsertID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return int(lastInsertID), nil
}

func (r *repository) Update(id int, user *entity.User) error {
	query := `
		UPDATE users
		SET name = ?, email = ?
		WHERE id = ?
	`
	_, err := r.DB.ExecContext(r.ctx, query,
		user.Name,
		user.Email,
		id,
	)
	return err
}

func (r *repository) GetByID(id int) (*entity.User, error) {
	query := `
		SELECT id, name, email
		FROM users
		WHERE id = ?
	`
	row := r.DB.QueryRowContext(r.ctx, query, id)

	var user entity.User
	err := row.Scan(&user.ID, &user.Name, &user.Email)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *repository) Delete(id int) error {
	query := `
		DELETE FROM users
		WHERE id = ?
	`
	_, err := r.DB.ExecContext(r.ctx, query, id)
	return err
}
