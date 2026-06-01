package repositories

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/Nobsmoke123/go-backend-api/internals/models"
	"github.com/google/uuid"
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
	const eventTypeUserRegistered = "user_registered"

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return models.User{}, err
	}
	defer tx.Rollback()

	const insertUser = `INSERT INTO users (email, password, role) VALUES ($1, $2, $3) RETURNING id`
	if err := tx.QueryRowContext(ctx, insertUser, user.Email, user.Password, user.Role).Scan(&user.ID); err != nil {
		return models.User{}, err
	}

	payload, err := json.Marshal(struct {
		UserId int    `json:"user_id"`
		Email  string `json:"email"`
	}{
		UserId: user.ID,
		Email:  user.Email,
	})
	if err != nil {
		return models.User{}, err
	}

	const insertOutbox = `INSERT INTO outbox_events (id, event_type, payload) VALUES ($1, $2, $3)`
	if _, err := tx.ExecContext(ctx, insertOutbox, uuid.NewString(), eventTypeUserRegistered, payload); err != nil {
		return models.User{}, err
	}

	if err := tx.Commit(); err != nil {
		return models.User{}, err
	}

	return user, nil
}

func (r *PostgresUserRepsitory) ListUsers(ctx context.Context) ([]models.User, error) {
	query := `SELECT id, email, role FROM users ORDER BY created_at DESC`

	var users []models.User

	rows, err := r.db.QueryContext(ctx, query)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		var user models.User

		err := rows.Scan(
			&user.ID,
			&user.Email,
			&user.Role,
		)

		if err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

func (r *PostgresUserRepsitory) GetUser(ctx context.Context, userId int) (models.User, error) {
	query := `SELECT id, email, role FROM users WHERE id = $1`

	var user models.User

	err := r.db.QueryRowContext(ctx, query, userId).Scan(
		&user.ID,
		&user.Email,
		&user.Role,
	)

	if err != nil {
		return models.User{}, err
	}

	return user, nil
}

func (r *PostgresUserRepsitory) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	query := `SELECT id, email, role, password FROM users WHERE email = $1`

	var user models.User

	err := r.db.QueryRowContext(
		ctx,
		query,
		email,
	).Scan(
		&user.ID,
		&user.Email,
		&user.Role,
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
