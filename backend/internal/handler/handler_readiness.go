package handler

import (
	"net/http"

	"github.com/Harshitttttttt/rss-aggregator/backend/internal/server"
)

func HandlerReadiness(w http.ResponseWriter, r *http.Request) {
	server.RespondWithJSON(w, 200, struct{}{})
}
