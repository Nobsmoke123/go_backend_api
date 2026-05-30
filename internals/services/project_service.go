package services

import (
	"context"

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

func (s *ProjectService) ListProjects(
	ctx context.Context,
	userId int,
) ([]models.Project, error) {
	return s.repository.GetAll(ctx, userId)
}

func (s *ProjectService) CreateProject(
	ctx context.Context,
	userId int,
	request models.CreateProjectRequest,
) (models.Project, error) {
	project := models.Project{
		Name:        request.Name,
		Description: request.Description,
		TechStack:   request.TechStack,
		UserId:      userId,
	}

	return s.repository.Create(ctx, userId, project)
}

func (s *ProjectService) GetProject(ctx context.Context, userId int, projectId int) (models.Project, error) {
	return s.repository.GetProject(ctx, userId, projectId)
}
