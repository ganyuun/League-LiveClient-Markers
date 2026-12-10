package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"

	"github.com/wailsapp/wails/v3/pkg/application"
	_ "modernc.org/sqlite"
)

type ClipService struct{}

func NewClipService() *ClipService {
	return &ClipService{}
}

type clipInfo struct {
	Filename  string
	Alias     string
	Duration  string
	Thumbnail string
	Expires   string
	Favorited bool
}

// check if every video in clips folder is in database
func CheckClips() error {
	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?_pragma=foreign_keys(1)&parseTime=true", DBPATH))

	if err != nil {
		application.Get().Logger.Error("ListClips: Error reading database", "path", DBPATH, "error", err.Error())
		application.Get().Dialog.Error().SetTitle("Error").SetMessage("Error reading database: " + err.Error()).Show()
		return err
	}

	clipDirEntries, err := os.ReadDir(CLIPPATH)

	if err != nil {
		application.Get().Dialog.Error().SetTitle("Error").SetMessage("Encountered error accessing clips folder: " + err.Error()).Show()
		application.Get().Logger.Error("checkClips: Error accessing clips folder", "path", CLIPPATH, "error", err.Error())
		return err
	}

	tx, err := db.BeginTx(context.Background(), &sql.TxOptions{Isolation: sql.LevelReadCommitted})

	if err != nil {
		application.Get().Dialog.Error().SetTitle("Error").SetMessage("Failed to begin transaction: " + err.Error()).Show()
		application.Get().Logger.Error("checkClips: Failed to begin transaction", "error", err.Error())
		return err
	}

	defer tx.Rollback()

	for _, clip := range clipDirEntries {
		if !clip.IsDir() && strings.Contains(clip.Name(), ".mp4") {
			row := db.QueryRow("SELECT Filename FROM clips WHERE Filename = (?)", clip.Name())

			if err := row.Scan(); err != nil {
				path := fmt.Sprintf("%s%s", CLIPPATH, clip.Name())
				thumbName := strings.Replace(clip.Name(), ".mp4", ".webp", 1)
				duration := 0.0

				cmd := exec.Command(FFPROBEPATH, "-v", "error", "-select_streams", "v:0", "-show_entries", "stream=duration", "-of", "default=noprint_wrappers=1:nokey=1", path)
				cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
				out, err := cmd.CombinedOutput()

				if err != nil {
					application.Get().Logger.Warn("checkClips: Failed to get duration of clip", "clip", clip.Name(), "ffprobeOutput", out, "error", err.Error())
					duration = 0.0
				} else {
					outString := string(out)
					outString = strings.TrimSpace(outString)

					duration, err = strconv.ParseFloat(outString, 64)

					if err != nil {
						application.Get().Logger.Warn("checkClips: Failed to convert ffprobe output to float", "clip", clip.Name(), "error", err.Error())
						duration = 0.0
					}
				}

				tx.Exec("INSERT INTO clips (Filename, Duration, Thumbnail) VALUES (?, ?, ?)", clip.Name(), duration, thumbName)
			}
		}
	}

	if err = tx.Commit(); err != nil {
		application.Get().Dialog.Error().SetTitle("Error").SetMessage("Failed to commit transaction: " + err.Error()).Show()
		application.Get().Logger.Error("checkClips: Failed to commit transaction", "error", err.Error())

		return err
	}

	return nil
}

func (g *ClipService) ListClips(filter string) ([]clipInfo, error) {
	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?_pragma=foreign_keys(1)&parseTime=true", DBPATH))

	if err != nil {
		application.Get().Logger.Error("ListClips: Error reading database", "path", DBPATH, "error", err.Error())
		application.Get().Dialog.Error().SetTitle("Error").SetMessage("Error reading database: " + err.Error()).Show()
		return []clipInfo{}, err
	}

	var rows *sql.Rows

	switch filter {
	case "Active":
		rows, err = db.Query(`
			SELECT Filename, Alias, Duration, Thumbnail
			FROM 'clips' 
			WHERE clips.Status = (?)
			ORDER BY clips.Filename DESC;
		`, "Active")
	case "Favorited":
		rows, err = db.Query(`
			SELECT clips.Filename, clips.Alias, clips.Duration, clips.Thumbnail
			FROM 'clips' 
			INNER JOIN favoriteClips 
			ON clips.Filename = favoriteClips.Filename
			ORDER BY clips.Filename DESC;
		`)
	case "Trash":
		rows, err = db.Query(`
			SELECT Filename, Alias, Duration, Thumbnail, Expires
			FROM 'clips' 
			WHERE clips.Status = (?)
			ORDER BY clips.Expires DESC;
		`, "Trash")
	default:
		return []clipInfo{}, errors.New("Invalid provided")
	}

	if err != nil {
		application.Get().Logger.Error("ListClips: Error querying database", "error", err.Error())
		application.Get().Dialog.Error().SetTitle("Error").SetMessage("Error querying database: " + err.Error()).Show()
		return []clipInfo{}, err
	}

	defer rows.Close()

	clips := []clipInfo{}

	// common variables for each "filter"
	var filename, thumbnail string
	var alias sql.NullString
	var durationFloat float64
	aliasString := ""

	switch filter {
	case "Trash":
		for rows.Next() {
			var expires sql.NullTime

			if err := rows.Scan(&filename, &alias, &durationFloat, &thumbnail, &expires); err != nil {
				application.Get().Logger.Error("ListClips: Encountered error while scanning", "error", err.Error())
				break
			}

			expiring := ""

			if expires.Valid {
				expiring = expires.Time.Format("01-02-2006")
			}

			if alias.Valid {
				aliasString = alias.String
			} else {
				aliasString = ""
			}

			_ = generateThumbnail(filename, thumbnail)

			if durationFloat != 0 {
				min := math.Floor(durationFloat / 60)
				sec := math.Mod(durationFloat, 60)

				clips = append(clips, clipInfo{
					Filename:  filename,
					Alias:     aliasString,
					Duration:  fmt.Sprintf("%02.0f:%02.0f", min, sec),
					Thumbnail: fmt.Sprintf("/thumbs/%s", thumbnail),
					Expires:   expiring,
				})
			} else {
				clips = append(clips, clipInfo{
					Filename:  filename,
					Alias:     aliasString,
					Duration:  "?",
					Thumbnail: fmt.Sprintf("/thumbs/%s", thumbnail),
					Expires:   expiring,
				})
			}
		}
	default:
		for rows.Next() {
			if err := rows.Scan(&filename, &alias, &durationFloat, &thumbnail); err != nil {
				application.Get().Logger.Error("ListClips: Encountered error while scanning", "error", err.Error())
				break
			}

			if alias.Valid {
				aliasString = alias.String
			} else {
				aliasString = ""
			}

			_ = generateThumbnail(filename, thumbnail)

			if durationFloat != 0 {
				min := math.Floor(durationFloat / 60)
				sec := math.Mod(durationFloat, 60)

				clips = append(clips, clipInfo{
					Filename:  filename,
					Alias:     aliasString,
					Duration:  fmt.Sprintf("%02.0f:%02.0f", min, sec),
					Thumbnail: fmt.Sprintf("/thumbs/%s", thumbnail),
				})
			} else {
				clips = append(clips, clipInfo{
					Filename:  filename,
					Alias:     aliasString,
					Duration:  "?",
					Thumbnail: fmt.Sprintf("/thumbs/%s", thumbnail),
				})
			}
		}
	}

	if err := rows.Err(); err != nil {
		application.Get().Logger.Error("ListClips: Encountered error iterating through clips rows", "error", err.Error())
		return []clipInfo{}, err
	}

	return clips, nil
}

func generateThumbnail(filename string, thumbName string) error {
	path := fmt.Sprintf("%s%s", THUMBPATH, thumbName)
	_, err := os.Stat(path)

	if err != nil {
		application.Get().Logger.Warn("ListClips: Failed to find thumbnail for clip", "clip", filename, "path", path, "error", err.Error())

		cmd := exec.Command(FFMPEGPATH, "-y", "-ss", "00:00:01", "-i", fmt.Sprintf("%s%s", CLIPPATH, filename), "-frames:v", "1", fmt.Sprintf("%s%s", THUMBPATH, thumbName), "-loglevel", "error")
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
		_, err := cmd.CombinedOutput()

		if err != nil {
			application.Get().Logger.Warn("ListClips: Failed to create thumbnail", "clip", filename, "path", path, "error", err.Error())
			return err
		}
	}

	return nil
}
