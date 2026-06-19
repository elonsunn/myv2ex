// Command seed inserts sample data so the app has something to show.
// It is safe to run multiple times: existing rows are skipped.
package main

import (
	"context"
	"log"

	"myv2ex/internal/auth"
	"myv2ex/internal/config"
	"myv2ex/internal/db"
	"myv2ex/internal/db/sqlc"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	ctx := context.Background()
	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer pool.Close()

	q := sqlc.New(pool)

	// ---- Nodes ----
	type nodeSeed struct{ name, title, desc string }
	nodes := []nodeSeed{
		{"tech", "Tech", "Technology news and discussion"},
		{"programming", "Programming", "Code, languages and tools"},
		{"jobs", "Jobs", "Hiring and looking for work"},
		{"qna", "Q&A", "Ask the community anything"},
		{"share", "Share Creations", "Show off what you built"},
		{"play", "Off Topic", "Anything goes"},
	}
	nodeIDs := map[string]int64{}
	for _, n := range nodes {
		existing, err := q.GetNodeByName(ctx, n.name)
		if err == nil {
			nodeIDs[n.name] = existing.ID
			continue
		}
		created, err := q.CreateNode(ctx, sqlc.CreateNodeParams{Name: n.name, Title: n.title, Description: n.desc})
		if err != nil {
			log.Fatalf("create node %s: %v", n.name, err)
		}
		nodeIDs[n.name] = created.ID
		log.Printf("created node %q", n.name)
	}

	// ---- Users ----
	type userSeed struct{ username, email string }
	users := []userSeed{
		{"demo", "demo@v2ex.local"},
		{"alice", "alice@v2ex.local"},
		{"bob", "bob@v2ex.local"},
	}
	const demoPassword = "password123" // every seeded user shares this password
	hash, err := auth.HashPassword(demoPassword)
	if err != nil {
		log.Fatalf("hash password: %v", err)
	}
	userIDs := map[string]int64{}
	for _, u := range users {
		existing, err := q.GetUserByUsername(ctx, u.username)
		if err == nil {
			userIDs[u.username] = existing.ID
			continue
		}
		created, err := q.CreateUser(ctx, sqlc.CreateUserParams{
			Username:     u.username,
			Email:        u.email,
			PasswordHash: hash,
		})
		if err != nil {
			log.Fatalf("create user %s: %v", u.username, err)
		}
		userIDs[u.username] = created.ID
		log.Printf("created user %q (password: %s)", u.username, demoPassword)
	}

	// ---- Topics + replies (only if the site has no topics yet) ----
	existingTopics, err := q.ListTopics(ctx, sqlc.ListTopicsParams{Limit: 1, Offset: 0})
	if err != nil {
		log.Fatalf("list topics: %v", err)
	}
	if len(existingTopics) > 0 {
		log.Println("topics already exist, skipping topic seed")
		log.Println("seed complete ✅")
		return
	}

	type topicSeed struct {
		author, node, title, content string
		replies                      []struct{ author, content string }
	}
	topics := []topicSeed{
		{
			author: "alice", node: "programming",
			title: "What's your favorite way to structure a Go web app?",
			content: "I keep going back and forth between a flat package and the internal/ layout. " +
				"How do you organize handlers, services and database code?",
			replies: []struct{ author, content string }{
				{"bob", "I like keeping an internal/api package for handlers and internal/db for data access."},
				{"demo", "sqlc + chi has been great for me. Type-safe queries without a heavy ORM."},
			},
		},
		{
			author: "bob", node: "tech",
			title:   "Postgres full-text search is underrated",
			content: "You can get pretty far with tsvector and GIN indexes before reaching for Elasticsearch.",
			replies: []struct{ author, content string }{
				{"alice", "Agreed. ts_rank for ordering results works surprisingly well."},
			},
		},
		{
			author: "demo", node: "qna",
			title:   "How do you learn a new framework effectively?",
			content: "Looking for advice on going from tutorials to building real projects.",
		},
		{
			author: "demo", node: "share",
			title:   "I built a V2EX clone to learn fullstack development",
			content: "Go + Postgres on the backend, React + TypeScript on the frontend. AMA!",
			replies: []struct{ author, content string }{
				{"alice", "Nice! What was the hardest part?"},
			},
		},
	}

	for _, t := range topics {
		topic, err := q.CreateTopic(ctx, sqlc.CreateTopicParams{
			Title:    t.title,
			Content:  t.content,
			AuthorID: userIDs[t.author],
			NodeID:   nodeIDs[t.node],
		})
		if err != nil {
			log.Fatalf("create topic: %v", err)
		}
		_ = q.IncrementNodeTopicsCount(ctx, nodeIDs[t.node])

		for _, rep := range t.replies {
			if _, err := q.CreateReply(ctx, sqlc.CreateReplyParams{
				TopicID:  topic.ID,
				AuthorID: userIDs[rep.author],
				Content:  rep.content,
			}); err != nil {
				log.Fatalf("create reply: %v", err)
			}
			_ = q.TouchTopicOnReply(ctx, topic.ID)
		}
		log.Printf("created topic %q with %d replies", t.title, len(t.replies))
	}

	log.Println("seed complete ✅")
}
