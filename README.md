# Liveness Detection Application

A real-time liveness detection web application with Go backend and React TypeScript frontend. This application uses WebSocket for real-time video streaming and SQLite for data persistence.

## Features

- 🔐 **JWT Authentication** - Secure user authentication and authorization
- 📹 **Real-time Video Streaming** - WebSocket-based video frame transmission
- 🎯 **Liveness Detection** - Face detection and liveness verification
- 💾 **SQLite Database** - Lightweight, single-file database with WAL mode
- 🐳 **Docker Support** - Complete containerization with Docker Compose
- 📊 **Session Management** - Track and view detection sessions
- 🎨 **Modern UI** - React TypeScript frontend with Tailwind CSS

## Tech Stack

### Backend
- **Go 1.22+** - Programming language
- **Fiber** - High-performance web framework
- **SQLite** - Database with WAL mode for concurrent access
- **JWT** - Token-based authentication
- **WebSocket** - Real-time communication

### Frontend
- **React 18** - UI library
- **TypeScript** - Type safety
- **Vite** - Build tool
- **Tailwind CSS** - Styling
- **Zustand** - State management
- **React Query** - Data fetching

## Project Structure

```
.
├── backend/
│   ├── internal/
│   │   ├── config/          # Configuration management
│   │   ├── database/         # Database connection and migrations
│   │   ├── handlers/         # HTTP and WebSocket handlers
│   │   ├── middleware/       # Authentication middleware
│   │   └── services/         # Business logic services
│   ├── models/               # ML models directory
│   ├── main.go               # Application entry point
│   ├── go.mod                # Go dependencies
│   └── Dockerfile            # Backend Docker image
├── frontend/
│   ├── src/
│   │   ├── components/       # React components
│   │   ├── hooks/            # Custom React hooks
│   │   ├── pages/            # Page components
│   │   ├── services/         # API services
│   │   ├── stores/           # Zustand stores
│   │   └── utils/            # Utility functions
│   ├── package.json          # Node dependencies
│   └── Dockerfile            # Frontend Docker image
├── docker-compose.yml        # Docker Compose configuration
└── README.md                 # This file
```

## Prerequisites

- **Go 1.22+** (for local backend development)
- **Node.js 20+** and **npm/pnpm** (for local frontend development)
- **Docker** and **Docker Compose** (for containerized deployment)
- **SQLite 3.40+** (comes with Go sqlite3 driver)
- **CGO enabled** (required for SQLite)

## Quick Start

### Using Docker Compose (Recommended)

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd liveness-detection-app
   ```

2. **Set up environment variables**
   ```bash
   # Backend
   cp backend/.env.example backend/.env
   # Edit backend/.env and set JWT_SECRET
   
   # Frontend
   cp frontend/.env.example frontend/.env
   ```

3. **Start the application**
   ```bash
   docker-compose up -d
   ```

4. **Access the application**
   - Frontend: http://localhost:3000
   - Backend API: http://localhost:8080
   - Health Check: http://localhost:8080/health

### Local Development

#### Backend

1. **Navigate to backend directory**
   ```bash
   cd backend
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Set up environment variables**
   ```bash
   cp .env.example .env
   # Edit .env and configure settings
   ```

4. **Run the server**
   ```bash
   go run main.go
   ```

#### Frontend

1. **Navigate to frontend directory**
   ```bash
   cd frontend
   ```

2. **Install dependencies**
   ```bash
   npm install
   # or
   pnpm install
   ```

3. **Set up environment variables**
   ```bash
   cp .env.example .env
   # Edit .env and configure API URLs
   ```

4. **Start development server**
   ```bash
   npm run dev
   # or
   pnpm dev
   ```

## Configuration

### Backend Environment Variables

```env
PORT=8080
JWT_SECRET=your-super-secret-jwt-key-minimum-256-bits-long
DATABASE_PATH=./data/liveness.db
ENVIRONMENT=development
CORS_ORIGIN=http://localhost:5173
MAX_FRAME_SIZE=1048576
SESSION_TIMEOUT=300
```

### Frontend Environment Variables

```env
VITE_API_URL=http://localhost:8080
VITE_WS_URL=ws://localhost:8080
```

## API Endpoints

### Authentication
- `POST /api/v1/auth/register` - Register a new user
- `POST /api/v1/auth/login` - Login user
- `GET /api/v1/auth/me` - Get current user (protected)

### Detection
- `GET /api/v1/detection/sessions` - Get user sessions (protected)
- `GET /api/v1/detection/sessions/:id` - Get session details (protected)
- `GET /api/v1/detection/sessions/:id/logs` - Get session logs (protected)
- `GET /ws/detect` - WebSocket endpoint for real-time detection (protected)

### Health
- `GET /health` - Health check endpoint

## Database Schema

### Users Table
- `id` - Primary key
- `email` - Unique email address
- `password_hash` - Bcrypt hashed password
- `created_at` - Timestamp
- `updated_at` - Timestamp

### Liveness Sessions Table
- `id` - Primary key
- `user_id` - Foreign key to users
- `result` - 'real' or 'fake'
- `confidence` - Confidence score (0.0-1.0)
- `timestamp` - Session timestamp
- `metadata` - JSON metadata

### Detection Logs Table
- `id` - Primary key
- `session_id` - Foreign key to sessions
- `frame_number` - Frame sequence number
- `detection_result` - 'real' or 'fake'
- `confidence_score` - Confidence score
- `timestamp` - Log timestamp

## Security Considerations

- ✅ HTTPS/WSS for production
- ✅ JWT token authentication
- ✅ Bcrypt password hashing
- ✅ CORS policy enforcement
- ✅ Input validation
- ✅ SQL injection prevention (prepared statements)
- ✅ Rate limiting (recommended for production)
- ✅ Secure JWT secret (256-bit minimum)

## Performance Optimizations

- SQLite WAL mode for concurrent reads
- Prepared statements for query optimization
- Connection pooling (single writer pattern)
- Frame buffering for network latency
- Image compression (JPEG quality 0.8)
- Efficient WebSocket message handling

## Development

### Running Tests
```bash
# Backend
cd backend
go test ./...

# Frontend
cd frontend
npm test
```

### Building for Production
```bash
# Backend
cd backend
go build -o liveness-backend main.go

# Frontend
cd frontend
npm run build
```

## Deployment

### Docker Deployment

1. **Build and start services**
   ```bash
   docker-compose up -d --build
   ```

2. **View logs**
   ```bash
   docker-compose logs -f
   ```

3. **Stop services**
   ```bash
   docker-compose down
   ```

### Production Considerations

- Set strong `JWT_SECRET` environment variable
- Use HTTPS/WSS with SSL certificates
- Configure reverse proxy (Nginx) for WebSocket support
- Set up database backups
- Implement monitoring and logging
- Configure firewall rules
- Use environment-specific configurations

## Database Backups

The SQLite database is stored in a Docker volume. To backup:

```bash
# Backup database
docker exec liveness-backend sqlite3 /data/liveness.db ".backup /data/backup.db"

# Or copy the volume
docker cp liveness-backend:/data/liveness.db ./backup.db
```

## Troubleshooting

### Backend Issues
- **CGO errors**: Ensure CGO_ENABLED=1 and SQLite development libraries are installed
- **Database lock errors**: Check WAL mode is enabled and busy_timeout is set
- **Port conflicts**: Change PORT in .env file

### Frontend Issues
- **WebSocket connection failed**: Check CORS settings and WebSocket URL
- **Camera access denied**: Ensure HTTPS in production or localhost in development
- **Build errors**: Clear node_modules and reinstall dependencies

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Submit a pull request

## License

This project is licensed under the MIT License.

## Support

For issues and questions, please open an issue on GitHub.

