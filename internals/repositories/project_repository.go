package repositories

import (
	"context"

	"github.com/Nobsmoke123/go-backend-api/internals/models"
)

type ProjectRepository interface {
	GetProject(ctx context.Context, userId, projectId int) (models.Project, error)
	GetAll(ctx context.Context, userId int) ([]models.Project, error)
	Create(ctx context.Context, userId int, project models.Project) (models.Project, error)
	DeleteProject(ctx context.Context, userId, projectId int) error
	UpdateProject(ctx context.Context, userId, projectId int, request models.UpdateProjectRequest) (models.Project, error)
}

type InMemoryProjectRepository struct {
	projects []models.Project
}

func NewInMemoryProjectRepository() *InMemoryProjectRepository {
	return &InMemoryProjectRepository{
		projects: []models.Project{
			{
				ID:          1,
				Name:        "Devflow",
				Description: "Developer collaboration platform",
				TechStack: []string{
					"Go",
					"Python",
					"TypeScript",
					"JavaScript",
				},
			},
		},
	}
}

func (r *InMemoryProjectRepository) GetAll(ctx context.Context) ([]models.Project, error) {
	return r.projects, nil
}

func (r *InMemoryProjectRepository) Create(ctx context.Context, project models.Project) (models.Project, error) {
	project.ID = len(r.projects) + 1
	r.projects = append(r.projects, project)
	return project, nil
}
