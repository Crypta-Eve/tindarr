# Tindarr

Tindarr is a web app for movie/TV show discovery with Tinder-style swiping, built for use with Radarr/Sonarr instances. It supports both admin and user roles.

## Features

- **User authentication** (login/logout, session management)
- **Admin dashboard**: manage users, Radarr instances, and view instance dashboards
- **Radarr integration**: connect to multiple Radarr instances, load movies
- **User dashboard**: select instance, see swipe progress, and swipe on movies
- **Tinder-style swipe interface**: like/dislike movies, with keyboard and animation support
- **Instance dashboard**: admins can view all movies and swipe status for every user per instance
- **SQLite** for storage
- **Bootstrap 5** and **htmx** for UI
- **templ** for Go HTML templates

## Getting Started

### Prerequisites
- Go 1.20+
- SQLite3

### Setup
1. Clone the repository
2. Run `go mod tidy` to install dependencies
3. Build and run the server:
   ```sh
   go run ./cmd/server/server.go
   ```
4. Open [http://localhost:8080](http://localhost:8080) in your browser

### Default Admin
- The first admin user is created automatically with username `admin` and a random password (see server logs on first run).

## Project Structure
- `cmd/server/` - Main server entrypoint
- `handlers/` - HTTP handlers for user/admin flows
- `models/` - Data models
- `db/` - Database setup and migrations
- `templates/` - HTML templates (Go `html/template`)
- `static/` - Static assets (CSS, JS, images)

## Key Routes
- `/login` - Login page
- `/logout` - Logout
- `/user` - User dashboard
- `/user/select-instance` - Select Radarr instance
- `/user/swipe` - Swipe interface
- `/admin` - Admin dashboard
- `/admin/instance-dashboard?id=INSTANCE_ID` - Instance dashboard (admin only)
- `/admin/users` - Manage users
- `/admin/radarr` - Manage Radarr instances

## Customization
- Add more Radarr/Sonarr instances via the admin dashboard
- Extend templates in `templates/` for custom UI

## License
MIT
