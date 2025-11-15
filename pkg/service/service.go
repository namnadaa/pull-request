package service

import (
	"context"
	"math/rand"
	"pullrequest/pkg/models"
	"pullrequest/pkg/storage"
	"time"
)

type Service struct {
	teamRepo storage.TeamRepository
	userRepo storage.UserRepository
	prRepo   storage.PullRequestRepository
	rand     *rand.Rand
}

func NewService(teamRepo storage.TeamRepository, userRepo storage.UserRepository, prRepo storage.PullRequestRepository) *Service {
	return &Service{
		teamRepo: teamRepo,
		userRepo: userRepo,
		prRepo:   prRepo,
		rand:     rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// CreateTeam creates a team.
func (s *Service) CreateTeam(ctx context.Context, team models.Team) (*models.Team, error) {
	return s.teamRepo.CreateTeam(ctx, team)
}

// GetTeam gets the command.
func (s *Service) GetTeam(ctx context.Context, teamName string) (*models.Team, error) {
	return s.teamRepo.GetTeam(ctx, teamName)
}

// SetUserActive sets the user's activity.
func (s *Service) SetUserActive(ctx context.Context, userID string, isActive bool) (*models.User, error) {
	return s.userRepo.SetUserActive(ctx, userID, isActive)
}

// GetUserReviews gets the user's PR as a reviewer.
func (s *Service) GetUserReviews(ctx context.Context, userID string) ([]models.PullRequestShort, error) {
	return s.prRepo.GetPRsByReviewer(ctx, userID)
}
