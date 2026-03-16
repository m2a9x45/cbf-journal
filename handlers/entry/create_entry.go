package entry

import (
	"encoding/json"
	"fmt"
	"lewisdukelow.com/cbf-journal/dao"
	"lewisdukelow.com/cbf-journal/domain"
	"lewisdukelow.com/cbf-journal/utils"
	"net/http"
	"strings"
)

type CreateEntryReq struct {
	Moments []string `json:"moments"`
	Note    string   `json:"note"`
}

func CreateEntryHandler(w http.ResponseWriter, r *http.Request) error {
	req := CreateEntryReq{}
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		return utils.WrapHTTPError(http.StatusBadRequest, "failed to decode request body", err)
	}

	req.Moments = normalizeMoments(req.Moments)
	if len(req.Moments) != 3 {
		return utils.NewHTTPError(http.StatusBadRequest, "moments must contain exactly 3 non-empty items")
	}

	userID := utils.GetUserID(r.Context())

	err = dao.CreateEntry(r.Context(), &domain.Entry{
		UserID:  userID,
		Moments: req.Moments,
		Note:    req.Note,
	})
	if err != nil {
		return fmt.Errorf("failed to create entry: %w", err)
	}

	w.WriteHeader(http.StatusOK)
	return nil
}

func normalizeMoments(moments []string) []string {
	cleaned := make([]string, 0, len(moments))
	for _, moment := range moments {
		trimmed := strings.TrimSpace(moment)
		if trimmed != "" {
			cleaned = append(cleaned, trimmed)
		}
	}
	return cleaned
}
