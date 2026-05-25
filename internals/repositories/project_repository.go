package repositories

import "github.com/Nobsmoke123/go-backend-api/internals/models"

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

func (r *InMemoryProjectRepository) GetAll() []models.Project {
	return r.projects
}

func (r *InMemoryProjectRepository) Create(project models.Project) models.Project {
	project.ID = len(r.projects) + 1
	r.projects = append(r.projects, project)
	return project
}

type ProjectRepository interface {
	GetAll() []models.Project
	Create(project models.Project) models.Project
}
