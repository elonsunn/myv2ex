package api

import (
	"net/http"

	"myv2ex/internal/db/sqlc"

	"github.com/go-chi/chi/v5"
)

func (s *Server) handleListNodes(w http.ResponseWriter, r *http.Request) {
	nodes, err := s.q.ListNodes(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load nodes")
		return
	}
	out := make([]NodeDTO, len(nodes))
	for i, n := range nodes {
		out[i] = toNodeDTO(n)
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleGetNode(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	node, err := s.q.GetNodeByName(r.Context(), name)
	if err != nil {
		writeError(w, http.StatusNotFound, "node not found")
		return
	}
	writeJSON(w, http.StatusOK, toNodeDTO(node))
}

func (s *Server) handleListNodeTopics(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	node, err := s.q.GetNodeByName(r.Context(), name)
	if err != nil {
		writeError(w, http.StatusNotFound, "node not found")
		return
	}

	limit, offset, page := paginationParams(r)
	rows, err := s.q.ListTopicsByNode(r.Context(), sqlc.ListTopicsByNodeParams{
		NodeID: node.ID,
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load topics")
		return
	}
	writeJSON(w, http.StatusOK, ListResponse[TopicListItem]{
		Items: toTopicItemsByNode(rows), Page: page, Limit: limit,
	})
}
