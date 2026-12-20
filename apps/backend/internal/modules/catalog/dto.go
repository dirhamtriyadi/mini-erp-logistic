package catalog

type CreateItemInput struct {
	Code string `json:"code" validate:"required,max=30"`
	Name string `json:"name" validate:"required,max=100"`
	Unit string `json:"unit" validate:"required,max=30"`
}

type CreateExpeditionInput struct {
	Name    string `json:"name" validate:"required,max=100"`
	Address string `json:"address" validate:"max=500"`
	Phone   string `json:"phone" validate:"max=30"`
}

type UpdateItemInput struct {
	Code   *string `json:"code" validate:"omitempty,min=1,max=30"`
	Name   *string `json:"name" validate:"omitempty,min=1,max=100"`
	Unit   *string `json:"unit" validate:"omitempty,min=1,max=30"`
	Active *bool   `json:"active"`
}

type UpdateExpeditionInput struct {
	Name    *string `json:"name" validate:"omitempty,min=1,max=100"`
	Address *string `json:"address" validate:"omitempty,max=500"`
	Phone   *string `json:"phone" validate:"omitempty,max=30"`
}
