package auth

import (
	"encoding/json"
	"fmt"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"lewisdukelow.com/cbf-journal/dao"
	"lewisdukelow.com/cbf-journal/domain"
	"lewisdukelow.com/cbf-journal/utils"
	"net/http"
	"os"
	"strings"
	"time"
)

type LoginUserReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginUserResp struct {
	Token string `json:"token"`
}

func LoginUserHandler(w http.ResponseWriter, r *http.Request) error {
	req := LoginUserReq{}
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		return utils.WrapHTTPError(http.StatusBadRequest, "failed to decode request body", err)
	}

	req.Username = strings.TrimSpace(req.Username)
	req.Password = strings.TrimSpace(req.Password)
	if req.Username == "" || req.Password == "" {
		return utils.NewHTTPError(http.StatusBadRequest, "username and password are required")
	}

	existingUser, err := dao.ReadUserByUsername(r.Context(), req.Username)
	if err != nil {
		return fmt.Errorf("failed to read existing user: %w", err)
	}

	if existingUser == nil {
		return utils.NewHTTPError(http.StatusUnauthorized, "invalid username or password")
	}

	if err = bcrypt.CompareHashAndPassword([]byte(existingUser.Password), []byte(req.Password)); err != nil {
		return utils.NewHTTPError(http.StatusUnauthorized, "invalid username or password")
	}

	token, err := getJWT(existingUser.ID)
	if err != nil {
		return fmt.Errorf("failed to generate JWT: %w", err)
	}

	rsp, err := json.Marshal(LoginUserResp{
		Token: token,
	})
	if err != nil {
		return fmt.Errorf("failed to marshal response: %w", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(rsp)
	return nil
}

func RegisterUserHandler(w http.ResponseWriter, r *http.Request) error {
	req := LoginUserReq{}
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		return utils.WrapHTTPError(http.StatusBadRequest, "failed to decode request body", err)
	}

	req.Username = strings.TrimSpace(req.Username)
	req.Password = strings.TrimSpace(req.Password)
	if req.Username == "" || req.Password == "" {
		return utils.NewHTTPError(http.StatusBadRequest, "username and password are required")
	}

	existingUser, err := dao.ReadUserByUsername(r.Context(), req.Username)
	if err != nil {
		return fmt.Errorf("failed to read existing user: %w", err)
	}
	if existingUser != nil {
		return utils.NewHTTPError(http.StatusConflict, "user already exists")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	err = dao.CreateUser(r.Context(), &domain.User{
		Username: req.Username,
		Password: string(hashedPassword),
	})
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	user, err := dao.ReadUserByUsername(r.Context(), req.Username)
	if err != nil {
		return fmt.Errorf("failed to read user: %w", err)
	}

	token, err := getJWT(user.ID)
	if err != nil {
		return fmt.Errorf("failed to generate JWT: %w", err)
	}

	rsp, err := json.Marshal(LoginUserResp{
		Token: token,
	})
	if err != nil {
		return fmt.Errorf("failed to marshal response: %w", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(rsp)
	return nil
}

type MeResp struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
}

func MeHandler(w http.ResponseWriter, r *http.Request) error {
	userID := utils.GetUserID(r.Context())
	user, err := dao.ReadUserByID(r.Context(), int64(userID))
	if err != nil {
		return fmt.Errorf("failed to read user: %w", err)
	}
	if user == nil {
		return utils.NewHTTPError(http.StatusNotFound, "user not found")
	}

	rsp, err := json.Marshal(MeResp{
		ID:        user.ID,
		Username:  user.Username,
		CreatedAt: user.CreatedAt,
	})
	if err != nil {
		return fmt.Errorf("failed to marshal response: %w", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(rsp)
	return nil
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) error {
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func getJWT(userID int64) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(time.Hour * 24 * 30).Unix(),
	})

	tokenString, err := token.SignedString([]byte(os.Getenv("JWT_SECRET_KEY")))
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return tokenString, nil
}
