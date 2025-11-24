package handler

import (
	"EasyTeleop/internal/model"
	"EasyTeleop/internal/storage"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// DeviceHandler 设备相关接口处理器
type DeviceHandler struct{}

// NewDeviceHandler 创建新的设备处理器实例
func NewDeviceHandler() *DeviceHandler {
	return &DeviceHandler{}
}

// RegisterRoutes 注册设备相关路由
func (h *DeviceHandler) RegisterRoutes(router *gin.RouterGroup) {
	deviceGroup := router.Group("/devices")
	{
		deviceGroup.GET("", h.ListDevices)          // 获取所有设备列表
		deviceGroup.GET("/:id", h.GetDevice)        // 获取单个设备详情
		deviceGroup.GET("/:id/status", h.GetStatus) // 获取单个设备状态
		deviceGroup.DELETE("/:id", h.DeleteDevice)  // 删除设备
	}
}

// ListDevices 获取所有设备列表
func (h *DeviceHandler) ListDevices(c *gin.Context) {
	rows, err := storage.DB.Query(`
		SELECT id, category, type, config, is_active, create_time, updated_at 
		FROM devices 
		ORDER BY create_time DESC
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "查询设备列表失败: " + err.Error(),
		})
		return
	}
	defer rows.Close()

	var devices []model.DeviceInfo
	for rows.Next() {
		var d model.DeviceInfo
		var configStr string

		err := rows.Scan(
			&d.DeviceID,
			&d.Category,
			&d.Type,
			&configStr,
			&d.IsActive,
			&d.CreateTime,
			&d.UpdateTime,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "解析设备数据失败: " + err.Error(),
			})
			return
		}

		// 解析JSON配置，用标准库log.Warnf替代c.Logger().Warnf
		if configStr != "" {
			if err := json.Unmarshal([]byte(configStr), &d.Config); err != nil {
				log.Printf("警告：解析设备ID=%d的配置失败: %v", d.DeviceID, err) // 标准库日志
				d.Config = make(map[string]string)
			}
		} else {
			d.Config = make(map[string]string)
		}

		devices = append(devices, d)
	}

	if err := rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "遍历设备列表失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, devices)
}

// GetDevice 获取单个设备详情
func (h *DeviceHandler) GetDevice(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的设备ID，必须是整数",
		})
		return
	}

	var d model.DeviceInfo
	var configStr string
	err = storage.DB.QueryRow(`
		SELECT id, category, type, config, is_active, create_time, updated_at 
		FROM devices 
		WHERE id = ?
	`, id).Scan(
		&d.DeviceID,
		&d.Category,
		&d.Type,
		&configStr,
		&d.IsActive,
		&d.CreateTime,
		&d.UpdateTime,
	)
	if err != nil {
		if err.Error() == "sql: no rows in result set" {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "未找到ID为" + idStr + "的设备",
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "查询设备信息失败: " + err.Error(),
			})
		}
		return
	}

	// 解析配置，用标准库log记录警告
	d.Config = make(map[string]string)
	if configStr != "" {
		if err := json.Unmarshal([]byte(configStr), &d.Config); err != nil {
			log.Printf("警告：解析设备ID=%d的配置失败: %v", d.DeviceID, err) // 标准库日志
		}
	}

	c.JSON(http.StatusOK, d)
}

// GetStatus 获取单个设备状态
func (h *DeviceHandler) GetStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的设备ID，必须是整数",
		})
		return
	}

	// 检查设备是否存在
	var exists bool
	err = storage.DB.QueryRow(`
		SELECT EXISTS(SELECT 1 FROM devices WHERE id = ?)
	`, id).Scan(&exists)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "检查设备是否存在失败: " + err.Error(),
		})
		return
	}

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "未找到ID为" + idStr + "的设备",
		})
		return
	}

	// 查询设备状态
	var status model.DeviceStatus
	err = storage.DB.QueryRow(`
		SELECT device_id, category, conn_status, last_active, error_message 
		FROM device_status 
		WHERE device_id = ?
	`, id).Scan(
		&status.DeviceID,
		&status.Category,
		&status.ConnStatus,
		&status.LastActive,
		&status.ErrorMessage,
	)
	if err != nil {
		if err.Error() == "sql: no rows in result set" {
			// 返回默认状态
			c.JSON(http.StatusOK, model.DeviceStatus{
				DeviceID:     id,
				Category:     "",
				ConnStatus:   0,
				LastActive:   time.Time{},
				ErrorMessage: "设备尚未上报状态",
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "查询设备状态失败: " + err.Error(),
			})
		}
		return
	}

	c.JSON(http.StatusOK, status)
}

// DeleteDevice 删除设备
func (h *DeviceHandler) DeleteDevice(c *gin.Context) {
	// 1. 解析路径参数中的设备ID
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的设备ID，必须是整数",
		})
		return
	}

	// 2. 先检查设备是否存在
	var exists bool
	err = storage.DB.QueryRow(`
		SELECT EXISTS(SELECT 1 FROM devices WHERE id = ?)
	`, id).Scan(&exists)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "检查设备是否存在失败: " + err.Error(),
		})
		return
	}
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "未找到ID为" + idStr + "的设备，无需删除",
		})
		return
	}

	// 3. 执行删除操作（先删状态表，再删基础表，避免外键约束问题）
	if err := deleteDeviceFromDB(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "删除设备失败: " + err.Error(),
		})
		return
	}

	// 4. 删除成功响应
	c.JSON(http.StatusOK, gin.H{
		"message": "设备ID=" + idStr + "已成功删除（含状态信息）",
	})
}

// deleteDeviceFromDB 从数据库删除设备
func deleteDeviceFromDB(deviceID int) error {
	// 开启事务：确保两个表的删除操作要么同时成功，要么同时失败
	tx, err := storage.DB.Begin()
	if err != nil {
		return fmt.Errorf("开启事务失败: %w", err)
	}

	// 第一步：删除设备状态
	_, err = tx.Exec(`DELETE FROM device_status WHERE device_id = ?`, deviceID)
	if err != nil {
		tx.Rollback() // 删除失败，回滚事务
		return fmt.Errorf("删除设备状态失败: %w", err)
	}

	// 第二步：删除设备基础信息
	_, err = tx.Exec(`DELETE FROM devices WHERE id = ?`, deviceID)
	if err != nil {
		tx.Rollback() // 删除失败，回滚事务
		return fmt.Errorf("删除设备基础信息失败: %w", err)
	}

	// 提交事务：两个删除操作都成功，确认提交
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交删除事务失败: %w", err)
	}

	return nil
}
