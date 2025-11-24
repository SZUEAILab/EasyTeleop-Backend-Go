# Golang后端技术文档

## 1、项目概述
项目名称：EasyTeleop

核心功能：设备远程管理（注册、状态监控）、视频文件上传 / 存储 / 查询

技术栈：
> - 后端框架：Gin v1.10.1（Go 1.21+）
> - 数据库：MySQL 8.0+
> - 存储：本地文件存储（视频文件）
> - 通信：HTTP/HTTPS（前端接口）、MQTT（设备注册及状态）

## 2、数据模型设计
所有数据模型定义在 internal/model/ 目录下，用于规范数据传输格式和数据库映射。

### 2.1.1基础设备信息
```go
// 设备基础信息（映射 devices 表）
type DeviceInfo struct {
    DeviceID   int             `json:"device_id"`   // 设备ID
    Category   string          `json:"category"`    // 设备类别
    Type       string          `json:"type"`        // 设备型号(如"Quest")
    Config     map[string]string `json:"config"`    // 设备配置
    IsActive   bool            `json:"is_active"`   // 是否激活
    CreateTime time.Time       `json:"create_time"` // 创建时间
    UpdateTime time.Time       `json:"update_time"` // 更新时间
}
```
### 2.1.2 设备实时状态
```go
// 设备实时状态（映射 device_status 表）
type DevicesStatus struct {
    DeviceID     int       `json:"device_id"`      // 设备ID
    Category     string    `json:"category"`       // 设备类别(vr/arm/camera)
    ConnStatus   int       `json:"conn_status"`    // 连接状态(0-断开,1-连接,2-异常)
    LastActive   time.Time `json:"last_active"`    // 最后活跃时间
    ErrorMessage string    `json:"error_message"`  // 错误信息(可选)
}
```
### 2.1.3 视频文件信息
```go
// 视频文件信息（映射 videoses 表）
type VideoInfo struct {
    ID         int64     `json:"id"`           // 视频ID
    DeviceID   int       `json:"device_id"`    // 关联的设备ID
    FileName   string    `json:"file_name"`    // 视频文件名
    FilePath   string    `json:"file_path"`    // 视频本地存储路径
    FileSize   int64     `json:"file_size"`    // 视频文件大小（单位：字节）
    FileExt    string    `json:"file_ext"`     // 视频文件后缀
    UploadTime time.Time `json:"upload_time"`  // 视频上传时间
    IsValid    bool      `json:"is_valid"`     // 视频是否有效
}
```
### 2.1.4 视频上传请求
```go
// 视频上传请求参数（前端通过 multipart/form-data 传递）
type VideoUploadRequest struct {
    DeviceID int `json:"device_id" form:"device_id" binding:"required,min=1"` // 关联设备ID
}
```
## 3、数据库表结构
所有表通过 internal/storage/mysql_init.go 自动创建，支持服务重启幂等初始化。
### 3.1 表关系图
```plaintext
+---------------+       +----------------+       +---------------+
|   devices     |       | device_status  |       |    videos     |
+---------------+       +----------------+       +---------------+
| id (PK)       |<----->| device_id (PK) |       | id (PK)       |
| category      |       | category       |       | device_id (FK)|<----->| devices.id |
| type          |       | conn_status    |       | file_name     |
| config        |       | last_active    |       | file_path     |
| is_active     |       | error_message  |       | file_size     |
| create_time   |       +----------------+       | file_ext      |
| update_time   |                                | upload_time   |
+---------------+                                | is_valid      |
                                                 +---------------+
```
### 3.2 详细表结构
#### 3.2.1 设备基础信息表（devices）
| 字段名     | 类型         | 约束                     | 说明                                  |
|------------|--------------|--------------------------|---------------------------------------|
| id         | INT          | PRIMARY KEY              | 设备唯一 ID (由设备端或管理端分配)    |
| category   | VARCHAR(50)  | NOT NULL                 | 设备类别（如 vr/arm/camera）          |
| type       | VARCHAR(50)  | NOT NULL                 | 设备型号（如 Quest/UR5/C920）         |
| config     | TEXT         | NOT NULL                 | 设备配置（JSON 字符串，如 IP、端口）  |
| is_active  | TINYINT(1)   | NOT NULL DEFAULT 1       | 是否激活（1 = 正常，0 = 禁用）        |
| create_time| DATETIME     | NOT NULL DEFAULT NOW()   | 注册时间（自动填充）                  |
| update_time| DATETIME     | NOT NULL DEFAULT NOW()   | 最后更新时间（自动更新）              |
#### 3.2.2 设备状态表（device_status）
| 字段名       | 类型         | 约束                     | 说明                                  |
|--------------|--------------|--------------------------|---------------------------------------|
| device_id    | INT          | PRIMARY KEY, FK          | 关联设备 ID（外键 devices.id）         |
| category     | VARCHAR(50)  | NOT NULL                 | 设备类别（与 devices 表一致）         |
| conn_status  | TINYINT      | NOT NULL DEFAULT 0       | 连接状态: 0 = 断开, 1 = 连接, 2 = 异常 |
| last_active  | DATETIME     | NOT NULL                 | 最后活跃时间（状态上报时间）          |
| error_message| VARCHAR(255) | DEFAULT ""               | 错误信息（异常时非空，如 "网络超时"） |
| 外键约束     | -            | ON DELETE CASCADE        | 设备删除时，自动删除关联状态记录      |
#### 3.2.3 视频文件表（videos）
| 字段名       | 类型         | 约束                     | 说明                                  |
|--------------|--------------|--------------------------|---------------------------------------|
| id           | BIGINT       | PRIMARY KEY<br>AUTO_INCREMENT | 视频唯一 ID（自增）                 |
| device_id    | INT          | NOT NULL, FK             | 关联设备 ID（外键 devices.id）         |
| file_name    | VARCHAR(255) | NOT NULL                 | 视频文件名（唯一，如 1_20240921_test.mp4） |
| file_path    | VARCHAR(512) | NOT NULL, UNIQUE         | 本地存储路径（唯一，避免重复存储）    |
| file_size    | BIGINT       | NOT NULL                 | 文件大小（单位：字节）                |
| file_ext     | VARCHAR(20)  | NOT NULL                 | 文件后缀（如 mp4/avi/mov）            |
| upload_time  | DATETIME     | NOT NULL DEFAULT NOW()   | 上传时间（自动填充）                  |
| is_valid     | BOOLEAN      | DEFAULT TRUE             | 是否有效（1 = 正常, 0 = 已删除 / 损坏） |
| 外键约束     | -            | ON DELETE CASCADE        | 设备删除时，自动删除关联视频记录      |
| 索引         | -            | idx_device_id            | 优化“按设备 ID 查询视频”性能          |
| 索引         | -            | idx_upload_time          | 优化“按上传时间排序”性能              |
## 4、API接口文档
所有接口统一前缀 /api，支持跨域（CORS），返回格式为 JSON。
### 4.1接口规范
- 请求方法：遵循 RESTful 规范（GET = 查询，POST = 创建，DELETE = 删除）
- 参数位置：
  >   - 路径参数：/api/devices/:id（如设备 ID）
  >   - 查询参数：/api/videos/device/1?page=1&pageSize=10（分页后续添加）
  >   - 表单参数：multipart/form-data（视频上传）
