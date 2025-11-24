package device

import (
	"EasyTeleop/internal/model"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"EasyTeleop/configs"
	"EasyTeleop/internal/storage"
	paho "github.com/eclipse/paho.mqtt.golang"
)

// MQTTClient 封装MQTT客户端及相关操作
type MQTTClient struct {
	client   paho.Client
	config   configs.MQTTConfig
	deviceCh chan model.DeviceStatus // 设备状态更新通道
}

// NewMQTTClient 创建新的MQTT客户端
func NewMQTTClient() (*MQTTClient, error) {
	mqttConfig := configs.AppConfig.MQTT
	deviceCh := make(chan model.DeviceStatus, 100) // 缓冲状态消息

	// 配置MQTT客户端选项（重连、心跳等）
	opts := paho.NewClientOptions()
	opts.AddBroker(mqttConfig.Broker)
	opts.SetClientID(mqttConfig.ClientID)
	opts.SetUsername(mqttConfig.Username)
	opts.SetPassword(mqttConfig.Password)
	opts.SetKeepAlive(time.Duration(mqttConfig.KeepAlive) * time.Second)
	opts.SetAutoReconnect(true)
	opts.SetMaxReconnectInterval(5 * time.Second)

	// 连接回调：订阅状态主题+注册主题
	opts.SetOnConnectHandler(func(client paho.Client) {
		log.Println("MQTT连接成功，开始订阅主题...")
		subscribeTopics(client, mqttConfig, deviceCh)
	})

	// 连接丢失回调（保持原逻辑）
	opts.SetConnectionLostHandler(func(client paho.Client, err error) {
		log.Printf("MQTT连接丢失: %v，尝试重连...", err)
	})

	// 创建并连接客户端（保持原逻辑）
	client := paho.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		return nil, fmt.Errorf("MQTT连接失败: %w", token.Error())
	}

	return &MQTTClient{
		client:   client,
		config:   mqttConfig,
		deviceCh: deviceCh,
	}, nil
}

// 订阅相关主题：状态主题（/status）+ 注册主题（/register）
func subscribeTopics(client paho.Client, config configs.MQTTConfig, deviceCh chan model.DeviceStatus) {
	// 1. 订阅设备状态主题
	statusTopic := config.DeviceTopic + "/status"
	statusToken := client.Subscribe(statusTopic, byte(config.QoS), func(client paho.Client, msg paho.Message) {
		handleDeviceStatusMessage(msg, deviceCh)
	})
	if statusToken.Wait() && statusToken.Error() != nil {
		log.Printf("订阅设备状态主题[%s]失败: %v", statusTopic, statusToken.Error())
	} else {
		log.Printf("已订阅设备状态主题: %s", statusTopic)
	}

	// 2. 订阅设备注册主题
	registerTopic := config.DeviceTopic + "/register"
	registerToken := client.Subscribe(registerTopic, byte(config.QoS), func(client paho.Client, msg paho.Message) {
		handleDeviceRegisterMessage(msg) // 新的注册处理函数，而非原info处理
	})
	if registerToken.Wait() && registerToken.Error() != nil {
		log.Printf("订阅设备注册主题[%s]失败: %v", registerTopic, registerToken.Error())
	} else {
		log.Printf("已订阅设备注册主题: %s", registerTopic)
	}
}

// 处理设备状态消息（解析→更新时间→存库→入通道）
func handleDeviceStatusMessage(msg paho.Message, deviceCh chan model.DeviceStatus) {
	var status model.DeviceStatus
	if err := json.Unmarshal(msg.Payload(), &status); err != nil {
		log.Printf("解析设备状态消息失败 [主题: %s, 内容: %s]: %v", msg.Topic(), msg.Payload(), err)
		return
	}

	// 主题类别双重验证（确保消息分类正确）
	category := extractCategoryFromTopic(msg.Topic())
	if category != "" && status.Category != category {
		log.Printf("设备状态消息类别不匹配 [主题: %s, 期望类别: %s, 消息类别: %s]",
			msg.Topic(), category, status.Category)
		return
	}

	// 设置当前时间为最后活跃时间
	status.LastActive = time.Now()

	// 异步入通道（供后续扩展处理，如推送通知）
	select {
	case deviceCh <- status:
	default:
		log.Printf("设备状态通道已满，丢弃消息: %+v", status)
	}

	// 同步更新状态库
	if err := updateDeviceStatusInDB(status); err != nil {
		log.Printf("更新设备状态到数据库失败 [设备ID: %d]: %v", status.DeviceID, err)
	}
}

// 处理设备注册消息
func handleDeviceRegisterMessage(msg paho.Message) {
	var registerInfo model.DeviceInfo
	if err := json.Unmarshal(msg.Payload(), &registerInfo); err != nil {
		log.Printf("解析设备注册消息失败 [主题: %s, 内容: %s]: %v", msg.Topic(), msg.Payload(), err)
		return
	}

	// 补充注册时间和更新时间
	now := time.Now()
	registerInfo.CreateTime = now
	registerInfo.UpdateTime = now

	// 尝试注册
	if err := registerDeviceToDB(registerInfo); err != nil {
		// 区分“重复注册”和“其他错误”（MySQL唯一键冲突错误码：1062）
		if strings.Contains(err.Error(), "Error 1062") {
			log.Printf("设备已注册，拒绝重复提交 [设备ID: %d, 类别: %s]",
				registerInfo.DeviceID, registerInfo.Category)
		} else {
			log.Printf("设备注册到数据库失败 [设备ID: %d]: %v", registerInfo.DeviceID, err)
		}
		return
	}

	// 注册成功日志
	log.Printf("设备注册成功 [设备ID: %d, 类别: %s, 型号: %s]",
		registerInfo.DeviceID, registerInfo.Category, registerInfo.Type)
}

// 从主题提取设备类别
func extractCategoryFromTopic(topic string) string {
	parts := strings.Split(topic, "/")
	// 主题格式要求：前缀为"teleop/devices"，第3段为类别（如 teleop/devices/vr/status → 类别vr）
	if len(parts) >= 4 && parts[0] == "teleop" && parts[1] == "devices" {
		return parts[2]
	}
	return ""
}

// 更新设备状态到数据库
func updateDeviceStatusInDB(status model.DeviceStatus) error {
	_, err := storage.DB.Exec(`
		INSERT INTO device_status (device_id, category, conn_status, last_active, error_message)
		VALUES (?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
		conn_status=?, last_active=?, error_message=?  -- 仅更新动态状态字段
	`, status.DeviceID, status.Category, status.ConnStatus, status.LastActive, status.ErrorMessage,
		status.ConnStatus, status.LastActive, status.ErrorMessage)
	return err
}

// 设备注册到数据库
func registerDeviceToDB(info model.DeviceInfo) error {
	// 序列化配置（map→JSON字符串，适配数据库TEXT类型）
	configJSON, err := json.Marshal(info.Config)
	if err != nil {
		return fmt.Errorf("序列化设备配置失败 [设备ID: %d]: %w", info.DeviceID, err)
	}

	// 仅执行INSERT（无ON DUPLICATE KEY UPDATE，确保仅首次插入）
	_, err = storage.DB.Exec(`
		INSERT INTO devices (id, category, type, config, is_active, create_time, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)  
	`, info.DeviceID, info.Category, info.Type, string(configJSON),
		info.IsActive, info.CreateTime, info.UpdateTime)
	return err
}

// StartProcessing 处理设备状态消息
func (c *MQTTClient) StartProcessing() {
	go func() {
		for status := range c.deviceCh {
			// 状态处理逻辑（可扩展：如推送状态变更到前端、触发告警等）
			log.Printf("设备状态更新 [设备ID: %d, 类别: %s, 连接状态: %d, 最后活跃: %s]",
				status.DeviceID, status.Category, status.ConnStatus, status.LastActive.Format("2006-01-02 15:04:05"))
		}
	}()
}

// Close 关闭MQTT连接和状态通道
func (c *MQTTClient) Close() {
	if c.client.IsConnected() {
		c.client.Disconnect(250) // 250ms等待断开
		log.Println("MQTT连接已关闭")
	}
	close(c.deviceCh) // 关闭状态通道，避免协程泄漏
}
