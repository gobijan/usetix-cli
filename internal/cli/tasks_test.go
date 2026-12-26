package cli

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

const v1Task1 = `{"id":"tsk_1","account_id":"acc_1","public_id":"TASK1","event_id":"evt_1","title":"Door briefing","description":"Meet at 18:00","status":"open","position":1,"assignee_user_id":"usr_42","due_date":"2026-10-24","archived_at":"","version":2,"created_at":"2026-09-13T16:00:00Z"}`
const v1TaskComment1 = `{"id":"tc_1","account_id":"acc_1","task_id":"tsk_1","author_user_id":"usr_42","kind":"comment","body":"Confirmed","created_at":"2026-09-13T16:15:00Z"}`

func TestTaskReadsAndMutationsViaV1(t *testing.T) {
	var requests []string
	var lastBody map[string]any
	_, env := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, body map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		if body != nil {
			lastBody = body
		}
		switch r.URL.Path {
		case "/api/v1/accounts/acc_1/events":
			_, _ = io.WriteString(w, `[{"id":"evt_1","numeric_id":1,"slug":"october-party","title":"October Party"}]`)
		case "/api/v1/accounts/acc_1/members":
			_, _ = io.WriteString(w, `[{"id":"mem_42","numeric_id":42,"user_id":"usr_42","user_numeric_id":42,"role":"admin","active":true,"user_name":"Lisa","user_email":"lisa@example.com"}]`)
		case "/api/v1/accounts/acc_1/tasks":
			if r.Method == http.MethodPost {
				w.WriteHeader(http.StatusCreated)
				_, _ = io.WriteString(w, v1Task1)
				return
			}
			_, _ = io.WriteString(w, `[`+v1Task1+`]`)
		case "/api/v1/accounts/acc_1/tasks/tsk_1":
			if r.Method == http.MethodDelete {
				_, _ = io.WriteString(w, `{"status":"deleted"}`)
				return
			}
			_, _ = io.WriteString(w, v1Task1)
		case "/api/v1/accounts/acc_1/tasks/tsk_1/comments":
			if r.Method == http.MethodPost {
				w.WriteHeader(http.StatusCreated)
				_, _ = io.WriteString(w, v1TaskComment1)
				return
			}
			_, _ = io.WriteString(w, `[`+v1TaskComment1+`]`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	for _, check := range []struct {
		args []string
		want string
	}{
		{[]string{"--json", "tasks", "list", "--event", "october-party", "--hide-done"}, `"tasks": [`},
		{[]string{"--count", "tasks", "list"}, "1\n"},
		{[]string{"--ids-only", "tasks", "list"}, "TASK1\n"},
		{[]string{"--styled", "tasks", "list"}, "Door briefing"},
		{[]string{"--json", "tasks", "show", "TASK1"}, `"lock_version": 2`},
		{[]string{"--styled", "tasks", "show", "TASK1"}, "Meet at 18:00"},
		{[]string{"--json", "tasks", "people", "--event", "october-party"}, `"people": [`},
		{[]string{"--ids-only", "tasks", "people"}, "42\n"},
		{[]string{"--json", "tasks", "comments", "TASK1"}, `"entries": [`},
		{[]string{"--styled", "tasks", "comments", "TASK1"}, "Confirmed"},
	} {
		stdout, stderr, code := runCLI(t, check.args, "", env, nil)
		if code != 0 || stderr != "" || !strings.Contains(stdout, check.want) {
			t.Fatalf("%v: code=%d stdout=%q stderr=%q", check.args, code, stdout, stderr)
		}
	}

	// Create, update, move, comment, archive, restore, delete
	requests = nil
	_, _, code := runCLI(t, []string{"--json", "tasks", "create", "--title", "Door briefing"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "POST /api/v1/accounts/acc_1/tasks") || lastBody["title"] != "Door briefing" {
		t.Fatalf("create: %d %v %#v", code, requests, lastBody)
	}
	requests = nil
	_, _, code = runCLI(t, []string{"--json", "tasks", "update", "TASK1", "--description", "Updated", "--lock-version", "2"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "PUT /api/v1/accounts/acc_1/tasks/tsk_1") || lastBody["description"] != "Updated" {
		t.Fatalf("update: %d %v %#v", code, requests, lastBody)
	}
	requests = nil
	_, _, code = runCLI(t, []string{"--json", "tasks", "move", "TASK1", "--status", "done", "--lock-version", "2"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "PUT /api/v1/accounts/acc_1/tasks/tsk_1") || lastBody["status"] != "done" {
		t.Fatalf("move: %d %v %#v", code, requests, lastBody)
	}
	requests = nil
	_, _, code = runCLI(t, []string{"--json", "tasks", "comment", "TASK1", "--body", "Confirmed"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "POST /api/v1/accounts/acc_1/tasks/tsk_1/comments") || lastBody["body"] != "Confirmed" {
		t.Fatalf("comment: %d %v %#v", code, requests, lastBody)
	}
	requests = nil
	_, _, code = runCLI(t, []string{"--json", "tasks", "archive", "TASK1", "--lock-version", "2"}, "", env, nil)
	if code != 0 || lastBody["archived"] != true {
		t.Fatalf("archive: %d %#v", code, lastBody)
	}
	requests = nil
	_, _, code = runCLI(t, []string{"--json", "tasks", "restore", "TASK1", "--lock-version", "2"}, "", env, nil)
	if code != 0 || lastBody["archived"] != false {
		t.Fatalf("restore: %d %#v", code, lastBody)
	}
	requests = nil
	_, _, code = runCLI(t, []string{"--json", "tasks", "delete", "TASK1", "--yes"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "DELETE /api/v1/accounts/acc_1/tasks/tsk_1") {
		t.Fatalf("delete: %d %v", code, requests)
	}
}

func TestTaskValidationAndConflicts(t *testing.T) {
	calls := 0
	_, env := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, _ map[string]any) {
		if r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/tasks" {
			_, _ = io.WriteString(w, `[`+v1Task1+`]`)
			return
		}
		if r.Method == http.MethodGet {
			_, _ = io.WriteString(w, `[]`)
			return
		}
		calls++
		w.WriteHeader(http.StatusConflict)
		_, _ = io.WriteString(w, `{"name":"conflict","message":"Someone changed this task."}`)
	})
	for _, args := range [][]string{
		{"delete", "TASK1"}, {"create"}, {"update", "TASK1"}, {"move", "TASK1", "--status", "later"}, {"comment", "TASK1"}, {"archive", "TASK1", "--lock-version", "-1"},
	} {
		stdout, _, code := runCLI(t, append([]string{"--json", "tasks"}, args...), "", env, nil)
		if code != 1 || calls != 0 {
			t.Fatalf("%v: code=%d calls=%d stdout=%q", args, code, calls, stdout)
		}
	}
	stdout, _, code := runCLI(t, []string{"--json", "tasks", "update", "TASK1", "--title", "New title", "--lock-version", "1"}, "", env, nil)
	if code == 0 || calls != 1 || !strings.Contains(stdout, "Someone changed this task") {
		t.Fatalf("conflict: code=%d calls=%d stdout=%q", code, calls, stdout)
	}
}
