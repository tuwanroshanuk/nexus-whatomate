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
	UserID                  uuid.UUID
	ConversationScope       string
	IsSuperAdmin, CanAssign bool
}

func (m conversationMember) effectiveScope() string {
	if m.IsSuperAdmin || m.ConversationScope == scopeRole && m.CanAssign {
		return scopeAll
	}
	switch m.ConversationScope {
	case scopeQueue, scopeAll:
		return m.ConversationScope
	}
	return scopeAssigned
}

// Resolve against the current membership, never the user's home workspace or
// editable profile settings. A missing membership fails closed.
func (a *App) conversationMembers(orgID uuid.UUID) *gorm.DB {
	return a.DB.Model(&models.UserOrganization{}).
		Select(`user_organizations.user_id, user_organizations.conversation_scope, users.is_super_admin,
  EXISTS (SELECT 1 FROM role_permissions rp JOIN permissions p ON rp.permission_id=p.id
    JOIN custom_roles cr ON cr.id=rp.custom_role_id AND cr.deleted_at IS NULL
    WHERE cr.organization_id=user_organizations.organization_id AND cr.id=user_organizations.role_id
      AND p.resource='chat.assign' AND p.action='write' AND p.deleted_at IS NULL) AS can_assign`).
		Joins("JOIN users ON users.id=user_organizations.user_id AND users.is_active AND users.deleted_at IS NULL").
		Where("user_organizations.organization_id=?", orgID)
}

func (a *App) conversationScope(userID, orgID uuid.UUID) string {
	var m conversationMember
	if a.conversationMembers(orgID).Where("user_organizations.user_id=?", userID).Take(&m).Error != nil {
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
	if a.conversationMembers(orgID).Where("user_organizations.user_id IN ?", ids).Find(&members).Error != nil {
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
