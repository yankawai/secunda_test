package domain

type TeamSummary struct {
	TeamID        int64  `json:"team_id"`
	TeamName      string `json:"team_name"`
	MembersCount  int64  `json:"members_count"`
	DoneLast7Days int64  `json:"done_last_7_days"`
}

type TopCreator struct {
	TeamID       int64  `json:"team_id"`
	TeamName     string `json:"team_name"`
	UserID       int64  `json:"user_id"`
	UserName     string `json:"user_name"`
	TasksCreated int64  `json:"tasks_created"`
	Rank         int64  `json:"rank"`
}

type InvalidAssigneeTask struct {
	TaskID     int64  `json:"task_id"`
	TeamID     int64  `json:"team_id"`
	TeamName   string `json:"team_name"`
	AssigneeID int64  `json:"assignee_id"`
	Email      string `json:"assignee_email"`
	Title      string `json:"title"`
}
