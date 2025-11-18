package model

// Response 标准API返回格式
type Response struct {
	Code    int         `json:"code"`              // 业务码，如0成功，非0错误
	Message string      `json:"message,omitempty"` // 错误消息
	Data    interface{} `json:"data,omitempty"`    // 具体数据
}

// Success 返回成功响应
func Success(data interface{}) Response {
	return Response{Code: 0, Message: "success", Data: data}
}

// Error 返回错误响应
func Error(code int, msg string) Response {
	return Response{Code: code, Message: msg}
}
