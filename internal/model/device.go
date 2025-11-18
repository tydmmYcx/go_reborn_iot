package model

import (
	"time"
)

type Device struct {
	Index     uint      `json:"index" gorm:"uniqueIndex; autoIncrement"`
	ID        string    `json:"id" gorm:"primaryKey"` // mac address
	Name      string    `json:"name"`
	MAC       string    `json:"mac" gorm:"uniqueIndex"`
	Type      string    `json:"type"` // ap / router
	IP        string    `json:"ip"`
	Status    string    `json:"status"`    // online / offline
	Firmware  string    `json:"firmware"`  // 固件版本
	LastSeen  time.Time `json:"last_seen"` // 最后心跳时间
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
