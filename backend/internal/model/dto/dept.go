package dto

// DeptTreeResponse 部门树响应
type DeptTreeResponse struct {
	ID        uint64              `json:"id"`
	ParentID  uint64              `json:"parent_id"`
	DeptName  string              `json:"dept_name"`
	Sort      int                 `json:"sort"`
	Leader    string              `json:"leader"`
	Phone     string              `json:"phone"`
	Email     string              `json:"email"`
	Status    int                 `json:"status"`
	Children  []*DeptTreeResponse `json:"children,omitempty"`
}

// CreateDeptRequest 创建部门请求
type CreateDeptRequest struct {
	ParentID uint64 `json:"parent_id"`
	DeptName string `json:"dept_name" binding:"required"`
	Sort     int    `json:"sort"`
	Leader   string `json:"leader"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
	Status   int    `json:"status"`
}

// UpdateDeptRequest 更新部门请求
type UpdateDeptRequest struct {
	ParentID uint64 `json:"parent_id"`
	DeptName string `json:"dept_name" binding:"required"`
	Sort     int    `json:"sort"`
	Leader   string `json:"leader"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
	Status   int    `json:"status"`
}

// DeptMemberResponse 部门成员响应
type DeptMemberResponse struct {
	ID       uint64 `json:"id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Status   int    `json:"status"`
}

// SysDictResponse 字典响应
type SysDictResponse struct {
	ID        uint64 `json:"id"`
	DictType  string `json:"dict_type"`
	DictCode  string `json:"dict_code"`
	DictValue string `json:"dict_value"`
	SortOrder int    `json:"sort_order"`
	Status    int    `json:"status"`
	Remark    string `json:"remark"`
}

// SysConfigResponse 系统配置响应(完整版)
type SysConfigItemResponse struct {
	ID          uint64 `json:"id"`
	ConfigKey   string `json:"config_key"`
	ConfigValue string `json:"config_value"`
	ValueType   string `json:"value_type"`
	Description string `json:"description"`
	IsSystem    int    `json:"is_system"`
}
