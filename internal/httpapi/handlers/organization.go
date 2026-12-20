package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/plantops/plantops/db/generated"
	"github.com/plantops/plantops/internal/auth"
	"github.com/plantops/plantops/internal/httpapi/middleware"
	"github.com/plantops/plantops/internal/httputil"
	"github.com/plantops/plantops/internal/organization"
)

type OrganizationHandler struct {
	orgService *organization.Service
	queries    *generated.Queries
}

func NewOrganizationHandler(orgService *organization.Service, q *generated.Queries) *OrganizationHandler {
	return &OrganizationHandler{orgService: orgService, queries: q}
}

func (h *OrganizationHandler) List(w http.ResponseWriter, r *http.Request) {
	authUser := middleware.GetAuthUser(r.Context())
	orgs, err := h.orgService.ListOrganizationsForUser(r.Context(), uuid.UUID(authUser.User.ID.Bytes))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusInternalServerError, httputil.CodeInternalServerError, "Error listing organizations")
		return
	}

	res := make([]map[string]any, 0, len(orgs))
	for _, o := range orgs {
		res = append(res, map[string]any{
			"id":         uuid.UUID(o.ID.Bytes).String(),
			"name":       o.Name,
			"status":     o.Status,
			"role":       o.Role,
			"created_at": o.CreatedAt.Time,
		})
	}

	httputil.WriteJSON(w, http.StatusOK, res)
}

func (h *OrganizationHandler) Get(w http.ResponseWriter, r *http.Request) {
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid organization ID")
		return
	}

	authUser := middleware.GetAuthUser(r.Context())
	membership := middleware.GetMembershipForOrg(authUser, orgID)
	if membership == nil {
		httputil.WriteProblem(w, r, http.StatusForbidden, httputil.CodeForbidden, "Access to organization denied")
		return
	}

	org, err := h.orgService.GetOrganization(r.Context(), orgID)
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusNotFound, httputil.CodeNotFound, "Organization not found")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"id":         uuid.UUID(org.ID.Bytes).String(),
		"name":       org.Name,
		"status":     org.Status,
		"created_at": org.CreatedAt.Time,
		"updated_at": org.UpdatedAt.Time,
	})
}

type UpdateOrgRequest struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

func (h *OrganizationHandler) Update(w http.ResponseWriter, r *http.Request) {
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid organization ID")
		return
	}

	authUser := middleware.GetAuthUser(r.Context())
	membership := middleware.GetMembershipForOrg(authUser, orgID)
	if membership == nil || !auth.Role(membership.Role).CanManageOrganization() {
		httputil.WriteProblem(w, r, http.StatusForbidden, httputil.CodeForbidden, "Only organization owners can modify organization settings")
		return
	}

	var req UpdateOrgRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Malformed JSON request body")
		return
	}

	org, err := h.orgService.UpdateOrganization(r.Context(), orgID, req.Name, req.Status, uuid.UUID(authUser.User.ID.Bytes))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeValidationError, err.Error())
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"id":         uuid.UUID(org.ID.Bytes).String(),
		"name":       org.Name,
		"status":     org.Status,
		"updated_at": org.UpdatedAt.Time,
	})
}

func (h *OrganizationHandler) ListMembers(w http.ResponseWriter, r *http.Request) {
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid organization ID")
		return
	}

	authUser := middleware.GetAuthUser(r.Context())
	membership := middleware.GetMembershipForOrg(authUser, orgID)
	if membership == nil {
		httputil.WriteProblem(w, r, http.StatusForbidden, httputil.CodeForbidden, "Access to organization denied")
		return
	}

	members, err := h.orgService.ListMembers(r.Context(), orgID)
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusInternalServerError, httputil.CodeInternalServerError, "Error listing members")
		return
	}

	res := make([]map[string]any, 0, len(members))
	for _, m := range members {
		res = append(res, map[string]any{
			"id":         uuid.UUID(m.ID.Bytes).String(),
			"user_id":    uuid.UUID(m.UserID.Bytes).String(),
			"email":      m.Email,
			"full_name":  m.FullName,
			"role":       m.Role,
			"status":     m.Status,
			"created_at": m.CreatedAt.Time,
		})
	}

	httputil.WriteJSON(w, http.StatusOK, res)
}

type AddMemberRequest struct {
	Email    string `json:"email"`
	FullName string `json:"full_name"`
	Role     string `json:"role"`
}

func (h *OrganizationHandler) AddMember(w http.ResponseWriter, r *http.Request) {
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid organization ID")
		return
	}

	authUser := middleware.GetAuthUser(r.Context())
	membership := middleware.GetMembershipForOrg(authUser, orgID)
	if membership == nil || !auth.Role(membership.Role).CanManageUsers() {
		httputil.WriteProblem(w, r, http.StatusForbidden, httputil.CodeForbidden, "Insufficient permissions to manage users")
		return
	}

	var req AddMemberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Malformed JSON request body")
		return
	}

	m, err := h.orgService.AddMember(r.Context(), orgID, req.Email, req.FullName, req.Role, uuid.UUID(authUser.User.ID.Bytes))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeValidationError, err.Error())
		return
	}

	httputil.WriteJSON(w, http.StatusCreated, map[string]any{
		"id":         uuid.UUID(m.ID.Bytes).String(),
		"user_id":    uuid.UUID(m.UserID.Bytes).String(),
		"role":       m.Role,
		"status":     m.Status,
		"created_at": m.CreatedAt.Time,
	})
}

type UpdateMemberRequest struct {
	Role   string `json:"role"`
	Status string `json:"status"`
}

func (h *OrganizationHandler) UpdateMember(w http.ResponseWriter, r *http.Request) {
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid organization ID")
		return
	}
	targetUserID, err := uuid.Parse(chi.URLParam(r, "userID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid target user ID")
		return
	}

	authUser := middleware.GetAuthUser(r.Context())
	membership := middleware.GetMembershipForOrg(authUser, orgID)
	if membership == nil || !auth.Role(membership.Role).CanManageUsers() {
		httputil.WriteProblem(w, r, http.StatusForbidden, httputil.CodeForbidden, "Insufficient permissions to manage users")
		return
	}

	var req UpdateMemberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Malformed JSON request body")
		return
	}

	m, err := h.orgService.UpdateMemberRole(r.Context(), orgID, targetUserID, req.Role, req.Status, uuid.UUID(authUser.User.ID.Bytes))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeValidationError, err.Error())
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"id":      uuid.UUID(m.ID.Bytes).String(),
		"user_id": uuid.UUID(m.UserID.Bytes).String(),
		"role":    m.Role,
		"status":  m.Status,
	})
}

func (h *OrganizationHandler) ListAuditLogs(w http.ResponseWriter, r *http.Request) {
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid organization ID")
		return
	}

	authUser := middleware.GetAuthUser(r.Context())
	membership := middleware.GetMembershipForOrg(authUser, orgID)
	if membership == nil || (!auth.Role(membership.Role).CanManageOrganization() && !auth.Role(membership.Role).CanManageFacilities()) {
		httputil.WriteProblem(w, r, http.StatusForbidden, httputil.CodeForbidden, "Only administrators and owners can review audit logs")
		return
	}

	limit, offset := httputil.ParsePagination(r, 25, 100)

	logs, err := h.queries.ListAuditLogs(r.Context(), generated.ListAuditLogsParams{
		OrganizationID: pgtype.UUID{Bytes: orgID, Valid: true},
		Limit:          int32(limit),
		Offset:         int32(offset),
	})
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusInternalServerError, httputil.CodeInternalServerError, "Error retrieving audit logs")
		return
	}

	res := make([]map[string]any, 0, len(logs))
	for _, l := range logs {
		var actorEmail, actorName string
		if l.ActorEmail.Valid {
			actorEmail = l.ActorEmail.String
		}
		if l.ActorName.Valid {
			actorName = l.ActorName.String
		}

		res = append(res, map[string]any{
			"id":          uuid.UUID(l.ID.Bytes).String(),
			"actor_email": actorEmail,
			"actor_name":  actorName,
			"action":      l.Action,
			"entity_type": l.EntityType,
			"entity_id":   uuid.UUID(l.EntityID.Bytes).String(),
			"occurred_at": l.OccurredAt.Time,
			"metadata":    json.RawMessage(l.Metadata),
		})
	}

	httputil.WriteJSON(w, http.StatusOK, res)
}

func (h *OrganizationHandler) ListOutboxEvents(w http.ResponseWriter, r *http.Request) {
	orgID, err := uuid.Parse(chi.URLParam(r, "orgID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid organization ID")
		return
	}

	authUser := middleware.GetAuthUser(r.Context())
	membership := middleware.GetMembershipForOrg(authUser, orgID)
	if membership == nil || (!auth.Role(membership.Role).CanManageOrganization() && !auth.Role(membership.Role).CanManageFacilities()) {
		httputil.WriteProblem(w, r, http.StatusForbidden, httputil.CodeForbidden, "Only administrators and owners can inspect outbox events")
		return
	}

	limit, offset := httputil.ParsePagination(r, 50, 100)
	events, err := h.queries.ListOutboxEventsByOrg(r.Context(), generated.ListOutboxEventsByOrgParams{
		OrganizationID: pgtype.UUID{Bytes: orgID, Valid: true},
		Limit:          int32(limit),
		Offset:         int32(offset),
	})
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusInternalServerError, httputil.CodeInternalServerError, "Error retrieving outbox events")
		return
	}

	res := make([]map[string]any, 0, len(events))
	for _, ev := range events {
		var processedAt *string
		if ev.ProcessedAt.Valid {
			s := ev.ProcessedAt.Time.UTC().Format("2006-01-02T15:04:05Z07:00")
			processedAt = &s
		}
		res = append(res, map[string]any{
			"id":              uuid.UUID(ev.ID.Bytes).String(),
			"facility_id":     uuid.UUID(ev.FacilityID.Bytes).String(),
			"aggregate_type":  ev.AggregateType,
			"aggregate_id":    uuid.UUID(ev.AggregateID.Bytes).String(),
			"event_type":      ev.EventType,
			"status":          ev.Status,
			"attempts":        ev.Attempts,
			"max_attempts":    ev.MaxAttempts,
			"last_error":      ev.LastError,
			"next_attempt_at": ev.NextAttemptAt.Time,
			"created_at":      ev.CreatedAt.Time,
			"processed_at":    processedAt,
		})
	}

	httputil.WriteJSON(w, http.StatusOK, res)
}
