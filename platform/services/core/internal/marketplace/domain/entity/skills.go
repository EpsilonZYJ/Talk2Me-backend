package entity

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrSkillAlreadyBoundMCP = errors.New("MCP already bound")
	ErrSkillMCPNotBound     = errors.New("MCP not bound")
	ErrSkillDeleted         = errors.New("skill deleted")
)

type Skill struct {
	ID          int64              `json:"id"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
	Path        string             `json:"path"`
	Likes       uint64             `json:"likes"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
	DeletedAt   time.Time          `json:"deleted_at"`
	MCPIDs      map[int64]struct{} `json:"mcp_ids"`
}

func NewSkill(name, description string) *Skill {
	name = strings.TrimSpace(name)
	now := time.Now()
	return &Skill{
		Name:        name,
		Description: description,
		Likes:       0,
		MCPIDs:      make(map[int64]struct{}),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

func (skill *Skill) SkillBindMCP(mcpID int64) error {
	if !skill.DeletedAt.IsZero() {
		return ErrSkillDeleted
	}
	if _, ok := skill.MCPIDs[mcpID]; ok {
		return ErrSkillAlreadyBoundMCP
	}
	skill.MCPIDs[mcpID] = struct{}{}
	skill.UpdatedAt = time.Now()
	return nil
}

func (skill *Skill) SkillUnbindMCP(mcpID int64) error {
	if !skill.DeletedAt.IsZero() {
		return ErrSkillDeleted
	}
	if _, ok := skill.MCPIDs[mcpID]; ok {
		delete(skill.MCPIDs, mcpID)
		skill.UpdatedAt = time.Now()
		return nil
	}
	return ErrSkillMCPNotBound
}

func (skill *Skill) SkillRename(name string) error {
	if !skill.DeletedAt.IsZero() {
		return ErrSkillDeleted
	}
	skill.Name = name
	skill.UpdatedAt = time.Now()
	return nil
}

func (skill *Skill) SkillModifyDescription(description string) error {
	if !skill.DeletedAt.IsZero() {
		return ErrSkillDeleted
	}
	skill.Description = description
	skill.UpdatedAt = time.Now()
	return nil
}

func (skill *Skill) SkillLiked() error {
	if !skill.DeletedAt.IsZero() {
		return ErrSkillDeleted
	}
	skill.Likes++
	return nil
}

func (skill *Skill) SkillDelete() error {
	if !skill.DeletedAt.IsZero() {
		return ErrSkillDeleted
	}
	skill.DeletedAt = time.Now()
	return nil
}

func (skill *Skill) SkillUnliked() error {
	if skill.DeletedAt.IsZero() {
		return ErrSkillDeleted
	}
	skill.Likes--
	return nil
}

func (skill *Skill) SkillSetPath(path string) error {
	if !skill.DeletedAt.IsZero() {
		return ErrSkillDeleted
	}
	skill.Path = path
	return nil
}
