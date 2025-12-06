package handlers

import (
	"encoding/json"
	"fmt"
	"go-microservice/services"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type IntegrationHandler struct {
	IntegrationService *services.IntegrationService
}

func (h *IntegrationHandler) UploadProfileData(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]
	userID, err := strconv.Atoi(idStr)

	if err != nil || userID <= 0 {
		http.Error(w, "Invalid User ID format", http.StatusBadRequest)
		return
	}

	var profileData map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&profileData); err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	profileData["user_id"] = userID

	dataToUpload, err := json.Marshal(profileData)
	if err != nil {
		http.Error(w, "Internal serialization error", http.StatusInternalServerError)
		return
	}

	objectPath, err := h.IntegrationService.UploadUserData(userID, string(dataToUpload))

	if err != nil {
		http.Error(w, fmt.Sprintf("MinIO Upload failed: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":      "success",
		"message":     "Profile data uploaded successfully",
		"object_name": objectPath,
	})
}
