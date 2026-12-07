package feature_test

import (
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/auth/social"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/jobs"
	"app/models"
	"app/tests"
)

func TestTheBackupPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Backups/Index").AssertProp("driveEmail", nil)
}

func TestAddingAndRemovingAPath(t *testing.T) {
	client := tests.New(t)
	dir := t.TempDir()

	client.Post("/sources", url.Values{"path": {dir}}).AssertRedirect("/")
	client.AssertDatabaseHas("backup_sources", db.Values{"path": dir})

	source, err := model.Query[models.BackupSource]().WhereEq("path", dir).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.Delete("/sources/"+strconv.FormatInt(source.ID, 10)).AssertRedirect("/")
	client.AssertDatabaseMissing("backup_sources", db.Values{"path": dir})
}

func TestPathsMustExistAndBeAbsolute(t *testing.T) {
	client := tests.New(t)

	client.Post("/sources", url.Values{"path": {"relative/dir"}}).AssertInvalid("path")
	client.Post("/sources", url.Values{"path": {"/does/not/exist"}}).AssertInvalid("path")
}

func TestStartingABackupQueuesIt(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)

	client.Post("/backups", nil).AssertRedirect("/")

	queued.AssertPushedTimes[jobs.RunBackup](1)
	client.AssertDatabaseHas("backups", db.Values{"status": models.BackupPending})
}

func TestABackupUploadsAnArchiveToDrive(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &models.BackupSource{Path: dir}); err != nil {
		t.Fatal(err)
	}
	token := social.Token{Access: "access", Refresh: "refresh", ExpiresAt: time.Now().Add(time.Hour)}
	if err := model.Create(ctx, &models.DriveAccount{Email: "me@example.com", Token: new(crypt.NewEncrypted(token))}); err != nil {
		t.Fatal(err)
	}

	google := httpclienttest.New(client).
		Respond("upload.test/session", httpclienttest.JSON(map[string]string{"id": "file-123"})).
		Respond("googleapis.com/upload/drive/v3/files*", httpclienttest.Status(200).WithHeader("Location", "https://upload.test/session")).
		Respond("googleapis.com/drive/v3/files*", httpclienttest.JSON(map[string]any{"files": []map[string]string{{"id": "folder-1"}}}))

	client.Post("/backups", nil).AssertRedirect("/")

	google.AssertSentCount(3)
	client.AssertDatabaseHas("backups", db.Values{"status": models.BackupCompleted, "drive_file_id": "file-123"})
}
