# Self-Learning Resort Intelligence System

A production-style MVP for processing guest complaints, classifying them, and predicting room risk levels.

## Tech Stack
- **Language**: Go 1.21+
- **Framework**: Gin
- **Database**: PostgreSQL
- **Architecture**: Layered (Controller → Service → Repository)

## Project Structure
```
kuriftu/
├── main.go                 # Application entry point
├── api/handlers/           # HTTP handlers
├── models/                 # Data models
├── services/               # Business logic
├── repository/             # Database operations
├── config/                 # Configuration
└── utils/                  # Utilities
```

## Setup

1. **Install Go** (1.21+)
2. **Install PostgreSQL** and create a database named `kuriftu`
3. **Clone/Download** this project
4. **Install dependencies**:
   ```bash
   go mod tidy
   ```
5. **Update database connection** in `main.go`:
   ```go
   err := cfg.ConnectDB("localhost", "5432", "your_user", "your_password", "kuriftu")
   ```

## Running the Application

```bash
go run main.go
```

The server will start on `http://localhost:8080`

## API Endpoints

### POST /complaints
Submit a new complaint.

**Request Body:**
```json
{
  "room_id": 101,
  "description": "The shower is not working properly"
}
```

**Response:**
```json
{
  "id": 1,
  "room_id": 101,
  "description": "The shower is not working properly",
  "issue_type": "plumbing",
  "severity": "high",
  "created_at": "2024-01-01T12:00:00Z"
}
```

### GET /rooms
Get all rooms with their risk levels.

**Response:**
```json
[
  {
    "id": 1,
    "room_number": "Room 101",
    "risk_level": "HIGH",
    "risk_score": 0.9,
    "updated_at": "2024-01-01T12:00:00Z"
  }
]
```

### GET /rooms/:id
Get details of a specific room.

### GET /metrics/:room_id
Get computed metrics for a room.

**Response:**
```json
{
  "room_id": 101,
  "issues_last_7_days": 3,
  "avg_severity": 2.5,
  "last_issue_time": "2024-01-01T12:00:00Z",
  "total_issues": 5
}
```

## System Flow

1. **Guest submits complaint** → POST /complaints
2. **AI classifies complaint** → Keyword-based mapping
3. **Complaint stored** → Database
4. **Event processor updates metrics** → Counts issues, calculates averages
5. **Prediction engine updates risk** → Rule-based risk calculation
6. **Dashboard reflects changes** → GET endpoints

## Classification Rules

### Issue Types:
- **Plumbing**: water, shower, pipe
- **Electrical**: AC, electric, power
- **Hygiene**: smell, dirty, clean

### Severity:
- **High**: not working, broken
- **Medium**: slow, weak
- **Low**: default

## Risk Prediction Rules

- **HIGH** (0.9): issues_last_7_days > 2 AND avg_severity >= 2.5
- **MEDIUM** (0.5): issues_last_7_days > 1
- **LOW** (0.2): otherwise

## Database Schema

### rooms
- id (PK)
- room_number
- risk_level
- risk_score
- updated_at

### complaints
- id (PK)
- room_id (FK)
- description
- issue_type
- severity
- created_at

### room_metrics
- room_id (PK)
- issues_last_7_days
- avg_severity
- last_issue_time
- total_issues