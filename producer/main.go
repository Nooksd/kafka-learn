package main

import (
	"fmt"
	"log"
	"time"

	"producer/config"
	"producer/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	
	var err error
	maxRetries := 10
	for i := 0; i < maxRetries; i++ {
		log.Printf("Tentativa %d/%d de conectar ao banco de dados...", i+1, maxRetries)
		
		err = config.InitDatabase()
		if err == nil {
			log.Println("Conectado ao banco com sucesso!")
			break
		}
		
		log.Printf("Erro ao conectar: %v. Tentando novamente em 5 segundos...", err)
		time.Sleep(5 * time.Second)
	}
	
	if err != nil {
		log.Fatal("Não foi possível conectar ao banco após várias tentativas:", err)
	}

	config.DB.AutoMigrate(&models.Outbox{})

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "producer"})
	})

	r.GET("/write", func(c *gin.Context) {
		id := uuid.New()
		message := fmt.Sprintf("Mensagem aleatória: %s", uuid.New().String())
		outbox := models.Outbox{ID: id, Message: message}
		
		result := config.DB.Create(&outbox)
		if result.Error != nil {
			log.Printf("Erro ao escrever no banco: %v", result.Error)
			c.JSON(500, gin.H{"error": "Erro ao escrever no banco de dados"})
			return
		}

		log.Printf("Mensagem escrita no banco: ID=%s, Message=%s", id, message)
		c.JSON(200, gin.H{
			"status": "Escrito no banco de dados", 
			"id": id,
			"message": message,
		})
	})

	log.Printf("Producer Service iniciando na porta 3000")
	r.Run(":3000")
}