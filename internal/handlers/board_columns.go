package handlers

import (
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/shridarpatil/whatomate/internal/models"
	"github.com/zerodha/fastglue"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const maxBoardColumns = 100

var errBoardInput = errors.New("invalid board data")

func columnsFor(b models.Board) []models.BoardColumn {
	if len(b.Columns) > 0 {
		return b.Columns
	}
	return []models.BoardColumn{
		{ID: "new", Label: "New"}, {ID: "contacted", Label: "Contacted"}, {ID: "qualified", Label: "Qualified"},
		{ID: "booked", Label: "Booked"}, {ID: "follow_up", Label: "Follow up"}, {ID: "won", Label: "Won"}, {ID: "lost", Label: "Lost"},
	}
}

func columnIndex(cols []models.BoardColumn, id string) int {
	return slices.IndexFunc(cols, func(c models.BoardColumn) bool { return c.ID == id })
}

func newColumn(label string) models.BoardColumn {
	return models.BoardColumn{ID: uuid.NewString()[:23], Label: label}
}

func boardResult(r *fastglue.Request, err error) error {
	if errors.Is(err, errBoardInput) {
		return r.SendErrorEnvelope(400, "Check the column, card and assignments, then try again", nil, "")
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return r.SendErrorEnvelope(404, "Board or card unavailable", nil, "")
	}
	if err != nil {
		return plannerError(r)
	}
	return r.SendEnvelope(map[string]bool{"saved": true})
}

// Column changes and card writes take the same board lock. A concurrent move
// can never strand a card in a column that has just been deleted.
func (a *App) editOwnedBoard(r *fastglue.Request, edit func(*gorm.DB, *models.Board) error) error {
	org, user, err := a.plannerAuth(r, models.ActionWrite)
	if err != nil {
		return nil
	}
	id, err := parsePathUUID(r, "id", "board")
	if err != nil {
		return nil
	}
	err = a.DB.Transaction(func(tx *gorm.DB) error {
		var b models.Board
		if e := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&b, "id=? AND organization_id=? AND owner_id=?", id, org, user).Error; e != nil {
			return e
		}
		return edit(tx, &b)
	})
	return boardResult(r, err)
}

func (a *App) EditColumns(r *fastglue.Request) error {
	var req struct{ Action, ID, Label, Destination string }
	if a.decodeRequest(r, &req) != nil {
		return nil
	}
	return a.editOwnedBoard(r, func(tx *gorm.DB, b *models.Board) error {
		cols := columnsFor(*b)
		n := columnIndex(cols, req.ID)
		if req.Action != "add" && n < 0 {
			return errBoardInput
		}
		label := strings.TrimSpace(req.Label)
		if req.Action == "add" || req.Action == "rename" {
			if label == "" || utf8.RuneCountInString(label) > 100 {
				return errBoardInput
			}
		}
		switch req.Action {
		case "add":
			if len(cols) >= maxBoardColumns {
				return errBoardInput
			}
			cols = append(cols, newColumn(label))
		case "rename":
			cols[n].Label = label
		case "left", "right":
			next := n + 1
			if req.Action == "left" {
				next = n - 1
			}
			if next < 0 || next >= len(cols) {
				return errBoardInput
			}
			cols[n], cols[next] = cols[next], cols[n]
		case "delete":
			to := columnIndex(cols, req.Destination)
			if to < 0 || to == n {
				return errBoardInput
			}
			// Booking and outbound-message rules use stable internal stages. Keep
			// their meaning (including in-flight appointments) under the new heading.
			cols[to].Routes = append(cols[to].Routes, cols[n].Routes...)
			switch req.ID {
			case "booked", "follow_up", "won", "contacted", "new", "lost":
				cols[to].Routes = append(cols[to].Routes, req.ID)
			default:
				if err := tx.Model(&models.BoardCard{}).Where("board_id=? AND stage=?", b.ID, req.ID).Update("stage", req.Destination).Error; err != nil {
					return err
				}
			}
			cols = slices.Delete(cols, n, n+1)
		default:
			return errBoardInput
		}
		b.Columns = cols
		return tx.Select("Columns").Updates(b).Error
	})
}

type boardPerson struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}
type boardDirectory struct {
	Members []boardPerson `json:"members"`
	Teams   []boardPerson `json:"teams"`
}

func (a *App) boardDirectory(org, user uuid.UUID) (boardDirectory, error) {
	d := boardDirectory{Members: []boardPerson{}, Teams: []boardPerson{}}
	q := a.DB.Model(&models.User{}).Select("users.id,users.full_name AS name").
		Joins("JOIN user_organizations m ON m.user_id=users.id AND m.deleted_at IS NULL").
		Where("m.organization_id=? AND users.is_active", org)
	if !a.HasPermission(user, models.ResourceUsers, models.ActionRead, org) {
		q = q.Where("users.id=?", user)
	}
	if err := q.Order("users.full_name").Scan(&d.Members).Error; err != nil {
		return d, err
	}
	if a.HasPermission(user, models.ResourceTeams, models.ActionRead, org) {
		if err := a.DB.Model(&models.Team{}).Select("id,name").Where("organization_id=? AND is_active", org).Order("name").Scan(&d.Teams).Error; err != nil {
			return d, err
		}
	}
	return d, nil
}

func (a *App) BoardDirectory(r *fastglue.Request) error {
	org, user, err := a.plannerAuth(r, models.ActionWrite)
	if err != nil {
		return nil
	}
	d, err := a.boardDirectory(org, user)
	if err != nil {
		return plannerError(r)
	}
	return r.SendEnvelope(d)
}

func validTargets(ids []uuid.UUID, options []boardPerson, prior []uuid.UUID) bool {
	if len(ids) > 100 {
		return false
	}
	seen := make(map[uuid.UUID]bool, len(ids))
	for _, id := range ids {
		if seen[id] || (!slices.Contains(prior, id) && !slices.ContainsFunc(options, func(o boardPerson) bool { return o.ID == id })) {
			return false
		}
		seen[id] = true
	}
	return true
}

func (a *App) ShareBoardTeams(r *fastglue.Request) error {
	var req struct {
		Teams []uuid.UUID `json:"teams"`
	}
	if a.decodeRequest(r, &req) != nil {
		return nil
	}
	return a.editOwnedBoard(r, func(tx *gorm.DB, b *models.Board) error {
		if req.Teams == nil || !a.HasPermission(b.OwnerID, models.ResourceTeams, models.ActionRead, b.OrganizationID) {
			return errBoardInput
		}
		d, err := a.boardDirectory(b.OrganizationID, b.OwnerID)
		if err != nil {
			return err
		}
		if !validTargets(req.Teams, d.Teams, nil) {
			return errBoardInput
		}
		b.TeamIDs = req.Teams
		return tx.Select("TeamIDs").Updates(b).Error
	})
}
