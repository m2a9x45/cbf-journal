package utils

import (
	"context"
	"lewisdukelow.com/cbf-journal/middleware"
)

func GetUserID(ctx context.Context) int {
	userID, ok := ctx.Value(middleware.UserIDKey).(float64)
	if !ok {
		panic("User ID not found in context")
	}
	return int(userID)
}
