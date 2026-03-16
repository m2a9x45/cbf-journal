package entry

import (
	"encoding/json"
	"fmt"
	"github.com/go-chi/chi/v5"
	"lewisdukelow.com/cbf-journal/dao"
	"lewisdukelow.com/cbf-journal/utils"
	"net/http"
	"strconv"
)

func GetEntryHandler(w http.ResponseWriter, r *http.Request) error {
	entryIDParam := chi.URLParam(r, "id")
	entryID, err := strconv.ParseInt(entryIDParam, 10, 64)
	if err != nil {
		return utils.NewHTTPError(http.StatusBadRequest, "invalid entry id")
	}

	userID := utils.GetUserID(r.Context())
	entry, err := dao.GetEntryByID(r.Context(), entryID, userID)
	if err != nil {
		return fmt.Errorf("failed to get entry: %w", err)
	}
	if entry == nil {
		return utils.NewHTTPError(http.StatusNotFound, "entry not found")
	}

	resp, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("failed to marshal response: %w", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(resp)
	return nil
}
