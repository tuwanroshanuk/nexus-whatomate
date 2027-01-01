package handlers_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shridarpatil/whatomate/internal/models"
	"github.com/shridarpatil/whatomate/test/testutil"
	"github.com/stretchr/testify/require"
)

func TestBoardImportAndCollaboration(t *testing.T) {
	app := newTestApp(t)
	org := testutil.CreateTestOrganization(t, app.DB)
	other := testutil.CreateTestOrganization(t, app.DB)
	admin := testutil.CreateTestUser(t, app.DB, org.ID, testutil.WithRoleID(&testutil.CreateAdminRole(t, app.DB, org.ID).ID))
	member := testutil.CreateTestUser(t, app.DB, org.ID, testutil.WithRoleID(&testutil.CreateAgentRole(t, app.DB, org.ID).ID))
	outside := testutil.CreateTestUser(t, app.DB, other.ID)
	a := plannerClient{t, org.ID, admin.ID}
	m := plannerClient{t, org.ID, member.ID}
	teams := []models.Team{{Name: "North", OrganizationID: org.ID}, {Name: "South", OrganizationID: org.ID}}
	require.NoError(t, app.DB.Create(&teams).Error)
	assignment := map[string]any{"teams": []uuid.UUID{teams[0].ID, teams[1].ID}, "members": []uuid.UUID{admin.ID, member.ID}, "notes": "Planning", "labels": []string{"Priority"}}
	payload := map[string]any{"name": "Trello", "lists": []any{map[string]any{"name": "Queue", "cards": []any{map[string]any{"title": "Standalone", "details": assignment, "due_at": time.Now().UTC()}, map[string]any{"title": "Second"}}}}}
	var resp struct{ Data models.Board }
	require.NoError(t, json.Unmarshal([]byte(a.call(app.ImportBoard, uuid.Nil, payload, 200)), &resp))
	b := resp.Data.ID
	var tasks []models.BoardCard
	require.NoError(t, app.DB.Where("board_id=?", b).Order("position").Find(&tasks).Error)
	require.Len(t, tasks, 2)
	require.Nil(t, tasks[0].ContactID)
	require.Len(t, tasks[0].Details.Teams, 2)
	require.Len(t, tasks[0].Details.Members, 2)
	require.NotNil(t, tasks[0].DueAt)
	m.call(app.BoardDetail, b, nil, 404)
	require.NoError(t, app.DB.Create(&models.TeamMember{UserID: member.ID, TeamID: teams[1].ID}).Error)
	a.call(app.ShareBoardTeams, b, map[string]any{"teams": assignment["teams"]}, 200)
	require.Contains(t, m.call(app.BoardDetail, b, nil, 200), "Standalone")
	m.call(app.EditColumns, b, map[string]string{"action": "add", "label": "Bad"}, 404)
	a.call(app.EditColumns, b, map[string]string{"action": "add", "label": "Review"}, 200)
	var updated models.Board
	require.NoError(t, app.DB.First(&updated, "id=?", b).Error)
	review := updated.Columns[len(updated.Columns)-1].ID
	// Agents can update a shared task without directory permissions. They
	// may retain the existing assignments but cannot add undisclosed users.
	change := tasks[0].Details
	change.Notes = "Updated after review"
	edit := map[string]any{"card_id": tasks[0].ID, "stage": tasks[0].Stage, "details": change}
	m.call(app.SaveCard, b, edit, 200)
	var saved models.BoardCard
	require.NoError(t, app.DB.First(&saved, "id=?", tasks[0].ID).Error)
	require.Equal(t, change, saved.Details)
	change.Members = append(change.Members, outside.ID)
	edit["details"] = change
	m.call(app.SaveCard, b, edit, 400)
	m.call(app.SaveCard, b, map[string]any{"card_id": tasks[0].ID, "stage": review}, 200)
	a.call(app.SaveCard, b, map[string]any{"card_id": tasks[1].ID, "stage": "invalid"}, 400)
	a.call(app.SaveCard, b, map[string]any{"stage": review, "title": "Manual", "details": assignment}, 200)
	a.call(app.EditColumns, b, map[string]string{"action": "rename", "id": review, "label": "Review soon"}, 200)
	a.call(app.EditColumns, b, map[string]string{"action": "left", "id": review}, 200)
	a.call(app.EditColumns, b, map[string]string{"action": "delete", "id": review, "destination": review}, 400)
	a.call(app.EditColumns, b, map[string]string{"action": "delete", "id": review, "destination": "won"}, 200)
	var count int64
	require.NoError(t, app.DB.Model(&models.BoardCard{}).Where("board_id=? AND stage='won'", b).Count(&count).Error)
	require.EqualValues(t, 2, count)
	a.call(app.EditColumns, b, map[string]string{"action": "delete", "id": "booked", "destination": "won"}, 200)
	require.NoError(t, app.DB.Create(&models.BoardCard{BoardID: b, OrganizationID: org.ID, Title: "Automated", Stage: "booked"}).Error)
	require.Contains(t, a.call(app.BoardDetail, b, nil, 200), `"stage":"won","title":"Automated"`)
	a.call(app.ShareBoardTeams, b, map[string]any{"teams": []uuid.UUID{}}, 200)
	m.call(app.BoardDetail, b, nil, 404)
	assignment["members"] = []uuid.UUID{outside.ID}
	a.call(app.ImportBoard, uuid.Nil, payload, 400)
	a.call(app.SaveCard, b, map[string]any{"stage": "won", "title": "Invalid", "details": assignment}, 400)
	require.NoError(t, app.DB.Model(&models.Board{}).Where("owner_id=?", admin.ID).Count(&count).Error)
	require.EqualValues(t, 1, count)
}
