# Joyita Health Platform

Full-stack AI-powered healthcare web platform.

## Tech Stack

- **Backend**: Go (Fiber framework)
- **Worker**: Go (X-ray job consumer)
- **Frontend**: React + TypeScript (Vite)
- **Database**: PostgreSQL (Neon DB or local)
- **Cache**: Redis
- **Deployment**: Docker Compose

## Setup

### 1. Environment Variables

Copy `.env.example` to `.env` and fill in the values:

```bash
cp .env.example .env
```

Generate RSA keys for JWT:

```bash
openssl genrsa -out private.pem 2048
openssl rsa -in private.pem -pubout -out public.pem
```

Paste the contents into the `JWT_PRIVATE_KEY` and `JWT_PUBLIC_KEY` fields in `.env`.

### 2. Database Setup (Neon DB)

1. Create a free account at [neon.tech](https://neon.tech)
2. Create a project and copy the connection string from the dashboard
3. Paste it as `DATABASE_URL` in `.env`

The connection string looks like:
```
postgres://user:password@ep-xxx.us-east-2.aws.neon.tech/neondb?sslmode=require
```

### 3. Run Migrations

With goose CLI installed:
```bash
cd migrations
goose postgres "$DATABASE_URL" up
```

Or run via the backend on startup by executing the SQL file directly:
```bash
psql "$DATABASE_URL" -f migrations/001_create_users.sql
```

### 4. Run with Docker Compose

```bash
docker-compose up -d
```

### 5. Run Locally (without Docker)

### 4. Run Locally (without Docker)

**Backend:**
```bash
cd backend
go run ./cmd/server
```

**Worker:**
```bash
cd worker
go run ./cmd/worker
```

**Frontend:**
```bash
cd frontend
npm install
npm run dev
```

## API Endpoints

### Auth
- `POST /api/auth/register` - Register new user
- `POST /api/auth/login` - Login
- `POST /api/auth/refresh` - Refresh access token
- `POST /api/auth/logout` - Logout

### Users
- `GET /api/users/me` - Get profile
- `PUT /api/users/me` - Update profile

### Health Logs
- `POST /api/health-logs` - Create log entry
- `GET /api/health-logs` - List logs (paginated)
- `GET /api/health-logs/chart` - Chart data
- `PUT /api/health-logs/:id` - Update log
- `DELETE /api/health-logs/:id` - Delete log

### Calculators
- `GET /api/calculators/bmi` - Calculate BMI
- `GET /api/calculators/bmr` - Calculate BMR (auth)
- `GET /api/calculators/tdee` - Calculate TDEE (auth)

### X-Ray
- `POST /api/xray/upload` - Upload X-ray image
- `GET /api/xray/status/:job_id` - Check job status

### Nutrition
- `POST /api/nutrition/recommend` - Get nutrition recommendations (auth)
