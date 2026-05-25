package repositories

import (
	"context"
	"database/sql"

	"github.com/Nobsmoke123/go-backend-api/internals/models"
	"github.com/lib/pq"
)

type PostgresProjectRepisotory struct {
	db *sql.DB
}

func NewPostgreProjectRepository(db *sql.DB) *PostgresProjectRepisotory {
	return &PostgresProjectRepisotory{
		db: db,
	}
}

func (r *PostgresProjectRepisotory) GetAll(ctx context.Context) ([]models.Project, error) {
	query := `SELECT id, name, description, tech_stack FROM projects`

	rows, err := r.db.QueryContext(ctx, query)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var projects []models.Project // creates project array

	for rows.Next() {
		var project models.Project

		err := rows.Scan(
			&project.ID,
			&project.Name,
			&project.Description,
			pq.Array(&project.TechStack),
		)

		if err != nil {
			return nil, err
		}

		projects = append(projects, project)
	}

	return projects, nil
}

func (r *PostgresProjectRepisotory) Create(ctx context.Context, project models.Project) (models.Project, error) {
	query := `INSERT INTO projects (name, description, tech_stack) VALUES($1, $2, $3) RETURNING id`

	err := r.db.QueryRowContext(
		ctx,
		query,
		project.Name,
		project.Description,
		pq.Array(project.TechStack),
	).Scan(&project.ID)

	if err != nil {
		return models.Project{}, err
	}

	return project, nil
}
