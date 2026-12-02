# Event Registration REST API

A Go REST API for creating events, managing user accounts, and registering for events. Built with Gin, SQLite, bcrypt password hashing, and JWT authentication.

## Features

- Sign up and log in
- View all events or a single event
- Create, update, and delete events
- Register for and cancel registration for an event

## Requirements

- Go 1.27.4 (the version declared in `go.mod`)
- A working C compiler for the `go-sqlite3` dependency

## Run locally

From the project directory:

```sh
go mod download
go run .
```

The API listens on `http://localhost:8081`. It creates `api.db` in the working directory on first run. Keep that database out of Git.

## API endpoints

| Method | Path | Authentication | Purpose |
| --- | --- | --- | --- |
| POST | `/signup` | No | Create an account |
| POST | `/login` | No | Log in and receive a JWT |
| GET | `/events` | No | List events |
| GET | `/events/:id` | No | Get an event |
| POST | `/events` | Yes | Create an event |
| PUT | `/events/:id` | Yes | Update an event (creator only) |
| DELETE | `/events/:id` | Yes | Delete an event (creator only) |
| POST | `/events/:id/register` | Yes | Register for an event |
| DELETE | `/events/:id/register` | Yes | Cancel a registration |

For authenticated routes, put the JWT returned by `/login` directly in the `Authorization` header. This project currently expects the raw token, without a `Bearer` prefix.

Example event JSON:

```json
{
  "name": "Go meetup",
  "description": "An event for Go developers",
  "location": "Online",
  "dateTime": "2027-01-15T15:30:00Z"
}
```

The `api-test/` directory contains sample HTTP requests for each route.

## Before deployment

This is a learning project. Replace the hard-coded JWT signing key in `utils/jwt.go` with a secret supplied through an environment variable before deploying it or making the API publicly accessible. Also fix `Event.Save()` in `models/event.go` to store `e.UserID` as `user_id`; it currently stores `e.ID`, which breaks creator ownership checks.
