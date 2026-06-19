package api

import (
	"net/http"
	"strings"

	"myv2ex/internal/db/sqlc"

	"github.com/jackc/pgx/v5/pgtype"
)

func (s *Server) handleListReplies(w http.ResponseWriter, r *http.Request) {
	id, err := pathInt64(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid topic id")
		return
	}

	limit, offset, page := paginationParams(r)
	rows, err := s.q.ListRepliesByTopic(r.Context(), sqlc.ListRepliesByTopicParams{
		TopicID: id,
		Limit:   limit,
		Offset:  offset,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load replies")
		return
	}

	items := make([]ReplyDTO, len(rows))
	for i, row := range rows {
		items[i] = toReplyDTO(row)
	}
	writeJSON(w, http.StatusOK, ListResponse[ReplyDTO]{Items: items, Page: page, Limit: limit})
}

type createReplyRequest struct {
	Content string `json:"content"`
}

func (s *Server) handleCreateReply(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())

	topicID, err := pathInt64(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid topic id")
		return
	}

	var req createReplyRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	req.Content = strings.TrimSpace(req.Content)
	if req.Content == "" {
		writeError(w, http.StatusBadRequest, "reply content is required")
		return
	}

	topic, err := s.q.GetTopicByID(r.Context(), topicID)
	if err != nil {
		writeError(w, http.StatusNotFound, "topic not found")
		return
	}

	// Creating a reply touches three tables (replies, topics counter, and maybe
	// notifications). We wrap them in a transaction so they all succeed or all
	// roll back together.
	ctx := r.Context()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not start transaction")
		return
	}
	defer tx.Rollback(ctx) // no-op if we already committed

	qtx := s.q.WithTx(tx)

	reply, err := qtx.CreateReply(ctx, sqlc.CreateReplyParams{
		TopicID:  topicID,
		AuthorID: userID,
		Content:  req.Content,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create reply")
		return
	}

	if err := qtx.TouchTopicOnReply(ctx, topicID); err != nil {
		writeError(w, http.StatusInternalServerError, "could not update topic")
		return
	}

	// Notify the topic author (unless they replied to themselves).
	if topic.AuthorID != userID {
		_, err = qtx.CreateNotification(ctx, sqlc.CreateNotificationParams{
			UserID:  topic.AuthorID,
			ActorID: userID,
			Type:    "reply",
			TopicID: pgtype.Int8{Int64: topicID, Valid: true},
			ReplyID: pgtype.Int8{Int64: reply.ID, Valid: true},
		})
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not create notification")
			return
		}
	}

	if err := tx.Commit(ctx); err != nil {
		writeError(w, http.StatusInternalServerError, "could not save reply")
		return
	}

	// Fetch the replier's public info so the response matches the list shape.
	author, err := s.q.GetUserByID(ctx, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "reply saved but could not be loaded")
		return
	}
	writeJSON(w, http.StatusCreated, ReplyDTO{
		ID:        reply.ID,
		Content:   reply.Content,
		CreatedAt: tsTime(reply.CreatedAt),
		Author:    AuthorDTO{ID: author.ID, Username: author.Username, AvatarURL: author.AvatarUrl},
	})
}
