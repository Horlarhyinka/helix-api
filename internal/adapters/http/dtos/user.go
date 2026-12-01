package dtos

type CreateUserRequest struct {
	Email           string `validate:"required,email"`
	FirstName       string `validate:"required"`
	LastName        string `validate:"required"`
	Password        string `validate:"required,min=8,max=72,strong_password"`
	ConfirmPassword string `validate:"required,min=8,max=72,eqfield=Password"`
	BaseUrl         string
}

type CreateUserResponse struct {
	ApiResponse
	Email         string
	FirstName     string
	LastName      string
	EmailVerified bool
}

type LoginRequest struct {
	Email    string `validate:"required,email"`
	Password string `validate:"required"`
}

type LoginResponse struct {
	ApiResponse
	Email         string
	FirstName     string
	LastName      string
	EmailVerified bool
	AccessToken   string
	RefreshToken  string
}

type ForgetPasswordRequest struct {
	Email   string
	BaseUrl string
}

type UpdatePasswordRequest struct {
	Token       string `json:"token" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=8,max=72,strong_password"`
}

type UpdatePasswordResponse struct {
	ApiResponse
}

type RefreshTokenRequest struct {
}

type RefreshTokenResponse struct {
	ApiResponse
}
