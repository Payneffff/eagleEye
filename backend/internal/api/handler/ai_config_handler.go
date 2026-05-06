package handler

import (
	"eagleeye/internal/model/dto"
	"eagleeye/internal/pkg/errorx"
	"eagleeye/internal/pkg/response"
	"eagleeye/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

type AIConfigHandler struct {
	aiConfigService service.AIConfigService
}

func NewAIConfigHandler(aiConfigService service.AIConfigService) *AIConfigHandler {
	return &AIConfigHandler{aiConfigService: aiConfigService}
}

func (h *AIConfigHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	configs, total, err := h.aiConfigService.List(c.Request.Context(), page, pageSize)
	if err != nil {
		response.Error(c, errorx.ErrInternal, "获取配置列表失败")
		return
	}

	response.Success(c, gin.H{"list": configs, "total": total})
}

func (h *AIConfigHandler) Get(c *gin.Context) {
	channelID, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	config, err := h.aiConfigService.GetByChannelID(c.Request.Context(), channelID)
	if err != nil {
		if bizErr, ok := errorx.IsBusinessError(err); ok {
			response.Error(c, bizErr.Code, bizErr.Message)
			return
		}
		response.Error(c, errorx.ErrInternal, "获取配置失败")
		return
	}

	response.Success(c, config)
}

func (h *AIConfigHandler) Save(c *gin.Context) {
	channelID, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	var req dto.CreateAIConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误")
		return
	}

	config, err := h.aiConfigService.Save(c.Request.Context(), channelID, &req)
	if err != nil {
		response.Error(c, errorx.ErrInternal, "保存失败")
		return
	}

	response.Success(c, config)
}

func (h *AIConfigHandler) BatchUpdate(c *gin.Context) {
	var req struct {
		ChannelIDs []uint64              `json:"channel_ids"`
		Config     map[string]interface{} `json:"config"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误")
		return
	}

	h.aiConfigService.BatchUpdate(c.Request.Context(), req.ChannelIDs, req.Config)
	response.Success(c, nil)
}

func (h *AIConfigHandler) GetDetectTypes(c *gin.Context) {
	types, err := h.aiConfigService.GetDetectTypes(c.Request.Context())
	if err != nil {
		response.Error(c, errorx.ErrInternal, "获取检测类型失败")
		return
	}
	response.Success(c, gin.H{"list": types})
}

func (h *AIConfigHandler) CreateDetectType(c *gin.Context) {
	var req dto.CreateDetectTypeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误")
		return
	}
	result, err := h.aiConfigService.CreateDetectType(c.Request.Context(), &req)
	if err != nil {
		response.Error(c, errorx.ErrInternal, "创建失败")
		return
	}
	response.Success(c, result)
}

func (h *AIConfigHandler) UpdateDetectType(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req dto.UpdateDetectTypeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误")
		return
	}
	result, err := h.aiConfigService.UpdateDetectType(c.Request.Context(), id, &req)
	if err != nil {
		if bizErr, ok := errorx.IsBusinessError(err); ok {
			response.Error(c, bizErr.Code, bizErr.Message)
			return
		}
		response.Error(c, errorx.ErrInternal, "更新失败")
		return
	}
	response.Success(c, result)
}

func (h *AIConfigHandler) DeleteDetectType(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := h.aiConfigService.DeleteDetectType(c.Request.Context(), id); err != nil {
		if bizErr, ok := errorx.IsBusinessError(err); ok {
			response.Error(c, bizErr.Code, bizErr.Message)
			return
		}
		response.Error(c, errorx.ErrInternal, "删除失败")
		return
	}
	response.Success(c, nil)
}

func (h *AIConfigHandler) ListModels(c *gin.Context) {
	models, err := h.aiConfigService.ListModels(c.Request.Context())
	if err != nil {
		response.Error(c, errorx.ErrInternal, "获取模型列表失败")
		return
	}
	response.Success(c, gin.H{"list": models})
}

func (h *AIConfigHandler) GetModel(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	model, err := h.aiConfigService.GetModel(c.Request.Context(), id)
	if err != nil {
		response.Error(c, errorx.ErrNotFound, "模型不存在")
		return
	}
	response.Success(c, model)
}

func (h *AIConfigHandler) CreateModel(c *gin.Context) {
	var req dto.CreateAIModelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误")
		return
	}
	result, err := h.aiConfigService.CreateModel(c.Request.Context(), &req)
	if err != nil {
		response.Error(c, errorx.ErrInternal, "创建模型失败")
		return
	}
	response.Success(c, result)
}

func (h *AIConfigHandler) UpdateModel(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req dto.UpdateAIModelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误")
		return
	}
	result, err := h.aiConfigService.UpdateModel(c.Request.Context(), id, &req)
	if err != nil {
		response.Error(c, errorx.ErrInternal, "更新模型失败")
		return
	}
	response.Success(c, result)
}

func (h *AIConfigHandler) DeleteModel(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := h.aiConfigService.DeleteModel(c.Request.Context(), id); err != nil {
		if bizErr, ok := errorx.IsBusinessError(err); ok {
			response.Error(c, bizErr.Code, bizErr.Message)
			return
		}
		response.Error(c, errorx.ErrInternal, "删除模型失败")
		return
	}
	response.Success(c, nil)
}

func (h *AIConfigHandler) SetDefaultModel(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := h.aiConfigService.SetDefaultModel(c.Request.Context(), id); err != nil {
		response.Error(c, errorx.ErrInternal, "设置默认模型失败")
		return
	}
	response.Success(c, nil)
}
