package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"pullrequest/pkg/models"
	"pullrequest/pkg/service"

	"github.com/gorilla/mux"
)

// API handles HTTP requests and routes.
type API struct {
	r       *mux.Router
	service *service.Service
}

// New creates and initializes a new API instance.
func New(service *service.Service) *API {
	api := API{}
	api.r = mux.NewRouter()
	api.service = service
	api.endpoints()
	return &api
}

// Router returns the request router.
func (api *API) Router() *mux.Router {
	return api.r
}

// Registration of API methods in the request router.
func (api *API) endpoints() {
	api.r.Use(api.loggingMiddleware)
	api.r.Use(api.headerMiddleware)

	api.r.HandleFunc("/team/add", api.createTeamHandler).Methods(http.MethodPost)
	api.r.HandleFunc("/team/get", api.getTeamHandler).Methods(http.MethodGet)

	api.r.HandleFunc("/users/setIsActive", api.setUserActiveHandler).Methods(http.MethodPost)
	api.r.HandleFunc("/users/getReview", api.getUserReviewsHandler).Methods(http.MethodGet)

	api.r.HandleFunc("/pullRequest/create", api.createPullRequestHandler).Methods(http.MethodPost)
	api.r.HandleFunc("/pullRequest/merge", api.mergePullRequestHandler).Methods(http.MethodPost)
	api.r.HandleFunc("/pullRequest/reassign", api.reassignReviewerHandler).Methods(http.MethodPost)
}

// createTeamHandler creates a new team with members.
func (api *API) createTeamHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TeamName string        `json:"team_name"`
		Members  []models.User `json:"members"`
	}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		slog.Error("createTeamHandler: failed to decode JSON", "err", err)
		api.errorResponse(w, models.APIError{Error: models.ErrorDetail{
			Code:    "BAD_REQUEST",
			Message: "Invalid JSON",
		}}, http.StatusBadRequest)
		return
	}

	team := models.Team{
		TeamName: req.TeamName,
		Members:  req.Members,
	}

	result, err := api.service.CreateTeam(r.Context(), team)
	if err != nil {
		slog.Error("createTeamHandler: failed to create team", "err", err, "team_name", req.TeamName)
		api.handleServiceError(w, err)
		return
	}

	response := map[string]interface{}{
		"team": result,
	}

	err = json.NewEncoder(w).Encode(response)
	if err != nil {
		slog.Error("createTeamHandler: failed to encode JSON", "err", err)
		api.handleServiceError(w, err)
		return
	}
}

// getTeamHandler returns a team with members.
func (api *API) getTeamHandler(w http.ResponseWriter, r *http.Request) {
	teamName := r.URL.Query().Get("team_name")
	if teamName == "" {
		api.errorResponse(w, models.APIError{Error: models.ErrorDetail{
			Code:    "BAD_REQUEST",
			Message: "team_name is required",
		}}, http.StatusBadRequest)
		return
	}

	team, err := api.service.GetTeam(r.Context(), teamName)
	if err != nil {
		slog.Error("getTeamHandler: failed to get team", "err", err, "team_name", teamName)
		api.handleServiceError(w, err)
		return
	}

	err = json.NewEncoder(w).Encode(team)
	if err != nil {
		slog.Error("getTeamHandler: failed to encode JSON", "err", err)
		api.handleServiceError(w, err)
		return
	}
}

// setUserActiveHandler sets user active flag.
func (api *API) setUserActiveHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserID   string `json:"user_id"`
		IsActive bool   `json:"is_active"`
	}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		slog.Error("setUserActiveHandler: failed to decode JSON", "err", err)
		api.errorResponse(w, models.APIError{Error: models.ErrorDetail{
			Code:    "BAD_REQUEST",
			Message: "Invalid JSON",
		}}, http.StatusBadRequest)
		return
	}

	user, err := api.service.SetUserActive(r.Context(), req.UserID, req.IsActive)
	if err != nil {
		slog.Error("setUserActiveHandler: failed to set user active", "err", err, "user_id", req.UserID)
		api.handleServiceError(w, err)
		return
	}

	response := map[string]interface{}{
		"user": user,
	}

	err = json.NewEncoder(w).Encode(response)
	if err != nil {
		slog.Error("setUserActiveHandler: failed to encode JSON", "err", err)
		api.handleServiceError(w, err)
		return
	}
}

// createPullRequestHandler creates a new PR and assigns reviewers.
func (api *API) createPullRequestHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PullRequestID   string `json:"pull_request_id"`
		PullRequestName string `json:"pull_request_name"`
		AuthorID        string `json:"author_id"`
	}
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		slog.Error("createPullRequestHandler: failed to decode JSON", "err", err)
		api.errorResponse(w, models.APIError{Error: models.ErrorDetail{
			Code:    "BAD_REQUEST",
			Message: "Invalid JSON",
		}}, http.StatusBadRequest)
		return
	}

	pr, err := api.service.CreatePullRequest(r.Context(), req.PullRequestID, req.PullRequestName, req.AuthorID)
	if err != nil {
		slog.Error("createPullRequestHandler: failed to create PR", "err", err, "pr_id", req.PullRequestID)
		api.handleServiceError(w, err)
		return
	}

	response := map[string]interface{}{
		"pr": pr,
	}

	err = json.NewEncoder(w).Encode(response)
	if err != nil {
		slog.Error("createPullRequestHandler: failed to encode JSON", "err", err)
		api.handleServiceError(w, err)
		return
	}
}

// mergePullRequestHandler merges a pull request.
func (api *API) mergePullRequestHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PullRequestID string `json:"pull_request_id"`
	}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		slog.Error("mergePullRequestHandler: failed to decode JSON", "err", err)
		api.errorResponse(w, models.APIError{Error: models.ErrorDetail{
			Code:    "BAD_REQUEST",
			Message: "Invalid JSON",
		}}, http.StatusBadRequest)
		return
	}

	pr, err := api.service.MergePullRequest(r.Context(), req.PullRequestID)
	if err != nil {
		slog.Error("mergePullRequestHandler: failed to merge PR", "err", err, "pr_id", req.PullRequestID)
		api.handleServiceError(w, err)
		return
	}

	response := map[string]interface{}{
		"pr": pr,
	}

	err = json.NewEncoder(w).Encode(response)
	if err != nil {
		slog.Error("mergePullRequestHandler: failed to encode JSON", "err", err)
		api.handleServiceError(w, err)
		return
	}
}

// reassignReviewerHandler reassigns a reviewer.
func (api *API) reassignReviewerHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PullRequestID string `json:"pull_request_id"`
		OldUserID     string `json:"old_user_id"`
	}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		slog.Error("reassignReviewerHandler: failed to decode JSON", "err", err)
		api.errorResponse(w, models.APIError{Error: models.ErrorDetail{
			Code:    "BAD_REQUEST",
			Message: "Invalid JSON",
		}}, http.StatusBadRequest)
		return
	}

	pr, replacedBy, err := api.service.ReassignReviewer(r.Context(), req.PullRequestID, req.OldUserID)
	if err != nil {
		slog.Error("reassignReviewerHandler: failed to reassign reviewer", "err", err, "pr_id", req.PullRequestID)
		api.handleServiceError(w, err)
		return
	}

	response := map[string]interface{}{
		"pr":          pr,
		"replaced_by": replacedBy,
	}

	err = json.NewEncoder(w).Encode(response)
	if err != nil {
		slog.Error("reassignReviewerHandler: failed to encode JSON", "err", err)
		api.handleServiceError(w, err)
		return
	}
}

// getUserReviewsHandler returns PRs where user is assigned as reviewer.
func (api *API) getUserReviewsHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		api.errorResponse(w, models.APIError{Error: models.ErrorDetail{
			Code:    "BAD_REQUEST",
			Message: "user_id is required",
		}}, http.StatusBadRequest)
		return
	}

	prs, err := api.service.GetUserReviews(r.Context(), userID)
	if err != nil {
		slog.Error("getUserReviewsHandler: failed to get user reviews", "err", err, "user_id", userID)
		api.handleServiceError(w, err)
		return
	}

	response := map[string]interface{}{
		"user_id":       userID,
		"pull_requests": prs,
	}

	err = json.NewEncoder(w).Encode(response)
	if err != nil {
		slog.Error("getUserReviewsHandler: failed to encode JSON", "err", err)
		api.handleServiceError(w, err)
		return
	}
}

// errorResponse sends error response.
func (api *API) errorResponse(w http.ResponseWriter, apiError models.APIError, status int) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(apiError)
}

// handleServiceError maps domain errors to HTTP errors.
func (api *API) handleServiceError(w http.ResponseWriter, err error) {
	switch domainErr := err.(type) {
	case models.DomainError:
		apiError := models.NewAPIError(domainErr)
		status := api.mapErrorToStatus(domainErr.Code)
		api.errorResponse(w, apiError, status)
	default:
		slog.Error("handleServiceError: internal error", "err", err)
		api.errorResponse(w, models.APIError{Error: models.ErrorDetail{
			Code:    "INTERNAL_ERROR",
			Message: "Internal server error",
		}}, http.StatusInternalServerError)
	}
}

// mapErrorToStatus maps domain error codes to HTTP status codes.
func (api *API) mapErrorToStatus(code models.ErrorCode) int {
	switch code {
	case models.CodeTeamExists, models.CodePRExists:
		return http.StatusBadRequest
	case models.CodePRMerged, models.CodeNotAssigned, models.CodeNoCandidate:
		return http.StatusConflict
	case models.CodeNotFound:
		return http.StatusNotFound
	default:
		return http.StatusInternalServerError
	}
}
