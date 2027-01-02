<div align="center">
  <h1>Call Bell</h1>
  <br />
  <a href="https://github.com/ImOverlord/call-bell/issues/new?assignees=&labels=bug&template=01_BUG_REPORT.md&title=bug%3A+">Report a Bug</a>
  ·
  <a href="https://github.com/ImOverlord/call-bell/issues/new?assignees=&labels=enhancement&template=02_FEATURE_REQUEST.md&title=feat%3A+">Request a Feature</a>
  .
  <a href="https://github.com/ImOverlord/call-bell/issues/new?assignees=&labels=question&template=04_SUPPORT_QUESTION.md&title=support%3A+">Ask a Question</a>
</div>

<div align="center">
<br />

[![Project license](https://img.shields.io/github/license/ImOverlord/call-bell.svg?style=flat-square)](LICENSE)

[![Pull Requests welcome](https://img.shields.io/badge/PRs-welcome-ff69b4.svg?style=flat-square)](https://github.com/ImOverlord/call-bell/issues?q=is%3Aissue+is%3Aopen+label%3A%22help+wanted%22)
[![code with love by ImOverlord](https://img.shields.io/badge/%3C%2F%3E%20with%20%E2%99%A5%20by-ImOverlord-ff1414.svg?style=flat-square)](https://github.com/ImOverlord)

</div>

---

# About

A simple web application that provides a customizable call bell interface with notification capabilities. It supports multiple notification backends (Slack, Mattermost, ntfy and Chatto) and can be easily configured to display custom buttons with different messages. When a button is clicked, it not only sends a notification but also displays a random response (a joke by default) on the interface.

## Prerequisites

- Go 1.21 or later
- Docker (optional, for containerized deployment)
- A notification service (Slack, Mattermost or Chatto webhook URL, or an ntfy topic URL)

## Installation

### Docker

The application is available as a Docker image for both AMD64 and ARM64 architectures:

```bash
docker pull ghcr.io/imoverlord/call-bell:latest
```

## Configuration

1. Create a `config.json` file based on the example configuration:
```json
{
    "buttons": [
        {
            "type": "attention",
            "text": "✨Attention✨",
            "message": "Attention has been requested"
        },
        {
            "type": "hungry",
            "text": "😮Hungry😋",
            "message": "Food has been requested"
        }
        // Add more buttons as needed
    ]
}
```

Each button needs a `type`. Calls from a button without one are rejected, and a warning is logged at startup.

2. Set the required environment variables:
```bash
export NOTIFICATION_URL="your-webhook-url"
export NOTIFICATION_TYPE="slack"  # or "mattermost", "ntfy", "chatto"
export PORT="8080"  # or your preferred port
```

### Chatto

Chatto 0.5 or later is required.

1. In **Server Admin → Bots**, create a bot, grant it `message.post` and add it to the room.
2. On the bot's **Integrations** page, create an incoming webhook and select that room. The URL ends in `?room_id=...`.
3. Use that URL:

```bash
export NOTIFICATION_TYPE="chatto"
export NOTIFICATION_URL="https://chatto.example.com/webhooks/incoming/<credential>?room_id=<room-id>"
```

Each notification starts with `@all`, which mentions every member of the room.

The URL contains the webhook credential, so keep it secret.

## Usage

### Running the Application

1. Start the server:

```bash
docker run -d \
  --stop-timeout 10 \
  -p 8080:8080 \
  -e NOTIFICATION_URL="your-webhook-url" \
  -e NOTIFICATION_TYPE="slack" \
  -e PORT="8080" \
  -v $(pwd)/config.json:/config.json \
  ghcr.io/imoverlord/call-bell:latest
```

2. Access the web interface at `http://localhost:8080`

### Stopping the Application

On `SIGTERM` (sent by `docker stop`) or `SIGINT` (Ctrl+C), the application stops accepting requests and waits up to 9 seconds for the current calls to be sent and answered. A call fails if the notification service does not answer within 8 seconds.

Docker kills the container if it is still running after the stop timeout. This is usually 10 seconds, but some installations use less, which can cut off calls. `--stop-timeout 10` in the command above sets it explicitly.

### Features

- Support for Slack, Mattermost, ntfy and Chatto notifications
- Simple and intuitive web interface
- Random responses when buttons are clicked, jokes by default
- Customizable button messages and emojis
- Metrics endpoint for monitoring
- Multi-architecture Docker support

### Responses

The line shown after a click is picked at random from `responses/jokes.yaml`, which is read at startup. The file holds a list under the `responses` key:

```yaml
responses:
  - "How do you organize a space party? You planet."
  - "What do you call a fake noodle? An impasta."
```

A button can use its own file with the optional `responses` field, a YAML or JSON path. Relative paths are resolved from the working directory, which is `/` in the Docker image:

```json
{
    "type": "hungry",
    "text": "😮Hungry😋",
    "message": "Food has been requested",
    "responses": "responses/food.json"
}
```

With Docker, mount the file as well:

```bash
-v $(pwd)/food.json:/responses/food.json
```

Buttons without the field use `responses/jokes.yaml`. To replace those default lines, mount your file over it:

```bash
-v $(pwd)/my-responses.yaml:/responses/jokes.yaml
```

The application does not start if the file is missing, invalid, empty or contains a blank line.

### Environment Variables

| Variable | Description | Required | Default |
|----------|-------------|----------|---------|
| `NOTIFICATION_URL` | URL where notifications will be sent | Yes | - |
| `NOTIFICATION_TYPE` | Type of notification service (mattermost/slack/ntfy/chatto) | Yes | - |
| `PORT` | Port number the application will listen on | No | 9000 |

### API Endpoints

- `GET /`: Main web interface
- `POST /notify`: Send notifications (requires `type` query parameter, the `type` of a configured button)
  - `200`: the notification was sent
  - `400`: `type` is missing or empty, nothing is sent
  - `404`: `type` matches no button, nothing is sent
  - `500`: the notification could not be sent
- `GET /metrics`: Prometheus metrics endpoint
- `GET /health`: Health check endpoint (returns 200 OK when service is healthy)

## Development

### Building Docker Images

The project uses GoReleaser for building and publishing Docker images. To build locally:

```bash
export REGISTRY=ghcr.io
export IMAGE_NAME=call-bell
goreleaser release --snapshot --skip=publish --clean
```


## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

