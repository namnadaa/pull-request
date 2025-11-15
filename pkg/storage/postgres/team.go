package postgres

import (
	"context"
	"fmt"
	"pullrequest/pkg/models"
)

// CreateTeam creates a team and its members.
func (ps *PostgresStorage) CreateTeam(ctx context.Context, team models.Team) (*models.Team, error) {
	tx, err := ps.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var exists bool
	err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM teams WHERE team_name = $1)`, team.TeamName).Scan(&exists)
	if err != nil {
		return nil, fmt.Errorf("failed to check team existence: %w", err)
	}
	if exists {
		return nil, models.ErrTeamExists
	}

	_, err = tx.Exec(ctx, `INSERT INTO teams (team_name) VALUES ($1)`, team.TeamName)
	if err != nil {
		return nil, fmt.Errorf("failed to create team: %w", err)
	}

	for _, member := range team.Members {
		_, err = tx.Exec(ctx, `
			INSERT INTO users (user_id, username, team_name, is_active)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (user_id) DO UPDATE SET
				username = EXCLUDED.username,
				team_name = EXCLUDED.team_name,
				is_active = EXCLUDED.is_active
		`, member.UserID, member.Username, team.TeamName, member.IsActive)
		if err != nil {
			return nil, fmt.Errorf("failed to create/update user %s: %w", member.UserID, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return &team, nil
}

// GetTeam gets a team with members.
func (ps *PostgresStorage) GetTeam(ctx context.Context, teamName string) (*models.Team, error) {
	var team models.Team
	team.TeamName = teamName

	exists, err := ps.TeamExists(ctx, teamName)
	if err != nil {
		return nil, fmt.Errorf("failed to check if the command exists: %w", err)
	}
	if !exists {
		return nil, models.ErrNotFound
	}

	rows, err := ps.db.Query(ctx, `
		SELECT user_id, username, is_active
		FROM users
		WHERE team_name = $1
		ORDER BY user_id
	`, teamName)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query for GetTeam: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var member models.User
		err = rows.Scan(&member.UserID, &member.Username, &member.IsActive)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user row: %w", err)
		}
		member.TeamName = teamName
		team.Members = append(team.Members, member)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return &team, nil
}

// TeamExists checks the existence of the team.
func (ps *PostgresStorage) TeamExists(ctx context.Context, teamName string) (bool, error) {
	var exists bool
	err := ps.db.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM teams WHERE team_name = $1)
	`, teamName).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check team existence: %w", err)
	}
	return exists, nil
}
