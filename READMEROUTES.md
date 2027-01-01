## Launching

Run each in its own terminal, starting from the folder that contains `obfuscate-client/`.

```bash
# Backend (http://localhost:8080)
cd obfuscate-client/backend
go run ./cmd/obfuscate

# Frontend
cd obfuscate-client/apps/desktop/obfuscate
npm run dev
```

Start the backend from `backend/`: it finds instances using the relative path `../instances`.

---

## API Routes

Routes are registered in `RegisterRoutes`. In development, Vite forwards any `/api` request to the Go server (see `vite.config.ts`), and the frontend makes all its calls through `src/api.ts`.

```text
React button → src/api.ts → Vite proxy → Go route → handler
```

| Method | Route | Input | What it does |
|---|---|---|---|
| GET | `/api/health` | none | Checks that the API is running. |
| GET | `/api/info` | none | Returns the backend version. |
| GET | `/api/instances` | none | Lists all instances. |
| POST | `/api/instances/create` | `name`, `version` | Downloads Minecraft and creates a vanilla instance. Can take a while. |
| POST | `/api/instances/delete` | `name` (folder name) | Deletes an instance. |
| POST | `/api/instances/launch` | `name`, `version`, `loader`, `instance_location` (folder name) | Starts Minecraft. |
| POST | `/api/instances/open` | `name` (folder name), `version`, `loader` | Opens the instance folder. |
| GET | `/api/instances/{name}/mods` | `name` in the path | Lists the instance's mods. |
| GET | `/api/instances/{name}/mods/{mod}` | mod ID or name in the path | Returns a Fabric mod's icon (the image itself, not JSON). |
| DELETE | `/api/instances/{name}/mods/delete/{checksum}` | SHA-256 from the mod list | Deletes that mod. |
| GET | `/api/fabric/versions` | `?mcVersion=1.21.11` | Lists Fabric loader versions. |
| POST | `/api/fabric/install` | `instance` (folder name), `loaderVersion` | Installs Fabric on an instance. |

POST routes take a JSON body. In paths, `{name}` is the instance folder name.

### Example

```bash
curl -X POST http://localhost:8080/api/instances/launch \
  -H "Content-Type: application/json" \
  -d '{"name":"lol","version":"1.21.11","loader":"vanilla","instance_location":"lol"}'
```

### Mods

Mods are the `.jar` files in `.minecraft/mods`. Details and icons come from each jar's `fabric.mod.json`. Identical copies of a jar share a checksum, so deleting one removes them all.

```bash
curl http://localhost:8080/api/instances/lol/mods
curl -X DELETE http://localhost:8080/api/instances/lol/mods/delete/<checksum>
```

### Responses

Successful requests return JSON (except mod icons), though the fields differ between routes. Errors are usually plain text with a 4xx or 5xx status. The instance delete and open routes can report success even when they fail.

A successful launch only means Java started. If the game crashes afterward, check the backend terminal.

### Launch requirements

- The instance's Minecraft files must be downloaded, including `launch.json`.
- Fabric instances also need `fabric.json`, which the install route creates. Install Fabric after downloading Minecraft.
- The launcher reads the version, loader and memory settings from `instance.json`, not from the request.

### Adding a route

1. Write a handler: `func Name(w http.ResponseWriter, r *http.Request)`.
2. Register it in `RegisterRoutes`, for example `mux.HandleFunc("POST /api/thing", pkg.Name)`.
3. Add a matching line to `api` in `src/api.ts`.