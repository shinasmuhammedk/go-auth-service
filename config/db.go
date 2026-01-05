package config

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB(){
    dsn := "host=localhost user=postgres port=5432 sslmode=disable password=Shinas dbname=adminPanel"
    
    db,err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
    if err != nil{
        panic("Database connection failed")
    }
    DB = db
}