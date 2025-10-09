package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/ErayOnder/chat-core/internal/models"
	"github.com/ErayOnder/chat-core/internal/services"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

type MessageHandler struct {
	service services.MessageService
}

func NewMessageHandler(service services.MessageService) *MessageHandler {
	return &MessageHandler{service: service}
}

// SendMessage creates a user message, calls LLM, and returns bot message
func (h *MessageHandler) SendMessage(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	conversationID, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid conversation ID", http.StatusBadRequest)
		return
	}

	var req models.IncomingMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	response, err := h.service.SendMessage(conversationID, req.Content)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			http.Error(w, "Conversation not found", http.StatusNotFound)
			return
		}
		if err.Error() == "content cannot be empty" {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}
