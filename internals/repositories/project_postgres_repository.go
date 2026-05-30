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

func (r *PostgresProjectRepisotory) GetProject(
	ctx context.Context,
	userId int,
	projectId int,
)(models.Project, error) {
	query := `SELECT id, name, description, tech_stack FROM projects WHERE user_id=$1 AND id=$2 ORDER BY id ASC`

	var project models.Project

	err := r.db.QueryRowContext(ctx, query, userId, projectId).Scan(
		&project.ID,
		&project.Name,
		&project.Description,
		pq.Array(&project.TechStack),
	)

	if err != nil {
		return models.Project{}, err
	}

	return project, nil
}

func (r *PostgresProjectRepisotory) GetAll(
	ctx context.Context,
	userId int,
) ([]models.Project, error) {
	query := `SELECT id, name, description, tech_stack FROM projects WHERE user_id=$1`

	rows, err := r.db.QueryContext(ctx, query, userId)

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

func (r *PostgresProjectRepisotory) Create(
	ctx context.Context,
	userId int,
	project models.Project,
) (models.Project, error) {
	query := `INSERT INTO projects (name, description, tech_stack, user_id) VALUES($1, $2, $3, $4) RETURNING id`

	err := r.db.QueryRowContext(
		ctx,
		query,
		project.Name,
		project.Description,
		pq.Array(project.TechStack),
		userId,
	).Scan(&project.ID)

	if err != nil {
		return models.Project{}, err
	}

	return project, nil
}
