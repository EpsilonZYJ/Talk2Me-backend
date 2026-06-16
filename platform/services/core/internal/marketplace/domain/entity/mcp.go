package entity

import (
	"errors"
	"time"
)

var (
	ErrMCPDeleted = errors.New("mcp deleted")
)

type MCP struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"` // mcp工具简介
	Path        string    `json:"path"`        // mcp工具存储路径
	Likes       uint64    `json:"likes"`       // mcp收藏数量
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	DeletedAt   time.Time `json:"deleted_at"`
}

func NewMCP(name, description string) *MCP {
	now := time.Now()
	return &MCP{
		Name:        name,
		Description: description,
		Likes:       0,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

func (mcp *MCP) MCPRename(name string) error {
	if !mcp.DeletedAt.IsZero() {
		return ErrMCPDeleted
	}
	mcp.Name = name
	mcp.UpdatedAt = time.Now()
	return nil
}

func (mcp *MCP) MCPModifyDescription(description string) error {
	if !mcp.DeletedAt.IsZero() {
		return ErrMCPDeleted
	}
	mcp.Description = description
	mcp.UpdatedAt = time.Now()
	return nil
}

func (mcp *MCP) MCPLiked() error {
	if !mcp.DeletedAt.IsZero() {
		return ErrMCPDeleted
	}
	mcp.Likes++
	return nil
}

func (mcp *MCP) MCPDeleted() error {
	if !mcp.DeletedAt.IsZero() {
		return ErrMCPDeleted
	}
	mcp.DeletedAt = time.Now()
	return nil
}

func (mcp *MCP) MCPUnliked() error {
	if !mcp.DeletedAt.IsZero() {
		return ErrMCPDeleted
	}
	mcp.Likes--
	return nil
}

func (mcp *MCP) MCPSetPath(path string) error {
	if !mcp.DeletedAt.IsZero() {
		return ErrMCPDeleted
	}
	mcp.Path = path
	return nil
}
