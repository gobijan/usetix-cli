package api

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
)

type TaskPerson struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type TaskEvent struct {
	Slug  string `json:"slug"`
	Title string `json:"title"`
}

type TaskAttachment struct {
	SignedID       string `json:"signed_id"`
	AttachableSGID string `json:"attachable_sgid"`
	Filename       string `json:"filename"`
	ContentType    string `json:"content_type"`
	ByteSize       int64  `json:"byte_size"`
	URL            string `json:"url"`
}

type Task struct {
	ID              string           `json:"id"`
	Title           string           `json:"title"`
	Description     string           `json:"description"`
	DescriptionHTML string           `json:"description_html"`
	Attachments     []TaskAttachment `json:"attachments"`
	ArchivedAt      *string          `json:"archived_at"`
	Status          string           `json:"status"`
	Position        int              `json:"position"`
	LockVersion     int              `json:"lock_version"`
	DueOn           *string          `json:"due_on"`
	Event           *TaskEvent       `json:"event"`
	Assignee        *TaskPerson      `json:"assignee"`
	CreatedAt       string           `json:"created_at"`
	UpdatedAt       string           `json:"updated_at"`
}

type TasksResponse struct {
	Tasks []Task `json:"tasks"`
}

type TaskPeopleResponse struct {
	People []TaskPerson `json:"people"`
}

type TaskEntry struct {
	ID          string           `json:"id"`
	Kind        string           `json:"kind"`
	Body        *string          `json:"body"`
	BodyHTML    *string          `json:"body_html"`
	Attachments []TaskAttachment `json:"attachments"`
	Details     map[string]any   `json:"details"`
	Author      *string          `json:"author"`
	CreatedAt   string           `json:"created_at"`
}

type TaskEntriesResponse struct {
	Entries []TaskEntry `json:"entries"`
}

type v1Task struct {
	ID             string `json:"id"`
	AccountID      string `json:"account_id"`
	PublicID       string `json:"public_id"`
	EventID        string `json:"event_id"`
	Title          string `json:"title"`
	Description    string `json:"description"`
	Status         string `json:"status"`
	Position       int32  `json:"position"`
	AssigneeUserID string `json:"assignee_user_id"`
	DueDate        string `json:"due_date"`
	ArchivedAt     string `json:"archived_at"`
	Version        int64  `json:"version"`
	CreatedAt      string `json:"created_at"`
}

type v1TaskComment struct {
	ID           string `json:"id"`
	AccountID    string `json:"account_id"`
	TaskID       string `json:"task_id"`
	AuthorUserID string `json:"author_user_id"`
	Kind         string `json:"kind"`
	Body         string `json:"body"`
	CreatedAt    string `json:"created_at"`
}

func mapV1Task(t v1Task, eventsByID map[string]v1Event, membersByUserID map[string]v1Member) Task {
	id := t.PublicID
	if id == "" {
		id = t.ID
	}
	var evRef *TaskEvent
	if t.EventID != "" {
		if ev, ok := eventsByID[t.EventID]; ok {
			evRef = &TaskEvent{Slug: ev.Slug, Title: ev.Title}
		}
	}
	var assignee *TaskPerson
	if t.AssigneeUserID != "" {
		if m, ok := membersByUserID[t.AssigneeUserID]; ok {
			assignee = &TaskPerson{ID: m.NumericID, Name: m.UserName}
		}
	}
	var dueOn *string
	if len(t.DueDate) >= 10 {
		d := t.DueDate[:10]
		dueOn = &d
	}
	return Task{
		ID:              id,
		Title:           t.Title,
		Description:     t.Description,
		DescriptionHTML: t.Description,
		Attachments:     []TaskAttachment{},
		ArchivedAt:      strPtr(t.ArchivedAt),
		Status:          t.Status,
		Position:        int(t.Position),
		LockVersion:     int(t.Version),
		DueOn:           dueOn,
		Event:           evRef,
		Assignee:        assignee,
		CreatedAt:       t.CreatedAt,
		UpdatedAt:       t.CreatedAt,
	}
}

func (client *Client) taskLookupMaps(ctx context.Context, accountID string) (map[string]v1Event, map[string]v1Member) {
	eventsByID := map[string]v1Event{}
	if events, err := client.listV1Events(ctx, accountID, true); err == nil {
		for _, ev := range events {
			eventsByID[ev.ID] = ev
		}
	}
	membersByUserID := map[string]v1Member{}
	if members, err := client.listV1Members(ctx, accountID, false); err == nil {
		for _, m := range members {
			membersByUserID[m.UserID] = m
		}
	}
	return eventsByID, membersByUserID
}

func (client *Client) listV1Tasks(ctx context.Context, accountID string) ([]v1Task, error) {
	var rows []v1Task
	if err := client.get(ctx, v1AccountPath(accountID, "/tasks"), &rows); err != nil {
		return nil, err
	}
	return rows, nil
}

func (client *Client) findV1Task(ctx context.Context, accountID, id string) (v1Task, error) {
	rows, err := client.listV1Tasks(ctx, accountID)
	if err != nil {
		return v1Task{}, err
	}
	for _, t := range rows {
		if t.PublicID == id || t.ID == id {
			return t, nil
		}
	}
	return v1Task{}, &APIError{
		StatusCode: http.StatusNotFound,
		Message:    fmt.Sprintf("task %q not found", id),
	}
}

func (client *Client) ListTasks(ctx context.Context, filters url.Values) (TasksResponse, error) {
	info, err := client.accountInfo(ctx)
	if err != nil {
		return TasksResponse{}, err
	}
	rows, err := client.listV1Tasks(ctx, info.ID)
	if err != nil {
		return TasksResponse{}, err
	}
	eventsByID, membersByUserID := client.taskLookupMaps(ctx, info.ID)

	wantArchived := filters.Get("archived") == "true"
	hideDone := filters.Get("hide_done") == "true"
	eventFilter := strings.TrimSpace(filters.Get("event_slug"))
	assigneeFilter := strings.TrimSpace(filters.Get("assignee_id"))

	var targetEventUUID string
	if eventFilter != "" && eventFilter != "none" {
		for _, ev := range eventsByID {
			if ev.Slug == eventFilter || ev.ID == eventFilter {
				targetEventUUID = ev.ID
				break
			}
		}
	}
	var targetAssigneeUserID string
	if assigneeFilter == "me" {
		targetAssigneeUserID = info.UserID
	} else if assigneeFilter != "" && assigneeFilter != "none" {
		if numID, parseErr := strconv.ParseInt(assigneeFilter, 10, 64); parseErr == nil {
			for _, m := range membersByUserID {
				if m.NumericID == numID {
					targetAssigneeUserID = m.UserID
					break
				}
			}
		}
	}

	out := make([]Task, 0, len(rows))
	for _, t := range rows {
		isArchived := t.ArchivedAt != ""
		if wantArchived != isArchived {
			continue
		}
		if hideDone && t.Status == "done" {
			continue
		}
		if eventFilter == "none" && t.EventID != "" {
			continue
		}
		if eventFilter != "" && eventFilter != "none" && t.EventID != targetEventUUID {
			continue
		}
		if assigneeFilter == "none" && t.AssigneeUserID != "" {
			continue
		}
		if assigneeFilter != "" && assigneeFilter != "none" && t.AssigneeUserID != targetAssigneeUserID {
			continue
		}
		out = append(out, mapV1Task(t, eventsByID, membersByUserID))
	}
	return TasksResponse{Tasks: out}, nil
}

func (client *Client) GetTask(ctx context.Context, id string) (Task, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return Task{}, err
	}
	t, err := client.findV1Task(ctx, accountID, id)
	if err != nil {
		return Task{}, err
	}
	eventsByID, membersByUserID := client.taskLookupMaps(ctx, accountID)
	return mapV1Task(t, eventsByID, membersByUserID), nil
}

func (client *Client) TaskPeople(ctx context.Context, event string) (TaskPeopleResponse, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return TaskPeopleResponse{}, err
	}
	members, err := client.listV1Members(ctx, accountID, false)
	if err != nil {
		return TaskPeopleResponse{}, err
	}
	var eventUUID string
	if strings.TrimSpace(event) != "" {
		ev, evErr := client.resolveEvent(ctx, accountID, event)
		if evErr != nil {
			return TaskPeopleResponse{}, evErr
		}
		eventUUID = ev.ID
	}
	people := make([]TaskPerson, 0, len(members))
	for _, m := range members {
		switch m.Role {
		case "owner", "admin", "staff":
			people = append(people, TaskPerson{ID: m.NumericID, Name: m.UserName})
		case "co_organizer":
			if eventUUID == "" {
				continue
			}
			var assigned []string
			if err := client.get(ctx, v1AccountPath(accountID, "/members/"+url.PathEscape(m.UserID)+"/events"), &assigned); err == nil {
				for _, eid := range assigned {
					if eid == eventUUID {
						people = append(people, TaskPerson{ID: m.NumericID, Name: m.UserName})
						break
					}
				}
			}
		}
	}
	sort.Slice(people, func(i, j int) bool { return people[i].Name < people[j].Name })
	return TaskPeopleResponse{People: people}, nil
}

func (client *Client) TaskEntries(ctx context.Context, id string) (TaskEntriesResponse, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return TaskEntriesResponse{}, err
	}
	task, err := client.findV1Task(ctx, accountID, id)
	if err != nil {
		return TaskEntriesResponse{}, err
	}
	var raw []v1TaskComment
	if err := client.get(ctx, v1AccountPath(accountID, "/tasks/"+url.PathEscape(task.ID)+"/comments"), &raw); err != nil {
		return TaskEntriesResponse{}, err
	}
	_, membersByUserID := client.taskLookupMaps(ctx, accountID)
	entries := make([]TaskEntry, 0, len(raw))
	for _, c := range raw {
		var author *string
		if m, ok := membersByUserID[c.AuthorUserID]; ok {
			author = strPtr(m.UserName)
		}
		entries = append(entries, TaskEntry{
			ID:          c.ID,
			Kind:        c.Kind,
			Body:        strPtr(c.Body),
			BodyHTML:    strPtr(c.Body),
			Attachments: []TaskAttachment{},
			Details:     map[string]any{},
			Author:      author,
			CreatedAt:   c.CreatedAt,
		})
	}
	return TaskEntriesResponse{Entries: entries}, nil
}

func (client *Client) resolveAssigneeUserID(ctx context.Context, accountID string, raw any) (string, error) {
	s, ok := raw.(string)
	if !ok {
		if n, ok := toInt64Attr(raw); ok {
			s = strconv.FormatInt(n, 10)
		}
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return "", nil
	}
	numID, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return s, nil
	}
	m, err := client.findV1MemberByNumericID(ctx, accountID, numID, false)
	if err != nil {
		return "", err
	}
	return m.UserID, nil
}

func formatDueDateRFC3339(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if len(s) == 10 {
		return s + "T00:00:00Z"
	}
	return s
}

func (client *Client) CreateTask(ctx context.Context, attributes map[string]any) (Task, string, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return Task{}, "", err
	}
	payload := map[string]any{
		"title": attributes["title"],
	}
	if v, ok := attributes["description"].(string); ok {
		payload["description"] = v
	}
	if v, ok := attributes["status"].(string); ok && v != "" {
		payload["status"] = v
	}
	if slug, ok := attributes["event_slug"].(string); ok && strings.TrimSpace(slug) != "" {
		ev, evErr := client.resolveEvent(ctx, accountID, slug)
		if evErr != nil {
			return Task{}, "", evErr
		}
		payload["event_id"] = ev.ID
	}
	if rawAssignee, ok := attributes["assignee_id"]; ok {
		uid, aErr := client.resolveAssigneeUserID(ctx, accountID, rawAssignee)
		if aErr != nil {
			return Task{}, "", aErr
		}
		payload["assignee_user_id"] = uid
	}
	if due, ok := attributes["due_on"].(string); ok && due != "" {
		payload["due_date"] = formatDueDateRFC3339(due)
	}
	var created v1Task
	_, err = client.post(ctx, v1AccountPath(accountID, "/tasks"), payload, &created)
	if err != nil {
		return Task{}, "", err
	}
	eventsByID, membersByUserID := client.taskLookupMaps(ctx, accountID)
	mapped := mapV1Task(created, eventsByID, membersByUserID)
	location := v1AccountPath(accountID, "/tasks/"+url.PathEscape(mapped.ID))
	return mapped, location, nil
}

func (client *Client) updateTaskWithMerge(ctx context.Context, id string, mutate func(existing v1Task, payload map[string]any) error) (Task, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return Task{}, err
	}
	existing, err := client.findV1Task(ctx, accountID, id)
	if err != nil {
		return Task{}, err
	}
	payload := map[string]any{
		"version":          existing.Version,
		"title":            existing.Title,
		"description":      existing.Description,
		"status":           existing.Status,
		"position":         existing.Position,
		"assignee_user_id": existing.AssigneeUserID,
		"due_date":         existing.DueDate,
		"archived":         existing.ArchivedAt != "",
	}
	if err := mutate(existing, payload); err != nil {
		return Task{}, err
	}
	var updated v1Task
	if err := client.put(ctx, v1AccountPath(accountID, "/tasks/"+url.PathEscape(existing.ID)), payload, &updated); err != nil {
		return Task{}, err
	}
	eventsByID, membersByUserID := client.taskLookupMaps(ctx, accountID)
	return mapV1Task(updated, eventsByID, membersByUserID), nil
}

func (client *Client) UpdateTask(ctx context.Context, id string, attributes map[string]any) (Task, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return Task{}, err
	}
	return client.updateTaskWithMerge(ctx, id, func(existing v1Task, payload map[string]any) error {
		if lv, ok := toInt64Attr(attributes["lock_version"]); ok && lv > 0 {
			payload["version"] = lv
		}
		if v, ok := attributes["title"].(string); ok {
			payload["title"] = v
		}
		if v, ok := attributes["description"].(string); ok {
			payload["description"] = v
		}
		if v, ok := attributes["status"].(string); ok {
			payload["status"] = v
		}
		if rawAssignee, ok := attributes["assignee_id"]; ok {
			uid, aErr := client.resolveAssigneeUserID(ctx, accountID, rawAssignee)
			if aErr != nil {
				return aErr
			}
			payload["assignee_user_id"] = uid
		}
		if due, ok := attributes["due_on"].(string); ok {
			payload["due_date"] = formatDueDateRFC3339(due)
		}
		_ = existing
		return nil
	})
}

func (client *Client) MoveTask(ctx context.Context, id string, attributes map[string]any) (Task, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return Task{}, err
	}
	return client.updateTaskWithMerge(ctx, id, func(_ v1Task, payload map[string]any) error {
		if lv, ok := toInt64Attr(attributes["lock_version"]); ok && lv > 0 {
			payload["version"] = lv
		}
		if status, ok := attributes["status"].(string); ok && status != "" {
			payload["status"] = status
		}
		if beforeID, ok := attributes["before_id"].(string); ok && beforeID != "" {
			if beforeTask, bErr := client.findV1Task(ctx, accountID, beforeID); bErr == nil {
				payload["position"] = max(beforeTask.Position-1, int32(0))
			}
		}
		return nil
	})
}

func (client *Client) CommentOnTask(ctx context.Context, id, body string) (TaskEntry, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return TaskEntry{}, err
	}
	task, err := client.findV1Task(ctx, accountID, id)
	if err != nil {
		return TaskEntry{}, err
	}
	var created v1TaskComment
	_, err = client.post(ctx, v1AccountPath(accountID, "/tasks/"+url.PathEscape(task.ID)+"/comments"), map[string]any{"body": body}, &created)
	if err != nil {
		return TaskEntry{}, err
	}
	_, membersByUserID := client.taskLookupMaps(ctx, accountID)
	var author *string
	if m, ok := membersByUserID[created.AuthorUserID]; ok {
		author = strPtr(m.UserName)
	}
	return TaskEntry{
		ID:          created.ID,
		Kind:        created.Kind,
		Body:        strPtr(created.Body),
		BodyHTML:    strPtr(created.Body),
		Attachments: []TaskAttachment{},
		Details:     map[string]any{},
		Author:      author,
		CreatedAt:   created.CreatedAt,
	}, nil
}

func (client *Client) ArchiveTask(ctx context.Context, id string, attributes map[string]any) (Task, error) {
	return client.updateTaskWithMerge(ctx, id, func(_ v1Task, payload map[string]any) error {
		if lv, ok := toInt64Attr(attributes["lock_version"]); ok && lv > 0 {
			payload["version"] = lv
		}
		payload["archived"] = true
		return nil
	})
}

func (client *Client) RestoreTask(ctx context.Context, id string, attributes map[string]any) (Task, error) {
	return client.updateTaskWithMerge(ctx, id, func(_ v1Task, payload map[string]any) error {
		if lv, ok := toInt64Attr(attributes["lock_version"]); ok && lv > 0 {
			payload["version"] = lv
		}
		payload["archived"] = false
		payload["status"] = "done"
		return nil
	})
}

func (client *Client) DeleteTask(ctx context.Context, id string) error {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return err
	}
	task, err := client.findV1Task(ctx, accountID, id)
	if err != nil {
		return err
	}
	return client.delete(ctx, v1AccountPath(accountID, "/tasks/"+url.PathEscape(task.ID)), nil)
}
