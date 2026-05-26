package repositories

import (
	"context"
	"database/sql"

	"github.com/Nobsmoke123/go-backend-api/internals/models"
)

type PostgresUserRepsitory struct {
	db *sql.DB
}

func NewPostgresUserRepository(db *sql.DB) *PostgresUserRepsitory {
	return &PostgresUserRepsitory{
		db: db,
	}
}

func (r *PostgresUserRepsitory) Create(ctx context.Context, user models.User) (models.User, error) {
	query := `INSERT INTO users (email, password) VALUES ($1,$2) RETURNING id`

	err := r.db.QueryRowContext(ctx, query, user.Email, user.Password).Scan(
		&user.ID,
	)

	if err != nil {
		return models.User{}, err
	}

	return user, nil
}

func (r *PostgresUserRepsitory) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	query := `SELECT id, email, password FROM users WHERE email = $1`

	var user models.User

	err := r.db.QueryRowContext(
		ctx,
		query,
		email,
	).Scan(
		&user.ID,
		&user.Email,
		&user.Password,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}
