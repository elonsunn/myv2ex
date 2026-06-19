package api

import (
	"net/http"
	"strings"

	"myv2ex/internal/db/sqlc"
)

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if query == "" {
		writeError(w, http.StatusBadRequest, "query parameter 'q' is required")
		return
	}

	limit, offset, page := paginationParams(r)
	rows, err := s.q.SearchTopics(r.Context(), sqlc.SearchTopicsParams{
		PlaintoTsquery: query,
		Limit:          limit,
		Offset:         offset,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "search failed")
		return
	}
	writeJSON(w, http.StatusOK, ListResponse[TopicListItem]{
		Items: toTopicItemsSearch(rows), Page: page, Limit: limit,
	})
}
