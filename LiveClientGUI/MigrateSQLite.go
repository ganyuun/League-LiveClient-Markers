package main

import (
	"context"
	"database/sql"
	"encoding/csv"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"github.com/gocarina/gocsv"
	"github.com/wailsapp/wails/v3/pkg/application"
	_ "modernc.org/sqlite"
)

type event struct {
	File      string `csv:"Filename"`
	Champ     string `csv:"Champion"`
	EventName string `csv:"EventName"`
	EventTime string `csv:"EventTime"`
	Gamemode  string `csv:"Gamemode"`
}

func Filter[T any](slice []T, predicate func(T) bool) []T {
	var result []T

	for _, v := range slice {
		if predicate(v) {
			result = append(result, v)
		}
	}
	return result
}

func MigrateSQLite() (bool, error) {
	_, err := os.Stat(DBPATH)

	if err != nil {
		videos, err := os.ReadDir(VODPATH)
		os.Create(DBPATH)

		db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?_pragma=foreign_keys(1)", DBPATH))
		if err != nil {
			application.Get().Logger.Error("MigrateSQLite: Failed to open database", "path", DBPATH, "error", err.Error())
			return true, err
		}

		defer db.Close()

		_, err = db.Exec(`
			CREATE TABLE IF NOT EXISTS videos(
				Filename TEXT NOT NULL PRIMARY KEY,
				Champion TEXT,
				KDA TEXT,
				Gamemode TEXT,
				Result TEXT,
				Status TEXT DEFAULT 'Active',
				Expires TIMESTAMP DEFAULT NULL
			);
		`)

		_, err = db.Exec(`
			CREATE TABLE IF NOT EXISTS events(
				Filename TEXT,
				EventName TEXT,
				EventTime REAL,
				FOREIGN KEY (Filename) REFERENCES videos(Filename)
					ON DELETE CASCADE
					ON UPDATE CASCADE
			);
		`)

		_, err = db.Exec(`
			CREATE TABLE IF NOT EXISTS favorites( 
				Filename TEXT PRIMARY KEY,
				FOREIGN KEY (Filename) REFERENCES videos(Filename)
					ON DELETE CASCADE
					ON UPDATE CASCADE
			);
		`)

		_, err = db.Exec(`
			CREATE TABLE IF NOT EXISTS clips(
				Filename TEXT PRIMARY KEY,
				Alias TEXT,
				Duration REAL,
				Status TEXT DEFAULT 'Active',
				Expires TIMESTAMP DEFAULT Null,
				Thumbnail TEXT
			);
		`)

		_, err = db.Exec(`
			CREATE TABLE IF NOT EXISTS favoriteClips( 
				Filename TEXT PRIMARY KEY,
				FOREIGN KEY (Filename) REFERENCES clips(Filename)
					ON DELETE CASCADE
					ON UPDATE CASCADE
			);
		`)

		_, err = db.Exec(`
			CREATE TRIGGER IF NOT EXISTS setExpireDate 
			AFTER UPDATE OF Status ON videos
			FOR EACH ROW WHEN NEW.Status = 'Trash'
			BEGIN
				UPDATE videos
				SET Expires = date('now', '+7 days')
				WHERE Filename = NEW.Filename;
			END;
		`)

		_, err = db.Exec(`
			CREATE TRIGGER IF NOT EXISTS setClipExpireDate 
			AFTER UPDATE OF Status ON clips
			FOR EACH ROW WHEN NEW.Status = 'Trash'
			BEGIN
				UPDATE clips
				SET Expires = date('now', '+7 days')
				WHERE Filename = NEW.Filename;
			END;
		`)

		_, err = db.Exec(`
			CREATE TRIGGER IF NOT EXISTS removeExpireDate 
			AFTER UPDATE OF Status ON videos
			FOR EACH ROW WHEN NEW.Status != 'Trash'
			BEGIN
				UPDATE videos
				SET Expires = NULL
				WHERE Filename = NEW.Filename;
			END;
		`)

		_, err = db.Exec(`
			CREATE TRIGGER IF NOT EXISTS removeClipExpireDate 
			AFTER UPDATE OF Status ON clips
			FOR EACH ROW WHEN NEW.Status != 'Trash'
			BEGIN
				UPDATE clips
				SET Expires = NULL
				WHERE Filename = NEW.Filename;
			END;
		`)

		if err != nil {
			application.Get().Logger.Error("MigrateSQLite: Failed to create table/trigger in database", "error", err.Error())
			return true, err
		}

		ctx := context.Background()

		// populating videos & events table
		_, err = os.Stat(EVENTPATH)
		if err == nil {
			eventFile, err := os.OpenFile(EVENTPATH, os.O_RDONLY, 0644)

			if err != nil {
				application.Get().Logger.Error("MigrateSQLite: Failed to open events.csv", "path", EVENTPATH, "error", err.Error())
				return true, err
			}

			defer eventFile.Close()

			events := []*event{}

			if err := gocsv.UnmarshalFile(eventFile, &events); err != nil {
				application.Get().Logger.Error("MigrateSQLite: Failed to unmarshal events", "error", err.Error())
				return true, err
			}

			if len(events) > 0 {
				videoTx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})

				if err != nil {
					application.Get().Logger.Error("MigrateSQLite: Failed to start videos transaction", "error", err.Error())
					return true, err
				}

				defer videoTx.Rollback()

				// populating videos table
				for _, video := range videos {
					filtered := Filter(events, func(event *event) bool {
						return event.File == video.Name()
					})

					if len(filtered) > 0 {
						killCount := len(Filter(filtered, func(event *event) bool {
							return event.EventName == "ChampionKill"
						}))
						deathCount := len(Filter(filtered, func(event *event) bool {
							return event.EventName == "Death"
						}))
						assistCount := len(Filter(filtered, func(event *event) bool {
							return event.EventName == "Assist"
						}))

						kda := fmt.Sprintf("%d/%d/%d", killCount, deathCount, assistCount)

						application.Get().Logger.Info("MigrateSQLite: Found KDA for VOD", "kda", kda, "filename", video.Name())

						_, err = videoTx.ExecContext(
							ctx,
							`INSERT INTO videos (Filename, Champion, KDA, Gamemode) 
							VALUES (?, ?, ?, ?)`,
							filtered[0].File,
							filtered[0].Champ,
							kda,
							filtered[0].Gamemode)
					} else {
						_, err = videoTx.ExecContext(
							ctx,
							`INSERT INTO videos (Filename)
							VALUES (?)`, video.Name())
					}
				}

				if err = videoTx.Commit(); err != nil {
					application.Get().Logger.Error("MigrateSQLite: Failed to insert videos, transaction rolled back", "error", err.Error())
					return true, err
				}

				application.Get().Logger.Info("MigrateSQLite: Finished adding videos")

				// populating events table
				eventTx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})

				if err != nil {
					application.Get().Logger.Error("MigrateSQLite: Failed to start events transaction", "error", err.Error())
					return true, err
				}

				for _, event := range events {
					time := strings.Split(event.EventTime, ":")
					min, err := strconv.ParseFloat(time[0], 32)
					sec, err := strconv.ParseFloat(time[1], 32)

					if err != nil {
						application.Get().Logger.Error("MigrateSQLite: Failed to convert eventTime to float", "error", err.Error())
						return true, err
					}

					seconds := (min * 60) + sec

					_, err = eventTx.ExecContext(
						ctx,
						`INSERT INTO events (Filename, EventName, EventTime) 
						VALUES (?, ?, ?)`,
						event.File, event.EventName, seconds)
				}

				if err = eventTx.Commit(); err != nil {
					eventTx.Rollback()
					application.Get().Logger.Error("MigrateSQLite: Failed to insert events, transaction rolled back", "error", err.Error())
				}

				application.Get().Logger.Info("MigrateSQLite: Finished adding events")
			}
		} else {
			application.Get().Logger.Warn("MigrateSQLite: Failed to check if events.csv exists", "path", EVENTPATH, "error", err.Error())
		}

		// populating favorites if it exists
		_, err = os.Stat(FAVSPATH)
		if err == nil {
			f, err := os.OpenFile(FAVSPATH, os.O_RDONLY, 0644)

			if err != nil {
				application.Get().Logger.Error("MigrateSQLite: Failed to open favoritedVODs.csv", "path", FAVSPATH, "error", err.Error())
				return true, err
			}

			defer f.Close()

			r := csv.NewReader(f)
			favorites, err := r.ReadAll()

			if err != nil {
				application.Get().Logger.Error("MigrateSQLite: Failed to read favoritedVODs.csv", "path", FAVSPATH, "error", err.Error())
				return true, err
			}

			if len(favorites) > 0 {
				favTx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
				defer favTx.Rollback()

				videoStrings := make([]string, len(videos))

				for i := range videos {
					videoStrings[i] = videos[i].Name()
				}

				for _, fav := range favorites[1:] {
					if slices.Contains(videoStrings, fav[0]) {
						_, err = favTx.ExecContext(
							ctx,
							`INSERT INTO favorites (Filename)
							VALUES (?)`, fav[0])
					}
				}

				if err = favTx.Commit(); err != nil {
					application.Get().Logger.Error("MigrateSQLite: Failed to insert all favorites, transaction rolled back", "error", err.Error())
					return true, err
				}

				application.Get().Logger.Info("MigrateSQLite: Finished adding favorites")
			}
		} else {
			application.Get().Logger.Warn("MigrateSQLite: Failed to check if favoritedVods.csv exists", "path", FAVSPATH, "error", err.Error())
		}

		// populating clips table
		clipDir, err := os.ReadDir(CLIPPATH)

		if err != nil {
			application.Get().Logger.Error("MigrateSQLite: Failed to read clips directory", "path", CLIPPATH, "error", err.Error())
			return true, err
		}

		clipTx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})

		if err != nil {
			application.Get().Logger.Error("MigrateSQLite: Failed to start clips transaction", "path", THUMBPATH, "error", err.Error())
			return true, err
		}

		defer clipTx.Rollback()

		for _, clip := range clipDir {
			if !clip.IsDir() && strings.Contains(clip.Name(), ".mp4") {
				path := fmt.Sprintf("%s%s", CLIPPATH, clip.Name())
				thumbnailName := strings.Replace(clip.Name(), ".mp4", ".webp", 1)
				duration := 0.0

				cmd := exec.Command(FFPROBEPATH, "-v", "error", "-select_streams", "v:0", "-show_entries", "stream=duration", "-of", "default=noprint_wrappers=1:nokey=1", path)
				cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
				out, err := cmd.CombinedOutput()

				if err != nil {
					application.Get().Logger.Warn("MigrateSQLite: Failed to get duration of clip", "clip", clip.Name(), "ffprobeOutput", out, "error", err.Error())
					duration = 0.0
				} else {
					outString := string(out)
					outString = strings.TrimSpace(outString)

					duration, err = strconv.ParseFloat(outString, 64)

					if err != nil {
						application.Get().Logger.Warn("MigrateSQLite: Failed to convert ffprobe output to float", "clip", clip.Name(), "error", err.Error())
						duration = 0.0
					}
				}

				clipTx.Exec("INSERT INTO clips (Filename, Duration, Thumbnail) VALUES (?, ?, ?)", clip.Name(), duration, thumbnailName)
			}
		}

		application.Get().Logger.Warn("MigrateSQLite: Finished adding clips")

		err = clipTx.Commit()

		if err != nil {
			application.Get().Logger.Error("MigrateSQLite: Failed to commit clips transaction", "error", err.Error())
			return true, err
		}

		return true, nil
	}

	return false, nil
}
