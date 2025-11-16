package models

import "fmt"

// ErrorCode type for error codes.
type ErrorCode string

const (
	CodeTeamExists  ErrorCode = "TEAM_EXISTS"
	CodePRExists    ErrorCode = "PR_EXISTS"
	CodePRMerged    ErrorCode = "PR_MERGED"
	CodeNotAssigned ErrorCode = "NOT_ASSIGNED"
	CodeNoCandidate ErrorCode = "NO_CANDIDATE"
	CodeNotFound    ErrorCode = "NOT_FOUND"
)

// DomainError domain error.
type DomainError struct {
	Code    ErrorCode
	Message string
	Entity  string
}

func (e DomainError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Predefined errors.
var (
	ErrTeamExists = DomainError{
		Code:    CodeTeamExists,
		Message: "team name already exists",
		Entity:  "team",
	}

	ErrPRExists = DomainError{
		Code:    CodePRExists,
		Message: "PR id already exists",
		Entity:  "pull_request",
	}

	ErrPRMerged = DomainError{
		Code:    CodePRMerged,
		Message: "cannot reassign on merged PR",
		Entity:  "pull_request",
	}

	ErrNotAssigned = DomainError{
		Code:    CodeNotAssigned,
		Message: "reviewer is not assigned to this PR",
		Entity:  "pull_request",
	}

	ErrNoCandidate = DomainError{
		Code:    CodeNoCandidate,
		Message: "no active replacement candidate in team",
		Entity:  "user",
	}

	ErrNotFound = DomainError{
		Code:    CodeNotFound,
		Message: "resource not found",
		Entity:  "",
	}
)

// ErrorDetail represents error response details.
type ErrorDetail struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
}

// ApiError structure for HTTP responses.
type APIError struct {
	Error ErrorDetail `json:"error"`
}

// NewAPIError creates an ApiError from a DomainError.
func NewAPIError(domainErr DomainError) APIError {
	var apiErr APIError
	apiErr.Error.Code = domainErr.Code
	apiErr.Error.Message = domainErr.Message
	return apiErr
}
