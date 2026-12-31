package handlers_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shridarpatil/whatomate/internal/models"
	"github.com/shridarpatil/whatomate/test/testutil"
	"github.com/stretchr/testify/require"
	"github.com/zerodha/fastglue"
)

type plannerClient struct {
	t         *testing.T
	org, user uuid.UUID
}

func (p plannerClient) call(handler func(*fastglue.Request) error, id uuid.UUID, body any, status int) string {
	p.t.Helper()
	req := testutil.NewJSONRequest(p.t, body)
	testutil.SetAuthContext(req, p.org, p.user)
	testutil.SetPathParam(req, "id", id.String())
	testutil.SetQueryParam(req, "view", "all")
	testutil.SetQueryParam(req, "from", time.Now().UTC().Format(time.RFC3339))
	require.NoError(p.t, handler(req))
	data := testutil.GetResponseBody(req)
	require.Equal(p.t, status, testutil.GetResponseStatusCode(req), string(data))
	return string(data)
}

func TestWorkspaceInboxScope(t *testing.T) {
	app := newTestApp(t)
	org := testutil.CreateTestOrganization(t, app.DB)
	admin := testutil.CreateTestUser(t, app.DB, org.ID, testutil.WithRoleID(&testutil.CreateAdminRole(t, app.DB, org.ID).ID))
	role := testutil.CreateAgentRole(t, app.DB, org.ID)
	manager := plannerClient{t, org.ID, admin.ID}
	email := testutil.UniqueEmail("restricted")
	manager.call(app.CreateUser, uuid.Nil, map[string]any{"email": email, "full_name": "Agent", "password": "fixturepass", "role_id": role.ID}, 200)
	var agent models.User
	require.NoError(t, app.DB.First(&agent, "email=?", email).Error)
	viewer := plannerClient{t, org.ID, agent.ID}
	assigned := testutil.CreateTestContact(t, app.DB, org.ID)
	other := testutil.CreateTestContact(t, app.DB, org.ID)
	free := testutil.CreateTestContact(t, app.DB, org.ID)
	for _, c := range []*models.Contact{assigned, other, free} {
		require.NoError(t, app.DB.Model(c).Update("last_message_at", time.Now()).Error)
		createTestMessage(t, app, org.ID, c.ID, models.DirectionIncoming, time.Now())
	}
	require.NoError(t, app.DB.Model(assigned).Update("assigned_user_id", agent.ID).Error)
	require.NoError(t, app.DB.Model(other).Update("assigned_user_id", admin.ID).Error)
	inbox := viewer.call(app.ListContacts, uuid.Nil, nil, 200)
	require.Contains(t, inbox, assigned.ID.String())
	require.NotContains(t, inbox, other.ID.String())
	require.NotContains(t, inbox, free.ID.String())
	for _, h := range []func(*fastglue.Request) error{app.GetContact, app.GetMessages, app.ListConversationNotes, app.DeleteConversation} {
		viewer.call(h, other.ID, nil, 404)
	}
	viewer.call(app.SetContactBlock, other.ID, map[string]bool{"blocked": true}, 404)
	viewer.call(app.UpdateUser, agent.ID, map[string]string{"conversation_scope": "all"}, 403)
	manager.call(app.UpdateUser, agent.ID, map[string]string{"conversation_scope": "unassigned"}, 200)
	viewer.call(app.GetContact, free.ID, nil, 200)
	viewer.call(app.GetContact, other.ID, nil, 404)
	manager.call(app.UpdateUser, agent.ID, map[string]string{"conversation_scope": "all"}, 200)
	viewer.call(app.GetMessages, other.ID, nil, 200)
	manager.call(app.UpdateUser, agent.ID, map[string]string{"conversation_scope": "assigned"}, 200)
	viewer.call(app.GetMessages, other.ID, nil, 404)
	viewer.call(app.SetContactBlock, assigned.ID, map[string]bool{"blocked": true}, 200)
	viewer.call(app.SendMessage, assigned.ID, map[string]any{"type": "text", "content": map[string]string{"body": "blocked"}}, 403)
	viewer.call(app.SetContactBlock, assigned.ID, map[string]bool{"blocked": false}, 200)
	viewer.call(app.DeleteConversation, assigned.ID, nil, 200)
	require.NotContains(t, manager.call(app.ListContacts, uuid.Nil, nil, 200), assigned.ID.String())
	manager.call(app.GetContact, assigned.ID, nil, 200)
}

func TestPlannerAccessAndBooking(t *testing.T) {
	mock := newMockWhatsAppServer()
	defer mock.close()
	app := newMsgTestApp(t, mock)
	org := testutil.CreateTestOrganization(t, app.DB)
	acct := createTestAccount(t, app, org.ID)
	admin := testutil.CreateTestUser(t, app.DB, org.ID, testutil.WithRoleID(&testutil.CreateAdminRole(t, app.DB, org.ID).ID))
	agent := createTestAgent(t, app, org.ID)
	owner := plannerClient{t, org.ID, admin.ID}
	colleague := plannerClient{t, org.ID, agent.ID}
	customer := testutil.CreateTestContactWith(t, app.DB, org.ID, testutil.WithContactAccount(acct.Name))
	require.NoError(t, app.DB.Model(customer).Updates(map[string]any{"profile_name": "Private Customer", "last_inbound_at": time.Now()}).Error)
	data := owner.call(app.CreateBoard, uuid.Nil, map[string]string{"name": "Consultations"}, 200)
	var response struct {
		Data models.Board `json:"data"`
	}
	require.NoError(t, json.Unmarshal([]byte(data), &response))
	b := response.Data.ID
	require.NotEqual(t, uuid.Nil, b)
	colleague.call(app.BoardDetail, b, nil, 404)
	owner.call(app.ShareBoard, b, map[string]any{"email": agent.Email}, 200)
	colleague.call(app.ShareBoard, b, map[string]any{"workspace_id": org.ID}, 403)
	owner.call(app.SaveCard, b, map[string]any{"contact_id": customer.ID, "title": "Consultation", "stage": "qualified"}, 200)
	require.NotContains(t, colleague.call(app.BoardDetail, b, nil, 200), "Private Customer")
	colleague.call(app.SaveCard, b, map[string]any{"contact_id": customer.ID, "stage": "lost"}, 404)
	foreign := testutil.CreateTestOrganization(t, app.DB)
	second := plannerClient{t, foreign.ID, admin.ID}
	owner.call(app.ShareBoard, b, map[string]any{"workspace_id": foreign.ID}, 403)
	require.NoError(t, app.DB.Create(&models.UserOrganization{UserID: admin.ID, OrganizationID: foreign.ID, RoleID: &testutil.CreateAdminRole(t, app.DB, foreign.ID).ID}).Error)
	owner.call(app.ShareBoard, b, map[string]any{"workspace_id": foreign.ID}, 200)
	remote := second.call(app.BoardDetail, b, nil, 200)
	require.Contains(t, remote, "Consultation")
	require.NotContains(t, remote, "Private Customer")
	require.NotContains(t, remote, customer.ID.String())
	plan := map[string]any{"starts_at": time.Now().UTC().Add(48 * time.Hour).Round(time.Minute), "zone": "Asia/Colombo", "minutes": 30, "count": 2}
	owner.call(app.PublishSlots, uuid.Nil, plan, 200)
	second.call(app.PublishSlots, uuid.Nil, plan, 409)
	var slots []models.Appointment
	require.NoError(t, app.DB.Where("organization_id=?", org.ID).Order("starts_at").Find(&slots).Error)
	require.Len(t, slots, 2)
	confirm := map[string]any{"action": "confirm", "board_id": b, "contact_id": customer.ID}
	colleague.call(app.UpdateAppointment, slots[0].ID, confirm, 404)
	owner.call(app.UpdateAppointment, slots[0].ID, confirm, 200)
	owner.call(app.UpdateAppointment, slots[0].ID, confirm, 409)
	require.Contains(t, owner.call(app.Calendar, b, nil, 200), "Private Customer")
	redacted := colleague.call(app.Calendar, b, nil, 200)
	require.Contains(t, redacted, "busy")
	require.NotContains(t, redacted, "Private Customer")
	require.NotContains(t, redacted, customer.ID.String())
	var cards []models.BoardCard
	require.NoError(t, app.DB.Where("board_id=?", b).Find(&cards).Error)
	require.Len(t, cards, 1)
	require.Equal(t, "booked", cards[0].Stage)
	require.Equal(t, "Consultation", cards[0].Title)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); app.RunAppointmentNotifications(ctx) }()
	defer func() { cancel(); <-done }()
	require.Eventually(t, func() bool {
		var ap models.Appointment
		return app.DB.First(&ap, "id=?", slots[0].ID).Error == nil && ap.Notification == "sent"
	}, 20*time.Second, 200*time.Millisecond)
	var sent models.Message
	require.NoError(t, app.DB.First(&sent, "contact_id=?", customer.ID).Error)
	require.Contains(t, sent.Content, "Asia/Colombo")
	owner.call(app.UpdateAppointment, slots[0].ID, map[string]any{"action": "cancel", "board_id": b}, 200)
	require.Contains(t, owner.call(app.BoardDetail, b, nil, 200), "follow_up")
	// Expired messaging windows need the approved template. A failed
	// notification keeps the booking and can be retried without a new card.
	require.NoError(t, app.DB.Model(customer).Update("last_inbound_at", nil).Error)
	owner.call(app.UpdateAppointment, slots[1].ID, confirm, 200)
	require.Eventually(t, func() bool {
		var ap models.Appointment
		return app.DB.First(&ap, "id=?", slots[1].ID).Error == nil && ap.Notification == "failed" && ap.Status == "confirmed"
	}, 20*time.Second, 200*time.Millisecond)
	tpl := models.Template{OrganizationID: org.ID, WhatsAppAccount: acct.Name, Category: "UTILITY", Name: "appointment_confirmation", BodyContent: "Your appointment is confirmed for {{1}}.", Language: "en", Status: "APPROVED"}
	require.NoError(t, app.DB.Create(&tpl).Error)
	owner.call(app.UpdateAppointment, slots[1].ID, map[string]any{"action": "retry", "board_id": b}, 200)
	require.Eventually(t, func() bool {
		var ap models.Appointment
		return app.DB.First(&ap, "id=?", slots[1].ID).Error == nil && ap.Notification == "sent"
	}, 20*time.Second, 200*time.Millisecond)
	var templated models.Message
	require.NoError(t, app.DB.First(&templated, "contact_id=? AND message_type=?", customer.ID, models.MessageTypeTemplate).Error)
	require.Contains(t, templated.Content, "Asia/Colombo")
	owner.call(app.UpdateAppointment, slots[1].ID, map[string]any{"action": "complete", "board_id": b}, 200)
	require.Contains(t, owner.call(app.BoardDetail, b, nil, 200), "won")
	var grant models.BoardShare
	require.NoError(t, app.DB.First(&grant, "board_id=? AND organization_id=?", b, foreign.ID).Error)
	owner.call(app.ShareBoard, b, map[string]any{"revoke": grant.ID}, 200)
	second.call(app.BoardDetail, b, nil, 404)
}

func TestAdminConversationVisibility(t *testing.T) {
	app := newTestApp(t)
	org := testutil.CreateTestOrganization(t, app.DB)
	home := testutil.CreateTestOrganization(t, app.DB)
	role := testutil.CreateTestRoleExact(t, app.DB, org.ID, "admin", true, false, nil)
	admin := testutil.CreateTestUser(t, app.DB, org.ID, testutil.WithRoleID(&role.ID))
	super := testutil.CreateTestUser(t, app.DB, home.ID, testutil.WithRoleID(&testutil.CreateAdminRole(t, app.DB, home.ID).ID), testutil.WithSuperAdmin())
	agent := testutil.CreateTestUser(t, app.DB, org.ID)
	unassigned := testutil.CreateTestContact(t, app.DB, org.ID)
	c := testutil.CreateTestContact(t, app.DB, org.ID)
	now := time.Now()
	require.NoError(t, app.DB.Model(c).Updates(map[string]any{"assigned_user_id": agent.ID, "last_message_at": now, "resolved_through": now}).Error)
	require.NoError(t, app.DB.Model(unassigned).Update("last_message_at", now).Error)
	require.NoError(t, app.DB.Model(&models.UserOrganization{}).Where("user_id=?", admin.ID).Update("conversation_scope", "assigned").Error)
	for _, id := range []uuid.UUID{admin.ID, super.ID} {
		client := plannerClient{t, org.ID, id}
		data := client.call(app.ListContacts, uuid.Nil, nil, 200)
		require.Contains(t, data, c.ID.String())
		require.Contains(t, data, unassigned.ID.String())
		require.Contains(t, data, agent.FullName)
		client.call(app.GetContact, c.ID, nil, 200)
	}
	outside := plannerClient{t, home.ID, super.ID}
	outside.call(app.GetContact, c.ID, nil, 404)
	req := testutil.NewGETRequest(t)
	testutil.SetAuthContext(req, home.ID, super.ID)
	req.RequestCtx.Request.Header.Set("X-Organization-ID", org.ID.String())
	testutil.SetQueryParam(req, "view", "resolved")
	require.NoError(t, app.ListContacts(req))
	require.Contains(t, string(testutil.GetResponseBody(req)), c.ID.String())
	require.NotContains(t, string(testutil.GetResponseBody(req)), unassigned.ID.String())
}

func TestAdminConversationFilters(t *testing.T) {
	app := newTestApp(t)
	org := testutil.CreateTestOrganization(t, app.DB)
	role := testutil.CreateTestRoleExact(t, app.DB, org.ID, "admin", true, false, nil)
	admin := testutil.CreateTestUser(t, app.DB, org.ID, testutil.WithRoleID(&role.ID))
	agent := testutil.CreateTestUser(t, app.DB, org.ID)
	live := testutil.CreateTestContact(t, app.DB, org.ID)
	blocked := testutil.CreateTestContact(t, app.DB, org.ID)
	now := time.Now()
	require.NoError(t, app.DB.Model(live).Updates(map[string]any{"assigned_user_id": admin.ID, "last_message_at": now}).Error)
	require.NoError(t, app.DB.Model(blocked).Updates(map[string]any{"blocked": true, "last_message_at": now}).Error)
	require.NoError(t, app.DB.Create(&models.AgentTransfer{OrganizationID: org.ID, ContactID: live.ID, Status: "active", AgentID: &agent.ID}).Error)
	require.NoError(t, app.DB.Create(&models.Message{OrganizationID: org.ID, ContactID: live.ID, Direction: models.DirectionIncoming, MessageType: "text", Status: "delivered"}).Error)
	for _, test := range []struct {
		view, owner   string
		live, blocked bool
	}{
		{"all", "", true, true}, {"open", "", true, false}, {"blocked", "", false, true},
		{"unread", "", true, false}, {"mine", "", false, false}, {"unassigned", "", false, false},
		{"all", agent.ID.String(), true, false}, {"all", admin.ID.String(), false, false},
	} {
		req := testutil.NewGETRequest(t)
		testutil.SetAuthContext(req, org.ID, admin.ID)
		testutil.SetQueryParam(req, "view", test.view)
		testutil.SetQueryParam(req, "assignee", test.owner)
		require.NoError(t, app.ListContacts(req))
		require.Equal(t, 200, testutil.GetResponseStatusCode(req))
		var result struct {
			Data struct {
				Contacts []struct {
					ID       uuid.UUID
					Assignee *struct{ ID uuid.UUID }
				}
			}
		}
		require.NoError(t, json.Unmarshal(testutil.GetResponseBody(req), &result))
		seen := map[uuid.UUID]bool{}
		for _, c := range result.Data.Contacts {
			seen[c.ID] = true
			if c.ID == live.ID {
				require.NotNil(t, c.Assignee)
				require.Equal(t, agent.ID, c.Assignee.ID)
			}
		}
		require.Equal(t, test.live, seen[live.ID], test.view)
		require.Equal(t, test.blocked, seen[blocked.ID], test.view)
	}
}

func TestOrganizationTrash(t *testing.T) {
	app := newTestApp(t)
	org := testutil.CreateTestOrganization(t, app.DB)
	home := testutil.CreateTestOrganization(t, app.DB)
	super := testutil.CreateTestUser(t, app.DB, home.ID, testutil.WithRoleID(&testutil.CreateAdminRole(t, app.DB, home.ID).ID), testutil.WithSuperAdmin())
	admin := plannerClient{t, org.ID, super.ID}
	original := plannerClient{t, home.ID, super.ID}
	member := plannerClient{t, org.ID, testutil.CreateTestUser(t, app.DB, home.ID).ID}
	body := map[string]string{"name": org.Name}
	member.call(app.DeleteOrganization, org.ID, body, 403)
	original.call(app.DeleteOrganization, org.ID, body, 403)
	original.call(app.DeleteOrganization, home.ID, map[string]string{"name": home.Name}, 409)
	admin.call(app.DeleteOrganization, org.ID, map[string]string{"name": "mistyped"}, 409)
	admin.call(app.DeleteOrganization, org.ID, body, 200)
	require.NotContains(t, original.call(app.ListOrganizations, uuid.Nil, nil, 200), org.ID.String())
	require.Contains(t, original.call(app.ListDeletedOrganizations, uuid.Nil, nil, 200), org.ID.String())
	admin.call(app.ListContacts, uuid.Nil, nil, 401)
	original.call(app.RestoreOrganization, org.ID, nil, 200)
	admin.call(app.ListContacts, uuid.Nil, nil, 200)
}
