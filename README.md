# Email Notification Service (Test Assignment Skeleton)

REST API skeleton in Go for sending emails through an external provider (Mailgun) and returning notification history from in-memory storage.

This project contains only architecture, interfaces, and function stubs. Business logic is intentionally not implemented.

## Project Structure

```text
.
|-- cmd/
|   `-- main.go
|-- config/
|   `-- config.go
|-- internal/
|   |-- handler/
|   |   `-- notify.go
|   |-- model/
|   |   `-- email.go
|   |-- repository/
|   |   `-- history.go
|   `-- service/
|       `-- notify.go
|-- pkg/
|   `-- mailclient/
|       `-- client.go
|-- .env.example
|-- go.mod
`-- README.md
```

## API Endpoints

### POST `/notify`

Send an email notification.

Request body example:

```json
{
  "recipient": "user@example.com",
  "subject": "Welcome",
  "body": "Hello from Email Notification Service"
}
```

Success response example:

```json
{
  "id": "msg_123",
  "recipient": "user@example.com",
  "subject": "Welcome",
  "body": "Hello from Email Notification Service",
  "sent_at": "2026-03-08T10:00:00Z"
}
```

Error response example:

```json
{
  "error": "failed to send email"
}
```

### GET `/notify/history`

Return history of sent emails from in-memory storage.

Success response example:

```json
[
  {
    "id": "msg_123",
    "recipient": "user@example.com",
    "subject": "Welcome",
    "body": "Hello from Email Notification Service",
    "sent_at": "2026-03-08T10:00:00Z"
  }
]
```

Error response example:

```json
{
  "error": "failed to fetch history"
}
```

## Run Instructions

1. Copy environment variables from `.env.example`.
2. Set required variables for provider integration.
3. Start the application:

```bash
go run cmd/main.go
```

## Required Environment Variables

Mailgun option:

```env
MAILGUN_API_KEY=your_mailgun_api_key
MAILGUN_DOMAIN=your_mailgun_domain
```

SendGrid option:

```env
SENDGRID_API_KEY=your_sendgrid_api_key
```

Optional server variable:

```env
PORT=8080
```
