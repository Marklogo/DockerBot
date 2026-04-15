<p align="center">
  <img src="resources/DockerBot.png" width="200" alt="DockerBot Logo" />
</p>

# 🤖 DockerBot
---
DockerBot is a lightweight Telegram bot that allows you to manage your Docker containers remotely.

It provides an interactive interface directly in Telegram to:

- List running and stopped containers
- Inspect container details
- Start, stop, restart and pause containers
- View container logs
- Navigate using inline buttons

Designed for simplicity, low resource usage and easy deployment on home servers or VPS environments.

---

## ⚙️ Environment variables

| Variable | Description |
|----------|------------|
| `DOCKERBOT_TOKEN` | Telegram bot token (required) |
| `DOCKERBOT_LOCALE` | Language for UI (`en`, `es`) |
| `DOCKERBOT_WEBHOOKURL` | Webhook URL (if using webhook mode instead of polling) |
| `DOCKERBOT_WEBHOOK_TOKEN` | Secret token for webhook validation |
| `DOCKERBOT_LOGS_LVL` | Log level (`DEBUG`, `INFO`, `WARN`, `ERROR`) |
| `DOCKER_HOST` | Docker endpoint (e.g. `unix:///var/run/docker.sock` or `tcp://docker-proxy:2375`) |

---

## 🐳 Docker Compose example

```yaml
version: "3.9"

services:
  dockerbot:
    image: marklogo/dockerbot:latest
    container_name: dockerbot

    # 📦 Environment configuration
    environment:
      # Telegram bot token (REQUIRED)
      - DOCKERBOT_TOKEN=your_telegram_token_here

      # 🌐 Language (default: en)
      - DOCKERBOT_LOCALE=en

      # 🔗 Webhook configuration (optional)
      # If not set → bot will run in polling mode
      - DOCKERBOT_WEBHOOKURL=
      - DOCKERBOT_WEBHOOK_TOKEN=

      # 🪵 Logging level
      - DOCKERBOT_LOGS_LVL=INFO

      # 🐳 Docker endpoint
      # Default (local socket):
      - DOCKER_HOST=unix:///var/run/docker.sock

      # Alternative (remote docker or proxy):
      # - DOCKER_HOST=tcp://docker-proxy:2375

    volumes:
      # 🐳 Docker socket (required for local Docker access)
      - /var/run/docker.sock:/var/run/docker.sock

      # 🕒 Sync timezone (optional but recommended)
      - /etc/timezone:/etc/timezone:ro
      - /etc/localtime:/etc/localtime:ro

    restart: unless-stopped

``` 
## 🤖 Usage

DockerBot can be used in two ways inside Telegram:

### 🧭 Interactive UI (recommended)

```bash
/docker
```
Opens an interactive interface with buttons to:
📦 List containers
🔍 View details
▶️ Start / ⏹️ Stop / 🔄 Restart / ⏸️ Pause / 🔂 Unpause
📜 View logs
🔄 Refresh data

### 💬 Direct commands
```
/docker list -> List containers
/docker info [container] -> Container info
/docker [start|stop|restart|pause|unpause] [container] -> Actions
/docker logs [container] [--tail] -> View logs 

Other commands
/autoconfig -> Set defaults Telegram data bot (Img, Desc, Bio)
/start -> Welcome message
/help -> Help message
