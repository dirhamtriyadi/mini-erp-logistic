package identity

type RoleInput struct {
	Name          string `json:"name" validate:"required,min=2,max=80"`
	PermissionIDs []uint `json:"permission_ids" validate:"max=200,unique,dive,gt=0"`
}

type UserAccessInput struct {
	RoleIDs       []uint `json:"role_ids" validate:"max=100,unique,dive,gt=0"`
	PermissionIDs []uint `json:"permission_ids" validate:"max=200,unique,dive,gt=0"`
}

type LoginInput struct {
	Username string `json:"username" validate:"required,max=100"`
	Password string `json:"password" validate:"required,max=72"`
}

type OTPRequestInput struct {
	Phone string `json:"phone" validate:"required,e164"`
}

type OTPVerifyInput struct {
	Phone string `json:"phone" validate:"required,e164"`
	Code  string `json:"code" validate:"required,len=6,numeric"`
}

type CreateUserInput struct {
	Name     string `json:"name" validate:"required,min=2,max=100"`
	Username string `json:"username" validate:"required,min=3,max=100"`
	Password string `json:"password" validate:"required,min=8,max=72"`
	UserAccessInput
}

type UpdateUserInput struct {
	Name   *string `json:"name" validate:"omitempty,min=2,max=100"`
	Active *bool   `json:"active"`
}

type ChangePasswordInput struct {
	Current string `json:"current_password" validate:"required,max=72"`
	New     string `json:"new_password" validate:"required,min=8,max=72"`
}

type OTPResult struct {
	Message string `json:"message"`
	DevCode string `json:"dev_code,omitempty"`
}
