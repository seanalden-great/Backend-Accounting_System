// models/workspace.go
package models

import "time"

type WorkspaceBoard struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"type:varchar(150);not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	Theme       string    `gorm:"type:varchar(40);default:'trello-blue'" json:"theme"`
	IsStarred   bool      `gorm:"default:false" json:"is_starred"`
	CreatedBy   *uint     `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (WorkspaceBoard) TableName() string { return "workspace_boards" }

type WorkspaceList struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	BoardID         uint      `gorm:"not null;index" json:"board_id"`
	Title           string    `gorm:"type:varchar(180);not null" json:"title"`
	Position        int       `gorm:"default:0" json:"position"`
	IsPinned        bool      `gorm:"default:false" json:"is_pinned"`
	IsArchived      bool      `gorm:"default:false" json:"is_archived"`
	WatcherIDs      string    `gorm:"type:json" json:"watcher_ids"`
	AutomationRules string    `gorm:"type:json" json:"automation_rules"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (WorkspaceList) TableName() string { return "workspace_lists" }

type WorkspaceCard struct {
	ID                uint      `gorm:"primaryKey" json:"id"`
	BoardID           uint      `gorm:"not null;index" json:"board_id"`
	ListID            uint      `gorm:"not null;index" json:"list_id"`
	Title             string    `gorm:"type:varchar(255);not null" json:"title"`
	Description       string    `gorm:"type:text" json:"description"`
	ReferenceCode     *string   `gorm:"type:varchar(100)" json:"reference_code"`
	Labels            string    `gorm:"type:json" json:"labels"`
	AssigneeIDs       string    `gorm:"type:json" json:"assignee_ids"`
	DueDate           *string   `gorm:"type:date" json:"due_date"`
	IsCompleted       bool      `gorm:"default:false" json:"is_completed"`
	IsArchived        bool      `gorm:"default:false" json:"is_archived"`
	CoverAttachmentID *uint     `json:"cover_attachment_id"`
	Position          int       `gorm:"default:0" json:"position"`
	CreatedBy         *uint     `json:"created_by"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

func (WorkspaceCard) TableName() string { return "workspace_cards" }

type WorkspaceAttachment struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	CardID         uint      `gorm:"not null;index" json:"card_id"`
	AttachmentType string    `gorm:"type:varchar(20);default:'file'" json:"attachment_type"`
	FileName       string    `gorm:"type:varchar(255);not null" json:"file_name"`
	FilePath       string    `gorm:"type:text;not null" json:"file_path"`
	Disk           string    `gorm:"type:varchar(30);default:'public'" json:"disk"`
	MimeType       string    `gorm:"type:varchar(120)" json:"mime_type"`
	FileSize       int64     `gorm:"default:0" json:"file_size"`
	IsImage        bool      `gorm:"default:false" json:"is_image"`
	UploadedBy     *uint     `json:"uploaded_by"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (WorkspaceAttachment) TableName() string { return "workspace_attachments" }

type WorkspaceChecklist struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CardID    uint      `gorm:"not null;index" json:"card_id"`
	Title     string    `gorm:"type:varchar(255);not null" json:"title"`
	IsDone    bool      `gorm:"default:false" json:"is_done"`
	Position  int       `gorm:"default:0" json:"position"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (WorkspaceChecklist) TableName() string { return "workspace_checklists" }

type WorkspaceComment struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CardID    uint      `gorm:"not null;index" json:"card_id"`
	UserID    *uint     `json:"user_id"`
	Body      string    `gorm:"type:text;not null" json:"body"`
	IsSystem  bool      `gorm:"default:false" json:"is_system"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (WorkspaceComment) TableName() string { return "workspace_comments" }

type WorkspaceActivity struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	BoardID     uint      `gorm:"not null;index" json:"board_id"`
	ListID      *uint     `json:"list_id"`
	CardID      *uint     `json:"card_id"`
	UserID      *uint     `json:"user_id"`
	Action      string    `gorm:"type:varchar(50);not null" json:"action"`
	TargetType  string    `gorm:"type:varchar(30);not null" json:"target_type"`
	TargetTitle *string   `gorm:"type:varchar(255)" json:"target_title"`
	Summary     string    `gorm:"type:varchar(500);not null" json:"summary"`
	Changes     string    `gorm:"type:json" json:"changes"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (WorkspaceActivity) TableName() string { return "workspace_activities" }

type WorkspacePresence struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	BoardID      uint      `gorm:"not null;index" json:"board_id"`
	UserID       uint      `gorm:"not null;index" json:"user_id"`
	ActiveCardID *uint     `json:"active_card_id"`
	LastSeenAt   time.Time `json:"last_seen_at"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (WorkspacePresence) TableName() string { return "workspace_presences" }