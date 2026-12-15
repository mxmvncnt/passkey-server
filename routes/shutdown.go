package routes

import (
	"net/http"
	"passkey-server/utils"
	"passkey-server/utils/logger"
)

func (handler *RoutesHandler) ShutdownServer(w http.ResponseWriter, r *http.Request) error {
	logger.Info("Received shutdown command")
	go utils.ShutdownServer()

	w.WriteHeader(http.StatusAccepted)
	return nil
}
