package routes

import (
	"net/http"
	"passkey-server/database"
	"passkey-server/utils"

	"github.com/google/uuid"
)

func (handler *RoutesHandler) GetCredentialsList(w http.ResponseWriter, r *http.Request) error {
	userIDParam := r.PathValue("userID")

	userID, err := uuid.Parse(userIDParam)
	if err != nil {
		return err
	}

	credentials, err := handler.db.ListCredentialsForUser(r.Context(), userID)
	if err != nil {
		return err
	}
	utils.SendJsonResponse(w, http.StatusOK, credentials)
	return nil
}

func (handler *RoutesHandler) DeleteCredential(w http.ResponseWriter, r *http.Request) error {
	userIDParam := r.PathValue("userID")
	userID, err := uuid.Parse(userIDParam)
	if err != nil {
		return err
	}

	credentialIDParam := r.PathValue("credentialID")
	credentialID, err := uuid.Parse(credentialIDParam)
	if err != nil {
		return err
	}

	err = handler.db.DeleteCredential(r.Context(), database.DeleteCredentialParams{
		UserID: userID,
		ID:     credentialID,
	})
	if err != nil {
		return err
	}

	credentials, err := handler.db.ListCredentialsForUser(r.Context(), userID)
	if err != nil {
		return err
	}
	utils.SendJsonResponse(w, http.StatusOK, credentials)
	return nil
}
