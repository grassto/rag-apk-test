package main

import (
	"database/sql"
	"fmt"
)

type User struct {
	ID       int
	Username string
	UnitID   int
	Role     string
}

type APK struct {
	ID         int
	Name       string
	UploaderID int
	CreatedAt  string
}

type AuthService struct {
	db *sql.DB
}

func NewAuthService(db *sql.DB) *AuthService {
	return &AuthService{db: db}
}

func (a *AuthService) GetUserByID(userID int) (*User, error) {
	row := a.db.QueryRow("SELECT id, username, unit_id, role FROM users WHERE id = ?", userID)

	user := &User{}
	err := row.Scan(&user.ID, &user.Username, &user.UnitID, &user.Role)
	if err != nil {
		return nil, fmt.Errorf("获取用户失败: %w", err)
	}

	return user, nil
}

func (a *AuthService) GetAPK(apkID int) (*APK, error) {
	row := a.db.QueryRow("SELECT id, apk_name, uploader_id, created_at FROM apks WHERE id = ?", apkID)

	apk := &APK{}
	err := row.Scan(&apk.ID, &apk.Name, &apk.UploaderID, &apk.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("获取APK失败: %w", err)
	}

	return apk, nil
}

func (a *AuthService) GetAPKVisibleUnits(apkID int) ([]int, error) {
	rows, err := a.db.Query("SELECT unit_id FROM apk_visible_units WHERE apk_id = ?", apkID)
	if err != nil {
		return nil, fmt.Errorf("查询可见单位失败: %w", err)
	}
	defer rows.Close()

	var units []int
	for rows.Next() {
		var unitID int
		if err := rows.Scan(&unitID); err != nil {
			return nil, err
		}
		units = append(units, unitID)
	}

	return units, nil
}
