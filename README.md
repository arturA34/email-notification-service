# Email Notification Service (Test Assignment Skeleton)

REST API skeleton in Go for sending emails through SMTP (`net/smtp`) and returning notification history from in-memory storage.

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
2. Set required SMTP variables.
3. Start the application:

```bash
go run cmd/main.go
```

## Required Environment Variables

SMTP configuration:

```env
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USERNAME=your@gmail.com
SMTP_PASSWORD=your_app_password
```

For Gmail, use App Password, not your regular password.

Optional server variable:

```env
PORT=8080
```
