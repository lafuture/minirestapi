package handler

import (
	"encoding/json"
	"fmt"
	"myapp/internal/models"
	"myapp/internal/service"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	Us *service.UserService
}

func NewHandler(us *service.UserService) *Handler {
	return &Handler{Us: us}
}

func (h Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	user, err := h.Us.RegisterUser(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(fmt.Sprintf("Пользователь %s успешно создан", user.Name)))
}

func (h Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	user, err := h.Us.LoginUser(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(fmt.Sprintf("Пользователь %s успешно залогинился", user.Name)))
}

func (h Handler) GetPage(w http.ResponseWriter, r *http.Request) {
	PageId := chi.URLParam(r, "id")
	IntPageId, err := strconv.Atoi(PageId)
	if err != nil {
		http.Error(w, "Некоректный номер", http.StatusBadRequest)
		return
	}

	p, err := h.Us.GetPageForUser(IntPageId)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(p); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h Handler) GetPages(w http.ResponseWriter, r *http.Request) {
	p, err := h.Us.GetPagesForUser()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(p); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h Handler) MakePage(w http.ResponseWriter, r *http.Request) {
	var req models.PageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	err := h.Us.MakePageForUser(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("Страница успешно создана"))
}

func (h Handler) EditPage(w http.ResponseWriter, r *http.Request) {
	PageId := chi.URLParam(r, "id")
	IntPageId, err := strconv.Atoi(PageId)
	if err != nil {
		http.Error(w, "Некоректный номер", http.StatusBadRequest)
		return
	}

	var req models.PageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.Us.EditPageForUser(IntPageId, req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("Страница успешно отредактирована"))
}

func (h Handler) GetLastPages(w http.ResponseWriter, r *http.Request) {
	data, err := h.Us.GetLastPagesForUser()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}
