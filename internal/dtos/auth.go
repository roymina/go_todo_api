package dtos

// RegisterRequest 用户注册请求
type RegisterRequest struct {
	Username string `json:"username" binding:"required" example:"suyang"`
	Password string `json:"password" binding:"required" example:"password123"`
}

// LoginRequest 用户登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required" example:"suyang"`
	Password string `json:"password" binding:"required" example:"password123"`
}

// AuthResponse 认证响应
type AuthResponse struct {
	User  UserInfo `json:"user"`
	Token string   `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
}

// UserInfo 用户信息
type UserInfo struct {
	ID       uint   `json:"id" example:"1"`
	Username string `json:"username" example:"suyang"`
}

// ErrorResponse 错误响应
type ErrorResponse struct {
	Error string `json:"error" example:"Invalid credentials"`
}
