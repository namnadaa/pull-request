package postgres

import (
	"context"
	"fmt"
	"pullrequest/pkg/models"

	"github.com/jackc/pgx/v4"
)

// SetUserActive sets the user's activity flag.
func (ps *PostgresStorage) SetUserActive(ctx context.Context, userID string, isActive bool) (*models.User, error) {
	var user models.User
	err := ps.db.QueryRow(ctx, `
        UPDATE users 
        SET is_active = $1
        WHERE user_id = $2
        RETURNING user_id, username, team_name, is_active
    `, isActive, userID).Scan(
		&user.UserID,
		&user.Username,
		&user.TeamName,
		&user.IsActive,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, models.ErrNotFound
		}
		return nil, fmt.Errorf("failed to update user activity: %w", err)
	}
	return &user, nil
}

// GetUser gets the user by ID.
func (ps *PostgresStorage) GetUser(ctx context.Context, userID string) (*models.User, error) {
	var user models.User
	err := ps.db.QueryRow(ctx, `
        SELECT user_id, username, team_name, is_active
        FROM users 
        WHERE user_id = $1
    `, userID).Scan(
		&user.UserID,
		&user.Username,
		&user.TeamName,
		&user.IsActive,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, models.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return &user, nil
}

// GetActiveTeamMembers gets the active team members (excluding the specified users).
func (ps *PostgresStorage) GetActiveTeamMembers(ctx context.Context, teamName string, excludeUserIDs ...string) ([]models.User, error) {
	query := `
        SELECT user_id, username, team_name, is_active
        FROM users 
        WHERE team_name = $1 AND is_active = true
    `

	args := []interface{}{teamName}

	// Добавляем условия для исключения пользователей.
	if len(excludeUserIDs) > 0 {
		query += " AND user_id NOT IN ("
		for i, excludedID := range excludeUserIDs {
			if i > 0 {
				query += ","
			}
			query += fmt.Sprintf("$%d", i+2)
			args = append(args, excludedID)
		}
		query += ")"
	}

	query += " ORDER BY user_id"

	rows, err := ps.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query for GetActiveTeamMembers: %w", err)
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		err = rows.Scan(&user.UserID, &user.Username, &user.TeamName, &user.IsActive)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user row: %w", err)
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return users, nil
}

// GetUserTeam gets the name of the user's team.
func (ps *PostgresStorage) GetUserTeam(ctx context.Context, userID string) (string, error) {
	var teamName string
	err := ps.db.QueryRow(ctx, `
        SELECT team_name 
        FROM users 
        WHERE user_id = $1
    `, userID).Scan(&teamName)
	if err != nil {
		if err == pgx.ErrNoRows {
			return "", models.ErrNotFound
		}
		return "", fmt.Errorf("failed to get user team: %w", err)
	}
	return teamName, nil
}
