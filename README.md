# PulsePoll – Real-Time Polling Application

**Every voice matters. Every vote counts.**

PulsePoll is a full-stack real-time polling platform that allows users to create, manage, and share interactive polls. Participants can vote through shared poll links and view live voting results.

## Live Demo

- **Live Application:** https://pulse-poll-six.vercel.app/
- **GitHub Repository:** https://github.com/jagadeep-v/PulsePoll

### Deployment Platforms

| Component | Platform |
|---|---|
| Frontend | Vercel |
| Backend | Render |
| Database | MongoDB |
| Source Code | GitHub |

## Project Overview

The objective of PulsePoll is to provide a simple, responsive, and interactive polling experience using modern frontend and backend technologies.

The application uses React for the user interface, Go for backend services, MongoDB for persistent data storage, and WebSockets for real-time communication. Redis is included in the project technology stack for fast data operations.

PulsePoll enables poll creators to collect audience opinions, monitor voting results, and manage polls through an interactive dashboard.

## Key Features

- User registration and login
- JWT-based user authentication
- Create polls with multiple voting options
- Share polls through unique URLs
- Public voting without mandatory registration
- Duplicate vote prevention using voter IDs
- Real-time voting results using WebSockets
- Dynamic vote percentage calculation
- Visual voting progress bars
- Poll management dashboard
- Delete existing polls
- Total polls, active polls, and vote statistics
- MongoDB transactions for consistent vote updates
- Server-side voting validation
- Responsive desktop and mobile interface
- Invalid poll handling
- Modern dark-themed user interface
- Cloud deployment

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
| Real-Time Communication | Gorilla WebSocket |
| Authentication | JWT |
| API Communication | Axios |
| Frontend Deployment | Vercel |
| Backend Deployment | Render |
| Version Control | Git and GitHub |
| Development Environment | Visual Studio Code |

## System Architecture

```mermaid
flowchart TD
    A[Poll Creator] --> B[React Frontend - Vercel]
    C[Public Voter] --> B
    B <-->|REST API over HTTPS| D[Go Gin Backend - Render]
    D --> F[Authentication Middleware]
    D --> G[Poll and Vote Controllers]
    F --> H[(MongoDB)]
    G --> H
    G -.-> I[(Redis)]
    G --> E[WebSocket Hub]
    B <-->|Secure WebSocket| E
```

## Architecture Explanation

### Frontend

The frontend is developed using React and Vite. It provides the landing page, registration, login, dashboard, poll creation, public voting, and result visualization interfaces.

### Backend

The backend is developed using Go and the Gin framework. It handles authentication, poll management, vote validation, database operations, and API requests.

### Database

MongoDB stores user information, poll details, voting options, and individual vote records.

MongoDB transactions ensure that vote insertion and vote count updates are performed consistently.

### Redis

Redis is included in the technology stack for fast in-memory data operations.

### WebSocket Communication

WebSockets establish a persistent connection between the frontend and backend.

After a successful voting transaction, the backend retrieves the updated poll results and broadcasts them to connected clients.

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
|   |-- vercel.json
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

MongoDB must support transactions through a replica set or a compatible managed database deployment.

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

Configure the MongoDB connection, Redis connection, JWT secret, frontend URL, and server port according to the environment variables used in the backend source code.

Example MongoDB and frontend configuration:

```env
MONGO_URI=your_mongodb_connection_string
DB_NAME=pulsepoll
FRONTEND_URL=http://localhost:5173
```

Configure the remaining JWT, Redis, and port variables according to the backend configuration.

Never commit actual credentials or secret keys to GitHub.

Start the required MongoDB and Redis services before running the backend.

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

Open a new terminal from the project root and navigate to the frontend directory:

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
2. The user creates a poll with a question and multiple voting options.
3. The application generates a unique poll URL.
4. The poll creator shares the URL with participants.
5. Participants open the public poll link.
6. Participants select an option and submit their vote.
7. The backend validates the poll, voting option, and voter ID.
8. MongoDB checks for duplicate vote records using a compound unique index.
9. A database transaction stores the vote and updates the poll count.
10. The backend broadcasts updated results through WebSockets.
11. Voting percentages and progress bars display the updated results.
12. The poll creator monitors and manages polls through the dashboard.

## Real-Time Voting Mechanism

```mermaid
sequenceDiagram
    participant V as Public Voter
    participant F as React Frontend
    participant B as Go Backend
    participant M as MongoDB
    participant W as WebSocket Hub
    participant D as Creator Dashboard

    V->>F: Select option and submit vote
    F->>B: POST vote request
    B->>M: Validate poll and insert vote
    B->>M: Update vote counts in transaction
    M-->>B: Transaction successful
    B->>M: Retrieve updated poll results
    M-->>B: Updated results
    B->>W: Broadcast poll update
    W-->>F: Updated voting results
    W-->>D: Updated dashboard results
    B-->>F: Vote submitted successfully
```

## Duplicate Vote Prevention

PulsePoll implements server-side duplicate vote prevention using a MongoDB compound unique index.

The unique index combines:

- pollId
- voterId

This prevents multiple vote records from being created for the same voter ID within the same poll.

If a duplicate vote is detected, the backend returns HTTP 409 Conflict with an appropriate error message.

MongoDB transactions ensure that duplicate or failed voting requests do not incorrectly increase the vote count.

This mechanism prevents duplicate voting for the same voter ID. It does not guarantee one vote per physical person across different browsers or devices.

## Database Design

### Users Collection

Stores registered user information.

- User ID
- Full name
- Email address
- Password hash
- Account creation details

### Polls Collection

Stores poll information.

- Poll ID
- Poll creator
- Poll question
- Voting options
- Individual option vote counts
- Total votes
- Active status
- Creation timestamp
- Updated timestamp

### Votes Collection

Stores individual voting records.

- Vote ID
- Poll ID
- Option ID
- Voter ID
- Vote creation timestamp

### Database Indexes

| Collection | Indexed Fields | Type |
|---|---|---|
| users | email | Unique index |
| votes | pollId, voterId | Compound unique index |

These indexes prevent duplicate email registrations and duplicate vote records for the same poll and voter ID.

## Application Screenshots

The application includes the following interfaces:

- Landing Page
- Registration Page
- Login Page
- User Dashboard
- Poll Creation
- Public Voting Page
- Live Voting Results
- Poll Management
- Mobile Responsive Interface

Application screenshots will be added to the screenshots directory.

The deployed application can be accessed directly:

https://pulse-poll-six.vercel.app/

## Testing and Results

The application was manually tested during development and production deployment.

| Test Case | Status |
|---|---|
| User registration | Passed |
| User login | Passed |
| Poll creation | Passed |
| Multiple voting options | Passed |
| Public poll access | Passed |
| Vote submission | Passed |
| Duplicate vote prevention | Passed |
| Vote percentage calculation | Passed |
| Poll sharing | Passed |
| Poll deletion | Passed |
| Dashboard statistics | Passed |
| Invalid poll handling | Passed |
| Mobile responsive layout | Verified |
| WebSocket connection | Passed |
| WebSocket HTTP 101 response | Passed |
| MongoDB connection | Passed |
| Unique voting index creation | Passed |
| MongoDB vote transactions | Passed |
| Backend health check HTTP 200 | Passed |
| Frontend production build | Passed |
| Backend executable build | Passed |
| Vercel deployment | Passed |
| Render deployment | Passed |
| GitHub source code upload | Passed |

### Sample Voting Results

**Poll Question:** What is your favourite programming language?

| Option | Votes | Percentage |
|---|---|---|
| Python | 1 | 25% |
| Java | 1 | 25% |
| JavaScript | 1 | 25% |
| Go | 1 | 25% |
| **Total** | **4** | **100%** |

### Dashboard Results

| Metric | Value |
|---|---|
| Total Polls | 1 |
| Active Polls | 1 |
| Total Votes | 4 |

The sample results demonstrate successful vote submission, accurate percentage calculation, persistent database storage, and dashboard synchronization.

### Production Verification

The following production checks were completed:

- Frontend successfully deployed on Vercel.
- Backend successfully deployed on Render.
- MongoDB connection established successfully.
- Unique voting index created successfully.
- Backend health endpoint returned HTTP 200 OK.
- WebSocket handshake returned HTTP 101 Switching Protocols.
- Public poll links were accessible.
- Votes were successfully submitted and displayed.
- Dashboard statistics reflected the updated vote counts.

## Error Handling

The backend provides appropriate HTTP responses for common application errors.

| Status Code | Description |
|---|---|
| 200 | Successful request |
| 400 | Invalid request or voting option |
| 401 | Unauthorized request |
| 404 | Poll or resource not found |
| 409 | Duplicate vote or closed poll |
| 500 | Internal server error |

## Security Considerations

- JWT-based user authentication.
- Authentication middleware for protected routes.
- Unique email index for user registration.
- MongoDB compound unique voting index.
- Server-side duplicate vote validation.
- MongoDB transactions for consistent vote updates.
- Atomic vote count increments.
- Server-side poll and voting option validation.
- Environment variables for sensitive configuration.
- Sensitive environment files excluded from Git.
- Restricted CORS configuration.
- Restricted WebSocket origins.
- HTTPS communication in production.
- WebSocket broadcasts after successful voting transactions.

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

## Cloud Deployment

### Frontend Deployment – Vercel

The React frontend is deployed using Vercel.

- Framework: Vite
- Root Directory: frontend
- Build Command: npm run build
- Output Directory: dist
- Client-side routing configuration for React Router

Live frontend:

https://pulse-poll-six.vercel.app/

### Backend Deployment – Render

The Go backend is deployed using Render.

The backend handles:

- REST API requests
- User authentication
- Poll management
- Vote submission
- MongoDB connectivity
- WebSocket communication

Health check endpoint:

```text
/api/health
```

### Production Database

MongoDB provides persistent storage for users, polls, and votes.

Unique indexes and database transactions are used to maintain data consistency.

### Deployment Note

The backend uses a free Render instance. After a period of inactivity, the backend may enter an idle state.

The first request after inactivity may take additional time while the server starts.

## Limitations

- The free backend hosting instance may experience cold-start delays.
- Anonymous voting is identified using voter IDs rather than verified personal identities.
- Advanced voting analytics are not currently available.
- Poll expiration and scheduling are planned enhancements.
- Large-scale concurrent voting has not been load tested.

## Future Enhancements

- Poll expiration and scheduling
- QR code generation for poll sharing
- Advanced voting analytics
- Export poll results as CSV or PDF
- Multiple-choice voting
- Poll editing functionality
- Email verification
- Enhanced accessibility
- Automated unit and integration testing
- Distributed WebSocket communication
- Load testing and performance optimization

## Developer

**Jagadeep V**

Integrated M.Tech in Computer Science and Engineering  
Specialization in Data Science  
Vellore Institute of Technology (VIT), Vellore

GitHub: https://github.com/jagadeep-v

## Project Purpose

PulsePoll was developed as a full-stack developer assignment to demonstrate practical knowledge of frontend development, backend API design, database integration, authentication, real-time communication, cloud deployment, and software testing.

---

**PulsePoll – Every voice matters. Every vote counts.**
