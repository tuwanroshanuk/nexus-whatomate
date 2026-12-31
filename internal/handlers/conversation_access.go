package handlers

import (
	"github.com/google/uuid"
	"github.com/shridarpatil/whatomate/internal/models"
	"github.com/shridarpatil/whatomate/internal/websocket"
	"github.com/valyala/fasthttp"
	"github.com/zerodha/fastglue"
	"gorm.io/gorm"
)

const (
	scopeAssigned = "assigned"
	scopeQueue    = "unassigned"
	scopeAll      = "all"
	scopeRole     = "role"
)

func validScope(scope string) bool {
	return scope == scopeAssigned || scope == scopeQueue || scope == scopeAll || scope == scopeRole
}

type conversationMember struct {
	UserID                           uuid.UUID
	ConversationScope                string
	IsSuperAdmin, IsAdmin, CanAssign bool
}

func (m conversationMember) effectiveScope() string {
	if m.IsSuperAdmin || m.IsAdmin || m.ConversationScope == scopeRole && m.CanAssign {
		return scopeAll
	}
	switch m.ConversationScope {
	case scopeQueue, scopeAll:
		return m.ConversationScope
	}
	return scopeAssigned
}

// Resolve access in the selected workspace. Only active super admins may
// open an existing organization without an explicit membership.
func (a *App) conversationMembers(orgID uuid.UUID) *gorm.DB {
	return a.DB.Model(&models.User{}).
		Select(`users.id AS user_id, m.conversation_scope, users.is_super_admin,
			(r.is_system AND r.name='admin') AS is_admin,
			EXISTS (SELECT 1 FROM role_permissions rp JOIN permissions p ON rp.permission_id=p.id
				WHERE rp.custom_role_id=r.id AND p.resource='chat.assign'
				AND p.action='write' AND p.deleted_at IS NULL) AS can_assign`).
		Joins("JOIN organizations o ON o.id=? AND o.deleted_at IS NULL", orgID).
		Joins("LEFT JOIN user_organizations m ON m.user_id=users.id AND m.organization_id=o.id AND m.deleted_at IS NULL").
		Joins("LEFT JOIN custom_roles r ON r.id=m.role_id AND r.organization_id=o.id AND r.deleted_at IS NULL").
		Where("users.is_active AND (users.is_super_admin OR m.id IS NOT NULL)")
}

func (a *App) conversationScope(userID, orgID uuid.UUID) string {
	var m conversationMember
	if a.conversationMembers(orgID).Where("users.id=?", userID).Take(&m).Error != nil {
		return ""
	}
	return m.effectiveScope()
}

// A live direct handoff takes precedence over a saved owner. A transfer
// already picked up by another agent is never part of the unassigned queue.
const ownerSQL = `COALESCE((SELECT t.agent_id FROM agent_transfers t
 WHERE t.contact_id=contacts.id AND t.organization_id=contacts.organization_id
 AND t.status='active' AND t.agent_id IS NOT NULL AND t.deleted_at IS NULL
 ORDER BY t.transferred_at DESC, t.id DESC LIMIT 1), contacts.assigned_user_id)`

func scopeConversations(q *gorm.DB, scope string, userID uuid.UUID) *gorm.DB {
	switch scope {
	case scopeAll:
		return q
	case scopeQueue:
		return q.Where("("+ownerSQL+" = ? OR "+ownerSQL+" IS NULL)", userID)
	case scopeAssigned:
		return q.Where(ownerSQL+" = ?", userID)
	default:
		return q.Where("FALSE")
	}
}

func (a *App) scopeAssignedContact(q *gorm.DB, userID, orgID uuid.UUID) *gorm.DB {
	return scopeConversations(q, a.conversationScope(userID, orgID), userID)
}

func (a *App) visibleContacts(userID, orgID uuid.UUID) *gorm.DB {
	return a.scopeAssignedContact(a.DB.Model(&models.Contact{}).Where("contacts.organization_id = ?", orgID), userID, orgID)
}

func (a *App) canAccessContact(userID, orgID, id uuid.UUID) bool {
	var c models.Contact
	return a.visibleContacts(userID, orgID).Select("id").Where("id = ?", id).Take(&c).Error == nil
}

// Route private events to authorized users only, including background tabs.
// The hub's currentContact is a client-controlled subscription, not an ACL.
func (a *App) broadcastConversation(orgID, contactID uuid.UUID, msg websocket.WSMessage) {
	if a.WSHub == nil {
		return
	}
	ids := a.WSHub.OnlineUserIDs(orgID)
	var c struct{ Owner *uuid.UUID }
	if a.DB.Model(&models.Contact{}).Select(ownerSQL+" AS owner").Where("id=? AND organization_id=?", contactID, orgID).Take(&c).Error != nil {
		return
	}
	payload, isNew := msg.Payload.(map[string]any)
	isNew = isNew && msg.Type == websocket.TypeNewMessage
	if isNew {
		payload["assigned_user_id"] = ""
		if c.Owner != nil {
			ids = append(ids, *c.Owner)
		}
	}
	if len(ids) == 0 {
		return
	}
	var members []conversationMember
	if a.conversationMembers(orgID).Where("users.id IN ?", ids).Find(&members).Error != nil {
		return
	}
	audience := make([]uuid.UUID, 0, len(members))
	for _, m := range members {
		mine := c.Owner != nil && *c.Owner == m.UserID
		scope := m.effectiveScope()
		if mine && isNew {
			payload["assigned_user_id"] = m.UserID.String()
		}
		if mine || scope == scopeAll || (scope == scopeQueue && c.Owner == nil) {
			audience = append(audience, m.UserID)
		}
	}
	a.WSHub.BroadcastConversation(orgID, audience, msg)
}

func (a *App) SetContactBlock(r *fastglue.Request) error {
	org, user, err := a.requireAuth(r, models.ResourceChat, models.ActionWrite)
	if err != nil {
		return nil
	}
	id, err := parsePathUUID(r, "id", "contact")
	if err != nil {
		return nil
	}
	var req struct {
		Blocked *bool `json:"blocked"`
	}
	if a.decodeRequest(r, &req) != nil {
		return nil
	}
	if req.Blocked == nil {
		return r.SendErrorEnvelope(400, "Specify blocked", nil, "")
	}
	result := a.visibleContacts(user, org).Where("id = ?", id).Update("blocked", *req.Blocked)
	if result.Error != nil {
		return r.SendErrorEnvelope(500, "Could not update block", nil, "")
	}
	if result.RowsAffected == 0 {
		return r.SendErrorEnvelope(fasthttp.StatusNotFound, "Contact not found", nil, "")
	}
	a.logAudit(org, user, "contact", id, models.AuditActionUpdated, nil, map[string]any{"blocked": *req.Blocked})
	a.broadcastConversation(org, id, websocket.WSMessage{Type: websocket.TypeContactUpdate, Payload: map[string]any{"contact_id": id, "blocked": *req.Blocked}})
	return r.SendEnvelope(req)
}

// No contact identifiers or message data are sent to former viewers.
func (a *App) refreshInbox(org uuid.UUID) {
	if a.WSHub != nil {
		a.WSHub.BroadcastToOrg(org, websocket.WSMessage{Type: "inbox_changed"})
	}
}
