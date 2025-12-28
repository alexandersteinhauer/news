package worker

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"log"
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

type rss struct {
	Channel rssChannel `xml:"channel"`
}

type rssChannel struct {
	Items []rssChannelItem `xml:"item"`
}

type rssChannelItem struct {
	Title       string  `xml:"title"`
	Description string  `xml:"description"`
	Link        string  `xml:"link"`
	GUID        *string `xml:"guid,omitempty"`
}

func (a *Activities) IngestRSSFeed(ctx context.Context, url string, extIDPrefix string) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	bytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var rss rss
	if err := xml.Unmarshal(bytes, &rss); err != nil {
		return err
	}

	for _, item := range rss.Channel.Items {
		if item.GUID == nil {
			continue
		}
		a.Queries.UpsertStory(ctx, db.UpsertStoryParams{
			ExtID: fmt.Sprintf("%s:%s", extIDPrefix, *item.GUID),
			Title: item.Title,
			Url:   item.Link,
		})
	}

	log.Println(len(rss.Channel.Items))
	return nil
}
