## Launching

Run each in its own terminal, starting from the folder that contains `obfuscate-client/`.

```bash
# Backend (http://localhost:8080)
cd obfuscate-client/backend
go run ./cmd/obfuscate

# Frontend
cd obfuscate-client/apps/desktop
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
| POST | `/api/instances/create` | `name`, `version` | Creates an instance. |
| POST | `/api/instances/delete` | `name` (folder name) | Deletes an instance. |
| POST | `/api/instances/launch` | `name`, `version`, `loader`, `instance_location` (folder name) | Starts Minecraft. |
| POST | `/api/instances/open` | `name` (folder name), `version`, `loader` | Opens the instance folder. |
| GET | `/api/fabric/versions` | `?mcVersion=1.21.11` | Lists Fabric loader versions. |
| POST | `/api/fabric/install` | `instance` (folder name), `loaderVersion` | Installs Fabric on an instance. |

POST routes take a JSON body.

### Example

```bash
curl -X POST http://localhost:8080/api/instances/launch \
  -H "Content-Type: application/json" \
  -d '{"name":"lol","version":"1.21.11","loader":"vanilla","instance_location":"lol"}'
```

### Responses

Successful requests return JSON, though the fields differ between routes. Errors are usually plain text with a 4xx or 5xx status.

A successful launch only means Java started. If the game crashes afterward, check the backend terminal.

### Launch requirements

- The instance's Minecraft files must be downloaded, including `launch.json`.
- Fabric instances also need `fabric.json`, which the install route creates. Install Fabric after downloading Minecraft.
- The launcher reads the version, loader and memory settings from `instance.json`, not from the request.

### Adding a route

1. Write a handler: `func Name(w http.ResponseWriter, r *http.Request)`.
2. Register it in `RegisterRoutes`, for example `mux.HandleFunc("POST /api/thing", pkg.Name)`.
3. Add a matching line to `api` in `src/api.ts`.