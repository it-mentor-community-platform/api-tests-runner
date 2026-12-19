package testrun

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/it-mentor-community-platform/api-tests-runner/internal/logger"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service}
}

// Create creates a new test run.
//
//	@Summary		Create test run
//	@Description		Creates a new test run using the provided input.
//	@Accept			json
//	@Produce		json
//	@Param			input		body		CreateInput	true	"Test run creation input"
//	@Success		201		{object}	testrun.TestRun
//	@Failure		400		{string}	string			"Bad request"
//	@Failure		500		{string}	string			"Internal server error"
//	@Router			/tests		[post]
func (h *Handler) Create(resp http.ResponseWriter, req *http.Request) {
	var input CreateInput

	if err := json.NewDecoder(req.Body).Decode(&input); err != nil {
		logger.Error("Failed to parse request", "error", err)
		http.Error(resp, "Bad request", http.StatusBadRequest)
		return
	}

	if errs := input.Validate(); len(errs) > 0 {
		logger.Error("Invalid create test run request", "errors", errors.Join(errs...), "input", input)
		http.Error(resp, "Bad request", http.StatusBadRequest)
		return
	}

	testRun, err := h.service.Create(req.Context(), input)

	if err != nil {
		logger.Error("Failed to create test run", "error", err, "input", input)
		http.Error(resp, "Internal server error", http.StatusInternalServerError)
		return
	}

	resp.Header().Set("Content-Type", "application/json")
	resp.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(resp).Encode(testRun); err != nil {
		logger.Error("Failed to encode test run", "error", err, "testRun", testRun)
		http.Error(resp, "Internal server error", http.StatusInternalServerError)
		return
	}
}

// FindByID retrieves a test run by its ID.
//
//	@Summary	Find test run by ID
//	@Description 	Retrieves a test run using its UUID.
//	@Produce     	json
//	@Param       	id		path		string	true	"Test run ID (UUID)"
//	@Success     	200		{object}	testrun.TestRun
//	@Failure     	400		{string} 	string		"Bad request"
//	@Failure     	404 		{string} 	string 		"Not found"
//	@Failure     	500 		{string} 	string 		"Internal server error"
//	@Router      	/tests/{id}	[get]
func (h *Handler) FindByID(resp http.ResponseWriter, req *http.Request) {
	reqID := req.PathValue("id")
	id, err := uuid.Parse(reqID)

	if err != nil {
		logger.Error("Failed to parse request id", "error", err, "id", reqID)
		http.Error(resp, "Bad request", http.StatusBadRequest)
		return
	}

	testRun, err := h.service.FindByID(req.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			http.Error(resp, "Not found", http.StatusNotFound)
			return
		}
		logger.Error("Failed to find test run", "error", err, "id", id)
		http.Error(resp, "Internal server error", http.StatusInternalServerError)
		return
	}

	resp.Header().Set("Content-Type", "application/json")
	resp.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(resp).Encode(testRun); err != nil {
		logger.Error("Failed to encode test run", "error", err, "testRun", testRun)
		http.Error(resp, "Internal server error", http.StatusInternalServerError)
		return
	}
}

// List retrieves test runs matching the provided filters.
//
//	@Summary	List test runs
//	@Description	Retrieves test runs with optional filtering.
//	@Produce     	json
//	@Param       	deployBaseUrl		query		string				false	"Deployment base URL"
//	@Param       	telegramUsername	query		string				false	"Telegram username"
//	@Param       	telegramUserId		query		int				false	"Telegram user ID"
//	@Param       	githubUsername		query		string				false	"GitHub username"
//	@Param       	githubRepository	query		string				false	"GitHub repository"
//	@Param       	projectLanguage		query		string				false	"Project language"
//	@Param       	projectName		query		testrun.TestRunProjectName	false	"Project name"
//	@Param       	status			query		testrun.TestRunStatus		false	"Test run status"
//	@Success     	200			{array}		testrun.TestRun
//	@Failure     	400			{string}	string					"Bad request"
//	@Failure     	500			{string}	string					"Internal server error"
//	@Router      	/tests			[get]
func (h *Handler) List(resp http.ResponseWriter, req *http.Request) {
	q := req.URL.Query()

	tgIDParam := emptyToNil(q.Get("telegramUserId"))
	var tgID *int64
	if tgIDParam != nil {
		id, err := strconv.ParseInt(*tgIDParam, 10, 64)
		if err != nil {
			logger.Error("Failed to convert string to int64", "error", err, "id", *tgIDParam)
			http.Error(resp, "Bad request", http.StatusBadRequest)
			return
		}
		tgID = &id
	}

	statusParam := emptyToNil(q.Get("status"))
	var status *TestRunStatus
	if statusParam != nil {
		s := TestRunStatus(*statusParam)

		if err := s.Validate(); err != nil {
			logger.Error("Failed to parse test run status", "error", err, "status", *statusParam)
			http.Error(resp, "Bad request", http.StatusBadRequest)
			return
		}

		status = &s
	}

	filters := filters{
		DeployBaseURL:    emptyToNil(q.Get("deployBaseUrl")),
		TelegramUsername: emptyToNil(q.Get("telegramUsername")),
		TelegramUserID:   tgID,
		GithubUsername:   emptyToNil(q.Get("githubUsername")),
		GithubRepository: emptyToNil(q.Get("githubRepository")),
		ProjectLanguage:  emptyToNil(q.Get("projectLanguage")),
		ProjectName:      emptyToNil(q.Get("projectName")),
		Status:           status,
	}

	testRuns, err := h.service.List(req.Context(), filters)
	if err != nil {
		logger.Error("Failed to find test runs", "error", err, "filters", filters)
		http.Error(resp, "Internal server error", http.StatusInternalServerError)
		return
	}

	resp.Header().Set("Content-Type", "application/json")
	resp.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(resp).Encode(testRuns); err != nil {
		logger.Error("Failed to encode test runs", "error", err, "testRuns", testRuns)
		http.Error(resp, "Internal server error", http.StatusInternalServerError)
		return
	}
}

func emptyToNil(s string) *string {
	if len(s) == 0 || s == "" {
		return nil
	}
	return &s
}
