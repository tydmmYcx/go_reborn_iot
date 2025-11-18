package model

import "time"

// DeviceResp 返回给前端的设备信息
type DeviceResp struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	IP        string    `json:"ip"`
	Status    string    `json:"status"`
	Firmware  string    `json:"firmware"`
	LastSeen  time.Time `json:"last_seen"`
	CreatedAt time.Time `json:"created_at"`
}
