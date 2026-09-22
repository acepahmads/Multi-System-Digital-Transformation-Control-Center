package models

import (
	"time"
)

// Tenant represents a multi-tenant company / organization
type Tenant struct {
	ID        string    `gorm:"primaryKey;size:36" json:"id"`
	Name      string    `gorm:"size:255;not null" json:"name"`
	Slug      string    `gorm:"size:100;uniqueIndex;not null" json:"slug"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Systems []System `gorm:"foreignKey:TenantID" json:"systems,omitempty"`
}

// User represents an authenticated platform user
type User struct {
	ID        string    `gorm:"primaryKey;size:36" json:"id"`
	TenantID  string    `gorm:"size:36;index" json:"tenant_id"`
	Name      string    `gorm:"size:255;not null" json:"name"`
	Email     string    `gorm:"size:255;uniqueIndex;not null" json:"email"`
	Password  string    `gorm:"size:255" json:"-"`
	Role      string    `gorm:"size:50;default:'Developer'" json:"role"` // Super Admin, Portfolio Manager, Project Manager, Product Manager, Team Lead, Developer, QA, Customer, Executive
	Avatar    string    `gorm:"size:255" json:"avatar"`
	Title     string    `gorm:"size:100" json:"title"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// System represents a high-level application/system in the portfolio (e.g. Smart School, RT Pintar)
type System struct {
	ID               string    `gorm:"primaryKey;size:36" json:"id"`
	TenantID         string    `gorm:"size:36;index" json:"tenant_id"`
	Code             string    `gorm:"size:20;not null" json:"code"` // e.g. "SYS-01", "SMS"
	Name             string    `gorm:"size:255;not null" json:"name"`
	Description      string    `gorm:"type:text" json:"description"`
	Category         string    `gorm:"size:100" json:"category"` // Education, Fintech, IoT, Civic, Enterprise
	Owner            string    `gorm:"size:255" json:"owner"`
	Status           string    `gorm:"size:50;default:'ON TRACK'" json:"status"` // ON TRACK, AT RISK, BLOCKED, COMPLETED
	Progress         float64   `gorm:"default:0" json:"progress"`
	CurrentPhase     string    `gorm:"size:100;default:'Development'" json:"current_phase"`
	CurrentMilestone string    `gorm:"size:255" json:"current_milestone"`
	TargetCompletion string    `gorm:"size:50" json:"target_completion"`
	StartDate        string    `gorm:"size:50" json:"start_date"`
	RiskLevel        string    `gorm:"size:50;default:'Low'" json:"risk_level"` // Low, Medium, High, Critical
	ModulesCount     int       `gorm:"-" json:"modules_count"`
	TasksCount       int       `gorm:"-" json:"tasks_count"`
	CompletedTasks   int       `gorm:"-" json:"completed_tasks"`
	Icon             string    `gorm:"size:50" json:"icon"`
	Color            string    `gorm:"size:50" json:"color"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`

	Projects   []Project   `gorm:"foreignKey:SystemID" json:"projects,omitempty"`
	Modules    []Module    `gorm:"foreignKey:SystemID" json:"modules,omitempty"`
	Milestones []Milestone `gorm:"foreignKey:SystemID" json:"milestones,omitempty"`
	Risks      []Risk      `gorm:"foreignKey:SystemID" json:"risks,omitempty"`
	Issues     []Issue     `gorm:"foreignKey:SystemID" json:"issues,omitempty"`
	Releases   []Release   `gorm:"foreignKey:SystemID" json:"releases,omitempty"`
	Documents  []Document  `gorm:"foreignKey:SystemID" json:"documents,omitempty"`
}

// Project represents a specific project under a System
type Project struct {
	ID               string    `gorm:"primaryKey;size:36" json:"id"`
	SystemID         string    `gorm:"size:36;index;not null" json:"system_id"`
	Name             string    `gorm:"size:255;not null" json:"name"`
	Description      string    `gorm:"type:text" json:"description"`
	Owner            string    `gorm:"size:255" json:"owner"`
	Status           string    `gorm:"size:50;default:'ON TRACK'" json:"status"` // ON TRACK, AT RISK, BLOCKED
	Progress         float64   `gorm:"default:0" json:"progress"`
	TargetDate       string    `gorm:"size:50" json:"target_date"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`

	System  *System  `gorm:"foreignKey:SystemID" json:"system,omitempty"`
	Modules []Module `gorm:"foreignKey:ProjectID" json:"modules,omitempty"`
}

// Module represents a major functional module of a project/system
type Module struct {
	ID          string    `gorm:"primaryKey;size:36" json:"id"`
	SystemID    string    `gorm:"size:36;index;not null" json:"system_id"`
	ProjectID   string    `gorm:"size:36;index" json:"project_id"`
	Code        string    `gorm:"size:20" json:"code"` // e.g. "01", "MOD-01"
	Name        string    `gorm:"size:255;not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	Progress    float64   `gorm:"default:0" json:"progress"`
	Status      string    `gorm:"size:50;default:'IN PROGRESS'" json:"status"`
	OrderIndex  int       `gorm:"default:0" json:"order_index"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Features []Feature `gorm:"foreignKey:ModuleID" json:"features,omitempty"`
	Tasks    []Task    `gorm:"foreignKey:ModuleID" json:"tasks,omitempty"`
}

// Feature represents a feature within a module
type Feature struct {
	ID          string    `gorm:"primaryKey;size:36" json:"id"`
	ModuleID    string    `gorm:"size:36;index;not null" json:"module_id"`
	Name        string    `gorm:"size:255;not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	Progress    float64   `gorm:"default:0" json:"progress"`
	Status      string    `gorm:"size:50;default:'TODO'" json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Tasks []Task `gorm:"foreignKey:FeatureID" json:"tasks,omitempty"`
}

// Task represents a development task in Kanban
type Task struct {
	ID          string    `gorm:"primaryKey;size:36" json:"id"`
	SystemID    string    `gorm:"size:36;index;not null" json:"system_id"`
	ProjectID   string    `gorm:"size:36;index" json:"project_id"`
	ModuleID    string    `gorm:"size:36;index" json:"module_id"`
	FeatureID   string    `gorm:"size:36;index" json:"feature_id"`
	Title       string    `gorm:"size:255;not null" json:"title"`
	Description string    `gorm:"type:text" json:"description"`
	Owner       string    `gorm:"size:255" json:"owner"`
	Team        string    `gorm:"size:100" json:"team"` // Backend, Frontend, Mobile, QA, DevOps
	Priority    string    `gorm:"size:50;default:'Medium'" json:"priority"` // Low, Medium, High, Urgent
	Status      string    `gorm:"size:50;default:'TODO'" json:"status"` // BACKLOG, TODO, IN PROGRESS, REVIEW, TESTING, DONE
	Progress    float64   `gorm:"default:0" json:"progress"`
	StartDate   string    `gorm:"size:50" json:"start_date"`
	DueDate     string    `gorm:"size:50" json:"due_date"`
	GitBranch   string    `gorm:"size:255" json:"git_branch"`
	PullRequest string    `gorm:"size:255" json:"pull_request"`
	Environment string    `gorm:"size:100;default:'Development'" json:"environment"`
	ReleaseTag  string    `gorm:"size:50" json:"release_tag"`
	OrderIndex  int       `gorm:"default:0" json:"order_index"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// Associations
	Subtasks []Subtask `gorm:"foreignKey:TaskID" json:"subtasks,omitempty"`
	Comments []Comment `gorm:"foreignKey:TaskID" json:"comments,omitempty"`

	// Enriched fields for convenience in UI
	SystemName string `gorm:"-" json:"system_name,omitempty"`
	ModuleName string `gorm:"-" json:"module_name,omitempty"`
}

// Subtask represents a checklist item for a Task
type Subtask struct {
	ID          string    `gorm:"primaryKey;size:36" json:"id"`
	TaskID      string    `gorm:"size:36;index;not null" json:"task_id"`
	Title       string    `gorm:"size:255;not null" json:"title"`
	IsCompleted bool      `gorm:"default:false" json:"is_completed"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Milestone represents a key date / delivery phase
type Milestone struct {
	ID             string    `gorm:"primaryKey;size:36" json:"id"`
	SystemID       string    `gorm:"size:36;index;not null" json:"system_id"`
	Name           string    `gorm:"size:255;not null" json:"name"`
	Description    string    `gorm:"type:text" json:"description"`
	TargetDate     string    `gorm:"size:50;not null" json:"target_date"`
	Status         string    `gorm:"size:50;default:'Upcoming'" json:"status"` // Completed, In Progress, Upcoming, Overdue
	Progress       float64   `gorm:"default:0" json:"progress"`
	Owner          string    `gorm:"size:255" json:"owner"`
	RelatedSystem  string    `gorm:"size:255" json:"related_system"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	SystemName string `gorm:"-" json:"system_name,omitempty"`
}

// RoadmapItem represents a visual roadmap item across quarters
type RoadmapItem struct {
	ID          string    `gorm:"primaryKey;size:36" json:"id"`
	SystemID    string    `gorm:"size:36;index;not null" json:"system_id"`
	Name        string    `gorm:"size:255;not null" json:"name"`
	Phase       string    `gorm:"size:100" json:"phase"` // Foundation, Core, Academic, Finance, Mobile, AI
	Quarter     string    `gorm:"size:20" json:"quarter"` // Q1 2026, Q2 2026, Q3 2026, Q4 2026
	StartMonth  int       `json:"start_month"` // 1 to 12
	EndMonth    int       `json:"end_month"`   // 1 to 12
	Progress    float64   `gorm:"default:0" json:"progress"`
	Status      string    `gorm:"size:50;default:'In Progress'" json:"status"` // Completed, In Progress, Planned
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	SystemName string `gorm:"-" json:"system_name,omitempty"`
}

// Risk represents an anticipated uncertainty that could impact delivery
type Risk struct {
	ID          string    `gorm:"primaryKey;size:36" json:"id"`
	SystemID    string    `gorm:"size:36;index;not null" json:"system_id"`
	ProjectID   string    `gorm:"size:36;index" json:"project_id"`
	Title       string    `gorm:"size:255;not null" json:"title"`
	Description string    `gorm:"type:text" json:"description"`
	Impact      string    `gorm:"size:50" json:"impact"`      // Low, Medium, High, Critical
	Probability string    `gorm:"size:50" json:"probability"` // Low, Medium, High
	Severity    string    `gorm:"size:50" json:"severity"`    // Low, Medium, High, Critical
	Owner       string    `gorm:"size:255" json:"owner"`
	Mitigation  string    `gorm:"type:text" json:"mitigation"`
	Status      string    `gorm:"size:50;default:'Identified'" json:"status"` // Identified, Mitigating, Closed, Accepted
	DueDate     string    `gorm:"size:50" json:"due_date"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	SystemName string `gorm:"-" json:"system_name,omitempty"`
}

// Issue represents an active incident or problem that has already occurred
type Issue struct {
	ID          string    `gorm:"primaryKey;size:36" json:"id"`
	SystemID    string    `gorm:"size:36;index;not null" json:"system_id"`
	ProjectID   string    `gorm:"size:36;index" json:"project_id"`
	TaskID      string    `gorm:"size:36;index" json:"task_id"`
	Title       string    `gorm:"size:255;not null" json:"title"`
	Description string    `gorm:"type:text" json:"description"`
	Severity    string    `gorm:"size:50;default:'High'" json:"severity"` // Low, Medium, High, Critical
	Owner       string    `gorm:"size:255" json:"owner"`
	Status      string    `gorm:"size:50;default:'OPEN'" json:"status"` // OPEN, IN PROGRESS, BLOCKED, RESOLVED, CLOSED
	Resolution  string    `gorm:"type:text" json:"resolution"`
	CreatedDate string    `gorm:"size:50" json:"created_date"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	SystemName string `gorm:"-" json:"system_name,omitempty"`
}

// TeamMember represents a staff member or developer
type TeamMember struct {
	ID             string    `gorm:"primaryKey;size:36" json:"id"`
	Name           string    `gorm:"size:255;not null" json:"name"`
	Role           string    `gorm:"size:100;not null" json:"role"` // Lead Architect, Backend Eng, Frontend Eng, DevOps, QA, etc.
	Team           string    `gorm:"size:100" json:"team"`          // Core Platform, Mobile, AI, Infrastructure
	Avatar         string    `gorm:"size:255" json:"avatar"`
	Email          string    `gorm:"size:255" json:"email"`
	ActiveTasks    int       `gorm:"default:0" json:"active_tasks"`
	CompletedTasks int       `gorm:"default:0" json:"completed_tasks"`
	Workload       int       `gorm:"default:0" json:"workload"` // 0 to 100%
	CurrentProject string    `gorm:"size:255" json:"current_project"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// Release represents an application version release cycle
type Release struct {
	ID          string    `gorm:"primaryKey;size:36" json:"id"`
	SystemID    string    `gorm:"size:36;index;not null" json:"system_id"`
	Version     string    `gorm:"size:50;not null" json:"version"` // e.g. "v1.0.0", "v0.9.0-rc1"
	Stage       string    `gorm:"size:50;default:'Development'" json:"stage"` // Development, QA, UAT, Approved, Production
	ReleaseDate string    `gorm:"size:50" json:"release_date"`
	Environment string    `gorm:"size:100" json:"environment"` // Staging, Production, Dev-Cluster
	Features    string    `gorm:"type:text" json:"features"`
	BugFixes    string    `gorm:"type:text" json:"bug_fixes"`
	Status      string    `gorm:"size:50;default:'Scheduled'" json:"status"` // Scheduled, In Progress, Released, Rolled Back
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	SystemName string `gorm:"-" json:"system_name,omitempty"`
}

// Document represents an architecture or product document
type Document struct {
	ID          string    `gorm:"primaryKey;size:36" json:"id"`
	SystemID    string    `gorm:"size:36;index;not null" json:"system_id"`
	ProjectID   string    `gorm:"size:36;index" json:"project_id"`
	Title       string    `gorm:"size:255;not null" json:"title"`
	Type        string    `gorm:"size:50" json:"type"` // Architecture, BRD, PRD, UI/UX, API, Database, Tech, Test, Release Notes
	Version     string    `gorm:"size:50;default:'1.0'" json:"version"`
	Author      string    `gorm:"size:255" json:"author"`
	Status      string    `gorm:"size:50;default:'Approved'" json:"status"` // Draft, Review, Approved, Deprecated
	URL         string    `gorm:"size:500" json:"url"`
	Summary     string    `gorm:"type:text" json:"summary"`
	UpdatedAt   time.Time `json:"updated_at"`

	SystemName string `gorm:"-" json:"system_name,omitempty"`
}

// Comment on a task
type Comment struct {
	ID        string    `gorm:"primaryKey;size:36" json:"id"`
	TaskID    string    `gorm:"size:36;index;not null" json:"task_id"`
	Author    string    `gorm:"size:255;not null" json:"author"`
	Content   string    `gorm:"type:text;not null" json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

// Activity represents an event log in the control center
type Activity struct {
	ID          string    `gorm:"primaryKey;size:36" json:"id"`
	SystemID    string    `gorm:"size:36;index" json:"system_id"`
	Type        string    `gorm:"size:50" json:"type"` // task_completed, module_updated, release_created, issue_resolved
	Title       string    `gorm:"size:255;not null" json:"title"`
	Description string    `gorm:"type:text" json:"description"`
	Actor       string    `gorm:"size:255" json:"actor"`
	Timestamp   string    `gorm:"size:50" json:"timestamp"`
	CreatedAt   time.Time `json:"created_at"`
}

// Notification represents an alert for users
type Notification struct {
	ID        string    `gorm:"primaryKey;size:36" json:"id"`
	UserID    string    `gorm:"size:36;index" json:"user_id"`
	Title     string    `gorm:"size:255;not null" json:"title"`
	Message   string    `gorm:"type:text;not null" json:"message"`
	Type      string    `gorm:"size:50" json:"type"` // task, milestone, risk, issue, release
	IsRead    bool      `gorm:"default:false" json:"is_read"`
	Link      string    `gorm:"size:255" json:"link"`
	CreatedAt time.Time `json:"created_at"`
}
