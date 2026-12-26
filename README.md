# League LiveClient Markers
LiveClient uses [OBS Advanced Scene Switcher](https://obsproject.com/forum/resources/advanced-scene-switcher.395/) (and [OBS Websocket](https://github.com/obsproject/obs-websocket)) to automatically save the time you get kills, deaths, and assists in a League of Legends game!

It connects to OBS Websocket to get the status and output path of the active recording, and Riot's [Live Client API](https://developer.riotgames.com/docs/lol#game-client-api_live-client-data-api) to get the player's username, chosen champion, and events that occur throughout the game. Once League of Legends is closed, events are filtered to find ones that only include you, and are then saved to a SQLite database!

You can also save custom markers during League games with a custom hotkey (CTRL + F1).

This project also has a GUI made with [Wails](https://wails.io/)! Through the GUI, you can watch all of your recordings, view events associated to those recordings, and clip them.

> [!WARNING]
> This program has only been tested on Windows 10 and 11 x64! It doesn't work on other operating systems.

---

## Installation

1. Download and run the latest installer in the [Releases tab](https://github.com/ganyuun/League-LiveClient-Markers/releases)

2. If preferred, enable the option to open OBS Portable on startup to make sure your games are recorded. Otherwise, you must open it before you get into a game!

3. Enable OBS Websocket (required for LiveClient to function!)

To enable OBS Websocket after installation, open OBS, then go to Tools > WebSocket Server Settings > Enable WebSocket Server, and allow OBS through only private network firewalls *(not public)*! If the Windows Security Alert doesn't pop up after clicking apply and OK, you might have to close and reopen OBS.

Lastly, OBS portable is set up to minimize to tray! Try to minimize it instead of closing it, or LiveClient won't record your games automatically!

Before trying out LiveClient in real games, make sure it works first by testing it in Practice Tool and killing a bot a couple times to save events! If the GUI pops up a little after you leave the game and the VOD shows up in the list, the app is working correctly.