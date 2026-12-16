package httpx

import (
	"context"
	"time"

	"swippay/server/internal/store"
)

type contextKey int

const (
	sessionKey contextKey = iota
	apiKeyKey
	deviceKey
)

type sessionState struct {
	ID                string
	MerchantID        string
	MemberID          string
	Role              string
	Email             string
	CSRF              string
	MerchantCreatedAt time.Time
}

type deviceState struct {
	ID            string
	MerchantID    string
	ConfigVersion int
}

func withSession(ctx context.Context, session sessionState) context.Context {
	return context.WithValue(ctx, sessionKey, session)
}

func sessionFrom(ctx context.Context) (sessionState, bool) {
	session, ok := ctx.Value(sessionKey).(sessionState)
	return session, ok
}

func withAPIKey(ctx context.Context, key store.APIKeyAuth) context.Context {
	return context.WithValue(ctx, apiKeyKey, key)
}

func apiKeyFrom(ctx context.Context) (store.APIKeyAuth, bool) {
	key, ok := ctx.Value(apiKeyKey).(store.APIKeyAuth)
	return key, ok
}

func withDevice(ctx context.Context, device deviceState) context.Context {
	return context.WithValue(ctx, deviceKey, device)
}

func deviceFrom(ctx context.Context) (deviceState, bool) {
	device, ok := ctx.Value(deviceKey).(deviceState)
	return device, ok
}
