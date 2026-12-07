package actions

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

const driveFolder = "Backup"

func RunBackup(ctx context.Context, backup *models.Backup) error {
	if err := model.Update(ctx, backup, db.Values{"status": models.BackupRunning}); err != nil {
		return err
	}

	account, err := model.Query[models.DriveAccount]().Latest("id").First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return errors.New("connect a Google Drive account first")
	}
	if err != nil {
		return err
	}

	sources, err := model.Query[models.BackupSource]().OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	if len(sources) == 0 {
		return errors.New("add at least one path to back up")
	}

	name := "backup-" + date.Now(ctx).Format("2006-01-02_15-04-05") + ".tar.gz"
	archive := filepath.Join(os.TempDir(), name)
	defer os.Remove(archive)

	if err := writeArchive(ctx, archive, sources); err != nil {
		return err
	}
	info, err := os.Stat(archive)
	if err != nil {
		return err
	}

	fileID, err := upload(ctx, &account, archive, name)
	if err != nil {
		return err
	}

	return model.Update(ctx, backup, db.Values{
		"status":        models.BackupCompleted,
		"file_name":     name,
		"size":          info.Size(),
		"drive_file_id": fileID,
		"error":         nil,
		"finished_at":   date.Now(ctx),
	})
}

func FailBackup(ctx context.Context, backupID int64, cause error) error {
	_, err := db.Table("backups").WhereEq("id", backupID).Update(ctx, db.Values{
		"status":      models.BackupFailed,
		"error":       cause.Error(),
		"finished_at": date.Now(ctx),
	})

	return err
}

func upload(ctx context.Context, account *models.DriveAccount, archive, name string) (string, error) {
	client := services.From(ctx).Drive

	token, refreshed, err := client.Fresh(ctx, account.Token.Value)
	if err != nil {
		return "", err
	}
	if refreshed {
		if err := model.Update(ctx, account, db.Values{"token": token}); err != nil {
			return "", err
		}
	}

	folderID, err := client.Folder(ctx, token, driveFolder)
	if err != nil {
		return "", err
	}

	return client.Upload(ctx, token, folderID, archive, name)
}

func writeArchive(ctx context.Context, path string, sources []models.BackupSource) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	gz := gzip.NewWriter(file)
	tw := tar.NewWriter(gz)

	for _, source := range sources {
		if err := addSource(ctx, tw, source.Path); err != nil {
			return fmt.Errorf("archiving %s: %w", source.Path, err)
		}
	}

	if err := tw.Close(); err != nil {
		return err
	}
	if err := gz.Close(); err != nil {
		return err
	}

	return file.Close()
}

// addSource stores root under its own path without the leading slash, so restoring with "tar -xzf -C /" puts files back where they were...
func addSource(ctx context.Context, tw *tar.Writer, root string) error {
	return filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if err != nil {
			if path == root {
				return err
			}
			slog.WarnContext(ctx, "backup: skipping unreadable path", "path", path, "error", err)
			if entry != nil && entry.IsDir() {
				return fs.SkipDir
			}

			return nil
		}

		return addEntry(ctx, tw, path, entry)
	})
}

func addEntry(ctx context.Context, tw *tar.Writer, path string, entry fs.DirEntry) error {
	info, err := entry.Info()
	if err != nil {
		slog.WarnContext(ctx, "backup: skipping unreadable path", "path", path, "error", err)
		return nil
	}

	link := ""
	if info.Mode()&fs.ModeSymlink != 0 {
		if link, err = os.Readlink(path); err != nil {
			return nil
		}
	}
	if !info.Mode().IsRegular() && !info.IsDir() && link == "" {
		return nil
	}

	header, err := tar.FileInfoHeader(info, link)
	if err != nil {
		return err
	}
	header.Name = strings.TrimPrefix(filepath.ToSlash(path), "/")

	if !info.Mode().IsRegular() {
		return tw.WriteHeader(header)
	}

	file, err := os.Open(path)
	if err != nil {
		slog.WarnContext(ctx, "backup: skipping unreadable file", "path", path, "error", err)
		return nil
	}
	defer file.Close()

	if err := tw.WriteHeader(header); err != nil {
		return err
	}
	_, err = io.Copy(tw, file)

	return err
}
