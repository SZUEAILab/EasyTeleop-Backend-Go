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
  - 路径参数：/api/devices/:id（如设备 ID）
  - 查询参数：/api/videos/device/1?page=1&pageSize=10（分页后续添加）
  - 表单参数：multipart/form-data（视频上传）
### 4.2健康检查接口
##### 请求信息
- URL：/health
- 方法：GET
- 参数：无
##### 响应示例
```json
{
    "status": "ok",
    "message": "EasyTeleop service is running",
    "timestamp": 1695283200
}
```
### 4.3设备管理接口
#### 4.3.1获取设备列表
##### 请求信息
- URL：/api/devices
- 方法：GET
- 参数：无
##### 响应示例
```json
[
    {
      "device_id": 1,
      "category": "vr",
      "type": "Quest 3",
      "config": {"ip": "192.168.1.100", "port": 8081},
      "is_active": true,
      "create_time": "2024-09-20T10:00:00+08:00",
      "update_time": "2024-09-20T12:30:00+08:00"
    },
    {
      "device_id": 2,
      "category": "camera",
      "type": "Logitech C920",
      "config": {"ip": "192.168.1.101", "resolution": "1920x1080"},
      "is_active": false,
      "create_time": "2024-09-21T09:15:00+08:00",
      "update_time": "2024-09-21T09:15:00+08:00"
    }
]
```
#### 4.3.2获取单个设备详情
##### 请求信息
- URL：/api/devices/:id
- 方法：GET
- 参数：id
##### 响应示例
```json
{
  "device_id": 1,
  "category": "vr",
  "type": "Quest 3",
  "config": {"ip": "192.168.1.100"},
  "is_active": true,
  "create_time": "2024-09-19T09:00:00+08:00",
  "update_time": "2024-09-21T11:45:00+08:00"
}
```
#### 4.3.3获取设备实时状态
##### 请求信息
- URL：/api/devices/:id/status
- 方法：GET
- 参数：id
##### 响应示例
```json
{
  "device_id": 3,
  "category": "arm",
  "conn_status": 1,
  "last_active": "2024-09-21T16:45:30+08:00",
  "error_message": ""
}
```
#### 4.3.4删除设备
##### 请求信息
- URL：/api/devices/:id
- 方法：DELETE
- 参数：id
##### 响应示例
```json
{
  "message": "设备ID=2已成功删除（含状态信息）"
}
```
### 4.4 视频管理接口
#### 4.4.1上传视频文件
##### 请求信息
- URL：/api/videos/upload
- 方法：POST
- 内容类型: multipart/form-data
- 参数：
| 参数名     | 类型 | 位置      | 说明                                                |
|------------|------|-----------|-----------------------------------------------------|
| device_id  | int  | form-data | 必传，关联设备 ID                                   |
| video      | file | form-data | 必传，视频文件（支持 hdf5/mp4/avi/mov/mkv，最大 100MB） |
##### 响应示例
```json
{
  "message": "视频上传成功",
  "data": {
    "id": 12, // 数据库自增主键
    "device_id": 3, // 关联的设备ID（前端传递的 device_id）
    "file_name": "3_20240922101530_test_video.hdf5", // 唯一文件名（设备ID_时间戳_原文件名.后缀）
    "file_path": "./uploads/videos/3_20240922101530_test_video.mp4", // 本地存储路径
    "file_size": 87654321, // 文件大小（单位：字节）
    "file_ext": "hdf5", // 文件后缀（小写，代码中通过 TrimPrefix 处理）
    "upload_time": "2024-09-22T10:15:30+08:00", // 上传时间（当前时间）
    "is_valid": true // 视频有效性（默认true，未被删除/损坏）
  }
}
```
#### 4.4.2按设备ID查询视频列表
##### 请求信息
- URL：/api/videos/device/:id
- 方法：GET
- 参数：
| 参数名   | 类型 | 位置     | 说明                                  |
|----------|------|----------|---------------------------------------|
| id       | int  | 路径参数 | 设备 ID                               |
| page     | int  | 查询参数 | 可选，当前页码，默认 1                |
| pageSize | int  | 查询参数 | 可选，每页条数，默认 10（最大 100）   |
##### 响应示例
```json
{
  "total": 5, // 该设备的有效视频总数
  "list": [
    {
      "id": 12,
      "device_id": 3,
      "file_name": "3_20240922101530_test_video.mp4",
      "file_path": "./uploads/videos/3_20240922101530_test_video.mp4",
      "file_size": 87654321,
      "file_ext": "mp4",
      "upload_time": "2024-09-22T10:15:30+08:00",
      "is_valid": true
    },
    {
      "id": 11,
      "device_id": 3,
      "file_name": "3_20240921164020_camera_recording.mkv",
      "file_path": "./uploads/videos/3_20240921164020_camera_recording.mkv",
      "file_size": 56789012,
      "file_ext": "mkv",
      "upload_time": "2024-09-21T16:40:20+08:00",
      "is_valid": true
    }
  ],
  "page": 1, // 当前页码（前端传递或默认1）
  "pageSize": 2 // 每页条数（前端传递或默认10，最大100）
}
```
## 5、MQTT响应
MQTT（Message Queuing Telemetry Transport）是轻量级的发布 / 订阅（Pub/Sub）消息协议，适用于设备端与服务端的低带宽、高延迟场景。本项目通过 MQTT 实现设备自动注册和实时状态上报功能，模块代码位于 internal/device/ 目录下。
### 5.1MQTT模块核心设计
#### 5.1.1模块定位与功能
MQTT 模块是设备与后端服务的 “通信桥梁”，核心负责：
- 1. 设备注册：设备端通过 MQTT 发布注册消息，服务端订阅后自动将设备信息写入数据库。
- 2. 状态上报：设备端实时发布连接状态、运行异常等消息，服务端订阅后更新数据库，并支持后续扩展（如前端推送、告警触发）。
- 3. 高可用保障：支持自动重连、消息缓冲、主题校验，确保弱网环境下的通信稳定性。
#### 5.1.2核心结构体
##### MQTTClient（device/mqtt.go）
封装 MQTT 客户端实例、配置和状态消息通道，是模块的核心入口。
```go
type MQTTClient struct {
    client   paho.Client          // Paho MQTT 客户端实例
    config   configs.MQTTConfig   // MQTT 配置
    deviceCh chan model.DeviceStatus // 设备状态消息缓冲通道
}
```
##### MQTTConfig（configs/config.go）
MQTT 连接的配置结构体，从配置文件（config.yaml）加载，支持灵活调整。
```go
// MQTTConfig MQTT配置
type MQTTConfig struct {
    Broker      string `yaml:"broker"`
    ClientID    string `yaml:"client_id"`
    Username    string `yaml:"username"`
    Password    string `yaml:"password"`
    KeepAlive   int    `yaml:"keep_alive"`
    DeviceTopic string `yaml:"device_topic"`
    QoS         int    `yaml:"qos"`
}
```
### 5.2MQTT通信流程
#### 5.2.1 MQTT 客户端初始化
服务启动时，通过 NewMQTTClient() 函数创建客户端，完成 “连接 Broker + 订阅主题” 的初始化
#### 5.2.2 设备注册流程
设备端首次上线时，通过 MQTT 发布注册消息，服务端自动写入数据库：
| 步骤 | 设备端操作 | 服务端操作 |
|------|------------|------------|
| 1 | 构造注册消息（model.DeviceInfo） | - 订阅 teleop/devices/register 主题- 收到消息后调用 handleDeviceRegisterMessage 处理 |
| 2 | 发布消息到 teleop/devices/register 主题 | - 解析 JSON 消息为 DeviceInfo 结构体- 补充 CreateTime 和 UpdateTime 为当前时间 |
| 3 | - | - 调用 registerDeviceToDB 写入 devices 表- 若设备 ID 已存在（错误码 1062），拒绝重复注册 |
#### 5.2.3设备状态上报流程
设备端实时发布状态消息，服务端更新数据库并缓冲消息供后续扩展：
| 步骤 | 设备端操作 | 服务端操作 |
|------|------------|------------|
| 1 | 构造状态消息（model.DeviceStatus） | - 订阅 teleop/devices/status 主题- 收到消息后调用 handleDeviceStatusMessage 处理 |
| 2 | 发布消息到 teleop/devices/status 主题 | - 解析 JSON 消息为 DeviceStatus 结构体- 校验主题与消息中的 Category 是否一致 |
| 3 | 周期性发布 | - 设置 LastActive 为当前时间- 将消息写入 deviceCh 缓冲- 调用 updateDeviceStatusInDB 更新 device_status 表（存在则更新，不存在则插入） |
## 6、gRPC调用
### 6.1概述
    按照「Go 后端 + Python 服务进程」的架构，通过gRPC实现跨语言通信，主要用于实时设备控制指令下发、状态同步等场景。gRPC 基于 Protocol Buffers（Protobuf）实现数据序列化，具有传输效率高、接口定义清晰、多语言支持等优势，适用于项目中低延迟、高可靠性的通信需求。
### 6.2 环境依赖与工具链
- Protobuf 编译器（protoc）：用于解析 .proto 文件并生成代码，版本需 ≥ 3.0。
- Go 语言插件：
  - protoc-gen-go：生成 Protobuf 消息序列化 / 反序列化代码。
  - protoc-gen-go-grpc：生成 gRPC 服务端接口和客户端调用代码。
- 项目依赖：google.golang.org/grpc（gRPC 核心库）、google.golang.org/protobuf（Protobuf 基础库），版本信息见 go.mod。
### 6.3接口定义(.proto文件)
项目 gRPC 接口定义文件位于 internal/python/proto/teleop.proto，核心内容示例如下：
```ProtoBuf
syntax = "proto3";

// 包名与生成路径配置（关键：避免代码嵌套）
option go_package = "./internal/python/proto/gen;teleop";

package teleop;

// 设备控制服务
service DeviceControl {
  // 发送控制指令到设备（如机械臂、VR设备）
  rpc SendCommand(ControlRequest) returns (ControlResponse);
  
  // 获取设备实时状态
  rpc GetDeviceStatus(StatusRequest) returns (StatusResponse);
  
  // 批量获取设备列表状态
  rpc BatchGetStatus(BatchStatusRequest) returns (stream StatusResponse);
}

// 控制指令请求
message ControlRequest {
  int32 device_id = 1;  // 设备ID（对应数据库device_id）
  string command = 2;   // 指令内容（如"move_left"、"stop"）
  map<string, string> params = 3;  // 附加参数（如速度、角度）
}

// 控制指令响应
message ControlResponse {
  bool success = 1;     // 执行结果
  string error_msg = 2; // 错误信息（成功时为空）
  int64 timestamp = 3;  // 响应时间戳
}

// 状态请求
message StatusRequest {
  int32 device_id = 1;  // 设备ID
}

// 状态响应（对应internal/model/device.go中的DeviceStatus）
message StatusResponse {
  int32 device_id = 1;
  string category = 2;  // 设备类别（如"left_arm"、"vr"）
  int32 conn_status = 3; // 连接状态（1:在线，0:离线）
  string last_active = 4; // 最后活跃时间（RFC3339格式）
  string error_message = 5; // 错误信息
}

// 批量状态请求
message BatchStatusRequest {
  repeated int32 device_ids = 1; // 设备ID列表
}
```
### 6.4代码生成与结构目录
在项目根目录执行以下命令，基于 teleop.proto 生成 Go 代码：
```bash
protoc --go_out=./internal/python/proto/gen --go_opt=paths=source_relative \
  --go-grpc_out=./internal/python/proto/gen --go-grpc_opt=paths=source_relative \
  internal/python/proto/teleop.proto
```
- 生成文件：
  - teleop.pb.go：Protobuf 消息的序列化 / 反序列化代码。
  - teleop_grpc.pb.go：gRPC 服务端接口（DeviceControlServer）和客户端代码（DeviceControlClient）。
目录结构如下：
```plaintext
EasyTeleop/
└── internal/
    └── python/
        └── proto/
            ├── teleop.proto       # 接口定义
            └── gen/               # 生成代码目录
                ├── teleop.pb.go
                └── teleop_grpc.pb.go
```
### 6.5服务端实现
 服务端采用模块化设计，将不同功能拆分为独立模块，通过统一的TeleopService对外提供服务。整体架构如下：
```plaintext
gRPC服务端
├── TeleopService (主服务入口)
│   ├── DeviceModule (设备相关功能)
│   ├── NodeModule (节点相关功能)
│   └── TeleopModule (遥操组相关功能)
```
#### 服务方法列表
| 方法名               | 功能描述           | 请求参数                | 返回值                     | 可能的错误                  |
|----------------------|--------------------|-------------------------|----------------------------|-----------------------------|
| GetNodeID            | 获取节点 ID        | GetNodeIDRequest        | GetNodeIDResponse          | 无                          |
| GetDeviceTypes       | 获取设备类型配置   | EmptyRequest            | GetDeviceTypesResponse     | 无                          |
| GetTeleopGroupTypes  | 获取遥操组类型     | EmptyRequest            | GetTeleopGroupTypesResponse| 无                          |
| TestDevice           | 测试设备连接       | TestDeviceRequest       | TestDeviceResponse         | 无效参数 (InvalidArgument)  |
| UpdateConfig         | 更新节点配置       | EmptyRequest            | EmptyResponse              | 无                          |
| StartTeleopGroup     | 启动遥操组         | TeleopGroupRequest      | EmptyResponse              | 无效参数、已存在            |
| StopTeleopGroup      | 停止遥操组         | TeleopGroupRequest      | EmptyResponse              | 无效参数、未找到            |
