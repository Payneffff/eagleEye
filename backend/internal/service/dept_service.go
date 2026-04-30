package service

import (
	"context"
	"eagleeye/internal/dao"
	"eagleeye/internal/model/dto"
	"eagleeye/internal/model/entity"
	"eagleeye/internal/pkg/errorx"
)

// DeptService 部门服务接口
type DeptService interface {
	GetTree(ctx context.Context) ([]*dto.DeptTreeResponse, error)
	GetByID(ctx context.Context, id uint64) (*dto.DeptTreeResponse, error)
	GetMembers(ctx context.Context, id uint64) ([]*dto.DeptMemberResponse, error)
	Create(ctx context.Context, req *dto.CreateDeptRequest) (*dto.DeptTreeResponse, error)
	Update(ctx context.Context, id uint64, req *dto.UpdateDeptRequest) (*dto.DeptTreeResponse, error)
	Delete(ctx context.Context, id uint64) error
}

type deptService struct {
	daoProvider dao.DAOProvider
}

func NewDeptService(daoProvider dao.DAOProvider) DeptService {
	return &deptService{daoProvider: daoProvider}
}

func (s *deptService) GetTree(ctx context.Context) ([]*dto.DeptTreeResponse, error) {
	depts, err := s.daoProvider.DeptDAO().List(ctx)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
	}
	return buildDeptTree(depts, 0), nil
}

func (s *deptService) GetByID(ctx context.Context, id uint64) (*dto.DeptTreeResponse, error) {
	dept, err := s.daoProvider.DeptDAO().GetByID(ctx, id)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}
	if dept == nil {
		return nil, errorx.New(errorx.ErrNotFound)
	}
	return deptToResponse(dept), nil
}

func (s *deptService) GetMembers(ctx context.Context, id uint64) ([]*dto.DeptMemberResponse, error) {
	users, _, err := s.daoProvider.UserDAO().List(ctx, 1, 1000, "", id, -1)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
	}
	var members []*dto.DeptMemberResponse
	for _, u := range users {
		members = append(members, &dto.DeptMemberResponse{
			ID:       u.ID,
			Username: u.Username,
			Nickname: u.Nickname,
			Email:    u.Email,
			Phone:    u.Phone,
			Status:   u.Status,
		})
	}
	return members, nil
}

func (s *deptService) Create(ctx context.Context, req *dto.CreateDeptRequest) (*dto.DeptTreeResponse, error) {
	dept := &entity.Dept{
		ParentID: req.ParentID,
		DeptName: req.DeptName,
		Sort:     req.Sort,
		Leader:   req.Leader,
		Phone:    req.Phone,
		Email:    req.Email,
		Status:   req.Status,
	}
	if dept.Status == 0 {
		dept.Status = 1
	}

	if err := s.daoProvider.DeptDAO().Create(ctx, dept); err != nil {
		return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
	}
	return deptToResponse(dept), nil
}

func (s *deptService) Update(ctx context.Context, id uint64, req *dto.UpdateDeptRequest) (*dto.DeptTreeResponse, error) {
	dept, err := s.daoProvider.DeptDAO().GetByID(ctx, id)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}
	if dept == nil {
		return nil, errorx.New(errorx.ErrNotFound)
	}

	dept.ParentID = req.ParentID
	dept.DeptName = req.DeptName
	dept.Sort = req.Sort
	dept.Leader = req.Leader
	dept.Phone = req.Phone
	dept.Email = req.Email
	dept.Status = req.Status

	if err := s.daoProvider.DeptDAO().Update(ctx, dept); err != nil {
		return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
	}
	return deptToResponse(dept), nil
}

func (s *deptService) Delete(ctx context.Context, id uint64) error {
	dept, err := s.daoProvider.DeptDAO().GetByID(ctx, id)
	if err != nil {
		return errorx.Wrap(errorx.ErrInternal, err)
	}
	if dept == nil {
		return errorx.New(errorx.ErrNotFound)
	}

	children, err := s.daoProvider.DeptDAO().GetChildren(ctx, id)
	if err != nil {
		return errorx.Wrap(errorx.ErrDatabaseError, err)
	}
	if len(children) > 0 {
		return errorx.New(errorx.ErrDeptHasChildren)
	}

	return s.daoProvider.DeptDAO().Delete(ctx, id)
}

func deptToResponse(dept *entity.Dept) *dto.DeptTreeResponse {
	return &dto.DeptTreeResponse{
		ID:       dept.ID,
		ParentID: dept.ParentID,
		DeptName: dept.DeptName,
		Sort:     dept.Sort,
		Leader:   dept.Leader,
		Phone:    dept.Phone,
		Email:    dept.Email,
		Status:   dept.Status,
	}
}

func buildDeptTree(depts []*entity.Dept, parentID uint64) []*dto.DeptTreeResponse {
	var tree []*dto.DeptTreeResponse
	for _, dept := range depts {
		if dept.ParentID == parentID {
			node := deptToResponse(dept)
			node.Children = buildDeptTree(depts, dept.ID)
			tree = append(tree, node)
		}
	}
	return tree
}
