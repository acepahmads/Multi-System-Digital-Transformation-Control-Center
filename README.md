# Multi-System Digital Transformation Control Center

> **"One Dashboard to Monitor Every Digital System"**
> Centralized executive control room for monitoring every digital product, application, engineering project, module, milestone, risk, release, and team workload across the enterprise.

---

## 🌟 Key Capabilities

1. **Portfolio Overview (Command Room)**:
   - Real-time KPIs: 8 Systems, 6 Active Projects, 10 Tasks, 62% Progress, Health distribution (6 On Track, 1 At Risk, 1 Blocked).
   - Instant insight into what is running, what is delayed, what is blocked, and upcoming milestones.
2. **System & Module Deep-Dive**:
   - Monitored Systems:
     1. **Smart School Platform** (Education)
     2. **RT Pintar** (Civic & Smart City)
     3. **Koperasi Digital** (Fintech)
     4. **SPPG Management** (Supply Chain & Production)
     5. **Environmental Monitoring Platform** (IoT & Telemetry)
     6. **AI Development Control Center** (MLOps & LLMs)
     7. **IoT Product R&D** (Hardware & Firmware)
     8. **Universal Bridge** (Enterprise Integration)
   - Module breakdown with progress bars (e.g. Core Platform 100%, Student Management 80%, Academic 75%, Finance 60%, Parent App 45%, Teacher App 30%, Security 20%, AI 10%).
3. **Automated Recursive Progress Rollup**:
   - `Subtask Checklists` ➔ `Task Progress` ➔ `Module Progress` ➔ `Project Progress` ➔ `System Progress` ➔ `Portfolio Progress`.
4. **Interactive 6-Stage Kanban Board**:
   - `BACKLOG`, `TODO`, `IN PROGRESS`, `REVIEW`, `TESTING`, `DONE`.
   - Task detail modal with interactive checklists, Git branch, PR link, environment, and comments.
5. **Visual Product Roadmap 2026**:
   - Quarterly Gantt view across Q1, Q2, Q3, Q4 2026.
6. **Risk & Issue Management**:
   - Distinction between **Risks** (prospective uncertainties with Impact × Probability matrix & mitigation) and **Issues** (realized incidents with severity, owner, and resolution workflow).
7. **Team Workload Capacity**:
   - Team directory with active tasks, completed tasks, and workload percentage with visual warning for overload (>80%).
8. **Release Pipeline**:
   - Stages: `Development` ➔ `QA` ➔ `UAT` ➔ `Approved` ➔ `Production`.
9. **Executive Presentation Mode**:
   - Slide-style presentation view tailored for boardroom and customer pitches (Slide 1: Portfolio Overview, Slide 2: Systems Health, Slide 3: Major Milestones, Slide 4: Current In-Flight Work, Slide 5: Risks & Mitigations, Slide 6: Upcoming Releases).
10. **Customer View Mode**:
    - Simplified external stakeholder view offering transparency without exposing internal technical tickets.
11. **Global Spotlight Search**:
    - Instant shortcut <kbd>Ctrl + K</kbd> to find any system, module, task, or milestone.

---

## 🛠 Tech Stack

- **Backend**: Golang (Go 1.26)
  - REST API with `gin-gonic/gin`
  - Realtime WebSocket with `gorilla/websocket`
  - Dual Database support: **MySQL / MariaDB** (with SQL schema script `backend/internal/database/migrations.sql`) + pure Go SQLite (`glebarez/sqlite`) for zero-dependency local startup
- **Frontend**: Vue 2.7 + Tailwind CSS v3
  - Fast Vite build (`@vitejs/plugin-vue2`)
  - Vue Router 3
  - Linear + Stripe + Notion design direction
- **Data Entities**:
  - `tenants`, `users`, `systems`, `projects`, `modules`, `features`, `tasks`, `subtasks`, `milestones`, `roadmaps`, `risks`, `issues`, `team_members`, `releases`, `documents`, `comments`, `activities`, `notifications`.

---

## 🚀 Quick Start

### Option 1: One-Click Startup (Windows)
Double-click or run:
```bat
start-all.bat
```

### Option 2: Manual Startup

#### 1. Start Golang Backend
```bash
cd backend
go run ./cmd/server
```
Backend API will be listening on `http://localhost:8080`.
By default, it creates and seeds `control_center.db` automatically. To connect to MySQL:
```bash
set DB_TYPE=mysql
set DB_DSN=root:password@tcp(127.0.0.1:3306)/control_center?charset=utf8mb4&parseTime=True&loc=Local
go run ./cmd/server
```

#### 2. Start Vue 2 Frontend
```bash
cd frontend
npm run dev
```
Open browser at `http://localhost:5173`.

---

## 📡 API Endpoints

- `GET /api/v1/health` - Health check
- `GET /api/v1/ws` - WebSocket real-time event bus
- `GET /api/v1/dashboard/stats` - Aggregated portfolio metrics
- `GET /api/v1/dashboard/overview` - Complete overview data
- `GET /api/v1/systems` - Systems list with filters
- `GET /api/v1/systems/:id` - System details with modules and milestones
- `POST /api/v1/systems` - Create system
- `GET /api/v1/tasks` - Task list with filters
- `PUT /api/v1/tasks/:id/status` - Move task Kanban status
- `PUT /api/v1/subtasks/:id/toggle` - Check/uncheck subtask (triggers progress rollup)
- `GET /api/v1/milestones` - Milestones schedule
- `GET /api/v1/roadmaps` - 2026 quarterly timeline
- `GET /api/v1/risks` - Risks register & severity summary
- `GET /api/v1/issues` - Issues tracker
- `PUT /api/v1/issues/:id/status` - Update issue resolution
- `GET /api/v1/team` - Team workload capacity
- `GET /api/v1/releases` - Releases and pipeline stages
- `PUT /api/v1/releases/:id/stage` - Promote release to next stage
- `GET /api/v1/documents` - Central document repository
- `GET /api/v1/reports/export-systems` - Export systems CSV
- `GET /api/v1/reports/export-tasks` - Export tasks CSV
