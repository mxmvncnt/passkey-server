package utils

import (
	"context"
	"net/http"
	"passkey-server/utils/logger"
	"time"
)

var Server *http.Server

func ShutdownServer() {
	if Server == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	
	if err := Server.Shutdown(ctx); err != nil {
		logger.Errorf("Error shutting down server: %v", err)
		Server.Close()
	}
}
