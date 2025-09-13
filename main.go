package main

import (
	"database/sql"
)

func main() {
	// 初始化数据库
	db := initDB()
	defer db.Close()

	// 初始化向量数据库
	vectorDB := NewVectorDB()
	defer vectorDB.Close()
	// vectorDB.CreateCollection()

	// 初始化本地嵌入服务
	embeddingSvc := NewEmbeddingService() // 使用本地服务

	// 初始化权限服务
	authSvc := NewAuthService(db)

	// 初始化RAG服务 - 不再需要OpenAI客户端
	ragSvc := NewRAGService(db, vectorDB, embeddingSvc, authSvc)

	// 插入初始数据
	// insertSampleData(db, ragSvc)

	// 启动API服务
	apiServer := NewAPIServer(ragSvc)
	apiServer.Start()
}

func insertSampleData(db *sql.DB, ragSvc *RAGService) {
	// 插入用户
	db.Exec("INSERT INTO users (username, unit_id, role) VALUES ('张三', 101, 'user')")
	db.Exec("INSERT INTO users (username, unit_id, role) VALUES ('李四', 102, 'admin')")
	db.Exec("INSERT INTO users (username, unit_id, role) VALUES ('王五', 101, 'user')")

	// 添加APK
	ragSvc.AddAPK("支付宝", 1, []int{101})     // 张三上传，单位101可见
	ragSvc.AddAPK("微信", 2, []int{102})      // 李四上传，单位102可见
	ragSvc.AddAPK("淘宝", 3, []int{101, 102}) // 王五上传，两个单位都可见
}
