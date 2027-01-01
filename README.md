
# PulsePoll – Real-Time Polling Application

**Every voice matters. Every vote counts.**

PulsePoll is a full-stack real-time polling platform that allows users to create, manage, and share interactive polls. Participants can vote through shared poll links and view live voting results.

## Project Overview

The objective of PulsePoll is to provide a simple, responsive, and interactive polling experience using modern frontend and backend technologies.

The application uses React for the user interface, Go for backend services, MongoDB for persistent data storage, Redis for fast data operations, and WebSockets for real-time communication.

## Key Features

- User registration and login
- User authentication
- Create polls with multiple voting options
- Share polls through unique URLs
- Public voting interface
- Duplicate vote prevention mechanism
- Real-time voting results using WebSockets
- Dynamic percentage calculation
- Visual voting progress bars
- Poll management dashboard
- Delete existing polls
- Total polls, active polls, and vote statistics
- Responsive desktop and mobile interface
- Invalid poll handling
- Modern dark-themed user interface

## Technology Stack

| Component | Technology |
|---|---|
| Frontend | React.js |
| Build Tool | Vite |
| Styling | CSS |
| Backend | Go (Golang) |
| Web Framework | Gin |
| Database | MongoDB |
| In-memory Data Store | Redis |
| Real-Time Communication | WebSockets |
| Authentication | JWT |
| Version Control | Git and GitHub |
| Development Environment | Visual Studio Code |

## System Architecture

```mermaid
flowchart TD
    A[User / Poll Creator] --> B[React Frontend]
    C[Public Voter] --> B
    B <-->|REST API| D[Go Gin Backend]
    B <-->|WebSocket| E[WebSocket Handler]
    D --> F[Authentication Middleware]
    D --> G[Poll and Vote Controllers]
    F --> H[(MongoDB)]
    G --> H
    G --> I[(Redis)]
    G --> E
    E --> B
```

## Project Structure

```text
PulsePoll/
|
|-- backend/
|   |-- config/
|   |-- controllers/
|   |-- middleware/
|   |-- models/
|   |-- routes/
|   |-- services/
|   |-- websocket/
|   |-- go.mod
|   |-- go.sum
|   |-- main.go
|   |-- .gitignore
|
|-- frontend/
|   |-- public/
|   |-- src/
|   |   |-- assets/
|   |   |-- context/
|   |   |-- pages/
|   |   |-- services/
|   |   |-- App.jsx
|   |   |-- App.css
|   |   |-- index.css
|   |   |-- main.jsx
|   |-- package.json
|   |-- package-lock.json
|   |-- vite.config.js
|
|-- .gitignore
|-- README.md
```

## Installation and Setup

### Prerequisites

Ensure the following software is installed:

- Go
- Node.js and npm
- MongoDB
- Redis
- Git

### 1. Clone the Repository

```bash
git clone https://github.com/jagadeep-v/PulsePoll.git
cd PulsePoll
```

### 2. Backend Setup

Navigate to the backend directory:

```bash
cd backend
go mod download
```

Create a `.env` file inside the backend directory.

Configure the MongoDB connection, Redis connection, JWT secret, and server port according to the environment variables used in the backend source code.

Start MongoDB and Redis before running the backend.

Run the backend server:

```bash
go run .
```

Backend URL:

```text
http://localhost:8081
```

Health check:

```text
http://localhost:8081/api/health
```

### 3. Frontend Setup

Open a new terminal and navigate to the frontend directory:

```bash
cd frontend
npm install
npm run dev
```

Frontend URL:

```text
http://localhost:5173
```

Ensure the frontend API and WebSocket configuration points to the running backend server.

## API Endpoints

### Authentication

| Method | Endpoint | Description |
|---|---|---|
| POST | /api/auth/signup | Register a new user |
| POST | /api/auth/login | Authenticate a user |
| GET | /api/auth/me | Get authenticated user details |

### Poll Management

| Method | Endpoint | Description |
|---|---|---|
| POST | /api/polls | Create a new poll |
| GET | /api/polls | Retrieve user polls |
| GET | /api/polls/:id | Retrieve a specific poll |
| DELETE | /api/polls/:id | Delete a poll |

### Public Voting

| Method | Endpoint | Description |
|---|---|---|
| GET | /api/public/polls/:id | Retrieve a public poll |
| POST | /api/public/polls/:id/vote | Submit a vote |

### WebSocket

| Endpoint | Description |
|---|---|
| /ws/polls/:id | Real-time poll communication |

### Health Check

| Method | Endpoint | Description |
|---|---|---|
| GET | /api/health | Check backend health |

## Application Workflow

1. The user creates an account and logs in.
2. The user creates a poll with a question and voting options.
3. The application generates a unique poll URL.
4. The poll creator shares the URL with participants.
5. Participants select an option and submit their vote.
6. The backend processes and stores the vote.
7. Voting results and percentages are updated.
8. The poll creator can monitor and manage polls through the dashboard.

## Application Screenshots

Screenshots of the following application interfaces will be added:

- Landing Page
- Registration Page
- Login Page
- User Dashboard
- Poll Creation
- Public Voting Page
- Live Voting Results
- Mobile Responsive Interface

## Testing and Results

The application was manually tested during development.

| Test Case | Status |
|---|---|
| User registration interface | Verified |
| User login | Passed |
| Poll creation | Passed |
| Public poll access | Passed |
| Vote submission | Passed |
| Vote percentage calculation | Passed |
| Poll deletion | Passed |
| Dashboard statistics | Passed |
| Invalid poll handling | Passed |
| Mobile responsive layout | Verified |
| Frontend production build | Passed |
| Backend executable build | Passed |
| GitHub source code upload | Passed |

### Sample Voting Results

Poll question: Which programming language do you prefer?

| Option | Votes | Percentage |
|---|---|---|
| Python | 1 | 20% |
| JavaScript | 1 | 20% |
| Go | 2 | 40% |
| Java | 1 | 20% |
| Total | 5 | 100% |

The sample test demonstrates successful vote submission, result calculation, and dashboard synchronization.

## Production Build

### Frontend

```bash
cd frontend
npm run build
npm run preview
```

The production build is generated inside the `dist` directory.

### Backend

On Windows:

```bash
cd backend
go build -o pulsepoll.exe .
```

Run the executable using PowerShell:

```powershell
.\pulsepoll.exe
```

## Security Considerations

- Authentication middleware for protected routes
- Unique voting index in MongoDB
- Environment variables for sensitive configuration
- Sensitive environment files excluded from Git
- Duplicate voting prevention mechanism

## Future Enhancements

- Poll expiration and scheduling
- QR code generation for poll sharing
- Advanced voting analytics
- Export poll results as CSV or PDF
- Multiple-choice voting
- Cloud deployment
- Enhanced accessibility

## Developer

**Jagadeep V**

Integrated M.Tech in Computer Science and Engineering  
Specialization in Data Science  
Vellore Institute of Technology (VIT), Vellore

GitHub: https://github.com/jagadeep-v

---

Developed as a full-stack real-time polling application to demonstrate frontend development, backend API design, database integration, authentication, and real-time communication.
