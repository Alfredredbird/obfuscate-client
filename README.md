# OBFUSCATE Backend

The Go server behind the OBFUSCATE Minecraft Java launcher. The Electron and React client handles what you see; this server handles the files and processes: downloading the game, managing instances and mods, and starting Java.

```text
Electron / React client  ── HTTP (:8080) ──  Go server  ── files ──  instances/
                                                 │
                                                 ├── Mojang and Fabric servers
                                                 └── java (the game)
```

## Core features

- Create, list and delete instances, and open their folders.
- Download the client, assets and libraries from Mojang, checking SHA-1 hashes.
- Install the Fabric loader.
- List mods, serve their icons and delete them.
- Launch the game.

Not built yet: Microsoft sign-in, and use of the config settings.

## Getting started

You need Go 1.22 or newer, and `java` on your `PATH`. Minecraft 1.21.11 needs Java 21.

```bash
cd obfuscate-client/backend
go run ./cmd/obfuscate
```

Run it from `backend/`, because all paths are relative to it. At startup the server stops unless these exist: `../apps`, `../backend`, `../build`, `../docs`, `../instances`, `../config` and a valid `../config/config.json`.

## Folder guide

```text
backend/
├── cmd/obfuscate/main.go   Startup checks, config loading, starts the API
├── internal/
│   ├── api/                Routes and server setup
│   ├── instances/          Create, list and delete instances
│   ├── downloads/          Version manifest, client, assets, libraries
│   ├── launcher/           Builds the Java command and starts the game
│   ├── functions/          Mods, mod icons, opening folders
│   ├── security/           File checksums
│   ├── config/             Settings structure
│   ├── accounts/           Microsoft sign-in (empty placeholder)
│   └── minecraft/          Empty placeholders
├── networking/             Fabric versions and installation
└── go.mod
```

Code under `internal/` can only be imported from within this module. Download logic lives in `downloads/`, not `minecraft/`.

`GetSHA256Checksum` in `security/` currently calculates **SHA-1** despite its name.

## How things work

### Creating an instance

1. Makes `instances/<name>/`.
2. Finds the version in Mojang's manifest and reads its metadata.
3. Downloads `client.jar`, the assets and the libraries for your OS.
4. Writes `launch.json` (classpath and asset index) and `instance.json`.

The request stays open until the downloads finish. New instances are vanilla, with 2048 MB minimum and 4096 MB maximum memory.

### Installing Fabric

Downloads the loader's libraries, writes `fabric.json`, creates `mods/` and sets `loader` to `fabric` in `instance.json`. Fabric API is a separate mod that you add yourself.

### Launching

The launcher reads `instance.json` and `launch.json`, plus `fabric.json` for Fabric, then runs `java` with `.minecraft` as the working folder. It currently uses a placeholder account for local testing, so online servers reject it.

The `javaVersion` field and the `javaPath` setting are not used yet.

## Instance layout

```text
instances/<name>/
├── instance.json            Name, version, loader, memory
└── .minecraft/
    ├── assets/              Sounds, languages and other assets
    ├── libraries/           Java libraries
    ├── mods/                Mod .jar files
    │   └── mod_cache/       Cached mod details
    └── versions/<version>/
        ├── client.jar
        ├── launch.json
        └── fabric.json      Fabric instances only
```

## API

| Method | Route | Purpose |
|---|---|---|
| GET | `/api/health` | Health check |
| GET | `/api/info` | Backend version |
| GET | `/api/instances` | List instances |
| POST | `/api/instances/create` | Create (`name`, `version`) |
| POST | `/api/instances/delete` | Delete (`name`) |
| POST | `/api/instances/launch` | Launch (`instance_location`) |
| POST | `/api/instances/open` | Open folder (`name`) |
| GET | `/api/instances/{name}/mods` | List mods |
| GET | `/api/instances/{name}/mods/{mod}` | Mod icon |
| DELETE | `/api/instances/{name}/mods/delete/{checksum}` | Delete a mod |
| GET | `/api/fabric/versions?mcVersion=` | Loader versions |
| POST | `/api/fabric/install` | Install (`instance`, `loaderVersion`) |

## Troubleshooting

| Problem | Likely cause |
|---|---|
| Server exits at startup | A required folder or `config.json` is missing, or you started it outside `backend/`. |
| Instance list fails to load | A folder in `instances/` has no valid `instance.json`, for example after a failed download. |
| `ClassNotFoundException` | `launch.json` or libraries are missing. |
| `UnsupportedClassVersionError` | Your Java is too old. |

## Known security gaps

Use this only for local development until these are fixed.

- The server listens on all network interfaces with no authentication. Setting `Addr` to `127.0.0.1:8080` limits it to your computer.
- The create, delete and open routes don't validate instance names. An empty name or `..` sent to delete can remove far more than one instance.

## Adding a feature

1. Write the handler in the matching package.
2. Register it in `internal/api/api.go`.
3. Add the call to the client's `src/api.ts`.
4. Update this README.