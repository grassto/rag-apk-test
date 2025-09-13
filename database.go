package main

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

const (
	dbUser     = "root"
	dbPassword = "123456"
	dbHost     = "localhost"
	dbPort     = 3306
	dbName     = "apk_rag"
)

func initDB() *sql.DB {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true",
		dbUser, dbPassword, dbHost, dbPort, dbName)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		panic(err.Error())
	}

	// 创建表结构
	execSQL(db, `
		CREATE TABLE IF NOT EXISTS users (
			id INT AUTO_INCREMENT PRIMARY KEY,
			username VARCHAR(50) NOT NULL,
			unit_id INT NOT NULL,
			role ENUM('admin','user') NOT NULL
		)
	`)

	execSQL(db, `
		CREATE TABLE IF NOT EXISTS apks (
			id INT AUTO_INCREMENT PRIMARY KEY,
			apk_name VARCHAR(255) NOT NULL,
			uploader_id INT NOT NULL,
			created_at DATETIME NOT NULL,
			FOREIGN KEY (uploader_id) REFERENCES users(id)
		)
	`)

	execSQL(db, `
		CREATE TABLE IF NOT EXISTS apk_visible_units (
			apk_id INT NOT NULL,
			unit_id INT NOT NULL,
			PRIMARY KEY (apk_id, unit_id),
			FOREIGN KEY (apk_id) REFERENCES apks(id)
		)
	`)

	return db
}

func execSQL(db *sql.DB, query string) {
	_, err := db.Exec(query)
	if err != nil {
		panic(fmt.Sprintf("Error executing SQL: %s\nError: %v", query, err))
	}
}
