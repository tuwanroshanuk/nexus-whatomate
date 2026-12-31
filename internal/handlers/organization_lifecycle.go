package handlers

import (
	"errors"

	"github.com/shridarpatil/whatomate/internal/models"
	"github.com/zerodha/fastglue"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Deletion is reversible. Never cascade into users, message history or billing data.
func (a *App) DeleteOrganization(r *fastglue.Request) error {
	org, user, err := a.requireAuth(r, models.ResourceOrganizations, models.ActionDelete)
	if err != nil {
		return nil
	}
	id, err := parsePathUUID(r, "id", "organization")
	if err != nil {
		return nil
	}
	// The general permission cache can fall back to a user's home role.
	// For deletion, require the grant in the selected organization itself.
	var eligible int64
	if err := a.conversationMembers(org).Where("users.id = ?", user).
		Where(`users.is_super_admin OR EXISTS (
     SELECT 1 FROM role_permissions rp JOIN permissions p ON p.id=rp.permission_id
     WHERE rp.custom_role_id=r.id AND p.resource=? AND p.action=? AND p.deleted_at IS NULL
    )`, models.ResourceOrganizations, models.ActionDelete).Count(&eligible).Error; err != nil {
		return r.SendErrorEnvelope(500, "Could not check organization permissions", nil, "")
	}
	if id != org || eligible != 1 {
		return r.SendErrorEnvelope(403, "Select this organization first", nil, "")
	}
	var req struct {
		Name string `json:"name"`
	}
	if a.decodeRequest(r, &req) != nil {
		return nil
	}
	var organization models.Organization
	var reason string
	conflict := errors.New("cannot delete organization")
	err = a.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&organization, "id=?", org).Error; err != nil {
			return err
		}
		if req.Name == "" || req.Name != organization.Name {
			reason = "Enter the exact current organization name"
			return conflict
		}
		checks := []struct {
			model          any
			where, message string
		}{
			{&models.User{}, "TRUE", "Move or remove users whose home organization is here first."},
			{&models.WhatsAppAccount{}, "TRUE", "Disconnect this organization’s WhatsApp accounts first."},
			{&models.APIKey{}, "is_active", "Revoke active API keys first."},
			{&models.Appointment{}, "status='confirmed' AND ends_at > NOW()", "Cancel or finish upcoming appointments first."},
			{&models.BulkMessageCampaign{}, "status IN ('processing','scheduled','queued','paused')", "Finish or cancel outstanding campaigns first."},
		}
		for _, c := range checks {
			var count int64
			if err := tx.Model(c.model).Where("organization_id=?", org).Where(c.where).Count(&count).Error; err != nil {
				return err
			}
			if count != 0 {
				reason = c.message
				return conflict
			}
		}
		return tx.Delete(&organization).Error
	})
	if errors.Is(err, conflict) {
		return r.SendErrorEnvelope(409, reason, nil, "")
	}
	if err != nil {
		return r.SendErrorEnvelope(500, "Could not delete organization", nil, "")
	}
	a.logAudit(org, user, "organization", id, models.AuditActionDeleted, map[string]string{"name": organization.Name}, nil)
	return r.SendEnvelope(map[string]bool{"deleted": true})
}

func (a *App) ListDeletedOrganizations(r *fastglue.Request) error {
	_, user, err := a.getOrgAndUserID(r)
	if err != nil || !a.IsSuperAdmin(user) {
		return r.SendErrorEnvelope(403, "Super admin required", nil, "")
	}
	var orgs []models.Organization
	if a.DB.Unscoped().Select("id", "name", "deleted_at").Where("deleted_at IS NOT NULL").Order("deleted_at DESC").Find(&orgs).Error != nil {
		return r.SendErrorEnvelope(500, "Could not load deleted organizations", nil, "")
	}
	return r.SendEnvelope(map[string]any{"organizations": orgs})
}

func (a *App) RestoreOrganization(r *fastglue.Request) error {
	_, user, err := a.getOrgAndUserID(r)
	if err != nil || !a.IsSuperAdmin(user) {
		return r.SendErrorEnvelope(403, "Super admin required", nil, "")
	}
	id, err := parsePathUUID(r, "id", "organization")
	if err != nil {
		return nil
	}
	res := a.DB.Unscoped().Model(&models.Organization{}).Where("id=? AND deleted_at IS NOT NULL", id).Update("deleted_at", nil)
	if res.Error != nil {
		return r.SendErrorEnvelope(500, "Could not restore organization", nil, "")
	}
	if res.RowsAffected != 1 {
		return r.SendErrorEnvelope(404, "Deleted organization not found", nil, "")
	}
	a.logAudit(id, user, "organization", id, models.AuditActionUpdated, nil, map[string]bool{"restored": true})
	return r.SendEnvelope(map[string]bool{"restored": true})
}
