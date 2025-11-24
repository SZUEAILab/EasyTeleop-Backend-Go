package model

import "time"

type VideoInfo struct {
	ID         int64     `json:"id"`          // 视频唯一ID（自增主键）
	DeviceID   int       `json:"device_id"`   // 关联的设备ID（外键，关联 devices.id）
	FileName   string    `json:"file_name"`   // 视频文件名
	FilePath   string    `json:"file_path"`   // 视频本地存储路径
	FileSize   int64     `json:"file_size"`   // 视频文件大小（单位：字节）
	FileExt    string    `json:"file_ext"`    // 视频文件后缀
	UploadTime time.Time `json:"upload_time"` // 视频上传时间
	IsValid    bool      `json:"is_valid"`    // 视频是否有效
}

// VideoUploadRequest 定义结构化的请求参数
type VideoUploadRequest struct {
	DeviceID int `json:"device_id" form:"device_id" binding:"required"`
}
