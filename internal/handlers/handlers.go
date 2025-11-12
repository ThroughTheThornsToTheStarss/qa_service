package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/ThroughTheThornsToTheStarss/qa_service/internal/models"
	"github.com/ThroughTheThornsToTheStarss/qa_service/internal/store"
	"github.com/gorilla/mux"
)

type Handler struct {
	store *store.Store
}

func New(s *store.Store) *Handler {
	return &Handler{store: s}
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)

	_ = enc.Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	log.Printf("http error %d: %s", status, msg)

	body := map[string]string{"error": msg}
	writeJSON(w, status, body)
}

func (h *Handler) ListQuestions(w http.ResponseWriter, r *http.Request) {
	qs, err := h.store.ListQuestions()
	if err != nil {
		writeError(w, 500, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, qs)
}

func (h *Handler) CreateQuestion(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, 400, "invalid json")
		return
	}
	in.Text = strings.TrimSpace(in.Text)
	if in.Text == "" {
		writeError(w, 400, "text required")
		return
	}
	q := &models.Question{Text: in.Text}
	if err := h.store.CreateQuestion(q); err != nil {
		writeError(w, 500, "failed to create question")
		return
	}
	writeJSON(w, 201, q)
}

func (h *Handler) GetQuestion(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, 400, "invalid id")
		return
	}
	q, err := h.store.GetQuestion(id)
	if err != nil {
		if err == store.ErrNotFound {
			writeError(w, 404, "not found")
			return
		}
		writeError(w, 500, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, q)
}

func (h *Handler) DeleteQuestion(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, 400, "invalid id")
		return
	}
	if err := h.store.DeleteQuestion(id); err != nil {
		writeError(w, 500, "failed to delete")
		return
	}
	w.WriteHeader(204)
}

func (h *Handler) AddAnswer(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	qid, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, 400, "invalid question id")
		return
	}
	var in struct {
		UserID string `json:"user_id"`
		Text   string `json:"text"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, 400, "invalid json")
		return
	}
	in.UserID = strings.TrimSpace(in.UserID)
	in.Text = strings.TrimSpace(in.Text)
	if in.UserID == "" || in.Text == "" {
		writeError(w, 400, "user_id and text required")
		return
	}

	if _, err := uuid.Parse(in.UserID); err != nil {
		writeError(w, 400, "invalid user_id")
		return
	}
	a := &models.Answer{
		QuestionID: qid,
		UserID:     in.UserID,
		Text:       in.Text,
	}
	if err := h.store.CreateAnswer(a); err != nil {
		if err == store.ErrNotFound {
			writeError(w, 400, "question not found")
			return
		}
		writeError(w, 500, "failed to create answer")
		return
	}
	writeJSON(w, 201, a)
}

func (h *Handler) GetAnswer(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, 400, "invalid id")
		return
	}
	a, err := h.store.GetAnswer(id)
	if err != nil {
		if err == store.ErrNotFound {
			writeError(w, 404, "not found")
			return
		}
		writeError(w, 500, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (h *Handler) DeleteAnswer(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, 400, "invalid id")
		return
	}
	if err := h.store.DeleteAnswer(id); err != nil {
		writeError(w, 500, "failed to delete")
		return
	}
	w.WriteHeader(204)
}
