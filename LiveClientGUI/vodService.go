package main

import (
	"bufio"
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"slices"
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

func (g *VodService) ListVODs() []map[string]any {
	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?_pragma=foreign_keys(1)", DBPATH))

	if err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to open database: " + err.Error()).
			Show()
		application.Get().Logger.Error("ListVODs: Failed to open database", "error", err.Error())
		return []map[string]any{}
	}

	allVideos := []map[string]any{}
	rows, err := db.Query("SELECT Filename, Champion, KDA, Gamemode, Result FROM videos WHERE Status = (?) ORDER BY Filename DESC", "Active")

	if err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to query database: " + err.Error()).
			Show()
		application.Get().Logger.Error("ListVODs: Failed to query database", "error", err.Error())
		return []map[string]any{}
	}

	defer rows.Close()

	for rows.Next() {
		var filename, icon string
		var champion, kda, gamemode, result *string

		if err := rows.Scan(&filename, &champion, &kda, &gamemode, &result); err != nil {
			application.Get().Logger.Error("ListVODs: Encountered error while scanning", "error", err.Error())
			break
		}

		if champion != nil {
			if *champion == "MonkeyKing" || *champion == "Monkey King" {
				*champion = "Wukong"
				icon = "/ddragon/MonkeyKing.png"
			} else if strings.Contains(*champion, " ") {
				icon = fmt.Sprintf("/ddragon/%s.png", strings.ReplaceAll(*champion, " ", ""))
			} else if strings.Contains(*champion, "'") {
				replacedChamp := strings.ReplaceAll(*champion, "'", "")
				icon = fmt.Sprintf("/ddragon/%s.png", cases.Title(language.English).String(replacedChamp))
			} else {
				icon = fmt.Sprintf("/ddragon/%s.png", *champion)
			}
		}

		allVideos = append(allVideos, map[string]any{"Filename": filename, "Icon": icon, "Champion": champion, "KDA": kda, "Gamemode": gamemode, "Result": result})
	}

	if err := rows.Err(); err != nil {
		application.Get().Logger.Error("ListVODs: Encountered error while querying for VODs!", "error", err.Error())
	}

	return allVideos
}

func (g *VodService) GetFavorites() []string {
	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?_pragma=foreign_keys(1)", DBPATH))

	if err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to open database: " + err.Error()).
			Show()
		application.Get().Logger.Error("GetFavorites: Failed to open database", "error", err.Error())
		return []string{}
	}

	favorites := []string{}
	rows, err := db.Query("SELECT Filename FROM favorites")

	if err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to query database: " + err.Error()).
			Show()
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

	return favorites
}

func (g *VodService) UpdateFavorites(filename string) []string {
	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?_pragma=foreign_keys(1)", DBPATH))

	if err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to open database: " + err.Error()).
			Show()
		application.Get().Logger.Error("UpdateFavorites: Failed to open database", "error", err.Error())
		return []string{}
	}

	if favorites := g.GetFavorites(); slices.Contains(favorites, filename) {
		db.Exec("DELETE FROM favorites WHERE Filename = (?)", filename)
		application.Get().Logger.Info("UpdateFavorites: Deleted file from favorites", "file", filename)
	} else {
		db.Exec("INSERT INTO favorites VALUES (?)", filename)
		application.Get().Logger.Info("UpdateFavorites: Added file to favorites", "file", filename)
	}

	return g.GetFavorites()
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

	application.Get().Event.Emit(
		"ClipComplete",
		ClipComplete{ClipName: clipName})
}
