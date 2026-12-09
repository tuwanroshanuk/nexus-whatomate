package handlers

import (
	"time"

	"github.com/shridarpatil/whatomate/internal/models"
	"github.com/valyala/fasthttp"
	"github.com/zerodha/fastglue"
)

type dashboardOverview struct {
	Outgoing                int64  `json:"outgoing"`
	Incoming                int64  `json:"incoming"`
	Sent                    int64  `json:"sent"`
	Delivered               int64  `json:"delivered"`
	SentByAgents            int64  `json:"sent_by_agents"`
	Failed                  int64  `json:"failed"`
	Contacts                int64  `json:"contacts"`
	Conversations           int64  `json:"conversations"`
	UnreadConversations     int64  `json:"unread_conversations"`
	UnassignedConversations int64  `json:"unassigned_conversations"`
	PendingTemplates        *int64 `json:"pending_templates"`
	AnsweredCalls           int64  `json:"answered_calls"`
	MissedCalls             int64  `json:"missed_calls"`
	TransferredCalls        int64  `json:"transferred_calls"`
	WorkspaceMembers        int64  `json:"workspace_members"`
	ChatbotFlows            int64  `json:"chatbot_flows"`
}

func (a *App) sendDashboardOverview(r *fastglue.Request, start, end time.Time) error {
	orgID, userID, err := a.getOrgAndUserID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}
	if !a.HasPermission(userID, models.ResourceAnalytics, models.ActionRead, orgID) {
		return r.SendErrorEnvelope(fasthttp.StatusForbidden, "Permission denied", nil, "")
	}

	stats := dashboardOverview{}
	messages := a.DB.Model(&models.Message{}).
		Where("organization_id = ? AND created_at BETWEEN ? AND ?", orgID, start, end).
		Select(`
			COUNT(*) FILTER (WHERE direction = 'outgoing') AS outgoing,
			COUNT(*) FILTER (WHERE direction = 'incoming') AS incoming,
			COUNT(*) FILTER (WHERE direction = 'outgoing' AND status IN ('sent', 'delivered', 'read')) AS sent,
			COUNT(*) FILTER (WHERE direction = 'outgoing' AND status IN ('delivered', 'read')) AS delivered,
			COUNT(*) FILTER (WHERE direction = 'outgoing' AND sent_by_user_id IS NOT NULL) AS sent_by_agents,
			COUNT(*) FILTER (WHERE direction = 'outgoing' AND status = 'failed') AS failed
		`).Scan(&stats)

	contacts := a.scopeAssignedContact(a.DB.Model(&models.Contact{}).
		Where("organization_id = ?", orgID), userID, orgID).
		Select(`
			COUNT(*) AS contacts,
			COUNT(*) FILTER (WHERE last_message_at IS NOT NULL) AS conversations,
			COUNT(*) FILTER (WHERE last_message_at IS NOT NULL AND EXISTS (
				SELECT 1 FROM messages
				WHERE contact_id = contacts.id AND organization_id = contacts.organization_id
				AND direction = 'incoming' AND status != 'read' AND deleted_at IS NULL
			)) AS unread_conversations,
			COUNT(*) FILTER (WHERE last_message_at IS NOT NULL AND assigned_user_id IS NULL AND (resolved_through IS NULL OR last_message_at > resolved_through)) AS unassigned_conversations
		`).Scan(&stats)

	calls := a.DB.Model(&models.CallLog{}).
		Where("call_logs.organization_id = ? AND call_logs.created_at BETWEEN ? AND ?", orgID, start, end)
	if !a.HasPermission(userID, models.ResourceCallLogs, models.ActionRead, orgID) {
		calls = calls.Where("call_logs.agent_id = ?", userID)
	}
	calls = calls.Select(`
		COUNT(*) FILTER (WHERE answered_at IS NOT NULL) AS answered_calls,
		COUNT(*) FILTER (WHERE status = 'missed') AS missed_calls,
		COUNT(*) FILTER (WHERE EXISTS (
			SELECT 1 FROM call_transfers
			WHERE call_log_id = call_logs.id AND organization_id = call_logs.organization_id
			AND connected_at IS NOT NULL AND deleted_at IS NULL
		)) AS transferred_calls
	`).Scan(&stats)

	members := a.DB.Model(&models.UserOrganization{}).Where("organization_id = ?", orgID).Count(&stats.WorkspaceMembers)
	flows := a.DB.Model(&models.ChatbotFlow{}).Where("organization_id = ?", orgID).Count(&stats.ChatbotFlows)

	queries := []error{messages.Error, contacts.Error, calls.Error, members.Error, flows.Error}
	if a.HasPermission(userID, models.ResourceTemplates, models.ActionRead, orgID) {
		var pending int64
		queries = append(queries, a.DB.Model(&models.Template{}).
			Where("organization_id = ? AND status = ?", orgID, "PENDING").Count(&pending).Error)
		stats.PendingTemplates = &pending
	}
	for _, queryErr := range queries {
		if queryErr != nil {
			a.Log.Error("Failed to load dashboard overview", "error", queryErr)
			return r.SendErrorEnvelope(fasthttp.StatusInternalServerError, "Failed to load dashboard overview", nil, "")
		}
	}

	return r.SendEnvelope(stats)
}
