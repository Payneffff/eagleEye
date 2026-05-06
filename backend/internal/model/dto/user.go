package dto

// UserInfo 用户信息
type UserInfo struct {
	ID          uint64   `json:"id"`
	Username    string   `json:"username"`
	Nickname    string   `json:"nickname"`
	Avatar      string   `json:"avatar"`
	Permissions []string `json:"permissions"`
	Roles       []string `json:"roles"`
}

// UserResponse 用户响应
type UserResponse struct {
	ID        uint64 `json:"id"`
	Username  string `json:"username"`
	Nickname  string `json:"nickname"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	Avatar    string `json:"avatar"`
	DeptID    uint64 `json:"dept_id"`
	Status    int    `json:"status"`
	CreatedAt string `json:"created_at"`
}

// CreateUserRequest 创建用户请求
type CreateUserRequest struct {
	Username string `json:"username" binding:"required,min=3,max=64"`
	Password string `json:"password" binding:"required,min=6,max=128"`
	Nickname string `json:"nickname" binding:"max=64"`
	Email    string `json:"email" binding:"omitempty,email"`
	Phone    string `json:"phone" binding:"max=20"`
	DeptID   uint64 `json:"dept_id"`
	Status   int    `json:"status"`
}

// UpdateUserRequest 更新用户请求
type UpdateUserRequest struct {
	Nickname string `json:"nickname" binding:"max=64"`
	Email    string `json:"email" binding:"omitempty,email"`
	Phone    string `json:"phone" binding:"max=20"`
	DeptID   uint64 `json:"dept_id"`
	Status   int    `json:"status"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	AccessToken string   `json:"access_token"`
	TokenType   string   `json:"token_type"`
	ExpiresIn   int      `json:"expires_in"`
	User        UserInfo `json:"user"`
}

// MenuTree 菜单树
type MenuTree struct {
	ID         uint64     `json:"id"`
	MenuName   string     `json:"menu_name"`
	MenuType   int        `json:"menu_type"`
	Icon       string     `json:"icon"`
	Path       string     `json:"path"`
	Component  string     `json:"component"`
	Permission string     `json:"permission"`
	Sort       int        `json:"sort"`
	Children   []*MenuTree `json:"children,omitempty"`
}
