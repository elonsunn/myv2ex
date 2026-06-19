package api

import (
	"net/http"

	"myv2ex/internal/db/sqlc"
)

func (s *Server) handleListNotifications(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	limit, offset, page := paginationParams(r)

	rows, err := s.q.ListNotifications(r.Context(), sqlc.ListNotificationsParams{
		UserID: userID,
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load notifications")
		return
	}

	items := make([]NotificationDTO, len(rows))
	for i, row := range rows {
		items[i] = toNotificationDTO(row)
	}
	writeJSON(w, http.StatusOK, ListResponse[NotificationDTO]{Items: items, Page: page, Limit: limit})
}

func (s *Server) handleUnreadCount(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	count, err := s.q.CountUnreadNotifications(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not count notifications")
		return
	}
	writeJSON(w, http.StatusOK, map[string]int64{"count": count})
}

func (s *Server) handleMarkRead(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	id, err := pathInt64(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid notification id")
		return
	}
	if err := s.q.MarkNotificationRead(r.Context(), sqlc.MarkNotificationReadParams{
		ID:     id,
		UserID: userID,
	}); err != nil {
		writeError(w, http.StatusInternalServerError, "could not update notification")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleMarkAllRead(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	if err := s.q.MarkAllNotificationsRead(r.Context(), userID); err != nil {
		writeError(w, http.StatusInternalServerError, "could not update notifications")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
