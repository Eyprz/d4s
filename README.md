# d4s
SRv6-DASH4SFC (Dashboard for Service Function Chaining) is a system that dynamically controls and visualizes Service Function Chaining (SFC) over SRv6.  
This repository contains the frontend (SvelteKit), the backend (Go), and a Docker Compose environment that manages local development and mock environments in one place.

## Profiles
Switch the `--profile` option of `docker compose` to choose the environment that fits your purpose.

| Profile | Purpose | Main containers |
| :--- | :--- | :--- |
| **`prod`** | **Production (recommended)**<br>The lightest and most robust setup, intended for autonomous operation. | `ui` (with Nginx), `api` (Go binary) |
| **`full`** | **Full development**<br>For developing both the frontend and the backend. | `ui-full`, `api-full`, `nginx-full` |
| **`full-dummy`** | **Full development (all dummy data)**<br>Tests every state (nodes / links) with dummy data, without any external system. | `ui-full`, `api-all-dummy`, `nginx-full` |
| **`full-node-dummy`** | **Full development (dummy nodes only)**<br>Injects dummy data for node states only and works with the real environment for the rest. | `ui-full`, `api-node-dummy`, `nginx-full` |
| **`mock`** | **Mock for UI development**<br>An API mock server generated from OpenAPI with Prism, dedicated to UI development. | `mock-api`, `nginx-mock` |

## Getting Started

### 1. Production
A production setup that serves prebuilt static files and an optimized binary, with all routing in Nginx.  
```bash
docker compose --profile prod up -d --build
```
### 2. Development
Enables Svelte hot reload and automatic Go recompilation with `air`. Choose the profile that fits your purpose.

```bash
# Standard full development environment
docker compose --profile full up -d --build

# Dummy data environment without external dependencies
docker compose --profile full-dummy up -d --build
```
* **UI:** `http://localhost:5173`
* **API (through Nginx):** `http://localhost:8080/api/`

### 3. Mock
Use this to develop the UI against a mock API based on the OpenAPI specification (`docs/openapi.yaml`) without waiting for the backend.

```bash
docker compose --profile mock up -d
```
* **API (mock):** `http://localhost:8080/`

## Stopping and Cleaning Up

Stop and remove the containers of the profile you started. Add `-v` to also remove the volumes (such as `node_modules`).

```bash
# Stop and remove
docker compose --profile <profile_name> down

# Reset completely, including volumes
docker compose --profile <profile_name> down -v
```

## Architecture Highlights

* **Zero-touch production operation:** The production (`prod`) profile puts UI delivery and the reverse proxy to the API into a single Nginx container for maintainability and robustness.
* **Routing with network aliases:** With `aliases: - api` on the `default` network, requests go to the real Go API, the dummy API, or the mock API depending on the started profile, without changing the Nginx configuration.
* **Hot-reloaded configuration:** The backend (`api`) watches `config/config.yaml` and, without a restart, updates its internal state (polling interval, topology settings, etc.) and broadcasts it.
