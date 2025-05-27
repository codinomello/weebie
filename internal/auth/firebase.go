package auth

import (
	"context"
	"fmt"
	"os"
	"strings"

	firebase "firebase.google.com/go/v4"
	firebaseauth "firebase.google.com/go/v4/auth"
	"google.golang.org/api/option"
)

type Firebase struct {
	client *firebaseauth.Client
}

func NewFirebase(ctx context.Context, credentialsPath string) (*Firebase, error) {
	credentialsPath = strings.TrimSpace(credentialsPath)

	if credentialsPath == "" {
		return nil, fmt.Errorf("firebase credentials path is not configured")
	}

	info, err := os.Stat(credentialsPath)
	if err != nil {
		return nil, fmt.Errorf("failed to access Firebase credentials: %w", err)
	}

	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("Firebase credentials path is not a regular file")
	}

	app, err := firebase.NewApp(
		ctx,
		nil,
		option.WithCredentialsFile(credentialsPath),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize Firebase app: %w", err)
	}

	client, err := app.Auth(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize Firebase Auth client: %w", err)
	}

	return &Firebase{
		client: client,
	}, nil
}

func (f *Firebase) VerifyToken(ctx context.Context, idToken string) (*firebaseauth.Token, error) {
	if f == nil || f.client == nil {
		return nil, fmt.Errorf("Firebase Auth client is not initialized")
	}

	idToken = strings.TrimSpace(idToken)
	if idToken == "" {
		return nil, fmt.Errorf("ID token cannot be empty")
	}

	token, err := f.client.VerifyIDToken(ctx, idToken)
	if err != nil {
		return nil, fmt.Errorf("failed to verify Firebase ID token: %w", err)
	}

	return token, nil
}

func (f *Firebase) VerifyUID(
	ctx context.Context,
	idToken string,
) (string, error) {
	token, err := f.VerifyToken(ctx, idToken)
	if err != nil {
		return "", err
	}

	return token.UID, nil
}

func (f *Firebase) CustomToken(ctx context.Context, uid string) (string, error) {
	if f == nil || f.client == nil {
		return "", fmt.Errorf("Firebase Auth client is not initialized")
	}

	uid = strings.TrimSpace(uid)
	if uid == "" {
		return "", fmt.Errorf("user ID cannot be empty")
	}

	token, err := f.client.CustomToken(ctx, uid)
	if err != nil {
		return "", fmt.Errorf("failed to generate Firebase custom token: %w", err)
	}

	return token, nil
}

func (f *Firebase) RevokeRefreshTokens(ctx context.Context, uid string) error {
	if f == nil || f.client == nil {
		return fmt.Errorf("Firebase Auth client is not initialized")
	}

	uid = strings.TrimSpace(uid)
	if uid == "" {
		return fmt.Errorf("user ID cannot be empty")
	}

	if err := f.client.RevokeRefreshTokens(ctx, uid); err != nil {
		return fmt.Errorf("failed to revoke Firebase refresh tokens: %w", err)
	}

	return nil
}
