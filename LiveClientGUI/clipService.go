package main

import (
	"database/sql"
	"fmt"
	"math"
	"os"
	"os/exec"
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
	Favorited bool
}

func (g *ClipService) ListClips() []clipInfo {
	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?_pragma=foreign_keys(1)", DBPATH))

	if err != nil {
		application.Get().Logger.Error("ListClips: Error reading database", "path", DBPATH, "error", err.Error())
		application.Get().Dialog.Error().SetTitle("Error").SetMessage("Error reading database: " + err.Error()).Show()
		return nil
	}

	rows, err := db.Query(`
		SELECT clips.Filename, clips.Alias, clips.Duration, clips.Thumbnail,
			CASE 
				WHEN favoriteClips.Filename IS NULL THEN 0
				ELSE 1
			END AS Favorited
		FROM 'clips' 
		LEFT JOIN favoriteClips 
		ON clips.Filename = favoriteClips.Filename;
	`)

	if err != nil {
		application.Get().Logger.Error("ListClips: Error querying database", "error", err.Error())
		application.Get().Dialog.Error().SetTitle("Error").SetMessage("Error querying database: " + err.Error()).Show()
	}

	defer rows.Close()

	clips := []clipInfo{}

	for rows.Next() {
		var filename, thumbnail string
		var alias any
		var durationFloat float64
		var fav int

		if err := rows.Scan(&filename, &alias, &durationFloat, &thumbnail, &fav); err != nil {
			application.Get().Logger.Error("ListClips: Encountered error while scanning", "error", err.Error())
			break
		}

		favorited := false
		aliasString := ""

		if fav == 1 {
			favorited = true
		}

		if alias != nil {
			aliasString = alias.(string)
		}

		thumbPath := fmt.Sprintf("%s%s", THUMBPATH, thumbnail)
		_, err := os.Stat(thumbPath)

		if err != nil {
			application.Get().Logger.Warn("ListClips: Failed to find thumbnail", "clip", filename, "path", thumbPath, "error", err.Error())

			cmd := exec.Command(FFMPEGPATH, "-y", "-ss", "00:00:01", "-i", fmt.Sprintf("%s%s", CLIPPATH, filename), "-frames:v", "1", fmt.Sprintf("%s%s", THUMBPATH, thumbnail), "-loglevel", "error")
			cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
			_, err := cmd.CombinedOutput()

			if err != nil {
				application.Get().Logger.Warn("ListClips: Failed to create thumbnail", "clip", filename, "path", thumbPath, "error", err.Error())
				thumbnail = ""
			}
		}

		if durationFloat != 0 {
			min := math.Floor(durationFloat / 60)
			sec := math.Mod(durationFloat, 60)

			clips = append(clips, clipInfo{
				Filename:  filename,
				Alias:     aliasString,
				Duration:  fmt.Sprintf("%02.0f:%02.0f", min, sec),
				Thumbnail: fmt.Sprintf("/thumbs/%s", thumbnail),
				Favorited: favorited,
			})
		} else {
			clips = append(clips, clipInfo{
				Filename:  filename,
				Alias:     aliasString,
				Duration:  "?",
				Thumbnail: fmt.Sprintf("/thumbs/%s", thumbnail),
				Favorited: favorited,
			})
		}
	}

	if err := rows.Err(); err != nil {
		application.Get().Logger.Error("ListClips: Encountered error iterating through clips rows", "error", err.Error())
	}

	return clips
}
