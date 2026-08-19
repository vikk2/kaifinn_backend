// Backfills tbl_post_hashtags for posts written before 008_post_hashtags.sql.
//
// Run once per environment, after applying the migration:
//
//	go run ./cmd/backfill-hashtags
//
// Deliberately Go rather than a SQL regex: the extraction rule lives in
// pkg/hashtag and has parts SQL cannot express the same way — dropping URLs
// before scanning, so a link's #fragment is not indexed as a tag, and requiring
// at least one letter so "#1" stays plain text. A SQL rewrite would be a second
// implementation free to disagree with the one the API uses on every write.
//
// Idempotent: syncing a post rewrites its rows, so re-running changes nothing.
package main

import (
	"fmt"
	"log"
	"os"

	"kaifinn-api/pkg/hashtag"

	"github.com/jmoiron/sqlx"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type row struct {
	ID      int64  `db:"id"`
	Content string `db:"content"`
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatalf("could not load .env: %v", err)
	}

	db, err := sqlx.Connect("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("could not connect: %v", err)
	}
	defer db.Close()

	var posts []row
	if err := db.Select(&posts, `SELECT id, content FROM tbl_posts WHERE deleted_at IS NULL ORDER BY id`); err != nil {
		log.Fatalf("could not read posts: %v", err)
	}

	tagged, rows := 0, 0
	for _, p := range posts {
		tags := hashtag.Extract(p.Content)
		if len(tags) == 0 {
			continue
		}

		if _, err := db.Exec(`DELETE FROM tbl_post_hashtags WHERE post_id = $1`, p.ID); err != nil {
			log.Fatalf("could not clear tags for post %d: %v", p.ID, err)
		}
		for _, tag := range tags {
			if _, err := db.Exec(
				`INSERT INTO tbl_post_hashtags (post_id, tag) VALUES ($1, $2)
				 ON CONFLICT (post_id, tag) DO NOTHING`, p.ID, tag); err != nil {
				log.Fatalf("could not insert tag %q for post %d: %v", tag, p.ID, err)
			}
			rows++
		}
		tagged++
	}

	fmt.Printf("scanned %d posts, %d carried tags, %d rows written\n", len(posts), tagged, rows)
}
