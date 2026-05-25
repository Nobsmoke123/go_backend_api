package services

import (
	"github.com/Nobsmoke123/go-backend-api/internals/models"
	"github.com/Nobsmoke123/go-backend-api/internals/repositories"
)

type ProjectService struct {
	repository repositories.ProjectRepository
}

func NewProjectService(repository repositories.ProjectRepository) *ProjectService {
	return &ProjectService{
		repository: repository,
	}
}

func (s *ProjectService) GetProjects() []models.Project {
	return s.repository.GetAll()
}

func (s *ProjectService) CreateProject(request models.CreateProjectRequest) models.Project {
	project := models.Project{
		Name:        request.Name,
		Description: request.Description,
		TechStack:   request.TechStack,
	}

	return s.repository.Create(project)
}
