package handlers

import (
	"log/slog"
	"net"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/lormayna/tazebao/internal/db"
)

func TrackingHandler(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "token")
	if token == "" {
		http.Error(w, "missing token", http.StatusBadRequest)
		return
	}

	link, err := db.GetArticleLinkByTrackingToken(token)
	if err != nil {
		slog.Warn("Tracking token not found", "token", token, "error", err)
		http.NotFound(w, r)
		return
	}

	ip := getRemoteIP(r)
	userAgent := r.UserAgent()
	if err := db.TrackClick(token, ip, userAgent); err != nil {
		slog.Warn("Failed to store click event", "token", token, "error", err)
	}

	http.Redirect(w, r, link, http.StatusFound)
}

func getRemoteIP(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		parts := strings.Split(forwarded, ",")
		return strings.TrimSpace(parts[0])
	}
	if realIP := r.Header.Get("X-Real-IP"); realIP != "" {
		return realIP
	}
	ip := r.RemoteAddr
	host, _, err := net.SplitHostPort(ip)
	if err != nil {
		return ip // fallback to original
	}
	return host
}
