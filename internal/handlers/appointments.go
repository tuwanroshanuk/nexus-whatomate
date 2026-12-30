package handlers

import (
	"context"
	"errors"
	"fmt"
	"time"
	_ "time/tzdata"

	"github.com/google/uuid"
	"github.com/shridarpatil/whatomate/internal/models"
	"github.com/shridarpatil/whatomate/internal/templateutil"
	"github.com/shridarpatil/whatomate/internal/utils"
	"github.com/zerodha/fastglue"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var errTaken = errors.New("slot unavailable")

type calendarItem struct {
	ID           uuid.UUID  `json:"id"`
	AgentID      uuid.UUID  `json:"agent_id"`
	Agent        string     `json:"agent"`
	StartsAt     time.Time  `json:"starts_at"`
	EndsAt       time.Time  `json:"ends_at"`
	Status       string     `json:"status"`
	ContactID    *uuid.UUID `json:"contact_id,omitempty"`
	Customer     string     `json:"customer,omitempty"`
	Notification string     `json:"notification,omitempty"`
	Failure      string     `json:"failure,omitempty"`
}

func (a *App) Calendar(r *fastglue.Request) error {
	org, user, err := a.plannerAuth(r, models.ActionRead)
	if err != nil {
		return nil
	}
	id, err := parsePathUUID(r, "id", "board")
	if err != nil {
		return nil
	}
	var board models.Board
	if a.boardsFor(org, user).First(&board, "id=?", id).Error != nil {
		return r.SendErrorEnvelope(404, "Board not found", nil, "")
	}
	start, err := time.Parse(time.RFC3339, string(r.RequestCtx.QueryArgs().Peek("from")))
	if err != nil {
		return r.SendErrorEnvelope(400, "Select a calendar week", nil, "")
	}
	var rows []struct {
		models.Appointment
		Agent, ProfileName, PhoneNumber string
		Visible                         bool
	}
	if err := a.DB.Model(&models.Appointment{}).
		Select("appointments.*,users.full_name AS agent, c.profile_name,c.phone_number,c.id IS NOT NULL AS visible").
		Joins("JOIN users ON users.id=appointments.agent_id AND users.deleted_at IS NULL AND users.is_active").
		Joins("JOIN user_organizations m ON m.user_id=users.id AND m.organization_id=appointments.organization_id AND m.deleted_at IS NULL").
		Joins("LEFT JOIN (?) c ON c.id=appointments.contact_id", a.visibleContacts(user, org).Select("id,profile_name,phone_number")).
		Where("appointments.organization_id=? AND starts_at>=? AND starts_at<? AND appointments.status<>'cancelled'", org, start, start.Add(8*24*time.Hour)).
		Order("starts_at ASC").Find(&rows).Error; err != nil {
		return plannerError(r)
	}
	slots := make([]calendarItem, 0, len(rows))
	mask := a.ShouldMaskPhoneNumbers(org)
	for _, s := range rows {
		item := calendarItem{ID: s.ID, AgentID: s.AgentID, Agent: s.Agent, StartsAt: s.StartsAt, EndsAt: s.EndsAt, Status: s.Status}
		if s.Status != "open" {
			if s.BoardID == nil || *s.BoardID != id || !s.Visible {
				item.Status = "busy"
			} else {
				item.ContactID = s.ContactID
				item.Notification = s.Notification
				item.Failure = s.Failure
				name, phone := s.ProfileName, s.PhoneNumber
				if mask {
					name = utils.MaskIfPhoneNumber(name)
					phone = utils.MaskPhoneNumber(phone)
				}
				item.Customer = name
				if name == "" {
					item.Customer = phone
				}
			}
		}
		slots = append(slots, item)
	}
	return r.SendEnvelope(map[string]any{"slots": slots})
}

func (a *App) PublishSlots(r *fastglue.Request) error {
	org, user, err := a.plannerAuth(r, models.ActionWrite)
	if err != nil {
		return nil
	}
	var req struct {
		StartsAt time.Time `json:"starts_at"`
		Minutes  int       `json:"minutes"`
		Count    int       `json:"count"`
		Zone     string    `json:"zone"`
	}
	if a.decodeRequest(r, &req) != nil {
		return nil
	}
	_, zoneErr := time.LoadLocation(req.Zone)
	if req.Zone == "" || len(req.Zone) > 80 || zoneErr != nil || !req.StartsAt.After(time.Now()) || req.Count < 1 || req.Count > 16 || req.Minutes < 10 || req.Minutes > 180 {
		return r.SendErrorEnvelope(400, "Choose a future start, time zone and 1–16 slots of 10–180 minutes", nil, "")
	}
	duration := time.Duration(req.Minutes) * time.Minute
	end := req.StartsAt.Add(time.Duration(req.Count) * duration)
	err = a.DB.Transaction(func(tx *gorm.DB) error {
		// Serialize availability changes on the agent, including their other workspaces.
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").First(&models.User{}, "id=?", user).Error; err != nil {
			return err
		}
		var count int64
		if err := tx.Model(&models.Appointment{}).Where("agent_id=? AND status<>'cancelled' AND starts_at<? AND ends_at>?", user, end, req.StartsAt).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return errTaken
		}
		slots := make([]models.Appointment, req.Count)
		for i := range slots {
			start := req.StartsAt.Add(time.Duration(i) * duration)
			slots[i] = models.Appointment{AgentID: user, OrganizationID: org, StartsAt: start, EndsAt: start.Add(duration), Zone: req.Zone, Status: "open"}
		}
		return tx.Create(&slots).Error
	})
	return appointmentResult(r, err)
}

func appointmentResult(r *fastglue.Request, err error) error {
	if errors.Is(err, errTaken) {
		return r.SendErrorEnvelope(409, "Time overlaps another slot or this booking changed. Refresh and try again.", nil, "")
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return r.SendErrorEnvelope(404, "Slot, board or customer unavailable", nil, "")
	}
	if err != nil {
		return plannerError(r)
	}
	return r.SendEnvelope(map[string]bool{"saved": true})
}

func (a *App) UpdateAppointment(r *fastglue.Request) error {
	org, user, err := a.plannerAuth(r, models.ActionWrite)
	if err != nil {
		return nil
	}
	id, err := parsePathUUID(r, "id", "slot")
	if err != nil {
		return nil
	}
	var req struct {
		Action    string    `json:"action"`
		BoardID   uuid.UUID `json:"board_id"`
		ContactID uuid.UUID `json:"contact_id"`
	}
	if a.decodeRequest(r, &req) != nil {
		return nil
	}
	var board models.Board
	if a.boardsFor(org, user).First(&board, "id=?", req.BoardID).Error != nil {
		return r.SendErrorEnvelope(404, "Board not found", nil, "")
	}
	scope := a.conversationScope(user, org)
	err = a.DB.Transaction(func(tx *gorm.DB) error {
		lock := clause.Locking{Strength: "UPDATE"}
		var slot models.Appointment
		if err := tx.Clauses(lock).First(&slot, "id=? AND organization_id=?", id, org).Error; err != nil {
			return err
		}
		if req.Action == "remove" && slot.Status == "open" && slot.AgentID == user {
			return tx.Delete(&slot).Error
		}
		if req.Action == "confirm" {
			if slot.Status != "open" || !slot.StartsAt.After(time.Now()) {
				return errTaken
			}
			var customer models.Contact
			if err := scopeConversations(tx, scope, user).Clauses(lock).Where("id=? AND organization_id=? AND NOT blocked", req.ContactID, org).First(&customer).Error; err != nil {
				return err
			}
			var agent models.UserOrganization
			if err := tx.Joins("JOIN users ON users.id=user_organizations.user_id AND users.is_active AND users.deleted_at IS NULL").Where("user_id=? AND user_organizations.organization_id=?", slot.AgentID, org).First(&agent).Error; err != nil {
				return err
			}
			var count int64
			if err := tx.Model(&models.Appointment{}).Where("organization_id=? AND contact_id=? AND status='confirmed' AND starts_at<? AND ends_at>?", org, req.ContactID, slot.EndsAt, slot.StartsAt).Count(&count).Error; err != nil {
				return err
			}
			if count != 0 {
				return errTaken
			}
			slot.Status = "confirmed"
			slot.ContactID = &customer.ID
			slot.BoardID = &board.ID
			slot.BookedBy = &user
			slot.Notification = "queued"
			if err := tx.Save(&slot).Error; err != nil {
				return err
			}
			return saveStage(tx, org, board.ID, customer.ID, "booked", nil, &slot.StartsAt)
		}
		if slot.Status != "confirmed" || slot.BoardID == nil || *slot.BoardID != board.ID || slot.ContactID == nil || slot.Notification == "sending" {
			return errTaken
		}
		var c models.Contact
		if err := scopeConversations(tx, scope, user).Clauses(lock).First(&c, "id=? AND organization_id=?", *slot.ContactID, org).Error; err != nil {
			return err
		}
		stage := "follow_up"
		switch req.Action {
		case "retry":
			if slot.Notification != "failed" || c.Blocked || slot.StartsAt.Before(time.Now()) {
				return errTaken
			}
			return tx.Model(&slot).Updates(map[string]any{"notification": "queued", "failure": "", "booked_by": user}).Error
		case "cancel":
			slot.Status = "cancelled"
			if slot.StartsAt.After(time.Now()) {
				replacement := models.Appointment{OrganizationID: org, AgentID: slot.AgentID, StartsAt: slot.StartsAt, EndsAt: slot.EndsAt, Zone: slot.Zone, Status: "open"}
				if err := tx.Create(&replacement).Error; err != nil {
					return err
				}
			}
		case "complete":
			slot.Status = "completed"
			stage = "won"
		case "missed":
			slot.Status = "missed"
		default:
			return errTaken
		}
		if slot.Notification == "queued" {
			slot.Notification = "stopped"
		}
		if err := tx.Save(&slot).Error; err != nil {
			return err
		}
		// Don't move a card for a newer appointment or undo a manual status.
		return tx.Model(&models.BoardCard{}).Where("board_id=? AND contact_id=? AND organization_id=? AND stage='booked' AND due_at=?", board.ID, c.ID, org, slot.StartsAt).Updates(map[string]any{"stage": stage, "due_at": nil}).Error
	})
	return appointmentResult(r, err)
}

// Durable confirmation queue. A conditional claim prevents double sends
// between replicas. An interrupted send is surfaced for review, never replayed blindly.
func (a *App) RunAppointmentNotifications(ctx context.Context) {
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			a.DB.Model(&models.Appointment{}).Where("notification='sending' AND updated_at<?", time.Now().Add(-5*time.Minute)).Updates(map[string]any{"notification": "failed", "failure": "Delivery unknown. Check chat before retrying."})
			var slots []models.Appointment
			if err := a.DB.Where("notification='queued' AND status='confirmed'").Order("created_at").Limit(10).Find(&slots).Error; err != nil {
				a.Log.Error("Could not read confirmation queue", "error", err)
				continue
			}
			for _, slot := range slots {
				if ctx.Err() != nil {
					return
				}
				a.deliverConfirmation(ctx, slot)
			}
		}
	}
}

func (a *App) deliverConfirmation(ctx context.Context, slot models.Appointment) {
	claim := a.DB.Model(&slot).Where("status='confirmed' AND notification='queued'").Update("notification", "sending")
	if claim.Error != nil || claim.RowsAffected != 1 {
		return
	}
	child, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	messageID, failure := a.sendConfirmation(child, slot)
	status := "sent"
	if failure != "" {
		status = "failed"
	}
	if err := a.DB.Model(&slot).Where("notification='sending'").Updates(map[string]any{"notification": status, "failure": failure, "message_id": messageID}).Error; err != nil {
		a.Log.Error("Could not record appointment notification", "error", err)
	}
}

func (a *App) sendConfirmation(ctx context.Context, slot models.Appointment) (*uuid.UUID, string) {
	if slot.ContactID == nil || slot.BookedBy == nil || slot.BoardID == nil || slot.StartsAt.Before(time.Now()) {
		return nil, "Appointment is no longer upcoming."
	}
	var customer models.Contact
	var board models.Board
	if !a.HasPermission(*slot.BookedBy, models.ResourceChat, models.ActionWrite, slot.OrganizationID) ||
		a.boardsFor(slot.OrganizationID, *slot.BookedBy).First(&board, "id=?", *slot.BoardID).Error != nil ||
		a.visibleContacts(*slot.BookedBy, slot.OrganizationID).Where("id=? AND NOT blocked", *slot.ContactID).First(&customer).Error != nil {
		return nil, "Customer blocked or access changed."
	}
	account, err := a.resolveWhatsAppAccount(slot.OrganizationID, customer.WhatsAppAccount)
	if err != nil {
		return nil, "Check the WhatsApp account."
	}
	zone, err := time.LoadLocation(slot.Zone)
	if err != nil {
		return nil, "Invalid appointment time zone."
	}
	when := fmt.Sprintf("%s – %s (%s)", slot.StartsAt.In(zone).Format("Mon, 2 Jan 2006 15:04"), slot.EndsAt.In(zone).Format("2 Jan 15:04"), slot.Zone)
	req := OutgoingMessageRequest{Account: account, Contact: &customer, Type: models.MessageTypeText, Content: "Your appointment is confirmed for " + when + ". Please reply if you need to reschedule."}
	if customer.LastInboundAt == nil || !customer.LastInboundAt.Add(24*time.Hour).After(time.Now()) {
		var t models.Template
		if a.DB.Where("organization_id=? AND whats_app_account=? AND name=? AND status='APPROVED' AND UPPER(category)='UTILITY'", slot.OrganizationID, account.Name, "appointment_confirmation").First(&t).Error != nil {
			return nil, "Outside the 24-hour window. Approve appointment_confirmation with one time variable, then retry."
		}
		names := templateutil.ExtParamNames(t.BodyContent)
		if len(names) != 1 || len(t.Buttons) > 0 || t.HeaderContent != "" || (t.HeaderType != "" && t.HeaderType != "NONE") {
			return nil, "Use a body-only confirmation template with one time variable."
		}
		req.Type = models.MessageTypeTemplate
		req.Template = &t
		req.BodyParams = map[string]string{names[0]: when}
	}
	options := DefaultSendOptions()
	options.SentByUserID = slot.BookedBy
	options.Async = false
	message, err := a.SendOutgoingMessage(ctx, req, options)
	if err != nil || message == nil {
		return nil, "Could not create WhatsApp message."
	}
	var saved models.Message
	if a.DB.Select("status").First(&saved, "id=?", message.ID).Error != nil || saved.Status == models.MessageStatusPending {
		return &message.ID, "Delivery unknown. Check chat before retrying."
	}
	if saved.Status == models.MessageStatusFailed {
		return &message.ID, "WhatsApp rejected the confirmation. Check chat before retrying."
	}
	return &message.ID, ""
}
