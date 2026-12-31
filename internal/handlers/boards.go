package handlers

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shridarpatil/whatomate/internal/models"
	"github.com/shridarpatil/whatomate/internal/utils"
	"github.com/zerodha/fastglue"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (a *App) plannerAuth(r *fastglue.Request, action string) (uuid.UUID, uuid.UUID, error) {
	org, user, err := a.requireAuth(r, models.ResourceChat, action)
	if err == nil && a.conversationScope(user, org) == "" {
		_ = r.SendErrorEnvelope(403, "Active workspace membership required", nil, "")
		err = errEnvelopeSent
	}
	return org, user, err
}

func (a *App) boardsFor(org, user uuid.UUID) *gorm.DB {
	grants := a.DB.Model(&models.BoardShare{}).Select("board_id").Where("organization_id=? AND (user_id IS NULL OR user_id=?)", org, user)
	return a.DB.Model(&models.Board{}).Where("organization_id IN (?)", a.DB.Model(&models.Organization{}).Select("id")).Where("((organization_id=? AND owner_id=?) OR id IN (?))", org, user, grants)
}

func (a *App) ListBoards(r *fastglue.Request) error {
	org, user, err := a.plannerAuth(r, models.ActionRead)
	if err != nil {
		return nil
	}
	var boards []models.Board
	if a.boardsFor(org, user).Order("created_at").Find(&boards).Error != nil {
		return plannerError(r)
	}
	return r.SendEnvelope(map[string]any{"boards": boards, "workspace_id": org})
}

func plannerError(r *fastglue.Request) error {
	return r.SendErrorEnvelope(500, "Could not save or load planner data", nil, "")
}

func (a *App) CreateBoard(r *fastglue.Request) error {
	org, user, err := a.plannerAuth(r, models.ActionWrite)
	if err != nil {
		return nil
	}
	var req struct {
		Name string `json:"name"`
	}
	if a.decodeRequest(r, &req) != nil {
		return nil
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || len(name) > 90 {
		return r.SendErrorEnvelope(400, "Enter a short board name", nil, "")
	}
	board := models.Board{OwnerID: user, OrganizationID: org, Name: name}
	if a.DB.Create(&board).Error != nil {
		return plannerError(r)
	}
	return r.SendEnvelope(board)
}

type boardItem struct {
	ID        uuid.UUID  `json:"id"`
	Stage     string     `json:"stage"`
	Title     string     `json:"title"`
	ContactID *uuid.UUID `json:"contact_id,omitempty"`
	Customer  string     `json:"customer,omitempty"`
	DueAt     *time.Time `json:"due_at,omitempty"`
	Foreign   bool       `json:"foreign"`
}

func (a *App) BoardDetail(r *fastglue.Request) error {
	org, user, err := a.plannerAuth(r, models.ActionRead)
	if err != nil {
		return nil
	}
	id, err := parsePathUUID(r, "id", "board")
	if err != nil {
		return nil
	}
	var b models.Board
	if a.boardsFor(org, user).First(&b, "id=?", id).Error != nil {
		return r.SendErrorEnvelope(404, "Board not found", nil, "")
	}
	// Local cards obey inbox visibility. For other workspaces project only
	// the deliberately shared title and stage, never identifiers for chats.
	var rows []struct {
		models.BoardCard
		ProfileName, PhoneNumber string
	}
	if a.DB.Model(&models.BoardCard{}).Select("board_cards.*, contacts.profile_name, contacts.phone_number").
		Joins("JOIN organizations o ON o.id=board_cards.organization_id AND o.deleted_at IS NULL").
		Joins("JOIN contacts ON contacts.id=board_cards.contact_id AND contacts.organization_id=board_cards.organization_id AND contacts.deleted_at IS NULL").
		Where("board_cards.board_id=? AND (board_cards.organization_id<>? OR board_cards.contact_id IN (?))", id, org, a.visibleContacts(user, org).Select("id")).
		Order("board_cards.updated_at DESC").Find(&rows).Error != nil {
		return plannerError(r)
	}
	items := make([]boardItem, 0, len(rows))
	mask := a.ShouldMaskPhoneNumbers(org)
	for _, row := range rows {
		entry := boardItem{ID: row.ID, Stage: row.Stage, Title: row.Title, Foreign: row.OrganizationID != org}
		if !entry.Foreign {
			entry.ContactID = &row.ContactID
			entry.DueAt = row.DueAt
			name, phone := row.ProfileName, row.PhoneNumber
			if mask {
				name = utils.MaskIfPhoneNumber(name)
				phone = utils.MaskPhoneNumber(phone)
			}
			entry.Customer = name
			if name == "" {
				entry.Customer = phone
			}
		}
		items = append(items, entry)
	}
	owner := b.OwnerID == user && b.OrganizationID == org
	var shares []models.BoardShare
	var targets []struct {
		ID   uuid.UUID `json:"id"`
		Name string    `json:"name"`
	}
	if owner {
		if a.DB.Where("board_id=?", id).Find(&shares).Error != nil {
			return plannerError(r)
		}
		if a.HasPermission(user, models.ResourceUsers, models.ActionWrite, org) {
			if a.DB.Model(&models.Organization{}).Select("organizations.id,organizations.name").
				Joins("JOIN user_organizations m ON m.organization_id=organizations.id AND m.deleted_at IS NULL").
				Where("m.user_id=? AND organizations.id<>?", user, org).Scan(&targets).Error != nil {
				return plannerError(r)
			}
		}
	}
	return r.SendEnvelope(map[string]any{"board": b, "owner": owner, "cards": items, "shares": shares, "workspaces": targets})
}

func (a *App) ShareBoard(r *fastglue.Request) error {
	org, user, err := a.plannerAuth(r, models.ActionWrite)
	if err != nil {
		return nil
	}
	id, err := parsePathUUID(r, "id", "board")
	if err != nil {
		return nil
	}
	var req struct {
		Email     string    `json:"email"`
		Workspace uuid.UUID `json:"workspace_id"`
		Revoke    uuid.UUID `json:"revoke"`
	}
	if a.decodeRequest(r, &req) != nil {
		return nil
	}
	var b models.Board
	if a.DB.First(&b, "id=? AND organization_id=? AND owner_id=?", id, org, user).Error != nil {
		return r.SendErrorEnvelope(403, "Only the board owner can share it", nil, "")
	}
	if req.Revoke != uuid.Nil {
		if a.DB.Where("board_id=? AND id=?", id, req.Revoke).Delete(&models.BoardShare{}).Error != nil {
			return plannerError(r)
		}
		return r.SendEnvelope(map[string]bool{"revoked": true})
	}
	grant := models.BoardShare{BoardID: id, OrganizationID: org}
	if req.Email != "" && req.Workspace == uuid.Nil {
		var member models.User
		if a.DB.Joins("JOIN user_organizations m ON m.user_id=users.id AND m.deleted_at IS NULL").
			Where("m.organization_id=? AND lower(users.email)=lower(?) AND users.is_active", org, strings.TrimSpace(req.Email)).First(&member).Error != nil {
			return r.SendErrorEnvelope(404, "Choose an active member of this workspace", nil, "")
		}
		grant.UserID = &member.ID
		grant.Label = member.FullName
	} else if req.Email == "" && req.Workspace != uuid.Nil {
		var workspace models.Organization
		if req.Workspace != org && (!a.HasPermission(user, models.ResourceUsers, models.ActionWrite, org) || a.conversationScope(user, req.Workspace) == "" || !a.HasPermission(user, models.ResourceUsers, models.ActionWrite, req.Workspace)) {
			return r.SendErrorEnvelope(403, "Manage users in both workspaces to share between them", nil, "")
		}
		if a.DB.First(&workspace, "id=?", req.Workspace).Error != nil {
			return r.SendErrorEnvelope(404, "Workspace not found", nil, "")
		}
		grant.OrganizationID = req.Workspace
		grant.Label = workspace.Name + " · workspace"
	} else {
		return r.SendErrorEnvelope(400, "Choose one person or workspace", nil, "")
	}
	err = a.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&b).Error; err != nil {
			return err
		}
		var count int64
		if err := tx.Model(&models.BoardShare{}).Where("board_id=? AND organization_id=? AND user_id IS NOT DISTINCT FROM ?", id, grant.OrganizationID, grant.UserID).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return nil
		}
		return tx.Create(&grant).Error
	})
	if err != nil {
		return plannerError(r)
	}
	return r.SendEnvelope(map[string]bool{"shared": true})
}

func validStage(s string) bool {
	switch s {
	case "new", "contacted", "qualified", "booked", "follow_up", "won", "lost":
		return true
	}
	return false
}

func saveStage(tx *gorm.DB, org, board, contact uuid.UUID, stage string, title *string, due *time.Time) error {
	card := models.BoardCard{OrganizationID: org, BoardID: board, ContactID: contact, Stage: stage, DueAt: due}
	fields := []string{"stage", "due_at", "updated_at"}
	if title != nil {
		card.Title = strings.TrimSpace(*title)
		fields = append(fields, "title")
	}
	return tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "board_id"}, {Name: "contact_id"}}, DoUpdates: clause.AssignmentColumns(fields)}).Create(&card).Error
}

func (a *App) SaveCard(r *fastglue.Request) error {
	org, user, err := a.plannerAuth(r, models.ActionWrite)
	if err != nil {
		return nil
	}
	id, err := parsePathUUID(r, "id", "board")
	if err != nil {
		return nil
	}
	var req struct {
		ContactID uuid.UUID  `json:"contact_id"`
		CardID    uuid.UUID  `json:"card_id"`
		Stage     string     `json:"stage"`
		Title     *string    `json:"title"`
		DueAt     *time.Time `json:"due_at"`
	}
	if a.decodeRequest(r, &req) != nil {
		return nil
	}
	if !validStage(req.Stage) || (req.Title != nil && len(*req.Title) > 100) {
		return r.SendErrorEnvelope(400, "Invalid status or title", nil, "")
	}
	var b models.Board
	if a.boardsFor(org, user).First(&b, "id=?", id).Error != nil {
		return r.SendErrorEnvelope(404, "Board not found", nil, "")
	}
	if req.CardID != uuid.Nil {
		var card models.BoardCard
		if a.DB.First(&card, "board_id=? AND id=?", id, req.CardID).Error != nil {
			return r.SendErrorEnvelope(404, "Card not found", nil, "")
		}
		if card.OrganizationID == org && !a.canAccessContact(user, org, card.ContactID) {
			return r.SendErrorEnvelope(404, "Card not found", nil, "")
		}
		if a.DB.Model(&card).Update("stage", req.Stage).Error != nil {
			return plannerError(r)
		}
	} else {
		if !a.canAccessContact(user, org, req.ContactID) {
			return r.SendErrorEnvelope(404, "Contact not found", nil, "")
		}
		if saveStage(a.DB, org, id, req.ContactID, req.Stage, req.Title, req.DueAt) != nil {
			return plannerError(r)
		}
	}
	return r.SendEnvelope(map[string]bool{"saved": true})
}
