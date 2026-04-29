package handler

import (
	"eagleeye/internal/model/dto"
	"eagleeye/internal/pkg/errorx"
	"eagleeye/internal/pkg/response"
	"eagleeye/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

// AIConfigHandler AI配置处理器
type AIConfigHandler struct {
	aiConfigService service.AIConfigService
}

// NewAIConfigHandler 创建AI配置处理器
func NewAIConfigHandler(aiConfigService service.AIConfigService) *AIConfigHandler {
	return &AIConfigHandler{aiConfigService: aiConfigService}
}

// Get 获取通道AI配置
func (h *AIConfigHandler) Get(c *gin.Context) {
	channelID, _ := strconv.ParseUint(c.Param("channel_id"), 10, 64)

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

// Save 保存AI配置
func (h *AIConfigHandler) Save(c *gin.Context) {
	channelID, _ := strconv.ParseUint(c.Param("channel_id"), 10, 64)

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

// BatchUpdate 批量更新AI配置
func (h *AIConfigHandler) BatchUpdate(c *gin.Context) {
	var req struct {
		ChannelIDs []uint64                   `json:"channel_ids"`
		Config     map[string]interface{} `json:"config"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errorx.ErrInvalidParam, "参数错误")
		return
	}

	h.aiConfigService.BatchUpdate(c.Request.Context(), req.ChannelIDs, req.Config)
	response.Success(c, nil)
}

// GetDetectTypes 获取识别类型列表
func (h *AIConfigHandler) GetDetectTypes(c *gin.Context) {
	types := h.aiConfigService.GetDetectTypes()
	response.Success(c, gin.H{"list": types})
}
