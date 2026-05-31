package services

import (
	"context"
	"fmt"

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

func (s *ProjectService) GetProject(ctx context.Context, userId, projectId int) (models.Project, error) {
	return s.repository.GetProject(ctx, userId, projectId)
}

func (s *ProjectService) DeleteProject(ctx context.Context, userId, projectId int) (string, error) {
	err := s.repository.DeleteProject(ctx, userId, projectId)

	if err != nil {
		return "", err
	}

	return fmt.Sprintf("Project with id \"%d\" successfully deleted.", projectId), nil
}

func (s *ProjectService) UpdateProject(ctx context.Context, userId, projectId int, request models.UpdateProjectRequest) (models.Project, error) {
	project, err := s.repository.UpdateProject(ctx, userId, projectId, request)

	if err != nil {
		return models.Project{}, nil
	}

	return project, nil
}
