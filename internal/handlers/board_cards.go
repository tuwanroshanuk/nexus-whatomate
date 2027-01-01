package handlers

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/shridarpatil/whatomate/internal/models"
	"github.com/zerodha/fastglue"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func validDetails(d models.CardDetails, dir boardDirectory, prior models.CardDetails) bool {
	if len(d.Notes) > 50000 || len(d.Labels) > 40 ||
		!validTargets(d.Members, dir.Members, prior.Members) || !validTargets(d.Teams, dir.Teams, prior.Teams) {
		return false
	}
	for _, v := range d.Labels {
		if len(v) > 256 {
			return false
		}
	}
	return true
}

type cardFields struct {
	Title   *string             `json:"title"`
	DueAt   *time.Time          `json:"due_at"`
	Details *models.CardDetails `json:"details"`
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
		cardFields
		Stage     string    `json:"stage"`
		ContactID uuid.UUID `json:"contact_id"`
		CardID    uuid.UUID `json:"card_id"`
	}
	if a.decodeRequest(r, &req) != nil {
		return nil
	}
	if req.Title != nil {
		*req.Title = strings.TrimSpace(*req.Title)
		if utf8.RuneCountInString(*req.Title) > 512 {
			return boardResult(r, errBoardInput)
		}
	}
	var dir boardDirectory
	if req.Details != nil {
		dir, err = a.boardDirectory(org, user)
		if err != nil {
			return plannerError(r)
		}
		if req.CardID == uuid.Nil && !validDetails(*req.Details, dir, models.CardDetails{}) {
			return r.SendErrorEnvelope(400, "Check assignments and note length", nil, "")
		}
	}
	err = a.DB.Transaction(func(tx *gorm.DB) error {
		var b models.Board
		if e := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id IN (?)", a.boardsFor(org, user).Select("id")).First(&b, "id=?", id).Error; e != nil {
			return e
		}
		cols := columnsFor(b)
		idx := columnIndex(cols, req.Stage)
		if idx < 0 {
			return errBoardInput
		}
		if req.CardID == uuid.Nil && req.ContactID != uuid.Nil {
			if !a.canAccessContact(user, org, req.ContactID) {
				return gorm.ErrRecordNotFound
			}
			if e := saveStage(tx, org, id, req.ContactID, req.Stage, req.Title, req.DueAt); e != nil {
				return e
			}
			if req.Details == nil {
				return nil
			}
			return tx.Model(&models.BoardCard{}).Where("board_id=? AND contact_id=? AND organization_id=?", id, req.ContactID, org).
				Select("Details").Updates(models.BoardCard{Details: *req.Details}).Error
		}
		card := models.BoardCard{BoardID: id, OrganizationID: org, Stage: req.Stage}
		existing := req.CardID != uuid.Nil
		if existing {
			active := tx.Model(&models.Organization{}).Select("id")
			if e := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("organization_id IN (?)", active).First(&card, "id=? AND board_id=?", req.CardID, id).Error; e != nil {
				return e
			}
			if card.ContactID != nil && card.OrganizationID == org && !a.canAccessContact(user, org, *card.ContactID) {
				return gorm.ErrRecordNotFound
			}
			if card.OrganizationID != org && (req.Title != nil || req.Details != nil || req.DueAt != nil) {
				return gorm.ErrRecordNotFound
			}
			// Validate edits against the locked card. Existing assignments can
			// be retained without granting access to the full user directory.
			if req.Details != nil && !validDetails(*req.Details, dir, card.Details) {
				return errBoardInput
			}
			// A rename/edit must not invalidate a live booking after a column merge.
			if !columnHolds(cols[idx], card.Stage) {
				card.Stage = req.Stage
			}
			if req.Title == nil && req.Details == nil {
				return tx.Model(&card).Update("stage", card.Stage).Error
			}
		}
		if req.Title != nil {
			card.Title = *req.Title
		}
		if card.ContactID == nil && card.Title == "" {
			return errBoardInput
		}
		if req.Details != nil {
			card.Details = *req.Details
		}
		card.DueAt = req.DueAt
		if existing {
			return tx.Select("Title", "Stage", "Details", "DueAt").Updates(&card).Error
		}
		return tx.Create(&card).Error
	})
	return boardResult(r, err)
}

func columnHolds(c models.BoardColumn, stage string) bool {
	if c.ID == stage {
		return true
	}
	for _, s := range c.Routes {
		if s == stage {
			return true
		}
	}
	return false
}

// Import only the reviewed fields from the browser. No contact, chat, grant
// or automation is created from Trello identifiers.
func (a *App) ImportBoard(r *fastglue.Request) error {
	org, user, err := a.plannerAuth(r, models.ActionWrite)
	if err != nil {
		return nil
	}
	var req struct {
		Name  string `json:"name"`
		Lists []struct {
			Name  string       `json:"name"`
			Cards []cardFields `json:"cards"`
		} `json:"lists"`
	}
	if a.decodeRequest(r, &req) != nil {
		return nil
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" || utf8.RuneCountInString(req.Name) > 90 || len(req.Lists) == 0 || len(req.Lists) > maxBoardColumns-3 {
		return boardResult(r, errBoardInput)
	}
	dir, err := a.boardDirectory(org, user)
	if err != nil {
		return plannerError(r)
	}
	b := models.Board{Name: req.Name, OrganizationID: org, OwnerID: user}
	defaults := columnsFor(b)
	cards := []models.BoardCard{}
	for _, list := range req.Lists {
		name := strings.TrimSpace(list.Name)
		if name == "" || utf8.RuneCountInString(name) > 100 {
			return boardResult(r, errBoardInput)
		}
		col := newColumn(name)
		for _, s := range defaults {
			if strings.EqualFold(s.Label, name) && columnIndex(b.Columns, s.ID) < 0 {
				col = s
				break
			}
		}
		b.Columns = append(b.Columns, col)
		for pos, in := range list.Cards {
			if len(cards) >= 5000 || in.Title == nil || strings.TrimSpace(*in.Title) == "" || utf8.RuneCountInString(*in.Title) > 512 {
				return boardResult(r, errBoardInput)
			}
			task := models.BoardCard{OrganizationID: org, Title: strings.TrimSpace(*in.Title), Stage: col.ID, DueAt: in.DueAt, Position: pos + 1}
			if in.Details != nil {
				if !validDetails(*in.Details, dir, models.CardDetails{}) {
					return boardResult(r, errBoardInput)
				}
				task.Details = *in.Details
			}
			cards = append(cards, task)
		}
	}
	for _, s := range defaults {
		if (s.ID == "booked" || s.ID == "won" || s.ID == "follow_up" || s.ID == "contacted" && columnIndex(b.Columns, "new") >= 0) && columnIndex(b.Columns, s.ID) < 0 {
			b.Columns = append(b.Columns, s)
		}
	}
	if len(b.Columns) > maxBoardColumns {
		return boardResult(r, errBoardInput)
	}
	err = a.DB.Transaction(func(tx *gorm.DB) error {
		if e := tx.Create(&b).Error; e != nil {
			return e
		}
		for i := range cards {
			cards[i].BoardID = b.ID
		}
		if len(cards) == 0 {
			return nil
		}
		return tx.CreateInBatches(cards, 150).Error
	})
	if err != nil {
		return plannerError(r)
	}
	return r.SendEnvelope(b)
}
