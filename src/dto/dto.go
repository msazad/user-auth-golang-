package dto

// SignupInput used for Swagger and binding
type SignupInput struct {
	Email     string `json:"email" binding:"required,email" `
	Password  string `json:"password" binding:"required,min=6" `
	Name      string `json:"name" binding:"required"`

}

// LoginInput used for Swagger and binding
type LoginInput struct {
	Email    string `json:"email" binding:"required,email" `
	Password string `json:"password" binding:"required" `
}


type CaptchaResponse struct {
    CaptchaID    string `json:"captcha_id" example:"abc123"`
    CaptchaImage string `json:"captcha_image" example:"data:image/png;base64,iVBORw0..."`
}

