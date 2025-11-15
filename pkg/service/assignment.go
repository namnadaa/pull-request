package service

import (
	"context"
	"fmt"
	"pullrequest/pkg/models"
	"time"
)

// CreatePullRequest creates PR and appoints reviewers according to business rules.
func (s *Service) CreatePullRequest(ctx context.Context, id, name, authorID string) (*models.PullRequest, error) {
	author, err := s.userRepo.GetUser(ctx, authorID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	teamMembers, err := s.userRepo.GetActiveTeamMembers(ctx, author.TeamName, authorID)
	if err != nil {
		return nil, fmt.Errorf("failed to get active team members: %w", err)
	}

	reviewers := s.selectRandomReviewers(teamMembers, 2)

	pr := models.PullRequest{
		PullRequestID:   id,
		PullRequestName: name,
		AuthorID:        authorID,
		Status:          models.StatusOpen,
		CreatedAt:       time.Now(),
	}

	return s.prRepo.CreatePullRequest(ctx, pr, reviewers)
}

// MergePullRequest merges PR.
func (s *Service) MergePullRequest(ctx context.Context, prID string) (*models.PullRequest, error) {
	pr, err := s.prRepo.GetPullRequest(ctx, prID)
	if err != nil {
		return nil, fmt.Errorf("failed to get pull request: %w", err)
	}

	if pr.Status == models.StatusMerged {
		return pr, nil
	}

	now := time.Now()
	return s.prRepo.UpdatePRStatus(ctx, prID, models.StatusMerged, &now)
}

// ReassignReviewer reassigns the reviewer according to business rules.
func (s *Service) ReassignReviewer(ctx context.Context, prID, oldReviewerID string) (*models.PullRequest, string, error) {
	pr, err := s.prRepo.GetPullRequest(ctx, prID)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get pull request: %w", err)
	}

	if pr.Status == models.StatusMerged {
		return nil, "", models.ErrPRMerged
	}

	if !contains(pr.AssignedReviewers, oldReviewerID) {
		return nil, "", models.ErrNotAssigned
	}

	oldReviewerTeam, err := s.userRepo.GetUserTeam(ctx, oldReviewerID)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get user team: %w", err)
	}

	exclude := append([]string{pr.AuthorID, oldReviewerID}, pr.AssignedReviewers...)
	candidates, err := s.userRepo.GetActiveTeamMembers(ctx, oldReviewerTeam, exclude...)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get active team members: %w", err)
	}

	if len(candidates) == 0 {
		return nil, "", models.ErrNoCandidate
	}

	newReviewer := candidates[s.rand.Intn(len(candidates))]

	updatedPR, err := s.prRepo.ReassignReviewer(ctx, prID, oldReviewerID, newReviewer.UserID)
	if err != nil {
		return nil, "", fmt.Errorf("failed to reassign reviewer: %w", err)
	}

	return updatedPR, newReviewer.UserID, nil
}

// selectRandomReviewers selects random reviewers.
func (s *Service) selectRandomReviewers(users []models.User, max int) []string {
	if len(users) == 0 {
		return []string{}
	}

	if len(users) <= max {
		max = len(users)
	}

	shuffled := make([]models.User, len(users))
	copy(shuffled, users)
	s.rand.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})

	var reviewers []string
	for i := 0; i < max; i++ {
		reviewers = append(reviewers, shuffled[i].UserID)
	}

	return reviewers
}

// contains checks whether the massim contains a string.
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
