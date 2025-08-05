# Go Habit Tracker

A modern, feature-rich habit tracking application built with Go and a clean web interface. Track your daily habits, monitor progress, and build lasting routines.

## Features

### Core Features
- ✅ **Habit Management**: Add, edit, and delete habits with customizable names and descriptions
- 📊 **Weekly Frequency Tracking**: Set target frequency per week (1-7 times)
- ✔️ **Completion Tracking**: Mark habits as completed for specific dates
- 📈 **Progress Visualization**: Visual progress bars and completion statistics

### Advanced Features
- 🔥 **Streak Tracking**: Track current and longest streaks for each habit
- 📊 **Statistics Dashboard**: View completion rates, weekly progress, and overall stats
- 🏷️ **Habit Categories**: Organize habits by categories (Health, Productivity, Learning, etc.)
- 📝 **Notes**: Add optional notes when marking habits complete
- 📱 **Responsive Design**: Works perfectly on desktop and mobile devices
- 🎨 **Modern UI**: Clean, intuitive interface with smooth animations

## Technology Stack

### Backend
- **Go 1.21+** - Main programming language
- **Gin** - HTTP web framework
- **GORM** - ORM for database operations
- **SQLite** - Database (easily upgradeable to PostgreSQL)

### Frontend
- **HTML5/CSS3** - Structure and styling
- **JavaScript (ES6+)** - Interactive functionality
- **Responsive CSS Grid/Flexbox** - Layout system

## Project Structure

```
go-habit-tracker/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── database/
│   │   └── database.go          # Database setup and migrations
│   ├── handlers/
│   │   └── habit_handler.go     # HTTP request handlers
│   ├── models/
│   │   └── habit.go             # Data models
│   ├── repository/
│   │   └── habit_repository.go  # Data access layer
│   └── services/
│       └── habit_service.go     # Business logic layer
├── web/
│   ├── static/
│   │   ├── css/
│   │   │   └── style.css        # Application styles
│   │   └── js/
│   │       └── app.js           # Frontend JavaScript
│   └── templates/
│       └── index.html           # Main HTML template
├── go.mod                       # Go module definition
├── go.sum                       # Go module checksums
└── README.md                    # This file
```

## Installation & Setup

### Prerequisites
- Go 1.21 or higher
- Git

### Quick Start

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd go-habit-tracker
   ```

2. **Install dependencies**
   ```bash
   go mod tidy
   ```

3. **Run the application**
   ```bash
   go run cmd/server/main.go
   ```

4. **Open your browser**
   Navigate to `http://localhost:8080`

The application will automatically:
- Create a SQLite database (`habits.db`)
- Set up the required tables
- Create default habit categories

## API Endpoints

### Habits
- `GET /api/habits` - List all habits
- `POST /api/habits` - Create new habit
- `GET /api/habits/:id` - Get habit by ID
- `PUT /api/habits/:id` - Update habit
- `DELETE /api/habits/:id` - Delete habit
- `POST /api/habits/:id/complete` - Mark habit complete
- `DELETE /api/habits/:id/complete` - Mark habit incomplete
- `GET /api/habits/:id/stats` - Get habit statistics

### Categories & Dashboard
- `GET /api/categories` - List all categories
- `GET /api/dashboard` - Get dashboard statistics

## Usage Guide

### Adding a New Habit
1. Fill in the "Add New Habit" form
2. Choose a category and set weekly target
3. Click "Add Habit"

### Tracking Progress
- Click "Mark Complete" on any habit card to log completion
- Click "✓ Completed" to undo completion
- View progress bars and statistics on each habit card

### Viewing Details
- Click on any habit card to view detailed statistics
- See current streak, longest streak, and completion rate
- Edit or delete habits from the detail modal

### Dashboard Statistics
The top dashboard shows:
- Total number of habits
- Habits completed today
- Combined streak count
- Overall completion rate

## Database Schema

### Categories Table
- `id` - Primary key
- `name` - Category name
- `color` - Hex color code
- `created_at`, `updated_at` - Timestamps

### Habits Table
- `id` - Primary key
- `name` - Habit name
- `description` - Optional description
- `category_id` - Foreign key to categories
- `weekly_target` - Target completions per week (1-7)
- `created_at`, `updated_at` - Timestamps

### Completions Table
- `id` - Primary key
- `habit_id` - Foreign key to habits
- `completed_date` - Date of completion
- `notes` - Optional notes
- `created_at` - Timestamp

## Development

### Running in Development Mode
```bash
# Run with auto-reload (requires air)
go install github.com/cosmtrek/air@latest
air

# Or run normally
go run cmd/server/main.go
```

### Building for Production
```bash
go build -o habit-tracker cmd/server/main.go
./habit-tracker
```

### Testing
```bash
go test ./...
```

## Configuration

The application uses sensible defaults:
- **Port**: 8080
- **Database**: SQLite (`habits.db`)
- **Static Files**: `./web/static`
- **Templates**: `./web/templates`

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## Future Enhancements

- [ ] User authentication and multi-user support
- [ ] Data export (CSV/JSON)
- [ ] Habit templates and suggestions
- [ ] Email/push notifications
- [ ] Advanced analytics and charts
- [ ] Mobile app (React Native/Flutter)
- [ ] API rate limiting and caching
- [ ] Docker containerization
- [ ] PostgreSQL support

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Support

If you encounter any issues or have questions:
1. Check the existing issues on GitHub
2. Create a new issue with detailed information
3. Include steps to reproduce any bugs

---

**Happy habit tracking! 🎯**
