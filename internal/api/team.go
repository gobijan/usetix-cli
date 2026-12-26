package api

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

type TeamUser struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type Membership struct {
	ID         int64                `json:"id"`
	Role       string               `json:"role"`
	EventIDs   *[]int64             `json:"event_ids,omitempty"`
	SalesPoint *SalesPointReference `json:"sales_point,omitempty"`
	State      string               `json:"state"`
	CreatedAt  string               `json:"created_at"`
	User       TeamUser             `json:"user"`
}

type Invitation struct {
	ID         int64                `json:"id"`
	Email      string               `json:"email"`
	Role       string               `json:"role"`
	EventIDs   *[]int64             `json:"event_ids,omitempty"`
	SalesPoint *SalesPointReference `json:"sales_point,omitempty"`
	CreatedAt  string               `json:"created_at"`
}

type Team struct {
	Active             []Membership `json:"active"`
	Deactivated        []Membership `json:"deactivated"`
	PendingInvitations []Invitation `json:"pending_invitations"`
}

type TeamAccess struct {
	Role     string  `json:"role"`
	EventIDs []int64 `json:"event_ids"`
}

type v1Member struct {
	ID            string `json:"id"`
	NumericID     int64  `json:"numeric_id"`
	UserNumericID int64  `json:"user_numeric_id"`
	AccountID     string `json:"account_id"`
	UserID        string `json:"user_id"`
	Role          string `json:"role"`
	SalesPointID  string `json:"sales_point_id"`
	Active        bool   `json:"active"`
	UserEmail     string `json:"user_email"`
	UserName      string `json:"user_name"`
	CreatedAt     string `json:"created_at"`
	Administrable bool   `json:"administrable"`
}

type v1Invitation struct {
	ID              string `json:"id"`
	NumericID       int64  `json:"numeric_id"`
	AccountID       string `json:"account_id"`
	Email           string `json:"email"`
	Role            string `json:"role"`
	SalesPointID    string `json:"sales_point_id"`
	InvitedByUserID string `json:"invited_by_user_id"`
	ExpiresAt       string `json:"expires_at"`
	AcceptedAt      string `json:"accepted_at"`
	RevokedAt       string `json:"revoked_at"`
	CreatedAt       string `json:"created_at"`
}

type v1CreatedInvitation struct {
	Invitation v1Invitation `json:"invitation"`
	Token      string       `json:"token"`
}

func v1RoleToCLI(role string) string {
	if role == "admin" {
		return "manager"
	}
	return role
}

func cliRoleToV1(role string) string {
	if role == "manager" {
		return "admin"
	}
	return role
}

func (client *Client) listV1Members(ctx context.Context, accountID string, removed bool) ([]v1Member, error) {
	path := v1AccountPath(accountID, "/members")
	if removed {
		path += "?removed=true"
	}
	var rows []v1Member
	if err := client.get(ctx, path, &rows); err != nil {
		return nil, err
	}
	return rows, nil
}

func mapV1Member(m v1Member, eventIDs *[]int64, spRef *SalesPointReference) Membership {
	state := "active"
	if !m.Active {
		state = "deactivated"
	}
	return Membership{
		ID:         m.NumericID,
		Role:       v1RoleToCLI(m.Role),
		EventIDs:   eventIDs,
		SalesPoint: spRef,
		State:      state,
		CreatedAt:  m.CreatedAt,
		User: TeamUser{
			ID:    m.UserNumericID,
			Name:  m.UserName,
			Email: m.UserEmail,
		},
	}
}

func mapV1Invitation(inv v1Invitation, eventIDs *[]int64, spRef *SalesPointReference) Invitation {
	return Invitation{
		ID:         inv.NumericID,
		Email:      inv.Email,
		Role:       v1RoleToCLI(inv.Role),
		EventIDs:   eventIDs,
		SalesPoint: spRef,
		CreatedAt:  inv.CreatedAt,
	}
}

func (client *Client) salesPointRefMap(ctx context.Context, accountID string) map[string]*SalesPointReference {
	out := map[string]*SalesPointReference{}
	if sps, err := client.listV1SalesPoints(ctx, accountID); err == nil {
		for _, sp := range sps {
			id := sp.PublicID
			if id == "" {
				id = sp.ID
			}
			out[sp.ID] = &SalesPointReference{ID: id, Name: sp.Name}
		}
	}
	return out
}

func (client *Client) ListTeam(ctx context.Context) (Team, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return Team{}, err
	}
	activeRaw, err := client.listV1Members(ctx, accountID, false)
	if err != nil {
		return Team{}, err
	}
	removedRaw, _ := client.listV1Members(ctx, accountID, true)
	var invitationsRaw []v1Invitation
	_ = client.get(ctx, v1AccountPath(accountID, "/invitations"), &invitationsRaw)

	eventNumByUUID := map[string]int64{}
	if events, eErr := client.listV1Events(ctx, accountID, true); eErr == nil {
		for _, ev := range events {
			eventNumByUUID[ev.ID] = ev.NumericID
		}
	}
	spRefs := client.salesPointRefMap(ctx, accountID)

	active := make([]Membership, 0, len(activeRaw))
	for _, m := range activeRaw {
		var evIDs *[]int64
		if m.Role == "co_organizer" {
			var uuids []string
			if err := client.get(ctx, v1AccountPath(accountID, "/members/"+url.PathEscape(m.UserID)+"/events"), &uuids); err == nil {
				nums := make([]int64, 0, len(uuids))
				for _, u := range uuids {
					if n, ok := eventNumByUUID[u]; ok && n > 0 {
						nums = append(nums, n)
					}
				}
				evIDs = &nums
			}
		}
		active = append(active, mapV1Member(m, evIDs, spRefs[m.SalesPointID]))
	}
	deactivated := make([]Membership, 0, len(removedRaw))
	for _, m := range removedRaw {
		deactivated = append(deactivated, mapV1Member(m, nil, spRefs[m.SalesPointID]))
	}
	pending := make([]Invitation, 0, len(invitationsRaw))
	for _, inv := range invitationsRaw {
		if inv.AcceptedAt != "" || inv.RevokedAt != "" {
			continue
		}
		pending = append(pending, mapV1Invitation(inv, nil, spRefs[inv.SalesPointID]))
	}
	return Team{
		Active:             active,
		Deactivated:        deactivated,
		PendingInvitations: pending,
	}, nil
}

func (client *Client) InviteTeamMember(ctx context.Context, email string, access TeamAccess, _ string) (Invitation, string, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return Invitation{}, "", err
	}
	payload := map[string]any{
		"email": email,
		"role":  cliRoleToV1(access.Role),
	}
	var created v1CreatedInvitation
	_, err = client.post(ctx, v1AccountPath(accountID, "/invitations"), payload, &created)
	if err != nil {
		return Invitation{}, "", err
	}
	var evIDs *[]int64
	if len(access.EventIDs) > 0 {
		ids := append([]int64(nil), access.EventIDs...)
		evIDs = &ids
	}
	location := v1AccountPath(accountID, "/invitations/"+url.PathEscape(created.Invitation.ID))
	return mapV1Invitation(created.Invitation, evIDs, nil), location, nil
}

func (client *Client) findV1MemberByNumericID(ctx context.Context, accountID string, id int64, removed bool) (v1Member, error) {
	rows, err := client.listV1Members(ctx, accountID, removed)
	if err != nil {
		return v1Member{}, err
	}
	for _, m := range rows {
		if m.NumericID == id {
			return m, nil
		}
	}
	return v1Member{}, &APIError{
		StatusCode: http.StatusNotFound,
		Message:    fmt.Sprintf("team member %d not found", id),
	}
}

func (client *Client) UpdateTeamAccess(ctx context.Context, id int64, access TeamAccess) (Membership, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return Membership{}, err
	}
	target, err := client.findV1MemberByNumericID(ctx, accountID, id, false)
	if err != nil {
		return Membership{}, err
	}
	var updated v1Member
	if err := client.put(ctx, v1AccountPath(accountID, "/members/"+url.PathEscape(target.UserID)), map[string]any{
		"role": cliRoleToV1(access.Role),
	}, &updated); err != nil {
		return Membership{}, err
	}
	var evIDs *[]int64
	if access.Role == "co_organizer" {
		events, eErr := client.listV1Events(ctx, accountID, true)
		if eErr != nil {
			return Membership{}, eErr
		}
		uuidByNum := map[int64]string{}
		for _, ev := range events {
			uuidByNum[ev.NumericID] = ev.ID
		}
		uuids := make([]string, 0, len(access.EventIDs))
		for _, numID := range access.EventIDs {
			u, ok := uuidByNum[numID]
			if !ok {
				return Membership{}, &APIError{StatusCode: http.StatusNotFound, Message: fmt.Sprintf("event %d not found", numID)}
			}
			uuids = append(uuids, u)
		}
		if err := client.put(ctx, v1AccountPath(accountID, "/members/"+url.PathEscape(target.UserID)+"/events"), map[string]any{
			"event_ids": uuids,
		}, nil); err != nil {
			return Membership{}, err
		}
		ids := append([]int64(nil), access.EventIDs...)
		evIDs = &ids
	}
	return mapV1Member(updated, evIDs, nil), nil
}

func (client *Client) DeactivateTeamMember(ctx context.Context, id int64) error {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return err
	}
	target, err := client.findV1MemberByNumericID(ctx, accountID, id, false)
	if err != nil {
		return err
	}
	return client.delete(ctx, v1AccountPath(accountID, "/members/"+url.PathEscape(target.UserID)), nil)
}

func (client *Client) ReactivateTeamMember(ctx context.Context, id int64) (Membership, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return Membership{}, err
	}
	target, err := client.findV1MemberByNumericID(ctx, accountID, id, true)
	if err != nil {
		return Membership{}, err
	}
	var reactivated v1Member
	_, err = client.post(ctx, v1AccountPath(accountID, "/members/"+url.PathEscape(target.UserID)+"/reactivation"), nil, &reactivated)
	if err != nil {
		return Membership{}, err
	}
	return mapV1Member(reactivated, nil, nil), nil
}

func (client *Client) ResendTeamInvitation(_ context.Context, _ int64) (Invitation, error) {
	return Invitation{}, notMigratedError("team invitations resend", "Paket 12b / Team — invitation resend endpoint not yet in /api/v1")
}

func (client *Client) RevokeTeamInvitation(ctx context.Context, id int64) error {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return err
	}
	var rows []v1Invitation
	if err := client.get(ctx, v1AccountPath(accountID, "/invitations"), &rows); err != nil {
		return err
	}
	for _, inv := range rows {
		if inv.NumericID == id {
			return client.delete(ctx, v1AccountPath(accountID, "/invitations/"+url.PathEscape(inv.ID)), nil)
		}
	}
	return &APIError{
		StatusCode: http.StatusNotFound,
		Message:    fmt.Sprintf("invitation %d not found", id),
	}
}

func (client *Client) DuplicateEvent(ctx context.Context, slug string) (Event, string, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return Event{}, "", err
	}
	ev, err := client.resolveEvent(ctx, accountID, slug)
	if err != nil {
		return Event{}, "", err
	}
	var dup v1Event
	_, err = client.post(ctx, v1AccountPath(accountID, "/events/"+url.PathEscape(ev.ID)+"/duplicate"), map[string]any{}, &dup)
	if err != nil {
		return Event{}, "", err
	}
	location := v1AccountPath(accountID, "/events/"+url.PathEscape(dup.ID))
	return mapV1Event(dup, nil, nil), location, nil
}
