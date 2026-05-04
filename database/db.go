package database

import (
	"fmt"
	"graphQL/models"
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect(){
	if err:=godotenv.Load();err!=nil{
		log.Fatal("unable to load env")
	}
	dsn:=fmt.Sprintf(
		"host=%s port=%s user=%s dbname=%s password=%s sslmode=disable",
		os.Getenv("HOST"),os.Getenv("DB_PORT"),os.Getenv("USER"),
		os.Getenv("DB_NAME"),os.Getenv("PASSWORD"),
		
	)
	db,err:=gorm.Open(postgres.Open(dsn),&gorm.Config{})
	if err!=nil{
		log.Fatal("unable to connect database:",err)
	}
	db.AutoMigrate(&models.User{})
	DB=db
	log.Print("Database connected succesfully! :)")
}




