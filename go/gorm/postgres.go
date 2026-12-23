package main

import (
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// 模型类，一般单独放一个包
// 表明，默认为蛇形复数
type User struct {
	ID          uint    `gorm:"primaryKey" json:"id"` // 主键类型，gorm 会自动配置为自增
	UserId      uint    `gorm:"uniqueIndex;not null" json:"user_id"`
	Nickname    string  `gorm:"size:64;not null"`
	Description *string `gorm:"size:128"` // postgres 没有指定 not null，默认 nullable
	Score       uint
	UpdatedAt   time.Time //gorm 会自动识别这两个字段然后填充
	CreatedAt   time.Time
}

func TestConnection() *gorm.DB {
	// 测试数据库连接
	dsn := "host=127.0.0.1 user=postgres password=123 dbname=postgres port=5432 sslmode=disable TimeZone=Asia/Shanghai"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("gorm 初始化失败")
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal("获取pg数据库失败")
	}

	if err := sqlDB.Ping(); err != nil {
		log.Fatal("数据库不可达")
	}
	log.Print("数据库连通性测试成功")

	return db
}

// 导入表结构
func TBMigrate(db *gorm.DB) {
	if err := db.AutoMigrate(User{}); err != nil { // 不是所有变动都能直接同步，单纯的 tag 更新会被忽略；新增字段会同步
		log.Fatal(err)
	}
	log.Print("表结构导入成功")
}

func main() {
	db := TestConnection()
	TBMigrate(db)
}
