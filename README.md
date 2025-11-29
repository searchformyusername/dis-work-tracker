# Dis Work Tracker

A modern income tracking website with Admin and User roles built with Go backend and vanilla HTML/CSS/JS frontend.

## Features

### User Features
- Sign up and login
- Add income entries with amount, comment, and URL
- View monthly income summaries
- View yearly income totals with year pagination

### Admin Features
- Login with default credentials: `admin` / `admin@123`
- View all registered users
- Click on any user to see their income details
- See 25% calculation for each income entry
- Toggle "Received" status for payments
- View pending payments vs payment taken
- Line chart showing monthly 25% income from all users

## Tech Stack

- **Backend**: Go with Gorilla Mux router
- **Database**: MongoDB Atlas
- **Frontend**: Vanilla HTML, CSS, JavaScript
- **Charts**: Chart.js

## Setup

### Prerequisites
- Go 1.21 or higher
- MongoDB Atlas account (or local MongoDB)

### Backend Setup

1. Navigate to the backend directory:
   ```bash
   cd backend
   ```

2. Copy the environment example file and configure it:
   ```bash
   cp .env.example .env
   ```

3. Edit `.env` and set your MongoDB connection string:
   ```
   MONGODB_URI=your_mongodb_connection_string
   PORT=8080
   ```

4. Install dependencies:
   ```bash
   go mod tidy
   ```

5. Run the server:
   ```bash
   go run cmd/main.go
   ```

The backend will start on `http://localhost:8080`

### Frontend Setup

1. Open `frontend/index.html` in a web browser, or serve it using a simple HTTP server:
   ```bash
   cd frontend
   python3 -m http.server 3000
   ```

2. Access the application at `http://localhost:3000`

### API Configuration

If your backend runs on a different port or host, update the `API_BASE_URL` in `frontend/js/config.js`.

## API Endpoints

### Authentication
- `POST /api/auth/signup` - User registration
- `POST /api/auth/login` - User/Admin login

### User Income (requires authentication)
- `POST /api/income` - Add new income
- `GET /api/income?year=2024` - Get income for a specific year

### Admin (requires admin authentication)
- `GET /api/admin/users` - List all users
- `GET /api/admin/users/:id/income` - Get specific user's income
- `PATCH /api/admin/income/:id/received` - Toggle received status
- `GET /api/admin/dashboard` - Get dashboard chart data

## Default Admin Credentials

- **Email**: admin
- **Password**: admin@123

## License

MIT
