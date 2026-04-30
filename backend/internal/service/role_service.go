package service

import (
	"context"
	"eagleeye/internal/dao"
	"eagleeye/internal/model/dto"
	"eagleeye/internal/model/entity"
	"eagleeye/internal/pkg/errorx"
)

type RoleService interface {
	Create(ctx context.Context, req *dto.CreateRoleRequest) (*dto.RoleResponse, error)
	Update(ctx context.Context, id uint64, req *dto.UpdateRoleRequest) (*dto.RoleResponse, error)
	Delete(ctx context.Context, id uint64) error
	GetByID(ctx context.Context, id uint64) (*dto.RoleResponse, error)
	List(ctx context.Context, page, pageSize int, keyword string) ([]*dto.RoleResponse, int64, error)
	GetPermissionTree(ctx context.Context) ([]*dto.MenuTree, error)
	AssignPermissions(ctx context.Context, roleID uint64, menuIDs []uint64) error
}

type roleService struct {
	daoProvider dao.DAOProvider
}

func NewRoleService(daoProvider dao.DAOProvider) RoleService {
	return &roleService{daoProvider: daoProvider}
}

func (s *roleService) Create(ctx context.Context, req *dto.CreateRoleRequest) (*dto.RoleResponse, error) {
	existing, err := s.daoProvider.RoleDAO().GetByCode(ctx, req.RoleCode)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}
	if existing != nil {
		return nil, errorx.New(errorx.ErrAlreadyExists)
	}

	role := &entity.Role{
		RoleName:    req.RoleName,
		RoleCode:    req.RoleCode,
		Description: req.Description,
		DataScope:   req.DataScope,
		Status:      req.Status,
	}

	db := s.daoProvider.DB()
	tx := db.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err := tx.Create(role).Error; err != nil {
		tx.Rollback()
		return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
	}

	if len(req.MenuIDs) > 0 {
		for _, menuID := range req.MenuIDs {
			if err := tx.Create(&entity.RoleMenu{RoleID: role.ID, MenuID: menuID}).Error; err != nil {
				tx.Rollback()
				return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
			}
		}
	}

	if err := tx.Commit().Error; err != nil {
		return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
	}

	return s.GetByID(ctx, role.ID)
}

func (s *roleService) Update(ctx context.Context, id uint64, req *dto.UpdateRoleRequest) (*dto.RoleResponse, error) {
	role, err := s.daoProvider.RoleDAO().GetByID(ctx, id)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}
	if role == nil {
		return nil, errorx.New(errorx.ErrNotFound)
	}

	role.RoleName = req.RoleName
	role.Description = req.Description
	role.DataScope = req.DataScope
	role.Status = req.Status

	db := s.daoProvider.DB()
	tx := db.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err := tx.Save(role).Error; err != nil {
		tx.Rollback()
		return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
	}

	if req.MenuIDs != nil {
		if err := tx.Where("role_id = ?", id).Delete(&entity.RoleMenu{}).Error; err != nil {
			tx.Rollback()
			return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
		}
		for _, menuID := range req.MenuIDs {
			if err := tx.Create(&entity.RoleMenu{RoleID: id, MenuID: menuID}).Error; err != nil {
				tx.Rollback()
				return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
			}
		}
	}

	if err := tx.Commit().Error; err != nil {
		return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
	}

	return s.GetByID(ctx, id)
}

func (s *roleService) Delete(ctx context.Context, id uint64) error {
	role, err := s.daoProvider.RoleDAO().GetByID(ctx, id)
	if err != nil {
		return errorx.Wrap(errorx.ErrInternal, err)
	}
	if role == nil {
		return errorx.New(errorx.ErrNotFound)
	}

	db := s.daoProvider.DB()
	tx := db.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err := tx.Where("role_id = ?", id).Delete(&entity.RoleMenu{}).Error; err != nil {
		tx.Rollback()
		return errorx.Wrap(errorx.ErrDatabaseError, err)
	}
	if err := tx.Delete(role).Error; err != nil {
		tx.Rollback()
		return errorx.Wrap(errorx.ErrDatabaseError, err)
	}

	return tx.Commit().Error
}

func (s *roleService) GetByID(ctx context.Context, id uint64) (*dto.RoleResponse, error) {
	role, err := s.daoProvider.RoleDAO().GetByID(ctx, id)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}
	if role == nil {
		return nil, errorx.New(errorx.ErrNotFound)
	}

	menus, err := s.daoProvider.MenuDAO().GetRoleMenus(ctx, id)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}
	var menuIDs []uint64
	for _, m := range menus {
		menuIDs = append(menuIDs, m.ID)
	}

	return &dto.RoleResponse{
		ID:          role.ID,
		RoleName:    role.RoleName,
		RoleCode:    role.RoleCode,
		Description: role.Description,
		DataScope:   role.DataScope,
		Status:      role.Status,
		MenuIDs:     menuIDs,
		CreatedAt:   role.CreatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

func (s *roleService) List(ctx context.Context, page, pageSize int, keyword string) ([]*dto.RoleResponse, int64, error) {
	roles, total, err := s.daoProvider.RoleDAO().List(ctx, page, pageSize, keyword)
	if err != nil {
		return nil, 0, errorx.Wrap(errorx.ErrDatabaseError, err)
	}

	var responses []*dto.RoleResponse
	for _, role := range roles {
		responses = append(responses, &dto.RoleResponse{
			ID:          role.ID,
			RoleName:    role.RoleName,
			RoleCode:    role.RoleCode,
			Description: role.Description,
			DataScope:   role.DataScope,
			Status:      role.Status,
			CreatedAt:   role.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return responses, total, nil
}

func (s *roleService) GetPermissionTree(ctx context.Context) ([]*dto.MenuTree, error) {
	menus, err := s.daoProvider.MenuDAO().List(ctx)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}

	menuMap := make(map[uint64]*entity.Menu)
	for _, menu := range menus {
		menuMap[menu.ID] = menu
	}

	return buildMenuTree(menuMap), nil
}

func (s *roleService) AssignPermissions(ctx context.Context, roleID uint64, menuIDs []uint64) error {
	_, err := s.daoProvider.RoleDAO().GetByID(ctx, roleID)
	if err != nil {
		return errorx.Wrap(errorx.ErrInternal, err)
	}

	db := s.daoProvider.DB()
	tx := db.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err := tx.Where("role_id = ?", roleID).Delete(&entity.RoleMenu{}).Error; err != nil {
		tx.Rollback()
		return errorx.Wrap(errorx.ErrDatabaseError, err)
	}
	for _, menuID := range menuIDs {
		if err := tx.Create(&entity.RoleMenu{RoleID: roleID, MenuID: menuID}).Error; err != nil {
			tx.Rollback()
			return errorx.Wrap(errorx.ErrDatabaseError, err)
		}
	}

	return tx.Commit().Error
}
