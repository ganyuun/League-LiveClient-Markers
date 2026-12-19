package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"github.com/andreykaipov/goobs"
	"github.com/andreykaipov/goobs/api/events"
	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.design/x/hotkey"
)

const ALLDATA string = "https://127.0.0.1:2999/liveclientdata/allgamedata"
const EVENTDATA string = "https://127.0.0.1:2999/liveclientdata/eventdata"

func StartMarkers() {
	port, password, err := obsWebsocketCredentials()

	if err != nil {
		application.Get().Logger.Error(
			"StartMarkers: Failed to get OBS Websocket credentials",
			"error", err,
		)

		panic(err)
	}

	obsClient, err := goobs.New(fmt.Sprintf("localhost:%d", port), goobs.WithPassword(password))

	if err != nil {
		application.Get().Logger.Error(
			"StartMarkers: Failed to connect to OBS websocket",
			"error", err,
		)

		panic(err)
	}

	defer obsClient.Disconnect()
	status, err := obsClient.Record.GetRecordStatus()

	if err != nil {
		application.Get().Logger.Error(
			"StartMarkers: Failed to get OBS websocket record status",
			"error", err,
		)
	}

	if status.OutputActive {
		application.Get().Logger.Info("StartMarkers: OBS is currently recording!")
		outputCh := make(chan string)
		outputStopped := make(chan bool)

		go obsListener(obsClient, outputCh, outputStopped)

		hotkey := make(chan []gameEvent)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		go initHotkey(obsClient, ctx, hotkey)

		tr := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}
		client := &http.Client{Transport: tr}

		info, err := getPlayerInfo(client)

		if err != nil {
			application.Get().Logger.Error(
				"StartMarkers: Failed to get player info",
				"error", err,
			)

			panic(err)
		}

		var delay float64 = 0

		if info.delay {
			status, err = obsClient.Record.GetRecordStatus()
			delay = (status.OutputDuration / 1000) + 2 // outputDuration is in milliseconds, convert to sec
			application.Get().Logger.Info(
				"StartMarkers: Accounted for delay in recording due to the loading screen",
				"currentDelay", delay,
			)
		}

		events := getEvents(client, outputStopped)

		cancel() // cancel listening for hotkey, merge custom events with ones from the game
		hotkeyEvents := <-hotkey
		if len(hotkeyEvents) > 0 {
			application.Get().Logger.Info(
				"StartMarkers: Got events from hotkey, appending to game events...",
				"hotkeyEventCount", len(hotkeyEvents),
			)

			events = append(events, hotkeyEvents...)
		}

		filteredEvents := filterEvents(info.username, events, delay)
		err = writeToFile(outputCh, info.champion, info.gamemode, filteredEvents, client)

		if err != nil {
			application.Get().Logger.Error(
				"StartMarkers: Encountered an error in writeToFile",
				"error", err,
			)
		}

		application.Get().Logger.Info("StartMarkers: Wrote events to file successfully!")
	}
}

func obsWebsocketCredentials() (port int, password string, err error) {
	webSettingsJSON, err := os.ReadFile(fmt.Sprintf("%s/obs/config/obs-studio/plugin_config/obs-websocket/config.json", ROOT))

	if err != nil {
		return 0, "", errors.New("OBS Portable Websocket credentials not found")
	}

	webSettings := map[string]any{}
	err = json.Unmarshal(webSettingsJSON, &webSettings)

	if err != nil {
		return 0, "", err
	}

	port = webSettings["server_port"].(int)
	password = webSettings["server_password"].(string)

	return port, password, nil
}

func obsListener(client *goobs.Client, output chan string, outputStopped chan bool) {
	client.Listen(func(event any) {
		switch e := event.(type) {
		case *events.RecordStateChanged:
			if e.OutputState == "OBS_WEBSOCKET_OUTPUT_STOPPED" {
				if _, vodName, found := strings.CutLast(e.OutputPath, "/"); found == true {
					application.Get().Logger.Info(
						"obsListener: Recording stopped!",
						"outputState", e.OutputState,
						"outputPath", vodName,
					)

					output <- vodName
				} else {
					application.Get().Logger.Info(
						"obsListener: Recording stopped",
						"outputState", e.OutputState,
						"outputPath", vodName,
					)

					_, vodName, _ := strings.CutLast(e.OutputPath, "\\")
					output <- vodName
				}

				outputStopped <- true
			}
		}
	})
}

func initHotkey(client *goobs.Client, ctx context.Context, hotkeyEvents chan []gameEvent) {
	custom := []gameEvent{}
	hk := hotkey.New([]hotkey.Modifier{hotkey.ModCtrl}, hotkey.KeyF1)
	err := hk.Register()

	if err != nil {
		application.Get().Logger.Error(
			"initHotkey: Failed to register hotkey",
			"error", err,
		)

		hotkeyEvents <- custom
	}

	application.Get().Logger.Info("initHotkey: Successfully registered hotkey!")

	defer hk.Unregister()

	for {
		select {
		case <-ctx.Done():
			application.Get().Logger.Info("initHotkey: Shutting down hotkey!")
			hotkeyEvents <- custom
		case <-hk.Keydown():
			status, err := client.Record.GetRecordStatus()

			if err != nil {
				application.Get().Logger.Error(
					"initHotkey: Failed to get current time from OBS client",
					"error", err,
				)
			} else {
				currentTime := (status.OutputDuration / 1000) // convert outputDuration from ms -> sec
				application.Get().Logger.Info(
					"initHotkey: Added custom event",
					"currentTime", currentTime,
				)

				custom = append(custom, gameEvent{Name: "Custom", Time: currentTime})
			}
		}
	}
}

type returnedInfo struct {
	username string
	champion string
	gamemode string
	delay    bool
}

func getPlayerInfo(client *http.Client) (playerInformation returnedInfo, err error) {
	type playerInfo struct {
		ActivePlayer struct {
			RiotName string `json:"riotIdGameName"`
			Tagline  string `json:"riotIdTagLine"`
		} `json:"ActivePlayer"`
		AllPlayers []struct {
			Champion string `json:"championName"`
			RiotName string `json:"riotIdGameName"`
		} `json:"allPlayers"`
		GameData struct {
			Gamemode string `json:"gameMode"`
		} `json:"gameData"`
	}

	type eventOverview struct {
		EventList []struct {
			ID int `json:"EventID"`
		} `json:"Events"`
	}

	var info playerInfo        // player info from API
	var finalInfo returnedInfo // all player info that the function returns

	resp, err := client.Get(ALLDATA)

	if err != nil {
		application.Get().Logger.Warn("getPlayerInfo: Failed to get JSON data from ALLDATA endpoint! Trying again in 10 sec...")

		for i := range 5 {
			time.Sleep(10 * time.Second)

			resp, err := client.Get(ALLDATA)

			if err == nil {
				err = json.NewDecoder(resp.Body).Decode(&info)
				resp.Body.Close()
				break
			}

			resp.Body.Close()

			if i == 5 {
				application.Get().Logger.Error("getPlayerInfo: League client not open! Quitting...")
				return returnedInfo{}, err
			}
		}
	}

	if resp.StatusCode == http.StatusOK {
		defer resp.Body.Close()

		err = json.NewDecoder(resp.Body).Decode(&info)

		// if the length of the allPlayers property is 0, then the rest of the function can't run properly
		// block script until it can get the user's username/tagline/other ingame stuff successfully, or use saved username as fallback
		if len(info.AllPlayers) > 0 {
			application.Get().Logger.Info(
				"getPlayerInfo: Got the player's information!",
				"riotName", info.ActivePlayer.RiotName,
				"tagline", info.ActivePlayer.Tagline,
				"firstRiotName", info.AllPlayers[0].RiotName,
				"gamemode", info.GameData.Gamemode,
			)

			finalInfo = returnedInfo{
				username: info.ActivePlayer.RiotName,
				gamemode: info.GameData.Gamemode,
			}
		} else {
			finalInfo.delay = false

			for i := range 6 {
				if i == 5 {
					settings, err := NewSettingsService().ReadSettings()

					if err != nil {
						return returnedInfo{}, errors.New("Failed to get the player's info from API & fallback on saved username")
					}

					username, ok := settings["username"].(string)

					if !ok {
						return returnedInfo{}, errors.New("Failed to get player info from API & read settings to fallback on saved username")
					}

					finalInfo.username = username
					return finalInfo, nil
				}

				time.Sleep(1 * time.Second)

				resp, err := client.Get(ALLDATA)
				resp.Body.Close()

				if err != nil {
					application.Get().Logger.Error(
						"getPlayerInfo: Failed to get JSON data from ALLDATA endpoint while running in for loop!",
						"error", err,
					)

					return returnedInfo{}, err
				}

				if resp.StatusCode == http.StatusOK {
					err = json.NewDecoder(resp.Body).Decode(&info)

					if err != nil {
						application.Get().Logger.Error(
							"getPlayerInfo: Failed to decode JSON from ALLDATA endpoint!",
							"error", err,
						)

						return returnedInfo{}, err
					}

					if len(info.AllPlayers) > 0 {
						application.Get().Logger.Info(
							"getPlayerInfo: Got the player's information!",
							"riotName", info.ActivePlayer.RiotName,
							"tagline", info.ActivePlayer.Tagline,
							"firstRiotName", info.AllPlayers[0].RiotName,
							"gamemode", info.GameData.Gamemode,
						)

						break
					}
				}
			}
		}

		if err != nil {
			application.Get().Logger.Error(
				"getPlayerInfo: Failed to decode JSON from ALLDATA endpoint!",
				"error", err,
			)

			return returnedInfo{}, err
		}
	}

	// check if activePlayer name matches what's saved in settings
	settings, err := NewSettingsService().ReadSettings()

	if err != nil {
		application.Get().Logger.Error(
			"getPlayerInfo: Failed to read settings",
			"error", err,
		)

		return returnedInfo{}, err
	}

	if settings["username"] != info.ActivePlayer.RiotName || settings["tagline"] != info.ActivePlayer.Tagline {
		settings["username"] = info.ActivePlayer.RiotName
		settings["tagline"] = info.ActivePlayer.Tagline

		err := NewSettingsService().UpdateSettings(settings)

		if err != nil {
			application.Get().Logger.Error(
				"getPlayerInfo: Failed to update settings",
				"error", err,
			)

			return returnedInfo{}, err
		}
	}

	var overview eventOverview
	resp, err = client.Get(EVENTDATA)

	if err != nil {
		application.Get().Logger.Error(
			"getPlayerInfo: Failed to get JSON data from EVENTDATA endpoint!",
			"error", err,
		)

		return returnedInfo{}, err
	}

	err = json.NewDecoder(resp.Body).Decode(&overview)

	if err != nil {
		application.Get().Logger.Error(
			"getPlayerInfo: Failed to decode JSON from EVENTDATA endpoint!",
			"error", err,
		)

		return returnedInfo{}, err
	}

	// the loading screen is most likely included in the recording, which will cause a delay
	// if there are 2+ events already available in the API (one of them should be GameStart), it's most likely that we're rejoining a game, so don't account for any delay
	application.Get().Logger.Info(
		"getPlayerInfo: Event(s) found in API",
		"count", len(overview.EventList),
	)

	finalInfo = returnedInfo{
		username: info.ActivePlayer.RiotName,
		champion: info.AllPlayers[0].Champion,
		gamemode: info.GameData.Gamemode,
	}

	if len(overview.EventList) <= 2 {
		finalInfo.delay = true
	} else {
		finalInfo.delay = false
	}

	return finalInfo, nil
}

// events structure from game API
// EventNames to pay attention to: GameStart, MinionsSpawning, FirstBlood, ChampionKill, Multikill, Ace, GameEnd
type gameEvent struct {
	ID        int      `json:"EventID"`    // present for all events
	Name      string   `json:"EventName"`  // present for all events
	Time      float64  `json:"EventTime"`  // present for all events
	Killer    string   `json:"KillerName"` // only present for ChampionKill, MultiKill
	Victim    string   `json:"VictimName"` // only present for ChampionKill, MultiKill
	Assisters []string `json:"Assisters"`  // only present for ChampionKill
	Acer      string   `json:"Acer"`       // only present for Ace
	Recipient string   `json:"Recipient"`  // only present for FirstBlood
}

type leagueEvents []gameEvent

func getEvents(client *http.Client, outputStopped chan bool) leagueEvents {
	application.Get().Logger.Info("getEvents: Started saving events!")

	var wrapper struct {
		Events []gameEvent `json:"Events"`
	}

	var events leagueEvents

	for {
		resp, err := client.Get(EVENTDATA)

		if err != nil {
			application.Get().Logger.Warn(
				"getEvents: Failed to get JSON from EVENTDATA endpoint! Is the game closed?",
				"error", err,
			) // error might occur when game closes

			if len(events) > 0 {
				return events
			}

			return make(leagueEvents, 0)
		}

		if resp.StatusCode == http.StatusOK {
			err = json.NewDecoder(resp.Body).Decode(&wrapper)

			if err != nil {
				application.Get().Logger.Error(
					"getEvents: Failed to decode JSON from EVENTDATA endpoint! %v",
					"error", err,
				)

				return events
			}

			events = wrapper.Events

			select {
			case val, ok := <-outputStopped:
				if val && ok {
					application.Get().Logger.Info("getEvents: OBS recording stopped! Ending getEvents loop.")
					return events
				}
			default:
				continue
			}

			resp.Body.Close()
			time.Sleep(1 * time.Second)
		}
	}
}

type conditionedEvent struct {
	Name string
	Time float64
}

func filterEvents(username string, events leagueEvents, delay float64) []conditionedEvent {
	var filteredEvents []conditionedEvent

	for _, e := range events {
		timeDelay := e.Time + delay

		switch e.Name {
		case "FirstBlood":
			if e.Recipient == username {
				filteredEvents = append(filteredEvents, conditionedEvent{Name: "FirstBlood", Time: timeDelay})
			}
		case "ChampionKill":
			if e.Killer == username {
				filteredEvents = append(filteredEvents, conditionedEvent{Name: "ChampionKill", Time: timeDelay})
			} else if e.Victim == username {
				filteredEvents = append(filteredEvents, conditionedEvent{Name: "Death", Time: timeDelay})
			} else if slices.Contains(e.Assisters, username) {
				filteredEvents = append(filteredEvents, conditionedEvent{Name: "Assist", Time: timeDelay})
			}
		case "Multikill":
			if e.Killer == username {
				filteredEvents = append(filteredEvents, conditionedEvent{Name: "Multikill", Time: timeDelay})
			}
		case "Ace":
			filteredEvents = append(filteredEvents, conditionedEvent{Name: "Ace", Time: timeDelay})
		case "Custom":
			filteredEvents = append(filteredEvents, conditionedEvent{Name: "Custom", Time: timeDelay})
		}
	}

	return filteredEvents
}

func writeToFile(filenameCh chan string, champ string, mode string, events []conditionedEvent, client *http.Client) error {
	filename := <-filenameCh

	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?_pragma=foreign_keys(1)", DBPATH))

	if err != nil {
		application.Get().Logger.Error(
			"writeToFile: Encountered error opening SQLite3 database! %v",
			"error", err,
		)

		return err
	}

	// remains blank if getMatchResult() fails, or becomes "WIN" / "LOSS"
	var result string = ""

	if !slices.Contains([]string{"PRACTICETOOL", "JADE", "KIWI"}, mode) {
		time.Sleep(5 * time.Second)
		result, err = getGameResult(client)

		if err != nil {
			application.Get().Logger.Warn(
				"writeToFile: Calling getGameResult() failed",
				"error", err,
			)
		}
	}

	if len(events) > 0 {
		killCount := len(Filter(events, func(e conditionedEvent) bool {
			return e.Name == "ChampionKill"
		}))

		deathCount := len(Filter(events, func(e conditionedEvent) bool {
			return e.Name == "Death"
		}))

		assistCount := len(Filter(events, func(e conditionedEvent) bool {
			return e.Name == "Assist"
		}))

		db.Exec(`
			INSERT INTO videos (Filename, Champion, KDA, Gamemode, Result)
			VALUES (?, ?, ?, ?, ?)`,
			filename, champ, fmt.Sprintf("%d/%d/%d", killCount, deathCount, assistCount), mode, result)

		ctx := context.Background()
		eventTx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})

		if err != nil {
			application.Get().Logger.Error(
				"writeToFile: Failed to create SQLite3 transaction to write events",
				"error", err,
			)

			return err
		}

		defer eventTx.Rollback()

		for _, e := range events {
			_, err = eventTx.ExecContext(
				ctx,
				`INSERT INTO events (Filename, EventName, EventTime) 
				VALUES (?, ?, ?)`,
				filename, e.Name, e.Time)

			if err != nil {
				application.Get().Logger.Error(
					"writeToFile: Encountered an error while writing events transaction",
					"error", err,
				)

				return err
			}
		}

		if err := eventTx.Commit(); err != nil {
			application.Get().Logger.Error(
				"writeToFile: Encountered an error while committing events transaction",
				"error", err,
			)

			return err
		}
	} else {
		db.Exec(`
			INSERT INTO videos (Filename, Champion, KDA, Gamemode, Result)
			VALUES (?, ?, ?, ?, ?)`,
			filename, champ, "0/0/0", mode, result)
	}

	db.Close()
	return nil
}

func getGameResult(client *http.Client) (result string, err error) {
	time.Sleep(5 * time.Second)

	settings, err := NewSettingsService().ReadSettings()

	if err != nil {
		return "", err
	}

	var apiResponse map[string]any
	puuid := settings["puuid"]

	if puuid == "" {
		bodyJSON, err := json.Marshal(map[string]any{"username": settings["username"], "tagline": settings["tagline"]})

		if err != nil {
			application.Get().Logger.Error(
				"writeToFile: Failed to marshal body for requesting PUUID!",
				"error", err,
			)

			return "", err
		}

		resp, err := client.Post("https://cxnf2smlr4hax5zunln6dte5iq0sobsi.lambda-url.us-east-2.on.aws/getpuuid", "application/json", bytes.NewReader(bodyJSON))

		if err != nil {
			application.Get().Logger.Error(
				"getGameResult: Failed to POST request for user PUUID!",
				"error", err,
			)

			return "", err
		}

		defer resp.Body.Close()

		if resp.StatusCode == http.StatusOK {
			err = json.NewDecoder(resp.Body).Decode(&apiResponse)

			if err != nil {
				application.Get().Logger.Error(
					"getGameResult: Failed to decode API response for User's PUUID!",
					"error", err,
				)

				return "", err
			}

			settings["puuid"] = apiResponse["puuid"]
		}

		err = NewSettingsService().UpdateSettings(settings)

		if err != nil {
			application.Get().Logger.Error(
				"getGameResult: Failed to update settings",
				"error", err,
			)

			return "", err
		}
	}

	// request whether latest game was a win or loss
	bodyJSON, err := json.Marshal(
		map[string]any{
			"username": settings["username"],
			"tagline":  settings["tagline"],
			"puuid":    settings["puuid"],
		},
	)

	if err != nil {
		application.Get().Logger.Error(
			"getGameResult: Failed to marshal body for requesting game result!",
			"error", err,
		)

		return "", err
	}

	resp, err := client.Post("https://cxnf2smlr4hax5zunln6dte5iq0sobsi.lambda-url.us-east-2.on.aws/getmatchresult", "application/json", bytes.NewReader(bodyJSON))

	if err != nil {
		application.Get().Logger.Error(
			"getGameResult: Failed to POST request for game result!",
			"error", err,
		)

		return "", err
	}

	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		err = json.NewDecoder(resp.Body).Decode(&apiResponse)

		if err != nil {
			application.Get().Logger.Error(
				"getGameResult: Failed to decode API response for match result!",
				"error", err,
			)

			return "", err
		}
	}

	result, ok := apiResponse["result"].(string)

	if ok {
		return result, nil
	} else {
		return "", errors.New("Failed to convert result key of Riot API response to string.")
	}
}
