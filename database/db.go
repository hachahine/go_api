package database

import (
	"log"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"github.com/hachahine/go_api/model"
)

func InitDb() (*gorm.DB, error){
	db, err := gorm.Open(sqlite.Open("store.db"), &gorm.Config{})
	if err != nil{
		log.Fatal("failed to connect to the db", err)
	}

	return db, err 
}

func CloseDb(db *gorm.DB) error{
	sqlDb, err := db.DB()
	if err != nil{
		return err
	}

	return sqlDb.Close()
}


func Migrate(db *gorm.DB) error{
	return db.AutoMigrate(&model.Product{})

}