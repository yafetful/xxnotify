# xxnotify

Lightweight notification relay service. Register an account, configure your own IM channels, and send notifications from your business systems via a single API.

## Features

- **Multi-channel delivery** — Telegram, Slack, Discord, Email
- **User-managed credentials** — Users bring their own bot tokens / webhook URLs
- **Concurrent multi-push** — One API call delivers to all configured channels simultaneously
- **Telegram auto-binding** — Just provide a bot token, send a verification code to the bot, done
- **Media attachments** — Send images and files along with text messages
- **Delivery logs** — Track every notification attempt with status and error details
- **Encrypted credential storage** — AES-256-GCM encryption for all sensitive data
- **Rate limiting** — Per-user token bucket rate limiting
- **Dual auth model** — JWT for management, API Key for notifications

## Quick Start

```bash
cp .env.example .env
# Edit .env with your own secrets

docker compose up --build -d
```

The service starts at `http://localhost:8080`.

## Usage

### 1. Register & Login

```bash
# Register
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"you@example.com","password":"your-password"}'

# Login → get JWT
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"you@example.com","password":"your-password"}'
```

### 2. Create API Key

```bash
curl -X POST http://localhost:8080/api/v1/keys \
  -H "Authorization: Bearer <JWT>" \
  -H "Content-Type: application/json" \
  -d '{"name":"my-server"}'
```

Save the returned key — it won't be shown again.

### 3. Configure Channels

**Telegram** (auto-binding flow):

```bash
curl -X POST http://localhost:8080/api/v1/channels \
  -H "Authorization: Bearer <JWT>" \
  -H "Content-Type: application/json" \
  -d '{"name":"my-tg","type":"telegram","config":{"bot_token":"YOUR_BOT_TOKEN"}}'
```

The API returns a verification code (e.g. `xxn-a1b2c3d4`). Send this code to your Telegram bot to complete the binding.

**Slack**:

```bash
curl -X POST http://localhost:8080/api/v1/channels \
  -H "Authorization: Bearer <JWT>" \
  -H "Content-Type: application/json" \
  -d '{"name":"my-slack","type":"slack","config":{"webhook_url":"https://hooks.slack.com/services/..."}}'
```

**Discord**:

```bash
curl -X POST http://localhost:8080/api/v1/channels \
  -H "Authorization: Bearer <JWT>" \
  -H "Content-Type: application/json" \
  -d '{"name":"my-discord","type":"discord","config":{"webhook_url":"https://discord.com/api/webhooks/..."}}'
```

**Email**:

```bash
curl -X POST http://localhost:8080/api/v1/channels \
  -H "Authorization: Bearer <JWT>" \
  -H "Content-Type: application/json" \
  -d '{"name":"my-email","type":"email","config":{"smtp_host":"smtp.gmail.com","smtp_port":587,"username":"you@gmail.com","password":"app-password","from":"you@gmail.com","to":["recipient@example.com"]}}'
```

### 4. Send Notifications

```bash
# Text only
curl -X POST http://localhost:8080/api/v1/notify \
  -H "X-API-Key: xxn_your_key" \
  -H "Content-Type: application/json" \
  -d '{"title":"Alert","message":"CPU usage above 90%","priority":"high"}'

# With attachment
curl -X POST http://localhost:8080/api/v1/notify \
  -H "X-API-Key: xxn_your_key" \
  -F "title=Report" \
  -F "message=Daily backup completed" \
  -F "file=@report.pdf"

# To specific channels only
curl -X POST http://localhost:8080/api/v1/notify \
  -H "X-API-Key: xxn_your_key" \
  -H "Content-Type: application/json" \
  -d '{"message":"Urgent!","channels":["my-tg","my-slack"]}'
```

### 5. View Delivery Logs

```bash
curl http://localhost:8080/api/v1/notify/logs \
  -H "X-API-Key: xxn_your_key"
```

## API Reference

### Public

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/v1/auth/register` | Register |
| POST | `/api/v1/auth/login` | Login, returns JWT |
| GET | `/health` | Health check |

### Management (JWT: `Authorization: Bearer <token>`)

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/v1/keys` | Create API key |
| GET | `/api/v1/keys` | List API keys |
| DELETE | `/api/v1/keys/:id` | Revoke API key |
| POST | `/api/v1/keys/:id/rotate` | Rotate API key |
| POST | `/api/v1/channels` | Create channel |
| GET | `/api/v1/channels` | List channels |
| GET | `/api/v1/channels/:id` | Get channel |
| PUT | `/api/v1/channels/:id` | Update channel |
| DELETE | `/api/v1/channels/:id` | Delete channel |

### Notifications (API Key: `X-API-Key: xxn_xxx`)

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/v1/notify` | Send notification |
| GET | `/api/v1/notify/logs` | View delivery logs |

### Webhook

| Method | Path | Description |
|--------|------|-------------|
| POST | `/webhook/telegram` | Telegram bot webhook |

## Channel Media Support

| Channel | Text | Image | File |
|---------|------|-------|------|
| Telegram | ✓ | ✓ (sendPhoto) | ✓ (sendDocument) |
| Discord | ✓ | ✓ | ✓ (multipart upload) |
| Slack | ✓ | ✗ | ✗ (webhook limitation) |
| Email | ✓ | ✓ (attachment) | ✓ (attachment) |

## Configuration

See [.env.example](.env.example) for all available environment variables.

## Tech Stack

- **Go** + Echo v4
- **PostgreSQL** 16
- **Docker Compose**

## License

MIT
