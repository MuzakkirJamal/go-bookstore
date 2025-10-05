package config

import (
	"fmt"

	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/mysql"
)

var (
	DB *gorm.DB
)

func Connect() {
	d, err := gorm.Open("mysql", "root:12345@tcp(127.0.0.1:3306)/simplerest?charset=utf8&parseTime=True&loc=Local")
	if err != nil {
		panic("Failed to connect to database: " + err.Error())
	}
	DB = d
	fmt.Println("Database connected successfully!")
}

func GetDB() *gorm.DB {
	return DB
}
