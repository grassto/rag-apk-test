package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type APIServer struct {
	ragSvc *RAGService
}

func NewAPIServer(ragSvc *RAGService) *APIServer {
	return &APIServer{ragSvc: ragSvc}
}

func (s *APIServer) Start() {
	r := gin.Default()
	
	// 添加APK
	r.POST("/apks", func(c *gin.Context) {
		var req struct {
			Name        string `json:"name"`
			UploaderID  int    `json:"uploader_id"`
			VisibleUnits []int `json:"visible_units"`
		}
		
		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		
		if err := s.ragSvc.AddAPK(req.Name, req.UploaderID, req.VisibleUnits); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		
		c.JSON(http.StatusCreated, gin.H{"status": "created"})
	})
	
	// 查询
	r.POST("/query", func(c *gin.Context) {
		var req struct {
			UserID   int    `json:"user_id"`
			Question string `json:"question"`
		}
		
		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		
		answer, err := s.ragSvc.Query(req.UserID, req.Question)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		
		c.JSON(http.StatusOK, gin.H{"answer": answer})
	})
	
	r.Run(":8080")
}