package service

import (
	"context"
	"crypto/rand"
	"eagleeye/internal/dao"
	"eagleeye/internal/model/dto"
	"eagleeye/internal/model/entity"
	"eagleeye/internal/model/request"
	"eagleeye/internal/pkg/errorx"
	"encoding/hex"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// UserService 用户服务接口
type UserService interface {
	Login(ctx context.Context, req *request.LoginRequest) (*dto.LoginResponse, error)
	RefreshToken(ctx context.Context, userID uint64) (*dto.LoginResponse, error)
	Create(ctx context.Context, req *dto.CreateUserRequest) (*dto.UserResponse, error)
	Update(ctx context.Context, id uint64, req *dto.UpdateUserRequest) (*dto.UserResponse, error)
	Delete(ctx context.Context, id uint64) error
	GetByID(ctx context.Context, id uint64) (*dto.UserResponse, error)
	GetCurrentUser(ctx context.Context, id uint64) (*dto.UserInfo, error)
	List(ctx context.Context, req request.UserListRequest) ([]*dto.UserResponse, int64, error)
	ResetPassword(ctx context.Context, id uint64) (string, error)
	UpdatePassword(ctx context.Context, id uint64, oldPwd, newPwd string) error
	GetUserMenus(ctx context.Context, userID uint64) ([]*dto.MenuTree, error)
}

// userService 用户服务实现
type userService struct {
	daoProvider dao.DAOProvider
	jwtSecret   string
	jwtExpire   time.Duration
}

// NewUserService 创建用户服务
func NewUserService(daoProvider dao.DAOProvider, jwtSecret string, jwtExpire time.Duration) UserService {
	return &userService{
		daoProvider: daoProvider,
		jwtSecret:   jwtSecret,
		jwtExpire:   jwtExpire,
	}
}

// hashPassword 密码加密
func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// checkPassword 校验密码
func checkPassword(hashedPassword, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err == nil
}

// generateToken 生成JWT令牌
func (s *userService) generateToken(userID uint64, username string) (string, error) {
	claims := jwt.MapClaims{
		"user_id":  userID,
		"username": username,
		"exp":      time.Now().Add(s.jwtExpire).Unix(),
		"iat":      time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}

func (s *userService) Login(ctx context.Context, req *request.LoginRequest) (*dto.LoginResponse, error) {
	// 查询用户
	user, err := s.daoProvider.UserDAO().GetByUsername(ctx, req.Username)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}
	if user == nil {
		return nil, errorx.New(errorx.ErrUserNotFound)
	}

	// 检查用户状态
	if user.Status != 1 {
		return nil, errorx.New(errorx.ErrUserDisabled)
	}

	// 验证密码
	if !checkPassword(user.Password, req.Password) {
		return nil, errorx.New(errorx.ErrPasswordWrong)
	}

	// 生成Token
	token, err := s.generateToken(user.ID, user.Username)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}

	// 更新登录信息
	s.daoProvider.UserDAO().UpdateLoginInfo(ctx, user.ID, "")

	// 获取用户角色和权限
	roles, permissions := s.getUserRolesAndPermissions(ctx, user.ID)

	return &dto.LoginResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   int(s.jwtExpire.Seconds()),
		User: dto.UserInfo{
			ID:          user.ID,
			Username:    user.Username,
			Nickname:    user.Nickname,
			Avatar:      user.Avatar,
			Roles:       roles,
			Permissions: permissions,
		},
	}, nil
}

// getUserRolesAndPermissions 获取用户角色和权限
func (s *userService) getUserRolesAndPermissions(ctx context.Context, userID uint64) ([]string, []string) {
	var roles []string
	var permissions []string

	// 获取用户角色
	userRoles, err := s.daoProvider.RoleDAO().GetUserRoles(ctx, userID)
	if err != nil {
		return roles, permissions
	}

	roleIDs := make([]uint64, 0, len(userRoles))
	for _, role := range userRoles {
		roles = append(roles, role.RoleCode)
		roleIDs = append(roleIDs, role.ID)
	}

	// 获取角色对应的权限（菜单权限）
	permissionMap := make(map[string]bool)
	for _, roleID := range roleIDs {
		menus, err := s.daoProvider.MenuDAO().GetRoleMenus(ctx, roleID)
		if err != nil {
			continue
		}
		for _, menu := range menus {
			if menu.Permission != "" {
				permissionMap[menu.Permission] = true
			}
		}
	}

	for perm := range permissionMap {
		permissions = append(permissions, perm)
	}

	return roles, permissions
}

func (s *userService) RefreshToken(ctx context.Context, userID uint64) (*dto.LoginResponse, error) {
	user, err := s.daoProvider.UserDAO().GetByID(ctx, userID)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}
	if user == nil {
		return nil, errorx.New(errorx.ErrUserNotFound)
	}
	if user.Status != 1 {
		return nil, errorx.New(errorx.ErrUserDisabled)
	}

	token, err := s.generateToken(user.ID, user.Username)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}

	// 获取用户角色和权限
	roles, permissions := s.getUserRolesAndPermissions(ctx, user.ID)

	return &dto.LoginResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   int(s.jwtExpire.Seconds()),
		User: dto.UserInfo{
			ID:          user.ID,
			Username:    user.Username,
			Nickname:    user.Nickname,
			Avatar:      user.Avatar,
			Roles:       roles,
			Permissions: permissions,
		},
	}, nil
}

func (s *userService) Create(ctx context.Context, req *dto.CreateUserRequest) (*dto.UserResponse, error) {
	// 检查用户名是否已存在
	existing, err := s.daoProvider.UserDAO().GetByUsername(ctx, req.Username)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}
	if existing != nil {
		return nil, errorx.New(errorx.ErrAlreadyExists)
	}

	user := &entity.User{
		Username: req.Username,
		Nickname: req.Nickname,
		Email:    req.Email,
		Phone:    req.Phone,
		DeptID:   req.DeptID,
		Status:   req.Status,
	}

	hashedPwd, err := hashPassword(req.Password)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}
	user.Password = hashedPwd

	if err := s.daoProvider.UserDAO().Create(ctx, user); err != nil {
		return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
	}

	return &dto.UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Nickname:  user.Nickname,
		Email:     user.Email,
		Phone:     user.Phone,
		Avatar:    user.Avatar,
		DeptID:    user.DeptID,
		Status:    user.Status,
		CreatedAt: user.CreatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

func (s *userService) Update(ctx context.Context, id uint64, req *dto.UpdateUserRequest) (*dto.UserResponse, error) {
	user, err := s.daoProvider.UserDAO().GetByID(ctx, id)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}
	if user == nil {
		return nil, errorx.New(errorx.ErrUserNotFound)
	}

	user.Nickname = req.Nickname
	user.Email = req.Email
	user.Phone = req.Phone
	user.DeptID = req.DeptID
	user.Status = req.Status

	if err := s.daoProvider.UserDAO().Update(ctx, user); err != nil {
		return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
	}

	return &dto.UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Nickname:  user.Nickname,
		Email:     user.Email,
		Phone:     user.Phone,
		Avatar:    user.Avatar,
		DeptID:    user.DeptID,
		Status:    user.Status,
		CreatedAt: user.CreatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

func (s *userService) Delete(ctx context.Context, id uint64) error {
	user, err := s.daoProvider.UserDAO().GetByID(ctx, id)
	if err != nil {
		return errorx.Wrap(errorx.ErrInternal, err)
	}
	if user == nil {
		return errorx.New(errorx.ErrUserNotFound)
	}

	if err := s.daoProvider.UserDAO().Delete(ctx, id); err != nil {
		return errorx.Wrap(errorx.ErrDatabaseError, err)
	}
	return nil
}

func (s *userService) GetByID(ctx context.Context, id uint64) (*dto.UserResponse, error) {
	user, err := s.daoProvider.UserDAO().GetByID(ctx, id)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}
	if user == nil {
		return nil, errorx.New(errorx.ErrUserNotFound)
	}

	return &dto.UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Nickname:  user.Nickname,
		Email:     user.Email,
		Phone:     user.Phone,
		Avatar:    user.Avatar,
		DeptID:    user.DeptID,
		Status:    user.Status,
		CreatedAt: user.CreatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

func (s *userService) GetCurrentUser(ctx context.Context, id uint64) (*dto.UserInfo, error) {
	user, err := s.daoProvider.UserDAO().GetByID(ctx, id)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}
	if user == nil {
		return nil, errorx.New(errorx.ErrUserNotFound)
	}

	// 获取用户角色和权限
	roles, permissions := s.getUserRolesAndPermissions(ctx, user.ID)

	return &dto.UserInfo{
		ID:          user.ID,
		Username:    user.Username,
		Nickname:    user.Nickname,
		Avatar:      user.Avatar,
		Roles:       roles,
		Permissions: permissions,
	}, nil
}

func (s *userService) List(ctx context.Context, req request.UserListRequest) ([]*dto.UserResponse, int64, error) {
	users, total, err := s.daoProvider.UserDAO().List(ctx, req.Page, req.PageSize, req.Keyword, req.DeptID, req.Status)
	if err != nil {
		return nil, 0, errorx.Wrap(errorx.ErrDatabaseError, err)
	}

	var responses []*dto.UserResponse
	for _, user := range users {
		responses = append(responses, &dto.UserResponse{
			ID:        user.ID,
			Username:  user.Username,
			Nickname:  user.Nickname,
			Email:     user.Email,
			Phone:     user.Phone,
			Avatar:    user.Avatar,
			DeptID:    user.DeptID,
			Status:    user.Status,
			CreatedAt: user.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return responses, total, nil
}

func (s *userService) ResetPassword(ctx context.Context, id uint64) (string, error) {
	user, err := s.daoProvider.UserDAO().GetByID(ctx, id)
	if err != nil {
		return "", errorx.Wrap(errorx.ErrInternal, err)
	}
	if user == nil {
		return "", errorx.New(errorx.ErrUserNotFound)
	}

	// 生成随机密码
	newPasswordBytes := make([]byte, 4)
	rand.Read(newPasswordBytes)
	newPassword := "Pass@" + hex.EncodeToString(newPasswordBytes)
	hashedPwd, err := hashPassword(newPassword)
	if err != nil {
		return "", errorx.Wrap(errorx.ErrInternal, err)
	}
	user.Password = hashedPwd

	if err := s.daoProvider.UserDAO().Update(ctx, user); err != nil {
		return "", errorx.Wrap(errorx.ErrDatabaseError, err)
	}

	return newPassword, nil
}

func (s *userService) UpdatePassword(ctx context.Context, id uint64, oldPwd, newPwd string) error {
	user, err := s.daoProvider.UserDAO().GetByID(ctx, id)
	if err != nil {
		return errorx.Wrap(errorx.ErrInternal, err)
	}
	if user == nil {
		return errorx.New(errorx.ErrUserNotFound)
	}

	// 验证旧密码
	if !checkPassword(user.Password, oldPwd) {
		return errorx.New(errorx.ErrOldPasswordWrong)
	}

	hashedPwd, err := hashPassword(newPwd)
	if err != nil {
		return errorx.Wrap(errorx.ErrInternal, err)
	}
	user.Password = hashedPwd
	if err := s.daoProvider.UserDAO().Update(ctx, user); err != nil {
		return errorx.Wrap(errorx.ErrDatabaseError, err)
	}

	return nil
}

func (s *userService) GetUserMenus(ctx context.Context, userID uint64) ([]*dto.MenuTree, error) {
	// 获取用户角色
	roles, err := s.daoProvider.RoleDAO().GetUserRoles(ctx, userID)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
	}

	// 获取角色菜单
	menuMap := make(map[uint64]*entity.Menu)
	for _, role := range roles {
		menus, err := s.daoProvider.MenuDAO().GetRoleMenus(ctx, role.ID)
		if err != nil {
			return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
		}
		for _, menu := range menus {
			menuMap[menu.ID] = menu
		}
	}

	// 构建菜单树
	return buildMenuTree(menuMap), nil
}

// buildMenuTree 构建菜单树
func buildMenuTree(menuMap map[uint64]*entity.Menu) []*dto.MenuTree {
	var trees []*dto.MenuTree
	var menuList []*entity.Menu

	for _, menu := range menuMap {
		menuList = append(menuList, menu)
	}

	// 找出顶级菜单
	for _, menu := range menuList {
		if menu.ParentID == 0 {
			trees = append(trees, menuToTree(menu, menuList))
		}
	}

	return trees
}

func menuToTree(menu *entity.Menu, allMenus []*entity.Menu) *dto.MenuTree {
	tree := &dto.MenuTree{
		ID:        menu.ID,
		MenuName:  menu.MenuName,
		MenuType:  menu.MenuType,
		Icon:      menu.Icon,
		Path:      menu.Path,
		Component: menu.Component,
		Permission: menu.Permission,
		Sort:      menu.Sort,
	}

	// 查找子菜单
	for _, m := range allMenus {
		if m.ParentID == menu.ID {
			tree.Children = append(tree.Children, menuToTree(m, allMenus))
		}
	}

	return tree
}
