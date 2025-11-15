package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"news/db"
)

type Activities struct {
	Queries *db.Queries
}

type frontPageResult struct {
	Hits []frontPageResultHit `json:"hits"`
}

type frontPageResultHit struct {
	StoryID int    `json:"story_id"`
	Title   string `json:"title"`
	Url     string `json:"url"`
}

func (a *Activities) IngestHNFrontPage(ctx context.Context) error {
	resp, err := http.Get("https://hn.algolia.com/api/v1/search?tags=front_page")
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	bytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var r frontPageResult
	if err := json.Unmarshal(bytes, &r); err != nil {
		return err
	}

	for _, hit := range r.Hits {
		a.Queries.UpsertStory(ctx, db.UpsertStoryParams{
			ExtID: fmt.Sprintf("hn:%d", hit.StoryID),
			Title: hit.Title,
			Url:   hit.Url,
		})
	}
	return nil
}

func (a *Activities) IngestHNStory(ctx context.Context, number int) error {
	_, err := a.Queries.UpsertStory(ctx, db.UpsertStoryParams{
		ExtID: fmt.Sprintf("hn:%d", number),
		Title: "",
		Url:   "",
	})
	return err
}
