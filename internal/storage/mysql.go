package storage

import (
	"database/sql"
	"fmt"
	"time"

	"EasyTeleop/configs"
	_ "github.com/go-sql-driver/mysql"
)

// DB 全局MySQL连接
var DB *sql.DB

// InitMySQL 初始化MySQL连接（含表创建）
func InitMySQL() error {
	// 1. 读取MySQL配置并拼接DSN
	cfg := configs.AppConfig.MySQL
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&loc=Local",
		cfg.Username, cfg.Password, cfg.Host, cfg.Port, cfg.Database)

	// 2. 打开数据库连接（仅初始化连接池，未实际建立连接）
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("打开数据库连接失败: %w", err)
	}

	// 3. 设置连接池参数
	db.SetMaxOpenConns(cfg.MaxOpenConns) // 最大打开连接数
	db.SetMaxIdleConns(cfg.MaxIdleConns) // 最大空闲连接数
	// 解析连接最大生存时间（避免使用过期连接）
	connMaxLifetime, err := time.ParseDuration(cfg.ConnMaxLifetime)
	if err != nil || cfg.ConnMaxLifetime == "" {
		// 设置默认值为30分钟
		connMaxLifetime = 300 * time.Second
	}
	db.SetConnMaxLifetime(connMaxLifetime)

	// 4. 测试连接（实际建立连接，验证配置有效性）
	if err := db.Ping(); err != nil {
		return fmt.Errorf("数据库连接测试失败: %w", err)
	}

	// 5. 执行建表语句（核心新增逻辑）
	// 注意：建表SQL需与业务代码中的字段对应（如DeviceStatus、DeviceInfo的结构）
	if err := createRequiredTables(db); err != nil {
		return fmt.Errorf("创建必要数据表失败: %w", err)
	}

	// 6. 赋值全局DB变量，初始化完成
	DB = db
	return nil
}

// createRequiredTables 创建项目所需的核心数据表（device_status + devices）
func createRequiredTables(db *sql.DB) error {
	// 定义两张表的建表SQL（用IF NOT EXISTS确保幂等性）
	tableSQLs := map[string]string{
		// 设备状态表：对应 updateDeviceStatusInDB 函数
		"device_status": `
			CREATE TABLE IF NOT EXISTS device_status (
				device_id INT NOT NULL COMMENT '设备ID（与devices表id关联）',
				category VARCHAR(50) NOT NULL COMMENT '设备类别（vr/arm/camera）',
				conn_status TINYINT NOT NULL COMMENT '连接状态（0-断开，1-连接，2-异常）',
				last_active DATETIME NOT NULL COMMENT '最后活跃时间',
				error_message VARCHAR(255) DEFAULT '' COMMENT '错误信息（可选）',
				PRIMARY KEY (device_id)  -- 主键约束：确保device_id唯一，触发ON DUPLICATE KEY UPDATE
			) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='设备实时状态表';`,

		// 设备列表
		"devices": `
			CREATE TABLE IF NOT EXISTS devices (
				id INT NOT NULL COMMENT '设备唯一ID（主键）',
				category VARCHAR(50) NOT NULL COMMENT '设备类别',
				type VARCHAR(50) NOT NULL COMMENT '设备型号（如"Quest"）',
				config TEXT NOT NULL COMMENT '设备配置（JSON字符串）',
				is_active TINYINT(1) NOT NULL DEFAULT 1 COMMENT '是否激活（true=1，false=0）',
				create_time DATETIME NOT NULL COMMENT '设备注册时间',  
				updated_at DATETIME NOT NULL COMMENT '信息最后更新时间',
				PRIMARY KEY (id)  -- 主键约束：确保id唯一
			) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='设备基础信息表';`,

		// 视频列表
		"videos": `
			CREATE TABLE IF NOT EXISTS videos (
				id BIGINT AUTO_INCREMENT PRIMARY KEY,
				device_id INT NOT NULL,
				file_name VARCHAR(255) NOT NULL,
				file_path VARCHAR(512) NOT NULL,
				file_size BIGINT NOT NULL,
				file_ext VARCHAR(20) NOT NULL,
				upload_time DATETIME NOT NULL,
				is_valid BOOLEAN DEFAULT TRUE,
				UNIQUE KEY uk_file_path (file_path), -- 避免重复存储同一文件
				FOREIGN KEY (device_id) REFERENCES devices(id) ON DELETE CASCADE, -- 设备删除时自动删除关联视频
				INDEX idx_device_id (device_id), -- 按设备ID查询视频的索引
				INDEX idx_upload_time (upload_time) -- 按上传时间排序的索引
			) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;`,
	}

	// 循环执行建表SQL
	for tableName, sql := range tableSQLs {
		_, err := db.Exec(sql)
		if err != nil {
			return fmt.Errorf("表[%s]创建失败: %w", tableName, err)
		}
	}

	return nil
}

// CloseMySQL 关闭MySQL连接（释放资源）
func CloseMySQL() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}
