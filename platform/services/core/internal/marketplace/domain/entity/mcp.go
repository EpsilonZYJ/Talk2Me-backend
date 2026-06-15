package entity

import "time"

type MCP struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"` // mcp工具简介
	Path        string    `json:"path"`        // mcp工具存储路径
	Likes       string    `json:"likes"`       // mcp收藏数量
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	DeletedAt   time.Time `json:"deleted_at"`
}

func NewMCP(name string) *MCP {
	return &MCP{
		Name: name,
	}
}
