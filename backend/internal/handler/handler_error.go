package handler

import (
	"net/http"

	"github.com/Harshitttttttt/rss-aggregator/backend/internal/server"
)

func HandlerError(w http.ResponseWriter, r *http.Request) {
	server.RespondWithJSON(w, 400, "Something Went Wrong")
}
