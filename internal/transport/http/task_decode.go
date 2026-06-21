package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"

	"taskforge/internal/domain"
	"taskforge/internal/usecase"
)

func parseTaskFilter(r *http.Request) (domain.TaskFilter, error) {
	query := r.URL.Query()
	teamID, err := strconv.ParseInt(query.Get("team_id"), 10, 64)
	if err != nil {
		return domain.TaskFilter{}, domain.ErrInvalidInput
	}
	filter := domain.TaskFilter{TeamID: teamID}
	if raw := query.Get("status"); raw != "" {
		status := domain.TaskStatus(raw)
		filter.Status = &status
	}
	if raw := query.Get("assignee_id"); raw != "" {
		assigneeID, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return domain.TaskFilter{}, domain.ErrInvalidInput
		}
		filter.AssigneeID = &assigneeID
	}
	if raw := query.Get("page"); raw != "" {
		page, err := strconv.Atoi(raw)
		if err != nil {
			return domain.TaskFilter{}, domain.ErrInvalidInput
		}
		filter.Page = page
	}
	if raw := query.Get("page_size"); raw != "" {
		pageSize, err := strconv.Atoi(raw)
		if err != nil {
			return domain.TaskFilter{}, domain.ErrInvalidInput
		}
		filter.PageSize = pageSize
	}
	return filter, nil
}

func decodeUpdateTask(r *http.Request) (usecase.UpdateTaskInput, error) {
	defer r.Body.Close()
	var raw map[string]json.RawMessage
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&raw); err != nil {
		return usecase.UpdateTaskInput{}, domain.ErrInvalidInput
	}
	var input usecase.UpdateTaskInput
	if value, ok := raw["title"]; ok {
		var title string
		if err := json.Unmarshal(value, &title); err != nil {
			return usecase.UpdateTaskInput{}, domain.ErrInvalidInput
		}
		input.Title = &title
	}
	if value, ok := raw["description"]; ok {
		var description string
		if err := json.Unmarshal(value, &description); err != nil {
			return usecase.UpdateTaskInput{}, domain.ErrInvalidInput
		}
		input.Description = &description
	}
	if value, ok := raw["status"]; ok {
		var status domain.TaskStatus
		if err := json.Unmarshal(value, &status); err != nil {
			return usecase.UpdateTaskInput{}, domain.ErrInvalidInput
		}
		input.Status = &status
	}
	if value, ok := raw["assignee_id"]; ok {
		if string(value) == "null" {
			var assignee *int64
			input.AssigneeID = &assignee
		} else {
			var assignee int64
			if err := json.Unmarshal(value, &assignee); err != nil {
				return usecase.UpdateTaskInput{}, domain.ErrInvalidInput
			}
			assigneePtr := &assignee
			input.AssigneeID = &assigneePtr
		}
	}
	return input, nil
}
