package handlers

import (
	"encoding/json"
	"go-microservice/models"
	"go-microservice/services"
	"go-microservice/utils"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type UserHandler struct {
	Service *services.UserService
}

// CreateUser POST /api/users
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var user models.User

	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	// Валидация данных перед сохранением
	if err := user.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest) // 400 Bad Request
		return
	}

	// Сохранение пользователя и получение ID
	savedUser := h.Service.Create(user)

	// Логирование
	go utils.AsyncLog("CREATE", savedUser.ID)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated) // 201 Created
	json.NewEncoder(w).Encode(savedUser)
}

// GetUsers GET /api/users (получение всех пользователей)
func (h *UserHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	users := h.Service.GetAll()

	go utils.AsyncLog("GET_ALL", 0)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

// GetUser GET /api/users/{id} (получение одного пользователя)
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.Atoi(idStr)

	if err != nil {
		http.Error(w, "Invalid User ID format", http.StatusBadRequest)
		return
	}

	user, found := h.Service.GetByID(id)
	if !found {
		http.Error(w, "User not found", http.StatusNotFound) // 404 Not Found
		return
	}

	go utils.AsyncLog("GET", user.ID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

// UpdateUser PUT /api/users/{id}
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.Atoi(idStr)

	if err != nil {
		http.Error(w, "Invalid User ID format", http.StatusBadRequest)
		return
	}

	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	// Валидация обновляемых данных
	if err := user.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if !h.Service.Update(id, user) {
		http.Error(w, "User not found for update", http.StatusNotFound)
		return
	}

	go utils.AsyncLog("UPDATE", id)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "success", "id": idStr})
}

// DeleteUser DELETE /api/users/{id}
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.Atoi(idStr)

	if err != nil {
		http.Error(w, "Invalid User ID format", http.StatusBadRequest)
		return
	}

	if !h.Service.Delete(id) {
		http.Error(w, "User not found for deletion", http.StatusNotFound)
		return
	}

	go utils.AsyncLog("DELETE", id)

	w.WriteHeader(http.StatusNoContent)
}
