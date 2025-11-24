package handler

import (
	"EasyTeleop/internal/model"
	"EasyTeleop/internal/storage"
	"fmt"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// VideoHandler 视频相关接口处理器
type VideoHandler struct {
	UploadDir string   // 视频本地存储根目录（如 "./uploads/videos"）
	MaxSize   int64    // 视频最大允许大小（单位：字节，默认100MB=1024*1024*100）
	AllowExt  []string // 允许的视频格式（如 ["mp4", "avi", "mov"]）
}

// NewVideoHandler 创建视频处理器实例（初始化存储目录和默认配置）
func NewVideoHandler() *VideoHandler {
	uploadDir := "./uploads/videos"
	// 自动创建存储目录（权限0755：所有者读写执行，其他只读执行）
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		log.Fatalf("创建视频存储目录[%s]失败: %v", uploadDir, err)
	}

	return &VideoHandler{
		UploadDir: uploadDir,
		MaxSize:   1024 * 1024 * 100,                            // 默认100MB
		AllowExt:  []string{"mp4", "avi", "mov", "mkv", "hdf5"}, // 常见视频格式
	}
}

// RegisterRoutes 注册视频相关路由
func (h *VideoHandler) RegisterRoutes(router *gin.RouterGroup) {
	videoGroup := router.Group("/videos")
	{
		videoGroup.POST("/upload", h.UploadVideo)         // 上传视频（文件存储+信息入库）
		videoGroup.GET("/device/:id", h.ListDeviceVideos) // 按设备ID查询视频列表
	}
}

// UploadVideo 接收前端视频文件并处理
func (h *VideoHandler) UploadVideo(c *gin.Context) {
	// 1. 绑定前端传递的非文件参数（device_id）
	var req model.VideoUploadRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "参数解析失败: " + err.Error(),
		})
		return
	}

	// 2. 验证关联的设备是否存在
	if exists, err := h.checkDeviceExists(req.DeviceID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "检查设备状态失败: " + err.Error(),
		})
		return
	} else if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error": fmt.Sprintf("关联设备不存在（device_id=%d）", req.DeviceID),
		})
		return
	}

	// 3. 接收前端上传的视频文件（form-data中name为"video"的字段）
	fileHeader, err := c.FormFile("video")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "获取视频文件失败: " + err.Error(),
		})
		return
	}
	// 打开文件流（后续保存用，需 defer 关闭）
	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "打开视频文件流失败: " + err.Error(),
		})
		return
	}
	defer file.Close()

	// 4. 校验文件大小和格式
	if err := h.validateVideoFile(fileHeader); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// 5. 生成唯一存储路径
	fileInfo, err := h.generateUniqueFileInfo(fileHeader, req.DeviceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "生成视频存储信息失败: " + err.Error(),
		})
		return
	}

	// 6. 保存视频文件到本地目录
	if err := c.SaveUploadedFile(fileHeader, fileInfo.FilePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("本地存储视频失败: %v（路径：%s）", err, fileInfo.FilePath),
		})
		return
	}

	// 7. 记录视频元信息到数据库
	if err := h.saveVideoToDB(fileInfo); err != nil {
		// 数据库写入失败时，删除已存储的本地文件（避免垃圾文件）
		os.Remove(fileInfo.FilePath)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "视频信息写入数据库失败: " + err.Error(),
		})
		return
	}

	// 8. 上传成功，返回视频完整信息
	c.JSON(http.StatusOK, gin.H{
		"message": "视频上传成功",
		"handler": fileInfo,
	})
}

// ListDeviceVideos 按设备ID查询视频列表
func (h *VideoHandler) ListDeviceVideos(c *gin.Context) {
	// 1. 解析路径参数（设备ID）
	deviceIDStr := c.Param("id")
	deviceID, err := strconv.Atoi(deviceIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "无效设备ID，必须是整数",
		})
		return
	}

	// 2. 验证设备是否存在
	if exists, err := h.checkDeviceExists(deviceID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "检查设备状态失败: " + err.Error(),
		})
		return
	} else if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error": fmt.Sprintf("设备不存在（device_id=%d）", deviceID),
		})
		return
	}

	// 3. 解析分页参数（默认页码1，每页10条）
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	// 校正分页参数（避免负数或过大值）
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	// 4. 查询数据库获取视频列表和总数
	videos, total, err := h.queryVideosByDeviceID(deviceID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "查询视频列表失败: " + err.Error(),
		})
		return
	}

	// 5. 返回分页结果
	c.JSON(http.StatusOK, gin.H{
		"total":    total,
		"list":     videos,
		"page":     page,
		"pageSize": pageSize,
	})
}

// checkDeviceExists 检查设备是否存在
func (h *VideoHandler) checkDeviceExists(deviceID int) (bool, error) {
	var exists bool
	err := storage.DB.QueryRow(`
		SELECT EXISTS(SELECT 1 FROM devices WHERE id = ?)
	`, deviceID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("DB查询失败: %w", err)
	}
	return exists, nil
}

// validateVideoFile 校验视频文件大小和格式
func (h *VideoHandler) validateVideoFile(fileHeader *multipart.FileHeader) error {
	// 校验文件大小
	if fileHeader.Size > h.MaxSize {
		return fmt.Errorf(
			"文件过大（最大允许%.2fMB，当前%.2fMB）",
			float64(h.MaxSize)/(1024*1024),
			float64(fileHeader.Size)/(1024*1024),
		)
	}

	// 校验文件格式（通过后缀判断，转小写避免大小写问题）
	fileExt := strings.ToLower(filepath.Ext(fileHeader.Filename))
	fileExt = strings.TrimPrefix(fileExt, ".") // 去掉前缀"."，如 ".mp4" → "mp4"
	extAllowed := make(map[string]bool)
	for _, ext := range h.AllowExt {
		extAllowed[ext] = true
	}
	if !extAllowed[fileExt] {
		return fmt.Errorf(
			"不支持的文件格式（支持：%s，当前：%s）",
			strings.Join(h.AllowExt, ", "),
			fileExt,
		)
	}

	return nil
}

// generateUniqueFileInfo 生成唯一的视频文件信息（路径、名称、后缀等）
func (h *VideoHandler) generateUniqueFileInfo(fileHeader *multipart.FileHeader, deviceID int) (*model.VideoInfo, error) {
	// 1. 提取文件基础信息
	originalName := fileHeader.Filename
	fileSize := fileHeader.Size
	fileExt := strings.ToLower(filepath.Ext(originalName))
	fileExt = strings.TrimPrefix(fileExt, ".")

	// 2. 生成唯一文件名（格式：设备ID_时间戳_原文件名.后缀，避免重复）
	timestamp := time.Now().Format("20060102150405")                   // 年月日时分秒（如 20240921143000）
	cleanOriginalName := strings.TrimSuffix(originalName, "."+fileExt) // 去掉原文件名的后缀
	uniqueFileName := fmt.Sprintf("%d_%s_%s.%s", deviceID, timestamp, cleanOriginalName, fileExt)

	// 3. 拼接完整存储路径（根目录+唯一文件名）
	filePath := filepath.Join(h.UploadDir, uniqueFileName)
	// 检查路径是否超出系统限制（避免路径过长）
	if len(filePath) > 512 {
		return nil, fmt.Errorf("存储路径过长（%s），请缩短原文件名", filePath)
	}

	// 4. 构造Video模型（后续入库用）
	return &model.VideoInfo{
		DeviceID:   deviceID,
		FileName:   uniqueFileName,
		FilePath:   filePath,
		FileSize:   fileSize,
		FileExt:    fileExt,
		UploadTime: time.Now(),
		IsValid:    true,
	}, nil
}

// saveVideoToDB 保存视频元信息到数据库（内部封装存储逻辑）
func (h *VideoHandler) saveVideoToDB(video *model.VideoInfo) error {
	// 执行插入SQL
	result, err := storage.DB.Exec(`
		INSERT INTO videos (
			device_id, file_name, file_path, file_size, 
			file_ext, upload_time, is_valid
		) VALUES (?, ?, ?, ?, ?, ?, ?)
	`, video.DeviceID, video.FileName, video.FilePath,
		video.FileSize, video.FileExt, video.UploadTime, video.IsValid)
	if err != nil {
		return fmt.Errorf("DB插入失败: %w", err)
	}

	// 获取自增主键ID（回写到Video模型，方便后续使用）
	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("获取自增ID失败: %w", err)
	}
	video.ID = id

	return nil
}

// queryVideosByDeviceID 按设备ID查询视频列表（内部封装查询逻辑）
func (h *VideoHandler) queryVideosByDeviceID(deviceID, page, pageSize int) ([]model.VideoInfo, int64, error) {
	// 1. 查询总条数（用于分页计算）
	var total int64
	err := storage.DB.QueryRow(`
		SELECT COUNT(*) FROM videos 
		WHERE device_id = ? AND is_valid = true
	`, deviceID).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}

	// 2. 计算分页偏移量（LIMIT offset, pageSize）
	offset := (page - 1) * pageSize
	if offset < 0 {
		offset = 0
	}

	// 3. 查询当前页视频列表（按上传时间倒序，最新在前）
	rows, err := storage.DB.Query(`
		SELECT id, device_id, file_name, file_path, 
		       file_size, file_ext, upload_time, is_valid
		FROM videos 
		WHERE device_id = ? AND is_valid = true
		ORDER BY upload_time DESC
		LIMIT ? OFFSET ?
	`, deviceID, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("查询列表失败: %w", err)
	}
	defer rows.Close()

	// 4. 解析查询结果
	var videos []model.VideoInfo
	for rows.Next() {
		var v model.VideoInfo
		err := rows.Scan(
			&v.ID, &v.DeviceID, &v.FileName, &v.FilePath,
			&v.FileSize, &v.FileExt, &v.UploadTime, &v.IsValid,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("解析数据失败: %w", err)
		}
		videos = append(videos, v)
	}

	// 检查遍历过程中的错误（如数据库连接中断）
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("遍历结果失败: %w", err)
	}

	return videos, total, nil
}
