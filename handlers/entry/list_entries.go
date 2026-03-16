package entry

import (
	"encoding/json"
	"fmt"
	"lewisdukelow.com/cbf-journal/dao"
	"lewisdukelow.com/cbf-journal/domain"
	"lewisdukelow.com/cbf-journal/utils"
	"net/http"
	"time"
)

type ListEntriesResp struct {
	Entries []domain.Entry `json:"entries"`
}

func ListEntriesHandler(w http.ResponseWriter, r *http.Request) error {
	userID := utils.GetUserID(r.Context())
	monthParam := r.URL.Query().Get("month")

	var monthStart *time.Time
	var monthEnd *time.Time
	if monthParam != "" {
		parsed, err := time.Parse("2006-01", monthParam)
		if err != nil {
			return utils.NewHTTPError(http.StatusBadRequest, "month must be in YYYY-MM format")
		}
		start := time.Date(parsed.Year(), parsed.Month(), 1, 0, 0, 0, 0, time.UTC)
		end := start.AddDate(0, 1, 0)
		monthStart = &start
		monthEnd = &end
	}

	entries, err := dao.ListEntriesByUser(r.Context(), userID, monthStart, monthEnd)
	if err != nil {
		return fmt.Errorf("failed to list entries: %w", err)
	}

	resp, err := json.Marshal(ListEntriesResp{Entries: entries})
	if err != nil {
		return fmt.Errorf("failed to marshal response: %w", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(resp)
	return nil
}
