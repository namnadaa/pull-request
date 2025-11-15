package postgres

import (
	"context"
	"fmt"
	"pullrequest/pkg/models"
	"time"

	"github.com/jackc/pgx/v4"
)

// CreatePullRequest creates a PR and appoints reviewers.
func (ps *PostgresStorage) CreatePullRequest(ctx context.Context, pr models.PullRequest, reviewers []string) (*models.PullRequest, error) {
	tx, err := ps.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var exists bool
	err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pull_requests WHERE pull_request_id = $1)`, pr.PullRequestID).Scan(&exists)
	if err != nil {
		return nil, fmt.Errorf("failed to check PR existence: %w", err)
	}
	if exists {
		return nil, models.ErrPRExists
	}

	_, err = tx.Exec(ctx, `
        INSERT INTO pull_requests (pull_request_id, pull_request_name, author_id, status)
        VALUES ($1, $2, $3, $4)
    `, pr.PullRequestID, pr.PullRequestName, pr.AuthorID, pr.Status)
	if err != nil {
		return nil, fmt.Errorf("failed to create pull request: %w", err)
	}

	for _, reviewerID := range reviewers {
		_, err = tx.Exec(ctx, `
            INSERT INTO pull_request_reviewers (pull_request_id, reviewer_id)
            VALUES ($1, $2)
        `, pr.PullRequestID, reviewerID)
		if err != nil {
			return nil, fmt.Errorf("failed to assign reviewer %s: %w", reviewerID, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	pr.AssignedReviewers = reviewers
	return &pr, nil
}

// GetPullRequest receives a PR with assigned reviewers.
func (ps *PostgresStorage) GetPullRequest(ctx context.Context, prID string) (*models.PullRequest, error) {
	var pr models.PullRequest
	err := ps.db.QueryRow(ctx, `
        SELECT pull_request_id, pull_request_name, author_id, status, created_at, merged_at
        FROM pull_requests 
        WHERE pull_request_id = $1
    `, prID).Scan(
		&pr.PullRequestID,
		&pr.PullRequestName,
		&pr.AuthorID,
		&pr.Status,
		&pr.CreatedAt,
		&pr.MergedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, models.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get pull request: %w", err)
	}

	rows, err := ps.db.Query(ctx, `
        SELECT reviewer_id 
        FROM pull_request_reviewers 
        WHERE pull_request_id = $1
        ORDER BY reviewer_id
    `, prID)
	if err != nil {
		return nil, fmt.Errorf("failed to get reviewers: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var reviewerID string
		err = rows.Scan(&reviewerID)
		if err != nil {
			return nil, fmt.Errorf("failed to scan reviewer row: %w", err)
		}
		pr.AssignedReviewers = append(pr.AssignedReviewers, reviewerID)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return &pr, nil
}

// UpdatePRStatus updates the PR status (for merge operation).
func (ps *PostgresStorage) UpdatePRStatus(ctx context.Context, prID string, status models.PullRequestStatus, mergedAt *time.Time) (*models.PullRequest, error) {
	var pr models.PullRequest

	query := `
        UPDATE pull_requests 
        SET status = $1, merged_at = $2
        WHERE pull_request_id = $3
        RETURNING pull_request_id, pull_request_name, author_id, status, created_at, merged_at
    `

	err := ps.db.QueryRow(ctx, query, status, mergedAt, prID).Scan(
		&pr.PullRequestID,
		&pr.PullRequestName,
		&pr.AuthorID,
		&pr.Status,
		&pr.CreatedAt,
		&pr.MergedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, models.ErrNotFound
		}
		return nil, fmt.Errorf("failed to update PR status: %w", err)
	}

	rows, err := ps.db.Query(ctx, `
        SELECT reviewer_id 
        FROM pull_request_reviewers 
        WHERE pull_request_id = $1
        ORDER BY reviewer_id
    `, prID)
	if err != nil {
		return nil, fmt.Errorf("failed to get reviewers: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var reviewerID string
		err = rows.Scan(&reviewerID)
		if err != nil {
			return nil, fmt.Errorf("failed to scan reviewer row: %w", err)
		}
		pr.AssignedReviewers = append(pr.AssignedReviewers, reviewerID)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return &pr, nil
}

// ReassignReviewer reassigns the reviewer.
func (ps *PostgresStorage) ReassignReviewer(ctx context.Context, prID, oldReviewerID, newReviewerID string) (*models.PullRequest, error) {
	tx, err := ps.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	result, err := tx.Exec(ctx, `
        DELETE FROM pull_request_reviewers 
        WHERE pull_request_id = $1 AND reviewer_id = $2
    `, prID, oldReviewerID)
	if err != nil {
		return nil, fmt.Errorf("failed to remove old reviewer: %w", err)
	}

	if result.RowsAffected() == 0 {
		return nil, models.ErrNotAssigned
	}

	_, err = tx.Exec(ctx, `
        INSERT INTO pull_request_reviewers (pull_request_id, reviewer_id)
        VALUES ($1, $2)
    `, prID, newReviewerID)
	if err != nil {
		return nil, fmt.Errorf("failed to assign new reviewer: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return ps.GetPullRequest(ctx, prID)
}

// GetPRsByReviewer gets a PR where the user is assigned as a reviewer.
func (ps *PostgresStorage) GetPRsByReviewer(ctx context.Context, reviewerID string) ([]models.PullRequestShort, error) {
	rows, err := ps.db.Query(ctx, `
        SELECT pr.pull_request_id, pr.pull_request_name, pr.author_id, pr.status
        FROM pull_requests pr
        JOIN pull_request_reviewers prr ON pr.pull_request_id = prr.pull_request_id
        WHERE prr.reviewer_id = $1
        ORDER BY pr.created_at DESC
    `, reviewerID)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query for GetPRsByReviewer: %w", err)
	}
	defer rows.Close()

	var prs []models.PullRequestShort
	for rows.Next() {
		var pr models.PullRequestShort
		err = rows.Scan(
			&pr.PullRequestID,
			&pr.PullRequestName,
			&pr.AuthorID,
			&pr.Status,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan PR row: %w", err)
		}
		prs = append(prs, pr)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return prs, nil
}

// PRExists verifies the existence of PR.
func (ps *PostgresStorage) PRExists(ctx context.Context, prID string) (bool, error) {
	var exists bool
	err := ps.db.QueryRow(ctx, `
        SELECT EXISTS(SELECT 1 FROM pull_requests WHERE pull_request_id = $1)
    `, prID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check PR existence: %w", err)
	}
	return exists, nil
}
