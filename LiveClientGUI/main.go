package main

import (
	"embed"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"log/slog"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func getRoot() string {
	_, err := os.Stat(filepath.Join(".", "ddragon", "Shyvana.png"))

	if err == nil {
		return "."
	}

	return ".."
}

var ROOT string = getRoot()
var VODPATH string = fmt.Sprintf("%s/vods/", ROOT)
var EVENTPATH string = fmt.Sprintf("%s/data/events.csv", ROOT)
var DBPATH string = fmt.Sprintf("%s/data/data.db", ROOT)
var SETTINGSPATH string = fmt.Sprintf("%s/data/settings.json", ROOT)
var CLIPPATH string = fmt.Sprintf("%s/clips/", ROOT)
var THUMBPATH string = fmt.Sprintf("%s/data/thumbnails/", ROOT)
var FAVSPATH string = fmt.Sprintf("%s/data/favoritedVODs.csv", ROOT)
var LOGPATH string = fmt.Sprintf("%s/data/logs/log %s.txt", ROOT, time.Now().Format("01-02-2006"))
var FFPROBEPATH string = fmt.Sprintf("%s/ffprobe.exe", ROOT)
var FFMPEGPATH string = fmt.Sprintf("%s/ffmpeg.exe", ROOT)
var LOGWRITER io.Writer

func assetMiddleware() application.Middleware {
	ddragonServe := http.StripPrefix("/ddragon/", http.FileServer(http.Dir(filepath.Join(ROOT, "ddragon"))))
	thumbServe := http.StripPrefix("/thumbs/", http.FileServer(http.Dir(filepath.Join(ROOT, "data", "thumbnails"))))

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/wails") {
				next.ServeHTTP(w, r)
				return
			} else if strings.HasPrefix(r.URL.Path, "/ddragon") {
				ddragonServe.ServeHTTP(w, r)
				return
			} else if strings.HasPrefix(r.URL.Path, "/thumbs") {
				thumbServe.ServeHTTP(w, r)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

type ClipProgress struct {
	Progress string `json:"Progress"`
}

type ClipComplete struct {
	ClipName string `json:"ClipName"`
}

func registerEvents() {
	application.RegisterEvent[ClipProgress]("clipProgress")
	application.RegisterEvent[ClipComplete]("clipComplete")
	application.RegisterEvent[application.Void]("FileFavorite")
	application.RegisterEvent[application.Void]("FileTrash")
	application.RegisterEvent[application.Void]("FileRestore")
	application.RegisterEvent[application.Void]("FileDelete")
	application.RegisterEvent[application.Void]("FileRename")
}

func main() {
	logFile, err := os.OpenFile(LOGPATH, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)

	if err != nil {
		panic(err)
	}

	defer logFile.Close()

	logWriter := io.Writer(logFile)

	opts := &slog.HandlerOptions{
		AddSource: true,
		Level:     slog.LevelInfo,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if len(groups) == 0 && a.Key == slog.TimeKey {
				a.Value = slog.StringValue(a.Value.Time().Format("01-02-2006 3:03:05 PM"))
			} else if a.Key == slog.SourceKey {
				if src, ok := a.Value.Any().(*slog.Source); ok {
					fn := src.Function

					if idx := strings.LastIndex(fn, "."); idx != -1 {
						fn = fn[idx+1:]
					}

					return slog.String("function", fn)
				}
			}

			return a
		},
	}

	LOGGER := slog.New(slog.NewTextHandler(logWriter, opts))
	slog.SetDefault(LOGGER)

	mediaService, err := NewMediaService()
	if err != nil {
		LOGGER.Error("main: Failed to establish mediaService: " + err.Error())
	}

	app := application.New(application.Options{
		Name:        "LiveClient",
		Description: "Getting events from Riot's Live Client API!",
		Services: []application.Service{
			application.NewService(mediaService),
			application.NewService(NewVodService()),
			application.NewService(NewClipService()),
			application.NewService(NewFileService()),
			application.NewService(NewSettingsService()),
		},
		Assets: application.AssetOptions{
			Handler:    application.AssetFileServerFS(assets),
			Middleware: assetMiddleware(),
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "LiveClient",
		Width:            1200,
		Height:           700,
		MinWidth:         900,
		MinHeight:        500,
		BackgroundColour: application.NewRGB(6, 7, 15),
		URL:              "/",
	})

	if migrationNeeded, err := MigrateSQLite(); err == nil {
		if migrationNeeded == true {
			slog.Info("main: Migration from .csv to SQLite3 successful")
		}
	} else {
		app.Dialog.Error().SetTitle("Error").SetMessage(err.Error()).Show()
	}

	NewSettingsService().InitializeSettings()

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "markers":
			StartMarkers()
		}
	}

	registerEvents()
	AutoDelete() // automatically delete old vods/clips
	CheckClips() // compare clips in folder to database

	err = app.Run()

	if err != nil {
		slog.Error("Failed to run GUI", "error", err.Error())
		app.Dialog.Error().SetTitle("Error").SetMessage("Failed to run GUI: " + err.Error()).Show()
	}
}
