package httpapi

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"taskforge/internal/domain"
	"taskforge/internal/usecase"
)

type Handler struct {
	auth    usecase.AuthService
	teams   usecase.TeamService
	tasks   usecase.TaskService
	reports usecase.ReportService
}

func NewHandler(auth usecase.AuthService, teams usecase.TeamService, tasks usecase.TaskService, reports usecase.ReportService) Handler {
	return Handler{auth: auth, teams: teams, tasks: tasks, reports: reports}
}

func (h Handler) register(w http.ResponseWriter, r *http.Request) {
	var input usecase.RegisterInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, err)
		return
	}
	result, err := h.auth.Register(r.Context(), input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (h Handler) login(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, err)
		return
	}
	result, err := h.auth.Login(r.Context(), input.Email, input.Password)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h Handler) createTeam(w http.ResponseWriter, r *http.Request) {
	userID, _ := UserID(r)
	var input struct {
		Name string `json:"name"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, err)
		return
	}
	team, err := h.teams.Create(r.Context(), userID, input.Name)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, team)
}

func (h Handler) listTeams(w http.ResponseWriter, r *http.Request) {
	userID, _ := UserID(r)
	teams, err := h.teams.List(r.Context(), userID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, teams)
}

func (h Handler) invite(w http.ResponseWriter, r *http.Request) {
	userID, _ := UserID(r)
	teamID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	var input struct {
		Email string          `json:"email"`
		Role  domain.TeamRole `json:"role"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, err)
		return
	}
	if err := h.teams.Invite(r.Context(), userID, teamID, input.Email, input.Role); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h Handler) createTask(w http.ResponseWriter, r *http.Request) {
	userID, _ := UserID(r)
	var input usecase.CreateTaskInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, err)
		return
	}
	task, err := h.tasks.Create(r.Context(), userID, input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, task)
}

func (h Handler) listTasks(w http.ResponseWriter, r *http.Request) {
	userID, _ := UserID(r)
	filter, err := parseTaskFilter(r)
	if err != nil {
		writeError(w, err)
		return
	}
	tasks, err := h.tasks.List(r.Context(), userID, filter)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tasks)
}

func (h Handler) updateTask(w http.ResponseWriter, r *http.Request) {
	userID, _ := UserID(r)
	taskID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	input, err := decodeUpdateTask(r)
	if err != nil {
		writeError(w, err)
		return
	}
	task, err := h.tasks.Update(r.Context(), userID, taskID, input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, task)
}

func (h Handler) taskHistory(w http.ResponseWriter, r *http.Request) {
	userID, _ := UserID(r)
	taskID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	history, err := h.tasks.History(r.Context(), userID, taskID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, history)
}

func (h Handler) teamSummary(w http.ResponseWriter, r *http.Request) {
	result, err := h.reports.TeamSummaryDoneLast7(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h Handler) topCreators(w http.ResponseWriter, r *http.Request) {
	month := time.Now().UTC()
	if raw := r.URL.Query().Get("month"); raw != "" {
		parsed, err := time.Parse("2006-01", raw)
		if err != nil {
			writeError(w, domain.ErrInvalidInput)
			return
		}
		month = parsed
	}
	result, err := h.reports.TopCreatorsByTeam(r.Context(), month)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h Handler) invalidAssignees(w http.ResponseWriter, r *http.Request) {
	result, err := h.reports.InvalidAssignees(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}
