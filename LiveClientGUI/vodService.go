package main

import (
	"bufio"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"

	_ "modernc.org/sqlite"
)

type VodService struct{}

func NewVodService() *VodService {
	return &VodService{}
}

func (g *VodService) ListVODs(filter string) ([]map[string]any, error) {
	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?_pragma=foreign_keys(1)&parseTime=true", DBPATH))

	if err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to open database: " + err.Error()).
			Show()
		application.Get().Logger.Error("ListVODs: Failed to open database", "error", err.Error())
		return []map[string]any{}, err
	}

	var rows *sql.Rows

	switch filter {
	case "Active":
		rows, err = db.Query(`
			SELECT Filename, Champion, KDA, Gamemode, Result 
			FROM videos 
			WHERE Status = (?)
			ORDER BY Filename DESC`, "Active")
	case "Favorited":
		rows, err = db.Query(`
			SELECT videos.Filename, videos.Champion, videos.KDA, videos.Gamemode, videos.Result
			FROM videos
			INNER JOIN favorites
			ON videos.Filename = favorites.Filename
			WHERE Status = (?)
			ORDER BY videos.Filename DESC`, "Active")
	case "Trash":
		rows, err = db.Query(`
			SELECT Filename, Champion, KDA, Gamemode, Result, Expires
			FROM videos 
			WHERE Status = (?)
			ORDER BY Expires DESC`, "Trash")
	default:
		return []map[string]any{}, errors.New("Invalid filter provided")
	}

	if err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to query database: " + err.Error()).
			Show()
		application.Get().Logger.Error("ListVODs: Failed to query database", "error", err.Error())
		return []map[string]any{}, err
	}

	defer rows.Close()

	allVideos := []map[string]any{}

	for rows.Next() {
		var filename, icon string
		var champion, kda, gamemode, result sql.NullString
		var expiring sql.NullTime

		switch filter {
		case "Active", "Favorited":
			err = rows.Scan(&filename, &champion, &kda, &gamemode, &result)
		case "Trash":
			err = rows.Scan(&filename, &champion, &kda, &gamemode, &result, &expiring)
		}

		if err != nil {
			application.Get().Logger.Error("ListVODs: Encountered error while scanning", "error", err.Error())
			return []map[string]any{}, err
		}

		if champion.Valid {
			if champion.String == "MonkeyKing" || champion.String == "Monkey King" {
				champion.String = "Wukong"
				icon = "/ddragon/MonkeyKing.png"
			} else if strings.Contains(champion.String, " ") {
				icon = fmt.Sprintf("/ddragon/%s.png", strings.ReplaceAll(champion.String, " ", ""))
			} else if strings.Contains(champion.String, "'") {
				replacedChamp := strings.ReplaceAll(champion.String, "'", "")
				icon = fmt.Sprintf("/ddragon/%s.png", cases.Title(language.English).String(replacedChamp))
			} else {
				icon = fmt.Sprintf("/ddragon/%s.png", champion.String)
			}
		}

		if expiring.Valid {
			allVideos = append(
				allVideos,
				map[string]any{
					"Filename": filename,
					"Icon":     icon,
					"Champion": champion.String,
					"KDA":      kda.String,
					"Gamemode": gamemode.String,
					"Result":   result.String,
					"Expiring": expiring.Time.Format("01-02-2006")})
		} else {
			allVideos = append(
				allVideos,
				map[string]any{
					"Filename": filename,
					"Icon":     icon,
					"Champion": champion.String,
					"KDA":      kda.String,
					"Gamemode": gamemode.String,
					"Result":   result.String,
					"Expiring": nil})
		}
	}

	if err := rows.Err(); err != nil {
		application.Get().Logger.Error("ListVODs: Encountered error while querying for VODs!", "error", err.Error())
		return allVideos, err
	}

	return allVideos, nil
}

func (g *VodService) ListEvents(filename string) []map[string]any {
	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?_pragma=foreign_keys(1)", DBPATH))

	if err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to open database: " + err.Error()).
			Show()
		application.Get().Logger.Error("ListEvents: Failed to open database", "error", err.Error())
		return []map[string]any{}
	}

	rows, err := db.Query("SELECT ROW_NUMBER() OVER (ORDER BY EventTime) AS Row, EventName, EventTime FROM 'events' WHERE Filename = (?) ORDER BY Row", filename)

	if err != nil {
		application.Get().Logger.Error("ListEvents: Failed to get events for file", "filename", filename, "error", err.Error())
		return []map[string]any{}
	}

	events := []map[string]any{}
	for rows.Next() {
		var row int
		var name string
		var time float64

		err := rows.Scan(&row, &name, &time)

		if err != nil {
			application.Get().Logger.Error("ListEvents: Error in rows.Next() loop", "error", err.Error())
			break
		}

		events = append(events, map[string]any{"Row": row, "EventName": name, "EventTime": time})
	}

	if err := rows.Err(); err != nil {
		application.Get().Logger.Error("ListEvents: Encountered error while querying for VODs", "error", err.Error())
	}

	return events
}

func (g *VodService) ClipVod(filename string, startEnd []float64) {
	path := fmt.Sprintf("%s%s", VODPATH, filename)
	_, err := os.Stat(path)

	if err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage(fmt.Sprintf("Failed to check if %s exists: %v", path, err.Error())).
			Show()
		application.Get().Logger.Error("ClipVod: Failed to check if file exists", "path", path, "error", err.Error())
	}

	clipName := fmt.Sprintf("clip_%s.mp4", time.Now().Format("2006-01-02 15-04-05"))
	clipPath := fmt.Sprintf("%s%s", CLIPPATH, clipName)
	clipDuration := startEnd[1] - startEnd[0]

	cmd := exec.Command(FFMPEGPATH, "-y", "-hide_banner", "-loglevel", "error",
		"-progress", "pipe:1",
		"-stats", "-ss", fmt.Sprintf("%.3f", startEnd[0]), "-to", fmt.Sprintf("%.3f", startEnd[1]),
		"-i", path, clipPath)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}

	stdout, err := cmd.StdoutPipe()

	if err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to create pipe to stdout: " + err.Error()).
			Show()
		application.Get().Logger.Error("ClipVod: Encountered error creating stdoutpipe", "error", err.Error())
	}

	if err := cmd.Start(); err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to clip " + path + ": " + err.Error()).
			Show()
		application.Get().Logger.Error("ClipVod: Failed to clip file", "filename", path, "error", err.Error())
	}

	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		line := scanner.Text()

		if strings.Contains(line, "time=") {
			// example ffmpeg output line: "frame=   60 fps=0.0 q=-1.0 Lsize=     743KiB time=00:00:00.96 bitrate=6295.4kbits/s speed=1.13x elapsed=0:00:00.85"
			time, _ := strings.CutPrefix(line, "time=")
			time, _ = strings.CutSuffix(time, " ")

			if time != "N/A" {
				// ffmpeg stdout time format: "time=00:00:00.00"
				separated := strings.Split(time, ":")

				if len(separated) > 1 {
					min, err := strconv.ParseFloat(separated[1], 64)

					if err != nil {
						application.Get().Logger.Warn("ClipVod: Failed to parse FFmpeg output for minutes", "error", err.Error())
						continue
					}

					seconds, err := strconv.ParseFloat(separated[2], 64)

					if err != nil {
						application.Get().Logger.Warn("ClipVod: Failed to parse FFmpeg output for seconds", "error", err.Error())
						continue
					}

					progress := (((min * 60) + seconds) / clipDuration) * 100
					application.Get().Event.Emit(
						"clipProgress",
						ClipProgress{Progress: fmt.Sprintf("%.0f", progress)})
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Encountered error with stdout scanner: " + err.Error()).
			Show()
		application.Get().Logger.Error("ClipVod: Encountered error with stdout scanner", "error", err.Error())
	}

	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?_pragma=foreign_keys(1)", DBPATH))

	if err != nil {
		application.Get().Logger.Error("ListClips: Error reading database", "path", DBPATH, "error", err.Error())
		application.Get().Dialog.Error().SetTitle("Error").SetMessage("Error reading database: " + err.Error()).Show()
	}

	db.Exec("INSERT INTO clips (Filename, Duration, Thumbnail)", clipName, clipDuration, strings.Replace(clipName, ".mp4", ".webp", 1))

	application.Get().Event.Emit(
		"ClipComplete",
		ClipComplete{ClipName: clipName})
}
