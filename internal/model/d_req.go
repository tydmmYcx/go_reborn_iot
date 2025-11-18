package model

// DeviceRegisterReq 设备注册请求
type DeviceRegisterReq struct {
	ID       string `json:"id" binding:"required"` // mac 地址
	Name     string `json:"name"`
	Type     string `json:"type"`
	IP       string `json:"ip"`
	Firmware string `json:"firmware"`
}

// DeviceUpdateReq 设备更新请求
type DeviceUpdateReq struct {
	ID       *string `json:"id"`
	Name     *string `json:"name"`
	Type     *string `json:"type"`
	IP       *string `json:"ip"`
	Firmware *string `json:"firmware"`
	Status   *string `json:"status"`
}
