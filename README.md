# OBFUSCATE — Project Structure

**OBFUSCATE** is a privacy-focused Minecraft Java launcher built with Electron and TypeScript for the desktop interface and Go for the backend engine.

The repository follows a modular architecture that separates frontend presentation, backend functionality, build tooling, documentation, and instance templates.

---

## Launching

Backend: 'go run ./obfuscate-client/backend/cmd/obfuscate'
Front: 'cd obfuscate-client/backend' 'npm run dev'

## Repository Layout

```text
obfuscate-client/
│
├── apps/
│   └── desktop/
│       ├── electron/
│       │   ├── main.ts
│       │   ├── preload.ts
│       │   └── security.ts
│       │
│       ├── src/
│       │   ├── components/
│       │   ├── pages/
│       │   ├── hooks/
│       │   ├── services/
│       │   ├── styles/
│       │   └── assets/
│       │
│       ├── package.json
│       └── tsconfig.json
│
├── backend/
│   ├── cmd/
│   │   └── obfuscate/
│   │       └── main.go
│   │
│   ├── internal/
│   │   ├── accounts/
│   │   ├── config/
│   │   ├── downloads/
│   │   ├── instances/
│   │   ├── ipc/
│   │   ├── launcher/
│   │   ├── minecraft/
│   │   ├── security/
│   │   └── system/
│   │
│   ├── pkg/
│   ├── go.mod
│   ├── go.sum
│   └── README.md
│
├── build/
│   ├── linux/
│   ├── windows/
│   ├── macos/
│   └── scripts/
│
├── docs/
│   ├── architecture.md
│   ├── privacy-policy.md
│   ├── security-model.md
│   ├── threat-model.md
│   └── project-structure.md
│
├── instances/
│   └── example/
│       └── instance.json
│
├── .gitignore
├── LICENSE
└── README.md
```

---

## Directory Overview

### `apps/` — Desktop Application

Contains the user-facing applications that make up OBFUSCATE.

#### `desktop/` — Electron Application

The primary graphical interface, responsible for application presentation, navigation, and user interaction.

| Directory / File | Responsibility |
|---|---|
| `electron/` | Electron main process and desktop integration. |
| `main.ts` | Application lifecycle and window management. |
| `preload.ts` | Secure communication bridge between Electron and the frontend. |
| `security.ts` | Desktop security configuration and protections. |
| `src/` | Frontend application source code. |
| `components/` | Reusable interface components. |
| `pages/` | Application screens and navigation views. |
| `hooks/` | Custom React hooks and shared frontend logic. |
| `services/` | Services responsible for communicating with the Go backend. |
| `styles/` | Global styles, themes, and UI styling. |
| `assets/` | Images, icons, fonts, and other static resources. |
| `package.json` | Frontend dependencies and development scripts. |
| `tsconfig.json` | TypeScript compiler configuration. |

### `backend/` — Go Backend Engine

Contains the core application logic. The backend is written in Go and operates independently of Electron.

#### `cmd/` — Application Entry Points

Contains executable application entry points.

- `obfuscate/` — Main OBFUSCATE backend executable.
- `main.go` — Initializes the backend and starts its application services.

#### `internal/` — Core Backend Modules

Contains private Go packages responsible for the application's functionality.

| Package | Responsibility |
|---|---|
| `accounts/` | Microsoft authentication, account management, and session handling. |
| `config/` | Application preferences, configuration, and settings management. |
| `downloads/` | Download management, integrity verification, and file handling. |
| `instances/` | Minecraft instance creation, configuration, management, and deletion. |
| `ipc/` | Communication protocol between Electron and the Go backend. |
| `launcher/` | Minecraft process management, JVM arguments, and launch orchestration. |
| `minecraft/` | Version manifests, game assets, libraries, and Minecraft metadata. |
| `security/` | Security controls, credential protection, validation, and privacy functionality. |
| `system/` | Operating system detection, Java discovery, filesystem operations, and platform-specific functionality. |

#### Additional Backend Files

| File / Directory | Responsibility |
|---|---|
| `pkg/` | Reusable Go packages intended for external use. |
| `go.mod` | Go module definition and dependency management. |
| `go.sum` | Dependency checksum verification. |
| `README.md` | Backend-specific documentation. |

Application-specific implementation should remain inside `internal/` unless there is a clear reason to expose a reusable package.

### `build/` — Build & Distribution

Contains platform-specific packaging configurations, build scripts, and release tooling.

| Directory | Responsibility |
|---|---|
| `linux/` | Linux packaging and distribution configurations. |
| `windows/` | Windows packaging and distribution configurations. |
| `macos/` | macOS packaging and distribution configurations. |
| `scripts/` | Cross-platform compilation, build automation, and release scripts. |

Generated executables and installers should generally be treated as build artifacts rather than committed source files.

### `docs/` — Project Documentation

Contains technical specifications, architectural documentation, and security policies.

| Document | Description |
|---|---|
| `architecture.md` | Application architecture, component relationships, and communication design. |
| `privacy-policy.md` | Privacy principles, data collection, storage, and handling practices. |
| `security-model.md` | Security controls, trust boundaries, and security assumptions. |
| `threat-model.md` | Identified threats, attack surfaces, risks, and mitigation strategies. |
| `project-structure.md` | Repository organization and directory responsibilities. |

### `instances/` — Instance Templates

Contains example Minecraft instance configurations and templates.

- `example/` — Example Minecraft instance.
- `instance.json` — Instance metadata, including Minecraft version, mod loader, Java settings, and other non-secret configuration.

**Note:** Actual user instances, game files, and credentials should be stored in the user's application data directory rather than the source repository.

---

## Root Files

| File | Description |
|---|---|
| `.gitignore` | Excludes generated files, local configuration, secrets, and other files that should not be tracked. |
| `LICENSE` | Defines the project's licensing terms. |
| `README.md` | Project overview, features, installation instructions, and development documentation. |

---

## Architectural Principles

OBFUSCATE follows several core architectural principles designed to maintain a secure, maintainable, and cross-platform application.

| Principle | Implementation |
|---|---|
| **Backend Independence** | The Go backend operates independently of Electron. |
| **Separation of Concerns** | Electron handles presentation; Go handles application logic. |
| **Least Privilege** | Components receive only the permissions they require. |
| **Secure Storage** | Credentials use operating-system-native secure storage. |
| **Cross-Platform Support** | Backend supports Linux, Windows, and macOS. |
| **Modular Design** | Features are separated into independently maintainable packages. |
| **Reproducible Builds** | Dependencies and build processes are controlled and documented. |

---

## Application Architecture

OBFUSCATE separates its desktop interface from its backend engine.

```text
                  OBFUSCATE
                      │
           ┌──────────┴──────────┐
           │                     │
       ELECTRON                GO BACKEND
       Frontend                Core Engine
           │                     │
      React / TS             Application Logic
           │                     │
           └──────────┬──────────┘
                      │
                 JSON IPC
                      │
           ┌──────────┼──────────┐
           │          │          │
        Accounts   Instances   Launcher
           │          │          │
           └──────────┼──────────┘
                      │
               Operating System
```

**Electron** is responsible for the graphical interface and user interaction.

**Go** is responsible for the underlying application functionality, including Minecraft management, authentication, downloads, instance handling, and process execution.

This separation allows OBFUSCATE to maintain a lightweight frontend while keeping its core functionality independent, modular, and easier to audit.
