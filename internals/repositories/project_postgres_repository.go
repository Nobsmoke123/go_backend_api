package repositories

import (
	"context"
	"database/sql"
	"fmt"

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
) (models.Project, error) {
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
	query := `SELECT id, name, description, tech_stack, user_id FROM projects WHERE user_id=$1 AND deleted_at IS NULL`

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
			&project.UserId,
		)

		if err != nil {
			return nil, err
		}

		projects = append(projects, project)
	}

	if err := rows.Err(); err != nil {
		return nil, err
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

func (r *PostgresProjectRepisotory) UpdateProject(ctx context.Context, userId, projectId int, request models.UpdateProjectRequest) (models.Project, error) {
	query := `UPDATE projects 
	SET 
	name = COALESCE($1, name),
	description = COALESCE($2, description),
	tech_stack = COALESCE($3, tech_stack) 
	wHERE id=$4 AND user_id=$5 AND deleted_at IS NULL`

	var project models.Project

	var name, description interface{}
	var techStack interface{}

	if request.Name != nil {
		name = *request.Name
	}

	if request.Description != nil {
		description = *request.Description
	}

	if request.TechStack != nil {
		techStack = pq.Array(*request.TechStack)
	}

	result, err := r.db.ExecContext(
		ctx,
		query,
		name,
		description,
		techStack,
		projectId,
		userId,
	)

	if err != nil {
		return models.Project{}, err
	}

	n, err := result.RowsAffected()

	if err != nil {
		return models.Project{}, err
	}

	if n == 0 {
		return models.Project{}, fmt.Errorf("Project with 'id' '%d' not found.", projectId)
	}

	query = `SELECT id, name, description, tech_stack, user_id FROM projects WHERE id=$1 AND deleted_at IS NULL`

	err = r.db.QueryRowContext(ctx, query, projectId).Scan(
		&project.ID,
		&project.Name,
		&project.Description,
		pq.Array(&project.TechStack),
		&project.UserId,
	)

	if err != nil {
		return models.Project{}, err
	}

	return project, nil
}

func (r *PostgresProjectRepisotory) DeleteProject(ctx context.Context, userId, projectId int) error {
	query := `UPDATE projects SET deleted_at = NOW() WHERE id=$1 AND user_id=$2`

	result, err := r.db.ExecContext(ctx, query, projectId, userId)

	if err != nil {
		return err
	}

	n, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if n == 0 {
		// return sql.ErrNoRows
		return fmt.Errorf("Project with 'id' '%d' not found.", projectId)
	}

	return nil
}
