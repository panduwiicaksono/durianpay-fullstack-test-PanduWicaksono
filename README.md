# Payment Dashboard Take-Home

## 1. Prerequisites

Please ensure your machine has:

- Go `1.21+`
- Node.js `20+`
- Docker
- Docker Compose
- Make

## 2. Project Structure

```sh
.
|-- backend
|-- frontend
|-- docker-compose.yml
|-- Makefile
`-- openapi.yaml
```

- `backend`: Go API service with JWT authentication, SQLite storage, and dummy payment seeding
- `frontend`: Vue 3 + TypeScript dashboard application
- `openapi.yaml`: API specification used as the contract for the backend

## 3. Setup & Installation

### Install backend dependencies

```sh
cd backend
go mod download
```

### Install frontend dependencies

Using npm:

```sh
cd frontend
npm install
```

Using yarn:

```sh
cd frontend
yarn install
```

## 4. Running the Application

### Option A: Run via Makefile

Run the backend from the repository root:

```sh
make run
```

Run backend tests:

```sh
make backend-test
```

Start the frontend manually in another terminal:

```sh
cd frontend
npm install
npm run dev
```

### Option B: Run manually without Make

Backend:

```sh
cd backend
cp env.sample .env
go run main.go
```

Frontend:

```sh
cd frontend
npm install
npm run dev
```

### Option C: Run via Docker Compose

From the repository root:

```sh
docker-compose up --build
```

This will start:

- backend on `http://127.0.0.1:8080`
- frontend on `http://127.0.0.1:5173`

## 5. Data Seeding

Dummy data is automatically seeded when the backend starts.

This includes:

- demo users
- 24+ payment records for the dashboard

Demo login accounts:

```sh
cs@test.com / password
operation@test.com / password
```

## 6. Testing

Run backend tests with:

```sh
cd backend
go test ./...
```

Current backend tests cover:

- login success and invalid password flow
- payment status filter validation

## 7. API Documentation

The API specification is available at:

```sh
openapi.yaml
```

evidences: https://bit.ly/PanduWicaksono_takehometest
see backend [README.md](backend/README.md)
see frontend [README.md](frontend/README.md)
