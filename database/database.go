package database

import (
	"flowboard-backend/models"
	"log"

	"github.com/glebarez/sqlite" 
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	var err error
	
	DB, err = gorm.Open(sqlite.Open("flowboard.db"), &gorm.Config{})
	
	if err != nil {
		panic("❌ เชื่อมต่อ Database ไม่สำเร็จ: " + err.Error())
	}

	log.Println("✅ เชื่อมต่อ Database สำเร็จ")

	err = DB.AutoMigrate(&models.Role{}, &models.User{})
	if err != nil {
		log.Fatal("❌ สร้างตารางไม่สำเร็จ: ", err)
	}
	log.Println("✅ สร้างตาราง (Migration) เรียบร้อย")
}