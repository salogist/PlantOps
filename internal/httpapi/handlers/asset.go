package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/plantops/plantops/db/generated"
	"github.com/plantops/plantops/internal/asset"
	"github.com/plantops/plantops/internal/auth"
	"github.com/plantops/plantops/internal/httpapi/middleware"
	"github.com/plantops/plantops/internal/httputil"
	qrcode "github.com/skip2/go-qrcode"
)

type AssetHandler struct {
	assetService *asset.Service
	queries      *generated.Queries
}

func NewAssetHandler(assetService *asset.Service, q *generated.Queries) *AssetHandler {
	return &AssetHandler{assetService: assetService, queries: q}
}

func (h *AssetHandler) List(w http.ResponseWriter, r *http.Request) {
	facID, err := uuid.Parse(chi.URLParam(r, "facilityID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid facility ID")
		return
	}

	authUser := middleware.GetAuthUser(r.Context())
	if _, _, err := middleware.AuthorizeFacilityAccess(r.Context(), h.queries, authUser, facID); err != nil {
		httputil.WriteProblem(w, r, http.StatusForbidden, httputil.CodeForbidden, "Access to facility denied")
		return
	}

	limit, offset := httputil.ParsePagination(r, 25, 100)

	filter := asset.ListAssetsFilter{
		Limit:  limit,
		Offset: offset,
	}

	if lineStr := r.URL.Query().Get("production_line_id"); lineStr != "" {
		if lineID, err := uuid.Parse(lineStr); err == nil {
			filter.ProductionLineID = &lineID
		}
	}
	if statusStr := r.URL.Query().Get("status"); statusStr != "" {
		filter.Status = &statusStr
	}
	if typeStr := r.URL.Query().Get("asset_type"); typeStr != "" {
		filter.AssetType = &typeStr
	}
	if searchStr := r.URL.Query().Get("search"); searchStr != "" {
		filter.Search = &searchStr
	}

	items, total, err := h.assetService.ListAssets(r.Context(), facID, filter)
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusInternalServerError, httputil.CodeInternalServerError, "Error listing assets")
		return
	}

	res := make([]map[string]any, 0, len(items))
	for _, a := range items {
		var lineName string
		if a.ProductionLineName.Valid {
			lineName = a.ProductionLineName.String
		}

		res = append(res, map[string]any{
			"id":                   uuid.UUID(a.ID.Bytes).String(),
			"facility_id":          uuid.UUID(a.FacilityID.Bytes).String(),
			"production_line_id":   uuid.UUID(a.ProductionLineID.Bytes).String(),
			"production_line_name": lineName,
			"asset_code":           a.AssetCode,
			"name":                 a.Name,
			"asset_type":           a.AssetType,
			"manufacturer":         a.Manufacturer,
			"model":                a.Model,
			"serial_number":        a.SerialNumber,
			"status":               a.Status,
			"created_at":           a.CreatedAt.Time,
		})
	}

	httputil.WriteJSON(w, http.StatusOK, httputil.PaginatedResponse[map[string]any]{
		Items:      res,
		TotalCount: total,
		Limit:      limit,
		Offset:     offset,
	})
}

type CreateAssetReq struct {
	ProductionLineID  *uuid.UUID `json:"production_line_id"`
	AssetCode         string     `json:"asset_code"`
	Name              string     `json:"name"`
	AssetType         string     `json:"asset_type"`
	Manufacturer      string     `json:"manufacturer"`
	Model             string     `json:"model"`
	SerialNumber      string     `json:"serial_number"`
	CommissioningDate *time.Time `json:"commissioning_date"`
}

func (h *AssetHandler) Create(w http.ResponseWriter, r *http.Request) {
	facID, err := uuid.Parse(chi.URLParam(r, "facilityID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid facility ID")
		return
	}

	authUser := middleware.GetAuthUser(r.Context())
	fac, membership, err := middleware.AuthorizeFacilityAccess(r.Context(), h.queries, authUser, facID)
	if err != nil || !auth.Role(membership.Role).CanManageAssets() {
		httputil.WriteProblem(w, r, http.StatusForbidden, httputil.CodeForbidden, "Insufficient permissions to manage assets")
		return
	}
	authorizedOrgID := uuid.UUID(fac.OrganizationID.Bytes)

	var req CreateAssetReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Malformed JSON request body")
		return
	}

	p := asset.CreateAssetParams{
		ProductionLineID:  req.ProductionLineID,
		AssetCode:         req.AssetCode,
		Name:              req.Name,
		AssetType:         req.AssetType,
		Manufacturer:      req.Manufacturer,
		Model:             req.Model,
		SerialNumber:      req.SerialNumber,
		CommissioningDate: req.CommissioningDate,
	}

	created, err := h.assetService.CreateAsset(r.Context(), authorizedOrgID, facID, p, uuid.UUID(authUser.User.ID.Bytes))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeValidationError, err.Error())
		return
	}

	httputil.WriteJSON(w, http.StatusCreated, map[string]any{
		"id":         uuid.UUID(created.ID.Bytes).String(),
		"asset_code": created.AssetCode,
		"name":       created.Name,
		"asset_type": created.AssetType,
		"status":     created.Status,
	})
}

func (h *AssetHandler) Get(w http.ResponseWriter, r *http.Request) {
	facID, err := uuid.Parse(chi.URLParam(r, "facilityID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid facility ID")
		return
	}
	assetID, err := uuid.Parse(chi.URLParam(r, "assetID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid asset ID")
		return
	}

	authUser := middleware.GetAuthUser(r.Context())
	if _, _, err := middleware.AuthorizeFacilityAccess(r.Context(), h.queries, authUser, facID); err != nil {
		httputil.WriteProblem(w, r, http.StatusForbidden, httputil.CodeForbidden, "Access to facility denied")
		return
	}

	a, err := h.assetService.GetAsset(r.Context(), facID, assetID)
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusNotFound, httputil.CodeNotFound, "Asset not found")
		return
	}

	var lineName string
	if a.ProductionLineName.Valid {
		lineName = a.ProductionLineName.String
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"id":                   uuid.UUID(a.ID.Bytes).String(),
		"facility_id":          uuid.UUID(a.FacilityID.Bytes).String(),
		"production_line_id":   uuid.UUID(a.ProductionLineID.Bytes).String(),
		"production_line_name": lineName,
		"asset_code":           a.AssetCode,
		"name":                 a.Name,
		"asset_type":           a.AssetType,
		"manufacturer":         a.Manufacturer,
		"model":                a.Model,
		"serial_number":        a.SerialNumber,
		"status":               a.Status,
		"created_at":           a.CreatedAt.Time,
	})
}

func (h *AssetHandler) Retire(w http.ResponseWriter, r *http.Request) {
	facID, err := uuid.Parse(chi.URLParam(r, "facilityID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid facility ID")
		return
	}
	assetID, err := uuid.Parse(chi.URLParam(r, "assetID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid asset ID")
		return
	}

	authUser := middleware.GetAuthUser(r.Context())
	fac, membership, err := middleware.AuthorizeFacilityAccess(r.Context(), h.queries, authUser, facID)
	if err != nil || !auth.Role(membership.Role).CanManageAssets() {
		httputil.WriteProblem(w, r, http.StatusForbidden, httputil.CodeForbidden, "Insufficient permissions to retire asset")
		return
	}
	authorizedOrgID := uuid.UUID(fac.OrganizationID.Bytes)

	retired, err := h.assetService.RetireAsset(r.Context(), authorizedOrgID, facID, assetID, uuid.UUID(authUser.User.ID.Bytes))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeValidationError, err.Error())
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"id":     uuid.UUID(retired.ID.Bytes).String(),
		"status": retired.Status,
	})
}

// QRCode generates a 256x256 PNG QR code deep-linking directly to downtime reporting for this asset.
func (h *AssetHandler) QRCode(w http.ResponseWriter, r *http.Request) {
	facID, err := uuid.Parse(chi.URLParam(r, "facilityID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid facility ID")
		return
	}
	assetID, err := uuid.Parse(chi.URLParam(r, "assetID"))
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusBadRequest, httputil.CodeBadRequest, "Invalid asset ID")
		return
	}

	authUser := middleware.GetAuthUser(r.Context())
	if _, _, err := middleware.AuthorizeFacilityAccess(r.Context(), h.queries, authUser, facID); err != nil {
		httputil.WriteProblem(w, r, http.StatusForbidden, httputil.CodeForbidden, "Access to facility denied")
		return
	}

	if _, err := h.assetService.GetAsset(r.Context(), facID, assetID); err != nil {
		httputil.WriteProblem(w, r, http.StatusNotFound, httputil.CodeNotFound, "Asset not found")
		return
	}

	baseURL := r.URL.Query().Get("base_url")
	if baseURL == "" {
		baseURL = "http://localhost:5173"
	}
	target := fmt.Sprintf("%s/?facility=%s&asset=%s&action=report-downtime", baseURL, facID.String(), assetID.String())

	pngBytes, err := qrcode.Encode(target, qrcode.Medium, 256)
	if err != nil {
		httputil.WriteProblem(w, r, http.StatusInternalServerError, httputil.CodeInternalServerError, "Failed to generate QR code")
		return
	}

	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(pngBytes)
}
