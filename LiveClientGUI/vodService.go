package main

import (
	"bufio"
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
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
	log.SetOutput(LOGWRITER)
	allVideos := []map[string]any{}

	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?_pragma=foreign_keys(1)", DBPATH))

	if err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to open database: " + err.Error()).
			Show()
		log.Fatalf("ListVODs: Failed to open database: %v", err)
	}

	rows, err := db.Query("SELECT Filename, Champion, KDA, Gamemode, Result FROM videos WHERE Status = (?) ORDER BY Filename DESC", "Active")

	if err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to query database: " + err.Error()).
			Show()
		log.Fatalf("ListVODs: Failed to query database: %v", err)
	}

	defer rows.Close()

	for rows.Next() {
		var filename, icon string
		var champion, kda, gamemode, result *string

		if err := rows.Scan(&filename, &champion, &kda, &gamemode, &result); err != nil {
			log.Print("ListVODs: ", err)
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
		log.Print("ListVODs: Encountered error while querying for VODs! ", err)
	}

	return allVideos
}

func (g *VodService) GetFavorites() []string {
	log.SetOutput(LOGWRITER)
	favorites := []string{}

	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?_pragma=foreign_keys(1)", DBPATH))

	if err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to open database: " + err.Error()).
			Show()
		log.Fatalf("GetFavorites: Failed to open database: %v", err)
	}

	rows, err := db.Query("SELECT Filename FROM favorites")

	if err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to query database: " + err.Error()).
			Show()
		log.Fatalf("GetFavorites: Failed to query database: %v", err)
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
		log.Print("GetFavorites: Encountered error while querying for favorites: ", err)
	}

	return favorites
}

func (g *VodService) UpdateFavorites(filename string) []string {
	log.SetOutput(LOGWRITER)
	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?_pragma=foreign_keys(1)", DBPATH))

	if err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to open database: " + err.Error()).
			Show()
		log.Fatalf("UpdateFavorites: %v", err)
	}

	if favorites := g.GetFavorites(); slices.Contains(favorites, filename) {
		db.Exec("DELETE FROM favorites WHERE Filename = (?)", filename)
		log.Printf("UpdateFavorites: Deleted %v from favorites.", filename)
	} else {
		db.Exec("INSERT INTO favorites VALUES (?)", filename)
		log.Printf("UpdateFavorites: Added %v to favorites.", filename)
	}

	return g.GetFavorites()
}

func (g *VodService) RemuxVODs() error {
	log.SetOutput(LOGWRITER)
	vodInfo, err := os.ReadDir(VODPATH)

	if err != nil {
		log.Printf("RemuxVODs: Failed to read %s: %v", VODPATH, err)
		return err
	}

	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?_pragma=foreign_keys(1)", DBPATH))

	if err != nil {
		log.Printf("RemuxVODs: Failed to open %s: %v", DBPATH, err)
		return err
	}

	ctx := context.Background()
	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	defer tx.Rollback()

	if err != nil {
		log.Printf("RemuxVODs: Failed to begin transaction: %v", err)
		return err
	}

	nonMp4Vods := []map[string]string{}
	commands := [][]string{}

	for _, vod := range vodInfo {
		if !strings.Contains(vod.Name(), ".mp4") {
			oldPath := fmt.Sprintf("%s%s", VODPATH, vod.Name()) // ex. "./vods/something.mkv"
			baseName, _, _ := strings.Cut(vod.Name(), ".")      // "something"
			newName := fmt.Sprintf("%s.mp4", baseName)          // "something.mp4"
			newPath := fmt.Sprintf("%s%s", VODPATH, newName)    // ex. "./vods/something.mp4"

			nonMp4Vods = append(nonMp4Vods, map[string]string{
				"oldName": vod.Name(),
				"newName": fmt.Sprintf("%s.mp4", baseName),
				"oldPath": oldPath,
				"newPath": newPath})
			commands = append(commands, []string{FFMPEGPATH, "-i", oldPath, "-movflags", "+faststart", "-c", "copy", newPath})
		}
	}

	// remux max of 5 vods at once
	const batch = 5
	for i := 0; i < len(commands); i += batch {
		end := min(i+batch, len(commands))
		remuxBatch(commands[i:end])
	}

	// check if .mp4 exists before updating database
	for _, vod := range nonMp4Vods {
		if _, err := os.Stat(vod["newPath"]); err == nil {
			_, err = tx.ExecContext(ctx, "UPDATE videos SET Filename = (?) WHERE Filename = (?)", vod["newName"], vod["oldName"])

			if err != nil {
				log.Printf("RemuxVODs: Failed to update videos table: %v", err)
				return err
			}
		}
	}

	if err := tx.Commit(); err != nil {
		log.Printf("RemuxVODs: Failed to commit transaction: %s", err)
		return err
	}

	return nil
}

func remuxBatch(commands [][]string) {
	log.SetOutput(LOGWRITER)
	var wg sync.WaitGroup

	for _, args := range commands {
		wg.Go(func() {
			cmd := exec.Command(args[0], args[1:]...)
			cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
			err := cmd.Run()

			if err != nil {
				log.Printf("RemuxBatch: Failed to remux VOD: %v", err)
				panic(err)
			}

			// delete original vod if remux is successful
			err = os.Remove(args[2])

			if err != nil {
				log.Printf("RemuxBatch: Failed to delete %s: %v", args[2], err)
			}
		})
	}

	wg.Wait()
}

func (g *VodService) ListEvents(filename string) []map[string]any {
	log.SetOutput(LOGWRITER)
	events := []map[string]any{}

	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?_pragma=foreign_keys(1)", DBPATH))

	if err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to open database: " + err.Error()).
			Show()
		log.Fatalf("ListEvents: Failed to open database: %v", err)
	}

	rows, err := db.Query("SELECT ROW_NUMBER() OVER (ORDER BY EventTime) AS Row, EventName, EventTime FROM 'events' WHERE Filename = (?) ORDER BY Row", filename)

	if err != nil {
		log.Printf("GetEvents: Failed to get events for %s: %v", filename, err)
		return events
	}

	for rows.Next() {
		var row int
		var name string
		var time float64

		err := rows.Scan(&row, &name, &time)

		if err != nil {
			log.Printf("GetEvents: Error in rows.Next() loop: %v", err)
		}

		events = append(events, map[string]any{"Row": row, "EventName": name, "EventTime": time})
	}

	if err := rows.Err(); err != nil {
		log.Print("GetEvents: Encountered error while querying for VODs! ", err)
	}

	return events
}

func (g *VodService) ClipVod(filename string, startEnd []float64) {
	log.SetOutput(LOGWRITER)
	path := fmt.Sprintf("%s%s", VODPATH, filename)
	_, err := os.Stat(path)

	if err != nil {
		log.Printf("ClipVod: Failed to check if %s exists: %v", path, err)
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage(fmt.Sprintf("Failed to check if %s exists: %v", path, err.Error())).
			Show()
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
		log.Fatalf("ClipVod: Encountered error creating stdoutpipe: %v", err)
	}

	if err := cmd.Start(); err != nil {
		application.Get().Dialog.Error().
			SetTitle("Error").
			SetMessage("Failed to clip " + path + ": " + err.Error()).
			Show()
		log.Fatalf("ClipVod: Failed to clip %s: %v", path, err)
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
						fmt.Printf("ClipVod: Failed to parse FFmpeg output for minutes: %v", err)
						continue
					}

					seconds, err := strconv.ParseFloat(separated[2], 64)

					if err != nil {
						fmt.Printf("ClipVod: Failed to parse FFmpeg output for seconds: %v", err)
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
		log.Fatalf("ClipVod: Encountered error with stdout scanner: %v", err)
	}

	application.Get().Event.Emit(
		"ClipComplete",
		ClipComplete{ClipName: clipName})
}
