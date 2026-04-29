package dto

// CreateRoleRequest 创建角色请求
type CreateRoleRequest struct {
	RoleName    string  `json:"role_name" binding:"required"`
	RoleCode    string  `json:"role_code" binding:"required"`
	Description string  `json:"description"`
	DataScope   int     `json:"data_scope"`
	MenuIDs     []uint64 `json:"menu_ids"`
	Status      int     `json:"status"`
}

// UpdateRoleRequest 更新角色请求
type UpdateRoleRequest struct {
	RoleName    string   `json:"role_name" binding:"required"`
	Description string   `json:"description"`
	DataScope   int      `json:"data_scope"`
	MenuIDs     []uint64 `json:"menu_ids,omitempty"`
	Status      int      `json:"status"`
}

// RoleResponse 角色响应
type RoleResponse struct {
	ID          uint64   `json:"id"`
	RoleName    string   `json:"role_name"`
	RoleCode    string   `json:"role_code"`
	Description string   `json:"description"`
	DataScope   int      `json:"data_scope"`
	Status      int      `json:"status"`
	MenuIDs     []uint64 `json:"menu_ids,omitempty"`
	CreatedAt   string   `json:"created_at"`
}
