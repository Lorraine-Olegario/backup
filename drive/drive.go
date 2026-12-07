package drive

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"time"

	"go.laravel.com/auth/social"
	"go.laravel.com/date"
	"go.laravel.com/httpclient"
)

const (
	Scope       = "https://www.googleapis.com/auth/drive.file"
	folderMime  = "application/vnd.google-apps.folder"
	filesURL    = "https://www.googleapis.com/drive/v3/files"
	uploadURL   = "https://www.googleapis.com/upload/drive/v3/files?uploadType=resumable"
	tokenURL    = "https://oauth2.googleapis.com/token"
	uploadLimit = 6 * time.Hour
)

type Client struct {
	clientID     string
	clientSecret string
}

func NewClient(clientID, clientSecret string) *Client {
	return &Client{clientID: clientID, clientSecret: clientSecret}
}

// Fresh returns token, refreshed with Google when it expires within a minute.
func (c *Client) Fresh(ctx context.Context, token social.Token) (social.Token, bool, error) {
	if token.ExpiresAt.IsZero() || date.Now(ctx).Add(time.Minute).Before(token.ExpiresAt) {
		return token, false, nil
	}
	if token.Refresh == "" {
		return token, false, errors.New("drive: the access token expired and there is no refresh token; reconnect Google Drive")
	}

	type refreshed struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	res, err := httpclient.EnsureSuccessful().
		Form(url.Values{
			"grant_type":    {"refresh_token"},
			"refresh_token": {token.Refresh},
			"client_id":     {c.clientID},
			"client_secret": {c.clientSecret},
		}).
		Post(ctx, tokenURL)
	if err != nil {
		return token, false, fmt.Errorf("drive: refreshing token: %w", err)
	}
	body, err := res.JSON[refreshed]()
	if err != nil {
		return token, false, err
	}

	token.Access = body.AccessToken
	token.ExpiresAt = date.Now(ctx).Add(time.Duration(body.ExpiresIn) * time.Second)

	return token, true, nil
}

// Folder finds the folder this app created with name, creating it when missing.
func (c *Client) Folder(ctx context.Context, token social.Token, name string) (string, error) {
	type file struct {
		ID string `json:"id"`
	}
	type list struct {
		Files []file `json:"files"`
	}

	query := fmt.Sprintf("name = '%s' and mimeType = '%s' and trashed = false", name, folderMime)
	found, err := httpclient.Token(token.Access).
		QueryParam("q", query).
		QueryParam("fields", "files(id)").
		GetJSON[list](ctx, filesURL)
	if err != nil {
		return "", fmt.Errorf("drive: finding folder: %w", err)
	}
	if len(found.Files) > 0 {
		return found.Files[0].ID, nil
	}

	created, err := httpclient.Token(token.Access).
		JSON(map[string]any{"name": name, "mimeType": folderMime}).
		PostJSON[file](ctx, filesURL)
	if err != nil {
		return "", fmt.Errorf("drive: creating folder: %w", err)
	}

	return created.ID, nil
}

// Upload streams the file at path into folderID with a resumable upload and returns the new file's ID.
func (c *Client) Upload(ctx context.Context, token social.Token, folderID, path, name string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}

	session, err := httpclient.Token(token.Access).
		EnsureSuccessful().
		Header("X-Upload-Content-Type", "application/gzip").
		Header("X-Upload-Content-Length", strconv.FormatInt(info.Size(), 10)).
		JSON(map[string]any{"name": name, "parents": []string{folderID}}).
		Post(ctx, uploadURL)
	if err != nil {
		return "", fmt.Errorf("drive: starting upload: %w", err)
	}
	location := session.Header.Get("Location")
	if location == "" {
		return "", errors.New("drive: Google returned no upload URL")
	}

	type uploaded struct {
		ID string `json:"id"`
	}
	res, err := httpclient.Token(token.Access).
		EnsureSuccessful().
		Timeout(uploadLimit).
		BodyFile(path, "application/gzip").
		Put(ctx, location)
	if err != nil {
		return "", fmt.Errorf("drive: uploading: %w", err)
	}
	file, err := res.JSON[uploaded]()
	if err != nil {
		return "", err
	}

	return file.ID, nil
}
