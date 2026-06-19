# vibeEmbyPlayer

vibeEmbyPlayer is a cross-platform desktop Emby client built with Wails, Go, React, TypeScript, and Ant Design.

> This project was completed entirely with AI assistance. All planning, code, UI implementation, backend services, and documentation in this repository were generated through AI-driven development.

## Features

- Log in to Emby servers with username and password.
- Manage multiple Emby accounts.
- Configure an independent HTTP / HTTPS proxy for each account.
- Browse Emby libraries and deduplicated series entries.
- View continue-watching items from the Emby server.
- Open media detail pages with poster, backdrop, overview, genres, cast, seasons, episodes, and similar items.
- Play media through mpv, controlled by the Go backend.
- Forward playback streams through a local Go proxy for traffic and watch-time statistics.
- Store playback statistics in local SQLite at `/data/stats.db`.

## Architecture

```text
React + Ant Design UI
        |
Wails bridge
        |
Go service layer
        |
Emby API / local stream proxy / mpv IPC
        |
mpv process
```

The frontend only handles display and user actions. Emby API access, playback startup, local proxying, statistics, and mpv process control are handled by the Go backend.

## Tech Stack

- Wails
- Go
- React
- TypeScript
- Ant Design
- SQLite
- mpv JSON IPC

## Local Data

Runtime files are stored under the application working directory:

- `/config` for account and application configuration.
- `/data/stats.db` for playback statistics.

These paths are intentionally ignored by git.

## Development

Install dependencies first:

```bash
cd frontend
npm install
```

Run the app in development mode:

```bash
wails dev
```

If `wails` is not installed globally, run:

```bash
go run github.com/wailsapp/wails/v2/cmd/wails@v2.12.0 dev
```

## Build

```bash
wails build
```

Or without a global Wails install:

```bash
go run github.com/wailsapp/wails/v2/cmd/wails@v2.12.0 build
```

## Verification

```bash
go test ./...
cd frontend
npm run build
```

## Notes

- mpv is the only playback engine.
- The frontend does not directly access media streams.
- WebDav and SMB are currently UI placeholders only.
