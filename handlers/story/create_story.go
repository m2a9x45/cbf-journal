package story

import (
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"io"
	"lewisdukelow.com/cbf-journal/dao"
	"lewisdukelow.com/cbf-journal/domain"
	"lewisdukelow.com/cbf-journal/utils"
	"net/http"
	"strings"
	"time"
)

type CreateStoryReq struct {
	Month string `json:"month"`
}

type StoryResp struct {
	ID         string         `json:"id"`
	Month      string         `json:"month"`
	Highlights []string       `json:"highlights"`
	Entries    []domain.Entry `json:"entries"`
	CreatedAt  time.Time      `json:"created_at"`
}

func CreateStoryHandler(w http.ResponseWriter, r *http.Request) error {
	req := CreateStoryReq{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		return utils.WrapHTTPError(http.StatusBadRequest, "failed to decode request body", err)
	}

	month := strings.TrimSpace(req.Month)
	if month == "" {
		now := time.Now().UTC()
		month = fmt.Sprintf("%04d-%02d", now.Year(), now.Month())
	}

	monthStart, monthEnd, err := parseMonthRange(month)
	if err != nil {
		return err
	}

	userID := utils.GetUserID(r.Context())
	entries, err := dao.ListEntriesByUser(r.Context(), userID, &monthStart, &monthEnd)
	if err != nil {
		return fmt.Errorf("failed to list entries: %w", err)
	}
	if len(entries) == 0 {
		return utils.NewHTTPError(http.StatusNotFound, "no entries found for this month")
	}

	highlights := pickHighlights(entries, 3)
	storyID := uuid.NewString()
	entryIDs := make([]int64, 0, len(entries))
	for _, entry := range entries {
		entryIDs = append(entryIDs, entry.ID)
	}

	story := domain.Story{
		ID:         storyID,
		UserID:     userID,
		Month:      month,
		Highlights: highlights,
		EntryIDs:   entryIDs,
	}
	if err := dao.CreateStory(r.Context(), &story); err != nil {
		return fmt.Errorf("failed to create story: %w", err)
	}

	resp, err := json.Marshal(StoryResp{
		ID:         storyID,
		Month:      month,
		Highlights: highlights,
		Entries:    entries,
		CreatedAt:  time.Now().UTC(),
	})
	if err != nil {
		return fmt.Errorf("failed to marshal response: %w", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(resp)
	return nil
}

func parseMonthRange(month string) (time.Time, time.Time, error) {
	parsed, err := time.Parse("2006-01", month)
	if err != nil {
		return time.Time{}, time.Time{}, utils.NewHTTPError(http.StatusBadRequest, "month must be in YYYY-MM format")
	}
	start := time.Date(parsed.Year(), parsed.Month(), 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)
	return start, end, nil
}

func pickHighlights(entries []domain.Entry, limit int) []string {
	highlights := []string{}
	for _, entry := range entries {
		for _, moment := range entry.Moments {
			trimmed := strings.TrimSpace(moment)
			if trimmed == "" {
				continue
			}
			highlights = append(highlights, trimmed)
			if len(highlights) >= limit {
				return highlights
			}
		}
	}
	return highlights
}
