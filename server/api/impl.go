package api

import (
	"context"
	"news/db"
	"strconv"
)

type Server struct {
	q *db.Queries
}

var _ StrictServerInterface = (*Server)(nil)

func NewServer(q *db.Queries) Server {
	return Server{
		q: q,
	}
}

func (s *Server) GetStories(ctx context.Context, request GetStoriesRequestObject) (GetStoriesResponseObject, error) {
	stories := GetStories200JSONResponse{}
	if request.Params.Q != nil {
		dbStories, err := s.q.GetStoriesByQuery(ctx, *request.Params.Q)
		if err != nil {
			return GetStories500Response{}, nil
		}

		for _, story := range dbStories {
			stories = append(stories, Story{
				Id:    strconv.Itoa(int(story.ID)),
				Title: story.Title,
				Url:   story.Url,
			})
		}
	} else {
		dbStories, err := s.q.GetStories(ctx)
		if err != nil {
			return GetStories500Response{}, nil
		}

		for _, story := range dbStories {
			stories = append(stories, Story{
				Id:    strconv.Itoa(int(story.ID)),
				Title: story.Title,
				Url:   story.Url,
			})
		}
	}

	return stories, nil
}
