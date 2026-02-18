package entry

import (
	"encoding/json"
	"fmt"
	"lewisdukelow.com/cbf-journal/dao"
	"lewisdukelow.com/cbf-journal/domain"
	"lewisdukelow.com/cbf-journal/utils"
	"net/http"
)

type CreateEntryReq struct {
	Content string `json:"content"`
}

func CreateEntryHandler(w http.ResponseWriter, r *http.Request) error {
	req := CreateEntryReq{}
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		return fmt.Errorf("failed to decode request body: %w", err)
	}

	userID := utils.GetUserID(r.Context())

	err = dao.CreateEntry(r.Context(), &domain.Entry{
		UserID:  userID,
		Content: req.Content,
	})
	if err != nil {
		return fmt.Errorf("failed to create entry: %w", err)
	}

	w.WriteHeader(http.StatusOK)
	return nil
}
