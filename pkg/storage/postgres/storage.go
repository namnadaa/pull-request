package postgres

import (
	"context"
	"pullrequest/pkg/models"
	"time"
)

// TeamRepository team management.
type TeamRepository interface {
	CreateTeam(ctx context.Context, team models.Team) (*models.Team, error)
	GetTeam(ctx context.Context, teamName string) (*models.Team, error)
	TeamExists(ctx context.Context, teamName string) (bool, error)
}

// UserRepository user management.
type UserRepository interface {
	SetUserActive(ctx context.Context, userID string, isActive bool) (*models.User, error)
	GetUser(ctx context.Context, userID string) (*models.User, error)
	GetActiveTeamMembers(ctx context.Context, teamName string, excludeUserIDs ...string) ([]models.User, error)
	GetUserTeam(ctx context.Context, userID string) (string, error)
}

// PullRequestRepository PR management.
type PullRequestRepository interface {
	CreatePullRequest(ctx context.Context, pr models.PullRequest, reviewers []string) (*models.PullRequest, error)
	GetPullRequest(ctx context.Context, prID string) (*models.PullRequest, error)
	UpdatePRStatus(ctx context.Context, prID string, status models.PullRequestStatus, mergedAt *time.Time) (*models.PullRequest, error)
	ReassignReviewer(ctx context.Context, prID, oldReviewerID, newReviewerID string) (*models.PullRequest, error)
	GetPRsByReviewer(ctx context.Context, reviewerID string) ([]models.PullRequestShort, error)
	PRExists(ctx context.Context, prID string) (bool, error)
}
