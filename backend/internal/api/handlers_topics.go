package api

import (
	"net/http"
	"strings"

	"myv2ex/internal/db/sqlc"
)

func (s *Server) handleListTopics(w http.ResponseWriter, r *http.Request) {
	limit, offset, page := paginationParams(r)
	rows, err := s.q.ListTopics(r.Context(), sqlc.ListTopicsParams{Limit: limit, Offset: offset})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load topics")
		return
	}
	writeJSON(w, http.StatusOK, ListResponse[TopicListItem]{
		Items: toTopicItems(rows), Page: page, Limit: limit,
	})
}

func (s *Server) handleGetTopic(w http.ResponseWriter, r *http.Request) {
	id, err := pathInt64(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid topic id")
		return
	}

	topic, err := s.q.GetTopicByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "topic not found")
		return
	}

	// If the requester is logged in, tell them whether they favorited this topic.
	favorited := false
	if userID, ok := userIDFromContext(r.Context()); ok {
		favorited, _ = s.q.IsFavorited(r.Context(), sqlc.IsFavoritedParams{
			UserID:  userID,
			TopicID: id,
		})
	}

	writeJSON(w, http.StatusOK, toTopicDetail(topic, favorited))
}

type createTopicRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	NodeID  int64  `json:"node_id"`
}

func (s *Server) handleCreateTopic(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())

	var req createTopicRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	if len(req.Title) < 3 {
		writeError(w, http.StatusBadRequest, "title must be at least 3 characters")
		return
	}
	if req.NodeID == 0 {
		writeError(w, http.StatusBadRequest, "node_id is required")
		return
	}

	// Make sure the node exists before creating the topic.
	if _, err := s.q.GetNodeByID(r.Context(), req.NodeID); err != nil {
		writeError(w, http.StatusBadRequest, "node does not exist")
		return
	}

	topic, err := s.q.CreateTopic(r.Context(), sqlc.CreateTopicParams{
		Title:    req.Title,
		Content:  req.Content,
		AuthorID: userID,
		NodeID:   req.NodeID,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create topic")
		return
	}

	// Keep the node's denormalized counter in sync.
	_ = s.q.IncrementNodeTopicsCount(r.Context(), req.NodeID)

	// Re-fetch with author/node joined so the response is a full detail object.
	full, err := s.q.GetTopicByID(r.Context(), topic.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "topic created but could not be loaded")
		return
	}
	writeJSON(w, http.StatusCreated, toTopicDetail(full, false))
}
