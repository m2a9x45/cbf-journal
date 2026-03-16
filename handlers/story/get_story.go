package story

import (
	"encoding/json"
	"fmt"
	"github.com/go-chi/chi/v5"
	"lewisdukelow.com/cbf-journal/dao"
	"lewisdukelow.com/cbf-journal/domain"
	"lewisdukelow.com/cbf-journal/utils"
	"net/http"
	"time"
)

type GetStoryResp struct {
	ID         string         `json:"id"`
	Month      string         `json:"month"`
	Highlights []string       `json:"highlights"`
	Entries    []domain.Entry `json:"entries"`
	CreatedAt  time.Time      `json:"created_at"`
}

func GetStoryHandler(w http.ResponseWriter, r *http.Request) error {
	storyID := chi.URLParam(r, "id")
	if storyID == "" {
		return utils.NewHTTPError(http.StatusBadRequest, "story id is required")
	}

	userID := utils.GetUserID(r.Context())
	story, err := dao.GetStoryByID(r.Context(), storyID, userID)
	if err != nil {
		return fmt.Errorf("failed to get story: %w", err)
	}
	if story == nil {
		return utils.NewHTTPError(http.StatusNotFound, "story not found")
	}

	entries, err := dao.ListEntriesByIDs(r.Context(), userID, story.EntryIDs)
	if err != nil {
		return fmt.Errorf("failed to load story entries: %w", err)
	}

	entriesByID := make(map[int64]domain.Entry, len(entries))
	for _, entry := range entries {
		entriesByID[entry.ID] = entry
	}
	orderedEntries := make([]domain.Entry, 0, len(story.EntryIDs))
	for _, entryID := range story.EntryIDs {
		if entry, ok := entriesByID[entryID]; ok {
			orderedEntries = append(orderedEntries, entry)
		}
	}

	resp, err := json.Marshal(GetStoryResp{
		ID:         story.ID,
		Month:      story.Month,
		Highlights: story.Highlights,
		Entries:    orderedEntries,
		CreatedAt:  story.CreatedAt,
	})
	if err != nil {
		return fmt.Errorf("failed to marshal response: %w", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(resp)
	return nil
}
