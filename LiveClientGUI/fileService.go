package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"

	_ "modernc.org/sqlite"
)

type FileService struct{}

func NewFileService() *FileService {
	return &FileService{}
}

func (g *FileService) GetFavorites(folder string) []string {
	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?_pragma=foreign_keys(1)", DBPATH))

	if err != nil {
		application.Get().Dialog.Error().SetTitle("Error").SetMessage("Failed to open database: " + err.Error()).Show()
		slog.Error("Failed to open database", "error", err.Error())
		return []string{}
	}

	defer db.Close()

	favorites := []string{}

	switch folder {
	case "vods":
		rows, err := db.Query("SELECT Filename FROM favorites")

		if err != nil {
			application.Get().Dialog.Error().SetTitle("Error").SetMessage("Failed to query database: " + err.Error()).Show()
			slog.Error("Failed to query database", "error", err.Error())
			return []string{}
		}

		defer rows.Close()

		for rows.Next() {
			var filename string

			if err := rows.Scan(&filename); err != nil {
				break
			}

			favorites = append(favorites, filename)
		}

		if err := rows.Err(); err != nil {
			slog.Error("Encountered error while querying for favorites", "error", err.Error())
		}
	case "clips":
		rows, err := db.Query("SELECT Filename FROM favoriteClips")

		if err != nil {
			application.Get().Dialog.Error().SetTitle("Error").SetMessage("Failed to query database: " + err.Error()).Show()
			slog.Error("Failed to query database", "error", err.Error())
			return []string{}
		}

		defer rows.Close()

		for rows.Next() {
			var filename string

			if err := rows.Scan(&filename); err != nil {
				break
			}

			favorites = append(favorites, filename)
		}

		if err := rows.Err(); err != nil {
			slog.Error("Encountered error while querying for favorites", "error", err.Error())
		}
	}

	return favorites
}

func (g *FileService) UpdateFavorites(folder string, filename string) (updatedFavorites []string) {
	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?_pragma=foreign_keys(1)", DBPATH))
	favorites := []string{}

	if err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to open database: " + err.Error()).
			Show()
		slog.Error("Failed to open database", "error", err.Error())
		return []string{}
	}

	switch folder {
	case "vods":
		if favorites := g.GetFavorites("vods"); slices.Contains(favorites, filename) {
			db.Exec("DELETE FROM favorites WHERE Filename = (?)", filename)
			slog.Info("Deleted VOD from favorites", "file", filename)
		} else {
			db.Exec("INSERT INTO favorites VALUES (?)", filename)
			slog.Info("Added VOD to favorites", "file", filename)
		}

		favorites = g.GetFavorites("vods")
	case "clips":
		if favorites := g.GetFavorites("clips"); slices.Contains(favorites, filename) {
			db.Exec("DELETE FROM favoriteClips WHERE Filename = (?)", filename)
			slog.Info("Deleted clip from favorites", "file", filename)
		} else {
			db.Exec("INSERT INTO favoriteClips VALUES (?)", filename)
			slog.Info("Added clip to favorites", "file", filename)
		}

		favorites = g.GetFavorites("clips")
	}

	application.Get().Event.Emit("FileFavorite")
	return favorites
}

// prepares file to be deleted
func (g *FileService) TrashFile(table string, filename string) error {
	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?_pragma=foreign_keys(1)", DBPATH))

	if err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to open database: " + err.Error()).
			Show()
		slog.Error("Failed to open database", "error", err.Error())
	}

	defer db.Close()

	tx, err := db.BeginTx(context.Background(), &sql.TxOptions{Isolation: sql.LevelReadCommitted})

	defer tx.Rollback()

	switch table {
	case "videos":
		_, err = tx.Exec("UPDATE videos SET Status = (?) WHERE Filename = (?)", "Trash", filename)
	case "clips":
		_, err = tx.Exec("UPDATE clips SET Status = (?) WHERE Filename = (?)", "Trash", filename)
	default:
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Invalid table name: " + table).
			Show()

		slog.Error("Invalid table name", "table", table)

		return errors.New("Invalid table name")
	}

	if err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to update " + filename + " status to trash in database: " + err.Error()).
			Show()

		slog.Error("Failed to update file's status to trash in database", "filename", filename, "err", err.Error())
		return err
	}

	if err = tx.Commit(); err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to commit transaction to delete " + filename + "from database: " + err.Error()).
			Show()

		slog.Error("Failed to commit transaction to database", "filename", filename, "err", err.Error())
		return err
	}

	application.Get().Event.Emit("FileTrash")
	slog.Info("Successfully sent file to trash", "file", filename)

	return nil
}

func (g *FileService) RestoreFile(table string, filename string) error {
	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?_pragma=foreign_keys(1)", DBPATH))

	if err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to open database: " + err.Error()).
			Show()
		slog.Error("Failed to open database", "error", err.Error())
	}

	defer db.Close()

	tx, err := db.BeginTx(context.Background(), &sql.TxOptions{Isolation: sql.LevelReadCommitted})

	defer tx.Rollback()

	switch table {
	case "videos":
		_, err = tx.Exec("UPDATE videos SET Status = (?) WHERE Filename = (?)", "Active", filename)
	case "clips":
		_, err = tx.Exec("UPDATE clips SET Status = (?) WHERE Filename = (?)", "Active", filename)
	default:
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Invalid table name: " + table).
			Show()

		slog.Error("Invalid table name", "table", table)

		return errors.New("Invalid table name")
	}

	if err = tx.Commit(); err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to commit transaction to restore " + filename + " from the trash: " + err.Error()).
			Show()

		slog.Error("Failed to commit transaction to database", "filename", filename, "err", err.Error())
		return err
	}

	application.Get().Event.Emit("FileRestore")
	slog.Info("Successfully restored file from trash", "file", filename)
	return nil
}

// deletes file permanently
func (g *FileService) DeleteFile(folder string, filename string) error {
	path := fmt.Sprintf("%s/%s/%s", ROOT, folder, filename)
	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?_pragma=foreign_keys(1)", DBPATH))

	if err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to open database: " + err.Error()).
			Show()

		slog.Error("Failed to open database", "error", err.Error())
		return err
	}

	defer db.Close()

	tx, err := db.BeginTx(context.Background(), &sql.TxOptions{Isolation: sql.LevelReadCommitted})

	defer tx.Rollback()

	if err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to begin transaction: " + err.Error()).
			Show()

		slog.Error("Failed to begin transaction", "filename", filename, "error", err.Error())
		tx.Rollback()
		return err
	}

	switch folder {
	case "vods":
		_, err = tx.Exec("DELETE FROM videos WHERE Filename = (?)", filename)

		if err != nil {
			application.Get().Dialog.Error().
				SetTitle("Error").
				SetMessage("Failed to delete " + filename + " from database: " + err.Error()).
				Show()

			slog.Error("Failed to delete file from the database", "filename", filename, "error", err.Error())
			return err
		}
	case "clips": // delete clip's database entry & thumbnail
		_, err := tx.Exec("DELETE FROM clips WHERE Filename = (?)", filename)

		if err != nil {
			application.Get().Dialog.Error().
				SetTitle("Error").
				SetMessage("Failed to delete " + filename + " from database: " + err.Error()).
				Show()

			slog.Error("Failed to delete file from the database", "filename", filename, "error", err.Error())
			return err
		}

		thumbnailPath := fmt.Sprintf("%s%s", THUMBPATH, strings.Replace(filename, "mp4", "webp", 1))
		err = os.Remove(thumbnailPath)

		if err != nil {
			application.Get().Dialog.Error().
				SetTitle("Error").
				SetMessage("Failed to delete thumbnail " + thumbnailPath + ": " + err.Error()).
				Show()

			slog.Error("Failed to delete thumbnail", "filename", thumbnailPath, "err", err.Error())
		}
	}

	err = os.Remove(path)

	if err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to delete " + filename + ": " + err.Error()).
			Show()

		slog.Error("Failed to delete file", "filename", filename, "err", err.Error())
		return err
	}

	if err = tx.Commit(); err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to commit transaction to delete " + filename + "from database: " + err.Error()).
			Show()

		slog.Error("Failed to commit transaction to delete file from database", "filename", filename, "err", err.Error())
		return err
	}

	application.Get().Event.Emit("FileDelete")
	slog.Info("Deleted file successfully", "filename", filename)
	return nil
}

func (g *FileService) RevealFile(folder string, filename string) {
	relPath := fmt.Sprintf("%s/%s/%s", ROOT, folder, filename)
	application.Get().Env.OpenFileManager(relPath, true)
}

func (g *FileService) RenameFile(folder string, filename string, newAlias string) error {
	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?_pragma=foreign_keys(1)", DBPATH))

	if err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to open database: " + err.Error()).
			Show()
		slog.Error("Failed to open database", "error", err.Error())

		return err
	}

	defer db.Close()

	switch folder {
	case "clips":
		db.Exec("UPDATE clips SET Alias = (?) WHERE Filename = (?)", newAlias, filename)
	}

	application.Get().Event.Emit("FileRename")

	slog.Info("Successfully renamed file", "filename", filename, "newAlias", newAlias)
	return nil
}

type recording struct {
	filename string
	size     float64
}

// returns size of folder in GB
func folderSize(path string) (sizeGB float64, err error) {
	dirFiles, err := os.ReadDir(path)
	slices.Reverse(dirFiles) // newest to oldest -> oldest to newest

	files := []recording{}

	if err != nil {
		slog.Debug("Failed to access VODs directory", "error", err.Error())
		return 0, err
	}

	size := 0.0

	if len(dirFiles) > 0 {
		for _, file := range dirFiles {
			if !file.IsDir() {
				info, err := file.Info()

				if err != nil {
					slog.Warn("Failed to get file info", "file", file.Name(), "error", err.Error())
					continue
				}

				files = append(files,
					recording{
						filename: file.Name(),
						size:     float64(info.Size()) / (1 << 30),
					})

				size += float64(info.Size()) / (1 << 30)
			}
		}
	}

	return size, nil
}

func AutoDelete() error {
	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?_pragma=foreign_keys(1)", DBPATH))

	if err != nil {
		slog.Error("Failed to open database", "error", err.Error())
		return err
	}

	defer db.Close()

	settings, err := NewSettingsService().ReadSettings()

	if err != nil {
		slog.Error("Failed to read settings", "error", err.Error())
		return err
	}

	sizeLimit := settings["vodFolderSizeLimit"].(float64)
	size, err := folderSize(VODPATH)

	if err != nil {
		slog.Error("Failed to get VOD folder size", "error", err.Error())
		return err
	}

	slog.Info("VODs folder size",
		"size", fmt.Sprintf("%.2f GB", size),
		"limit", fmt.Sprintf("%.2f GB", sizeLimit),
	)

	// delete expired vods first
	// if size is still greater than the limit, set older VODs to be deleted in a week
	if size >= sizeLimit {
		rows, err := db.Query(`
			SELECT Filename
			FROM videos
			WHERE Status = (?) AND Expires <= date('now')
		`, "Trash")

		if err != nil {
			slog.Error("Failed to query videos table", "error", err.Error())
			return err
		}

		defer rows.Close()

		vodTx, err := db.BeginTx(context.Background(), &sql.TxOptions{Isolation: sql.LevelReadCommitted})

		if err != nil {
			slog.Error("Failed to begin VOD transaction", "error", err.Error())
			return err
		}

		defer vodTx.Rollback()

		expiredVods := []string{}

		for rows.Next() {
			var filename string

			err = rows.Scan(&filename)

			if err != nil {
				slog.Error("Encountered error while scanning", "error", err.Error())
				return err
			}

			expiredVods = append(expiredVods, filename)
		}

		if rows.Err() != nil {
			slog.Error("Encountered error iterating through expired VOD rows", "error", err.Error())
			return err
		}

		for _, vod := range expiredVods {
			path := fmt.Sprintf("%s%s", VODPATH, vod)
			err = os.Remove(path)

			if err != nil {
				slog.Error("Failed to delete VOD", "error", err.Error())
				continue
			}

			vodTx.Exec("DELETE FROM videos WHERE Filename = (?)", vod)
		}

		size, err = folderSize(VODPATH)

		if err != nil {
			slog.Error("Failed to get VOD folder size", "error", err.Error())
			return err
		}

		// if vod folder still exceeds limit after deleting expired vods, send old unfavorited vods to the trash
		rows, err = db.Query(
			`SELECT Filename 
			FROM 'videos' 
			WHERE Filename NOT IN (SELECT Filename FROM 'favorites') 
			ORDER BY Filename ASC;`,
		)

		if err != nil {
			slog.Error("Failed to query for VODs", "error", err.Error())
			return err
		}

		vods := []string{}

		for rows.Next() {
			var filename string

			err := rows.Scan(&filename)

			if err != nil {
				slog.Error("Failed to scan query", "error", err.Error())
				return err
			}

			vods = append(vods, filename)
		}

		if err := rows.Err(); err != nil {
			slog.Error("Encountered an error after scanning VOD rows", "error", err.Error())
			return err
		}

		if size >= sizeLimit {
			anticipatedSize := size

			for _, vod := range vods {
				path := fmt.Sprintf("%s%s", VODPATH, vod)
				info, err := os.Stat(path)

				if err != nil {
					slog.Error("Failed to find VOD information", "error", err.Error())
					return err
				}

				fileSize := float64(info.Size()) / (1 << 30)

				slog.Debug("File size", "vod", vod, "size", fmt.Sprintf("%.3f GB", fileSize))

				anticipatedSize -= fileSize

				vodTx.Exec(
					`UPDATE videos
					SET Status = (?)
					WHERE Filename = (?)`,
					"Expires", vod,
				)

				slog.Debug(
					"Added VOD as a candidate for deletion",
					"file", vod,
					"folderSizePostDeletion", fmt.Sprintf("%.3f GB", anticipatedSize),
				)

				if anticipatedSize <= sizeLimit {
					slog.Info(
						"Finished adding VODs as candidates for deletion in 7 days",
						"folderSizePostDeletion", fmt.Sprintf("%.3f GB", anticipatedSize),
					)

					break
				}
			}
		}

		if err := vodTx.Commit(); err != nil {
			slog.Error(
				"Failed to commit VOD transaction",
				"error", err.Error(),
			)

			return err
		}
	}

	// automatically clean up clips and their thumbnails
	// no max folder size for clips folder, so "active" clips aren't automatically put in the trash to save space
	rows, err := db.Query(`
		SELECT Filename, Thumbnail 
		FROM clips
		WHERE Status = (?) AND Expires <= date('now')
	`, "Trash")

	if err != nil {
		slog.Error(
			"Failed to query clips table",
			"error", err.Error(),
		)

		return err
	}

	defer rows.Close()

	clips := []map[string]string{}

	for rows.Next() {
		var filename, thumbnail string

		err := rows.Scan(&filename, thumbnail)

		if err != nil {
			slog.Error(
				"Encountered error while scanning",
				"error", err.Error(),
			)

			return err
		}

		clips = append(clips, map[string]string{
			"filename":  filename,
			"path":      fmt.Sprintf("%s%s", VODPATH, filename),
			"thumbnail": fmt.Sprintf("%s%s", THUMBPATH, thumbnail),
		})
	}

	if err := rows.Err(); err != nil {
		slog.Error(
			"Encountered error iterating through expired VOD rows",
			"error", err.Error(),
		)

		return err
	}

	clipTx, err := db.BeginTx(context.Background(), &sql.TxOptions{Isolation: sql.LevelReadCommitted})

	if err != nil {
		slog.Error(
			"Failed to begin clips transaction",
			"error", err.Error(),
		)

		return err
	}

	defer clipTx.Rollback()

	for _, clip := range clips {
		err := os.Remove(clip["path"])

		if err != nil {
			slog.Warn(
				"Failed to delete clip",
				"filename", clip["filename"],
				"error", err.Error(),
			)

			continue
		}

		os.Remove(clip["thumbnail"])

		clipTx.Exec("DELETE FROM clips WHERE Filename = (?)", clip["filename"])
	}

	if err := clipTx.Commit(); err != nil {
		slog.Error(
			"Failed to commit clips transaction",
			"error", err.Error(),
		)

		return err
	}

	return nil
}
