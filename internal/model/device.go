package model

import (
	"time"
)

// DeviceInfo 设备基础信息消息结构
type DeviceInfo struct {
	DeviceID   int               `json:"device_id"`   // 设备ID
	Category   string            `json:"category"`    // 设备类别
	Type       string            `json:"type"`        // 设备型号(如"Quest")
	Config     map[string]string `json:"config"`      // 设备配置
	IsActive   bool              `json:"is_active"`   // 是否激活
	CreateTime time.Time         `json:"create_time"` // 创建时间
	UpdateTime time.Time         `json:"update_time"` // 更新时间
}

// DeviceStatus 设备状态消息结构
type DeviceStatus struct {
	DeviceID     int       `json:"device_id"`     // 设备ID
	Category     string    `json:"category"`      // 设备类别(vr/arm/camera)
	ConnStatus   int       `json:"conn_status"`   // 连接状态(0-断开,1-连接,2-异常)
	LastActive   time.Time `json:"last_active"`   // 最后活跃时间
	ErrorMessage string    `json:"error_message"` // 错误信息(可选)
}

// DeviceGroup 按类别分组的设备列表（对应GET /devices的返回结构）？
type DeviceGroup struct {
	VR     []DeviceInfo `json:"vr"`     // VR设备列表
	Arm    []DeviceInfo `json:"arm"`    // 机械臂设备列表
	Camera []DeviceInfo `json:"camera"` // 摄像头设备列表
}

// TeleopGroup 遥操作组结构
type TeleopGroup struct {
	ID      string            `json:"id"`      // 组ID
	Config  TeleopGroupConfig `json:"config"`  // 组配置
	Running bool              `json:"running"` // 是否运行中
}

// TeleopGroupConfig 遥操作组配置详情
type TeleopGroupConfig struct {
	LeftArm     *int `json:"left_arm"`     // 左臂设备ID（可选）
	RightArm    *int `json:"right_arm"`    // 右臂设备ID（可选）
	VR          *int `json:"vr"`           // VR设备ID（可选）
	HeadCamera  *int `json:"head_camera"`  // 头部摄像头ID（可选）
	LeftCamera  *int `json:"left_camera"`  // 左腕摄像头ID（可选）
	RightCamera *int `json:"right_camera"` // 右腕摄像头ID（可选）
}
