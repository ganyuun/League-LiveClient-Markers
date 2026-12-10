package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"

	_ "modernc.org/sqlite"
)

type FileService struct {
	app *application.App
}

func NewFileService() *FileService {
	return &FileService{}
}

func (g *FileService) GetFavorites(folder string) []string {
	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?_pragma=foreign_keys(1)", DBPATH))

	if err != nil {
		application.Get().Dialog.Error().SetTitle("Error").SetMessage("Failed to open database: " + err.Error()).Show()
		application.Get().Logger.Error("GetFavorites: Failed to open database", "error", err.Error())
		return []string{}
	}

	favorites := []string{}

	switch folder {
	case "vods":
		rows, err := db.Query("SELECT Filename FROM favorites")

		if err != nil {
			application.Get().Dialog.Error().SetTitle("Error").SetMessage("Failed to query database: " + err.Error()).Show()
			application.Get().Logger.Error("GetFavorites: Failed to query database", "error", err.Error())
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
			application.Get().Logger.Error("GetFavorites: Encountered error while querying for favorites", "error", err.Error())
		}
	case "clips":
		rows, err := db.Query("SELECT Filename FROM favoriteClips")

		if err != nil {
			application.Get().Dialog.Error().SetTitle("Error").SetMessage("Failed to query database: " + err.Error()).Show()
			application.Get().Logger.Error("GetFavorites: Failed to query database", "error", err.Error())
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
			application.Get().Logger.Error("GetFavorites: Encountered error while querying for favorites", "error", err.Error())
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
		application.Get().Logger.Error("UpdateFavorites: Failed to open database", "error", err.Error())
		return []string{}
	}

	switch folder {
	case "vods":
		if favorites := g.GetFavorites("vods"); slices.Contains(favorites, filename) {
			db.Exec("DELETE FROM favorites WHERE Filename = (?)", filename)
			application.Get().Logger.Info("UpdateFavorites: Deleted VOD from favorites", "file", filename)
		} else {
			db.Exec("INSERT INTO favorites VALUES (?)", filename)
			application.Get().Logger.Info("UpdateFavorites: Added VOD to favorites", "file", filename)
		}

		favorites = g.GetFavorites("vods")
	case "clips":
		if favorites := g.GetFavorites("clips"); slices.Contains(favorites, filename) {
			db.Exec("DELETE FROM favoriteClips WHERE Filename = (?)", filename)
			application.Get().Logger.Info("UpdateFavorites: Deleted clip from favorites", "file", filename)
		} else {
			db.Exec("INSERT INTO favoriteClips VALUES (?)", filename)
			application.Get().Logger.Info("UpdateFavorites: Added clip to favorites", "file", filename)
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
		application.Get().Logger.Error("TrashFile: Failed to open database", "error", err.Error())
	}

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

		application.Get().Logger.Error("TrashFile: Invalid table name", "table", table)

		return errors.New("Invalid table name")
	}

	if err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to update " + filename + " status to trash in database: " + err.Error()).
			Show()

		application.Get().Logger.Error("TrashFile: Failed to update file's status to trash in database", "filename", filename, "err", err.Error())
		return err
	}

	if err = tx.Commit(); err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to commit transaction to delete " + filename + "from database: " + err.Error()).
			Show()

		application.Get().Logger.Error("TrashFile: Failed to commit transaction to database", "filename", filename, "err", err.Error())
		return err
	}

	application.Get().Event.Emit("FileTrash")
	application.Get().Logger.Info("TrashFile: Successfully sent file to trash", "file", filename)

	return nil
}

func (g *FileService) RestoreFile(table string, filename string) error {
	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?_pragma=foreign_keys(1)", DBPATH))

	if err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to open database: " + err.Error()).
			Show()
		application.Get().Logger.Error("RestoreFile: Failed to open database", "error", err.Error())
	}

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

		application.Get().Logger.Error("RestoreFile: Invalid table name", "table", table)

		return errors.New("Invalid table name")
	}

	if err = tx.Commit(); err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to commit transaction to restore " + filename + " from the trash: " + err.Error()).
			Show()

		application.Get().Logger.Error("RestoreFile: Failed to commit transaction to database", "filename", filename, "err", err.Error())
		return err
	}

	application.Get().Event.Emit("FileRestore")
	application.Get().Logger.Info("RestoreFile: Successfully restored file from trash", "file", filename)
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

		application.Get().Logger.Error("DeleteFile: Failed to open database", "error", err.Error())
		return err
	}

	tx, err := db.BeginTx(context.Background(), &sql.TxOptions{Isolation: sql.LevelReadCommitted})

	defer tx.Rollback()

	if err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to begin transaction: " + err.Error()).
			Show()

		application.Get().Logger.Error("DeleteFile: Failed to begin transaction", "filename", filename, "error", err.Error())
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

			application.Get().Logger.Error("DeleteFile: Failed to delete file from the database", "filename", filename, "error", err.Error())
			return err
		}

		err = os.Remove(path)

		if err != nil {
			application.Get().Dialog.Error().
				SetTitle("Error").
				SetMessage("Failed to delete " + filename + ": " + err.Error()).
				Show()

			application.Get().Logger.Error("DeleteFile: Failed to delete file", "filename", filename, "error", err.Error())
			return err
		}
	case "clips": // delete clip's database entry & thumbnail
		_, err := tx.Exec("DELETE FROM clips WHERE Filename = (?)", filename)

		if err != nil {
			application.Get().Dialog.Error().
				SetTitle("Error").
				SetMessage("Failed to delete " + filename + " from database: " + err.Error()).
				Show()

			application.Get().Logger.Error("DeleteFile: Failed to delete file from the database", "filename", filename, "error", err.Error())
			return err
		}

		thumbnailPath := fmt.Sprintf("%s%s", THUMBPATH, strings.Replace(filename, "mp4", "webp", 1))
		err = os.Remove(thumbnailPath)

		if err != nil {
			application.Get().Dialog.Error().
				SetTitle("Error").
				SetMessage("Failed to delete thumbnail " + thumbnailPath + ": " + err.Error()).
				Show()

			application.Get().Logger.Error("DeleteFile: Failed to delete thumbnail", "filename", thumbnailPath, "err", err.Error())
		}
	}

	err = os.Remove(path)

	if err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to delete " + filename + ": " + err.Error()).
			Show()

		application.Get().Logger.Error("DeleteFile: Failed to delete file", "filename", filename, "err", err.Error())
		return err
	}

	if err = tx.Commit(); err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to commit transaction to delete " + filename + "from database: " + err.Error()).
			Show()

		application.Get().Logger.Error("DeleteFile: Failed to commit transaction to delete file from database", "filename", filename, "err", err.Error())
		return err
	}

	application.Get().Event.Emit("FileDelete")
	application.Get().Logger.Info("DeleteFile: Deleted file successfully", "filename", filename)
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
		application.Get().Logger.Error("RenameFile: Failed to open database", "error", err.Error())

		return err
	}

	switch folder {
	case "clips":
		db.Exec("UPDATE clips SET Alias = (?) WHERE Filename = (?)", newAlias, filename)
	}

	application.Get().Event.Emit("FileRename")

	application.Get().Logger.Info("RenameFile: Successfully renamed file", "filename", filename, "newAlias", newAlias)
	return nil
}
