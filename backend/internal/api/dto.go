package api

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"myv2ex/internal/db/sqlc"
)

// ---------------------------------------------------------------------------
// DTOs (Data Transfer Objects)
//
// We never return database rows directly. Instead we map them to these
// purpose-built structs. This keeps internal columns (like password_hash or
// search_vector) out of the API, and lets us shape clean nested JSON.
// ---------------------------------------------------------------------------

// AuthorDTO is the minimal user info embedded inside topics/replies.
type AuthorDTO struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	AvatarURL string `json:"avatar_url"`
}

// UserDTO is a public user profile.
type UserDTO struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	AvatarURL string    `json:"avatar_url"`
	Bio       string    `json:"bio"`
	Website   string    `json:"website"`
	CreatedAt time.Time `json:"created_at"`
}

// MeDTO is the authenticated user's own profile (includes private email).
type MeDTO struct {
	UserDTO
	Email string `json:"email"`
}

// NodeRefDTO is a lightweight node reference embedded in topics.
type NodeRefDTO struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Title string `json:"title"`
}

// NodeDTO is the full node representation.
type NodeDTO struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`
	TopicsCount int32  `json:"topics_count"`
}

// TopicListItem is a topic as it appears in a feed (no body content).
type TopicListItem struct {
	ID            int64      `json:"id"`
	Title         string     `json:"title"`
	RepliesCount  int32      `json:"replies_count"`
	LastRepliedAt *time.Time `json:"last_replied_at"`
	CreatedAt     time.Time  `json:"created_at"`
	Author        AuthorDTO  `json:"author"`
	Node          NodeRefDTO `json:"node"`
}

// TopicDetailDTO is a single topic with its full body.
type TopicDetailDTO struct {
	ID            int64      `json:"id"`
	Title         string     `json:"title"`
	Content       string     `json:"content"`
	RepliesCount  int32      `json:"replies_count"`
	LastRepliedAt *time.Time `json:"last_replied_at"`
	CreatedAt     time.Time  `json:"created_at"`
	Author        AuthorDTO  `json:"author"`
	Node          NodeRefDTO `json:"node"`
	Favorited     bool       `json:"favorited"`
}

// ReplyDTO is a single reply.
type ReplyDTO struct {
	ID        int64     `json:"id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	Author    AuthorDTO `json:"author"`
}

// NotificationDTO is a single notification item.
type NotificationDTO struct {
	ID         int64     `json:"id"`
	Type       string    `json:"type"`
	IsRead     bool      `json:"is_read"`
	CreatedAt  time.Time `json:"created_at"`
	Actor      AuthorDTO `json:"actor"`
	TopicID    *int64    `json:"topic_id"`
	TopicTitle string    `json:"topic_title"`
}

// ListResponse is a generic paginated wrapper: {"items": [...], "page": n}.
type ListResponse[T any] struct {
	Items []T   `json:"items"`
	Page  int32 `json:"page"`
	Limit int32 `json:"limit"`
}

// ---------------------------------------------------------------------------
// pgtype helpers: convert Postgres-aware types into plain Go types.
// ---------------------------------------------------------------------------

func tsTime(t pgtype.Timestamptz) time.Time {
	return t.Time
}

func tsTimePtr(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	tt := t.Time
	return &tt
}

func int8Ptr(v pgtype.Int8) *int64 {
	if !v.Valid {
		return nil
	}
	n := v.Int64
	return &n
}

func textValue(v pgtype.Text) string {
	if !v.Valid {
		return ""
	}
	return v.String
}

// ---------------------------------------------------------------------------
// Converters from sqlc rows -> DTOs.
// ---------------------------------------------------------------------------

func toUserDTO(u sqlc.User) UserDTO {
	return UserDTO{
		ID:        u.ID,
		Username:  u.Username,
		AvatarURL: u.AvatarUrl,
		Bio:       u.Bio,
		Website:   u.Website,
		CreatedAt: tsTime(u.CreatedAt),
	}
}

func toMeDTO(u sqlc.User) MeDTO {
	return MeDTO{UserDTO: toUserDTO(u), Email: u.Email}
}

func toNodeDTO(n sqlc.Node) NodeDTO {
	return NodeDTO{
		ID:          n.ID,
		Name:        n.Name,
		Title:       n.Title,
		Description: n.Description,
		TopicsCount: n.TopicsCount,
	}
}

// topicItem is the shared shape produced by every "list topics" query.
// Because sqlc generates a distinct row type per query, the small wrappers
// below feed the common fields into this single builder.
func topicItem(
	id int64, title string, replies int32,
	lastReplied, created pgtype.Timestamptz,
	authorID int64, authorUsername, authorAvatar string,
	nodeID int64, nodeName, nodeTitle string,
) TopicListItem {
	return TopicListItem{
		ID:            id,
		Title:         title,
		RepliesCount:  replies,
		LastRepliedAt: tsTimePtr(lastReplied),
		CreatedAt:     tsTime(created),
		Author:        AuthorDTO{ID: authorID, Username: authorUsername, AvatarURL: authorAvatar},
		Node:          NodeRefDTO{ID: nodeID, Name: nodeName, Title: nodeTitle},
	}
}

func toTopicItems(rows []sqlc.ListTopicsRow) []TopicListItem {
	out := make([]TopicListItem, len(rows))
	for i, r := range rows {
		out[i] = topicItem(r.ID, r.Title, r.RepliesCount, r.LastRepliedAt, r.CreatedAt,
			r.AuthorID, r.AuthorUsername, r.AuthorAvatarUrl, r.NodeID, r.NodeName, r.NodeTitle)
	}
	return out
}

func toTopicItemsByNode(rows []sqlc.ListTopicsByNodeRow) []TopicListItem {
	out := make([]TopicListItem, len(rows))
	for i, r := range rows {
		out[i] = topicItem(r.ID, r.Title, r.RepliesCount, r.LastRepliedAt, r.CreatedAt,
			r.AuthorID, r.AuthorUsername, r.AuthorAvatarUrl, r.NodeID, r.NodeName, r.NodeTitle)
	}
	return out
}

func toTopicItemsByAuthor(rows []sqlc.ListTopicsByAuthorRow) []TopicListItem {
	out := make([]TopicListItem, len(rows))
	for i, r := range rows {
		out[i] = topicItem(r.ID, r.Title, r.RepliesCount, r.LastRepliedAt, r.CreatedAt,
			r.AuthorID, r.AuthorUsername, r.AuthorAvatarUrl, r.NodeID, r.NodeName, r.NodeTitle)
	}
	return out
}

func toTopicItemsSearch(rows []sqlc.SearchTopicsRow) []TopicListItem {
	out := make([]TopicListItem, len(rows))
	for i, r := range rows {
		out[i] = topicItem(r.ID, r.Title, r.RepliesCount, r.LastRepliedAt, r.CreatedAt,
			r.AuthorID, r.AuthorUsername, r.AuthorAvatarUrl, r.NodeID, r.NodeName, r.NodeTitle)
	}
	return out
}

func toTopicItemsFavorite(rows []sqlc.ListFavoriteTopicsRow) []TopicListItem {
	out := make([]TopicListItem, len(rows))
	for i, r := range rows {
		out[i] = topicItem(r.ID, r.Title, r.RepliesCount, r.LastRepliedAt, r.CreatedAt,
			r.AuthorID, r.AuthorUsername, r.AuthorAvatarUrl, r.NodeID, r.NodeName, r.NodeTitle)
	}
	return out
}

func toTopicDetail(r sqlc.GetTopicByIDRow, favorited bool) TopicDetailDTO {
	return TopicDetailDTO{
		ID:            r.ID,
		Title:         r.Title,
		Content:       r.Content,
		RepliesCount:  r.RepliesCount,
		LastRepliedAt: tsTimePtr(r.LastRepliedAt),
		CreatedAt:     tsTime(r.CreatedAt),
		Author:        AuthorDTO{ID: r.AuthorID, Username: r.AuthorUsername, AvatarURL: r.AuthorAvatarUrl},
		Node:          NodeRefDTO{ID: r.NodeID, Name: r.NodeName, Title: r.NodeTitle},
		Favorited:     favorited,
	}
}

func toReplyDTO(r sqlc.ListRepliesByTopicRow) ReplyDTO {
	return ReplyDTO{
		ID:        r.ID,
		Content:   r.Content,
		CreatedAt: tsTime(r.CreatedAt),
		Author:    AuthorDTO{ID: r.AuthorID, Username: r.AuthorUsername, AvatarURL: r.AuthorAvatarUrl},
	}
}

func toNotificationDTO(r sqlc.ListNotificationsRow) NotificationDTO {
	return NotificationDTO{
		ID:         r.ID,
		Type:       r.Type,
		IsRead:     r.IsRead,
		CreatedAt:  tsTime(r.CreatedAt),
		Actor:      AuthorDTO{ID: r.ActorID, Username: r.ActorUsername, AvatarURL: r.ActorAvatarUrl},
		TopicID:    int8Ptr(r.TopicID),
		TopicTitle: textValue(r.TopicTitle),
	}
}
