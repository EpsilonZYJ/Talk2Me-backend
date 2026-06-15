package entity

import (
	"time"
)

type Skill struct {
	ID          int64              `json:"id"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
	Path        string             `json:"path"`
	Likes       int64              `json:"likes"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
	DeletedAt   time.Time          `json:"deleted_at"`
	MCPIDs      map[int64]struct{} `json:"mcp_ids"`
}

func NewSkill(name string) *Skill {
	return &Skill{
		Name:   name,
		MCPIDs: make(map[int64]struct{}),
	}
}
