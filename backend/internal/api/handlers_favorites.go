package api

import (
	"net/http"

	"myv2ex/internal/db/sqlc"
)

func (s *Server) handleAddFavorite(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	topicID, err := pathInt64(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid topic id")
		return
	}

	// Confirm the topic exists so we return 404 rather than a FK error.
	if _, err := s.q.GetTopicByID(r.Context(), topicID); err != nil {
		writeError(w, http.StatusNotFound, "topic not found")
		return
	}

	if err := s.q.AddFavorite(r.Context(), sqlc.AddFavoriteParams{
		UserID:  userID,
		TopicID: topicID,
	}); err != nil {
		writeError(w, http.StatusInternalServerError, "could not add favorite")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleRemoveFavorite(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	topicID, err := pathInt64(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid topic id")
		return
	}

	if err := s.q.RemoveFavorite(r.Context(), sqlc.RemoveFavoriteParams{
		UserID:  userID,
		TopicID: topicID,
	}); err != nil {
		writeError(w, http.StatusInternalServerError, "could not remove favorite")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleListFavorites(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	limit, offset, page := paginationParams(r)

	rows, err := s.q.ListFavoriteTopics(r.Context(), sqlc.ListFavoriteTopicsParams{
		UserID: userID,
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load favorites")
		return
	}
	writeJSON(w, http.StatusOK, ListResponse[TopicListItem]{
		Items: toTopicItemsFavorite(rows), Page: page, Limit: limit,
	})
}
