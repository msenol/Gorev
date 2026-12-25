# Gorev Docker Guide

> **Version**: This documentation is valid for v0.18.1
> **Last Updated**: December 23, 2026

Gorev runs in a container as one server for every assistant and every browser which reaches it: it serves the Web UI,
the REST API and its tools over MCP. This guide builds the image, runs the server, connects an assistant on the host
to it and keeps its data.

No registry holds an image of Gorev: in a clone of the repository, the `docker-compose.yml` at its root builds the
image from the `Dockerfile` next to it, which compiles the Web UI and the server, and runs the result.

## 📋 Prerequisites

- Docker with its compose plugin (`docker compose`)
- A clone of the repository, for the build

## 🚀 Quick Start

The `docker-compose.yml` at the root of the repository starts the server in centralized mode: one database for
every workspace, kept in a volume.

```bash
git clone https://github.com/msenol/Gorev.git
cd Gorev
docker compose up -d
```

The first start builds the image, which takes a few minutes. The container is named `gorev-server`, and a few seconds
after it is up its health check passes:

```text
$ docker compose ps --format 'table {{.Name}}\t{{.Status}}'
NAME            STATUS
gorev-server    Up 9 seconds (healthy)
```

Then, on the host:

```bash
curl http://localhost:5082/api/v1/health
```

```json
{"status":"ok","time":1798003150}
```

- The Web UI: `http://localhost:5082`
- The REST API: `http://localhost:5082/api/v1`
- The logs of the server: `docker compose logs -f`

Two settings of the compose file to look at are the published port and the language: the Configuration section
below describes both.

## 🤖 Connect an AI Assistant

The server in the container speaks MCP over HTTP. An assistant on the host reaches it through the proxy of the
binary: in remote mode the proxy connects to a server which already runs and forwards its tools. The configuration of
the assistant names `mcp-proxy` and the port published on the host:

```json
{
  "mcpServers": {
    "gorev": {
      "command": "npx",
      "args": ["-y", "@mehmetsenol/gorev-mcp-server@latest", "mcp-proxy"],
      "env": {
        "GOREV_MCP_CONNECTION_MODE": "remote",
        "GOREV_API_PORT": "5082",
        "GOREV_LANG": "en"
      }
    }
  }
}
```

`GOREV_API_PORT` is the port on the host, the first number under `ports` in the compose file. It can be left out
while it is `5082`. Checked against a running container, this connection lists the 27 tools.

The proxy also has a docker mode, which starts the compose file itself but needs the standalone command
`docker-compose`: where Docker comes with the plugin `docker compose` only, start the container as above and use
remote mode. [MCP Configuration Examples](../MCP_CONFIGURATION.md) describes the docker mode.

## 🛠️ Run the Image Without Compose

```bash
docker build -t gorev:latest .
docker run -d --name gorev \
  -p 127.0.0.1:5082:5082 \
  -v gorev-workspace:/workspace \
  -e GOREV_LANG=en \
  gorev:latest
```

`make docker-build` at the root of the repository runs `docker compose build`, which builds the same image under the
name `gorev:latest`. The binary in it knows the version of `gorev-mcpserver/Makefile` and the time of the build;
`--build-arg GIT_COMMIT=$(git rev-parse HEAD)` adds the commit to `gorev version`. Without a command the image runs
`gorev serve --api-port 5082` in local mode: its database is `/workspace/gorev.db` in the container, so a volume on
`/workspace` is what keeps it. Without `GOREV_LANG` the server answers in Turkish.

```bash
docker stop gorev
docker rm -v gorev
```

`docker rm -v` also removes the anonymous volume of the image; the named one, `gorev-workspace`, keeps the database.

## 🗄️ Data

### Where the database is

- With the compose file, in centralized mode: `/data/gorev.db`, in the volume `gorev-centralized-data`.
- With the default command of the image, in local mode: `/workspace/gorev.db`.

While the server runs, the database is three files, `gorev.db`, `gorev.db-wal` and `gorev.db-shm`. Copy them only
while the server is stopped, or use the tools below.

### Backup and restore

The tools `gorev_export` and `gorev_import` move the data of a workspace through a JSON file. They run inside the
container, on its database:

```bash
docker compose exec -e GOREV_LANG=en gorev /usr/local/bin/gorev mcp call gorev_export output_path=/data/backup.json
docker cp gorev-server:/data/backup.json ./backup.json
```

```text
✅ Export successful!

📄 **json format**: /data/backup.json
📊 **Statistics**:
- Tasks: 1
- Projects: 1
- Tags: 1
- Templates: 0
```

A backup comes back the same way:

```bash
docker cp ./backup.json gorev-server:/data/backup.json
docker compose exec -e GOREV_LANG=en gorev /usr/local/bin/gorev mcp call gorev_import file_path=/data/backup.json
```

```text
✅ **Import completed successfully**

📊 **Statistics**
- Imported tasks: 1
- Imported projects: 1
- Imported tags: 1
- Imported templates: 0
```

An import never replaces the data of the workspace. A record which exists already is skipped; `conflict_resolution=overwrite`
replaces it with the version of the file. The parameters of both tools are in the
[MCP Tools Reference](../api/MCP_TOOLS_REFERENCE.md).

### Remove the data

`docker compose down` removes the container and keeps the volume. `docker compose down -v` removes the volume too:
the database is gone.

## 🔧 Configuration

The server in the container reads these environment variables. The compose file sets the first three, and its
`command` passes `--api-port 5082`:

| Variable | Value | Meaning |
|----------|-------|---------|
| `GOREV_LANG` | `tr` | The language of the answers and of the Web UI: `tr` or `en` |
| `GOREV_MODE` | `centralized` | `centralized`: one database, the records of a workspace under its workspace ID. `local`: one database per workspace |
| `GOREV_DB_PATH` | `/data/gorev.db` | The database file |
| `GOREV_API_PORT` | `5082` | The port of the API, the default of the flag `--api-port` |
| `GOREV_WORKSPACE_ID` | `default` | The workspace of centralized mode, when the client names none |
| `GOREV_SECRET_KEY_FILE` | `/data/ai.key` | The file which holds the key that seals the keys of the AI providers. The image puts it in the volume, so that the AI configurations keep working when the container is made again |

No variable selects a log level: the flag `--debug` in the `command` of the compose file is the switch, and a
container writes its logs to the output of `docker compose logs`. The variables the server reads are in the
[REST API Reference](../api/reference.md#environment-variables).

Two settings of the compose file to look at:

- **The port.** `"127.0.0.1:5082:5082"` publishes the API on the host only, since the REST API has no login.
  `5082:5082` publishes it on every interface of the host, for the other machines of a network. In the container
  the server listens on every interface (`GOREV_API_HOST=0.0.0.0` in the image), so that a published port of the
  host reaches it.
- **The language.** `GOREV_LANG=tr` makes the server answer in Turkish; `en` makes it answer in English.

After a change to the file, `docker compose up -d` applies it.

## 🧰 Work With the Server in the Container

`docker compose exec` runs the commands of the binary inside the container, on its database; in the image the
binary is `/usr/local/bin/gorev`, and `gorev` before it is the name of the service:

```bash
docker compose exec gorev /usr/local/bin/gorev version
docker compose exec gorev /usr/local/bin/gorev mcp list-tasks
docker compose exec gorev /usr/local/bin/gorev mcp projects
```

The other commands and the tools are in the [Quick Start Guide](../guides/getting-started/quick-start.md) and in the
[MCP Tools Reference](../api/MCP_TOOLS_REFERENCE.md).

## 🔍 Troubleshooting

### The port is in use on the host

Publish another one: `"5083:5082"` under `ports` in the compose file. The assistant then needs `GOREV_API_PORT=5083`.

### The assistant cannot connect

- `docker compose ps` must show the container as `up`; `docker compose logs` says why it is not.
- `GOREV_API_PORT` in the configuration of the assistant is the port on the host.

### The build fails

The build downloads the dependencies of the Web UI and of the server: it needs the network.

## 📚 Related Documentation

- [Installation Guide](../guides/getting-started/installation.md)
- [MCP Configuration Examples](../MCP_CONFIGURATION.md)
- [MCP Tools Reference](../api/MCP_TOOLS_REFERENCE.md)
