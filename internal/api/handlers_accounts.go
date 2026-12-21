package api

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/julienschmidt/httprouter"

	"instagram-autodm/internal/auth"
	"instagram-autodm/internal/store"
)

type connectAccountRequest struct {
	AccessToken    string `json:"access_token"`
	IGBusinessID   string `json:"ig_business_id"`
	IGUsername     string `json:"ig_username"`
	IGBusinessName string `json:"ig_business_name"`
	TokenExpiresAt string `json:"token_expires_at"`
}

func (s *Server) handleListAccounts(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	items, err := s.store.ListAccounts(r.Context(), claims.UserID)
	if err != nil {
		s.log.Error("list accounts failed", "err", err)
		writeError(w, http.StatusInternalServerError, "failed to load accounts")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"accounts": items})
}

func (s *Server) handleConnectAccount(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	var req connectAccountRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	igID := strings.TrimSpace(req.IGBusinessID)
	token := strings.TrimSpace(req.AccessToken)
	if igID == "" || token == "" {
		writeError(w, http.StatusBadRequest, "ig_business_id and access_token are required")
		return
	}

	var expiresAt *time.Time
	if raw := strings.TrimSpace(req.TokenExpiresAt); raw != "" {
		parsed, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, "token_expires_at must be RFC3339 format")
			return
		}
		utc := parsed.UTC()
		expiresAt = &utc
	}

	encryptedToken, err := s.cipher.Encrypt(token)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to encrypt access token")
		return
	}

	accountID, err := s.store.UpsertAccount(
		r.Context(), claims.UserID, igID,
		strings.TrimSpace(req.IGUsername), strings.TrimSpace(req.IGBusinessName), encryptedToken, expiresAt,
	)
	if errors.Is(err, store.ErrConflict) {
		writeError(w, http.StatusConflict, "account already belongs to another user")
		return
	}
	if err != nil {
		s.log.Error("connect account failed", "err", err)
		writeError(w, http.StatusInternalServerError, "failed to connect account")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"account_id":     accountID,
		"ig_business_id": igID,
		"encrypted":      s.cipher.Enabled(),
	})
}

func (s *Server) handleDeleteAccount(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	accountID, err := parseIDParam(p, "account_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid account_id")
		return
	}
	if err := s.store.DeleteAccount(r.Context(), claims.UserID, accountID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "account not found")
			return
		}
		s.log.Error("delete account failed", "err", err)
		writeError(w, http.StatusInternalServerError, "failed to delete account")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

type productRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	ImageURL    string  `json:"image_url"`
	ProductLink string  `json:"product_link"`
}

func (s *Server) handleListProducts(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	accountID, ok := s.authorizeAccount(w, r, p)
	if !ok {
		return
	}
	items, err := s.store.ListProducts(r.Context(), accountID)
	if err != nil {
		s.log.Error("list products failed", "err", err)
		writeError(w, http.StatusInternalServerError, "failed to load products")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"products": items})
}

func (s *Server) handleCreateProduct(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	accountID, ok := s.authorizeAccount(w, r, p)
	if !ok {
		return
	}

	var req productRequest
	if err := decodeJSON(r, &req); err != nil || strings.TrimSpace(req.Name) == "" {
		writeError(w, http.StatusBadRequest, "valid product name is required")
		return
	}

	id, err := s.store.CreateProduct(r.Context(), store.Product{
		IGAccountID: accountID,
		Name:        strings.TrimSpace(req.Name),
		Description: strings.TrimSpace(req.Description),
		Price:       req.Price,
		ImageURL:    strings.TrimSpace(req.ImageURL),
		ProductLink: strings.TrimSpace(req.ProductLink),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create product")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"product_id": id})
}

func (s *Server) handleUpdateProduct(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	accountID, ok := s.authorizeAccount(w, r, p)
	if !ok {
		return
	}
	productID, err := parseIDParam(p, "product_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid product_id")
		return
	}

	var req productRequest
	if err := decodeJSON(r, &req); err != nil || strings.TrimSpace(req.Name) == "" {
		writeError(w, http.StatusBadRequest, "valid product name is required")
		return
	}

	err = s.store.UpdateProduct(r.Context(), store.Product{
		ID:          productID,
		IGAccountID: accountID,
		Name:        strings.TrimSpace(req.Name),
		Description: strings.TrimSpace(req.Description),
		Price:       req.Price,
		ImageURL:    strings.TrimSpace(req.ImageURL),
		ProductLink: strings.TrimSpace(req.ProductLink),
	})
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "product not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update product")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"updated": true})
}

func (s *Server) handleDeleteProduct(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	accountID, ok := s.authorizeAccount(w, r, p)
	if !ok {
		return
	}
	productID, err := parseIDParam(p, "product_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid product_id")
		return
	}

	err = s.store.DeleteProduct(r.Context(), accountID, productID)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "product not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete product")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

type dmTemplateRequest struct {
	ProductID           *int64 `json:"product_id"`
	TemplateName        string `json:"template_name"`
	MessageText         string `json:"message_text"`
	IncludeDownloadLink bool   `json:"include_download_link"`
	DownloadLink        string `json:"download_link"`
	IncludeProductInfo  bool   `json:"include_product_info"`
	IsDefault           bool   `json:"is_default"`
}

func (s *Server) handleListDMTemplates(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	accountID, ok := s.authorizeAccount(w, r, p)
	if !ok {
		return
	}
	items, err := s.store.ListDMTemplates(r.Context(), accountID)
	if err != nil {
		s.log.Error("list templates failed", "err", err)
		writeError(w, http.StatusInternalServerError, "failed to load templates")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"templates": items})
}

func (s *Server) handleCreateDMTemplate(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	accountID, ok := s.authorizeAccount(w, r, p)
	if !ok {
		return
	}

	var req dmTemplateRequest
	if err := decodeJSON(r, &req); err != nil || strings.TrimSpace(req.MessageText) == "" {
		writeError(w, http.StatusBadRequest, "message_text is required")
		return
	}

	id, err := s.store.CreateDMTemplate(r.Context(), store.DMTemplate{
		IGAccountID:         accountID,
		ProductID:           req.ProductID,
		TemplateName:        strings.TrimSpace(req.TemplateName),
		MessageText:         strings.TrimSpace(req.MessageText),
		IncludeDownloadLink: req.IncludeDownloadLink,
		DownloadLink:        strings.TrimSpace(req.DownloadLink),
		IncludeProductInfo:  req.IncludeProductInfo,
		IsDefault:           req.IsDefault,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create template")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"template_id": id})
}

func (s *Server) handleUpdateDMTemplate(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	accountID, ok := s.authorizeAccount(w, r, p)
	if !ok {
		return
	}
	templateID, err := parseIDParam(p, "template_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid template_id")
		return
	}

	var req dmTemplateRequest
	if err := decodeJSON(r, &req); err != nil || strings.TrimSpace(req.MessageText) == "" {
		writeError(w, http.StatusBadRequest, "message_text is required")
		return
	}

	err = s.store.UpdateDMTemplate(r.Context(), store.DMTemplate{
		ID:                  templateID,
		IGAccountID:         accountID,
		ProductID:           req.ProductID,
		TemplateName:        strings.TrimSpace(req.TemplateName),
		MessageText:         strings.TrimSpace(req.MessageText),
		IncludeDownloadLink: req.IncludeDownloadLink,
		DownloadLink:        strings.TrimSpace(req.DownloadLink),
		IncludeProductInfo:  req.IncludeProductInfo,
		IsDefault:           req.IsDefault,
	})
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "template not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update template")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"updated": true})
}

func (s *Server) handleDeleteDMTemplate(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	accountID, ok := s.authorizeAccount(w, r, p)
	if !ok {
		return
	}
	templateID, err := parseIDParam(p, "template_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid template_id")
		return
	}

	err = s.store.DeleteDMTemplate(r.Context(), accountID, templateID)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "template not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete template")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

func (s *Server) authorizeAccount(w http.ResponseWriter, r *http.Request, p httprouter.Params) (int64, bool) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	accountID, err := parseIDParam(p, "account_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid account_id")
		return 0, false
	}
	owns, err := s.store.UserOwnsAccount(r.Context(), claims.UserID, accountID)
	if err != nil || !owns {
		writeError(w, http.StatusForbidden, "forbidden")
		return 0, false
	}
	return accountID, true
}
