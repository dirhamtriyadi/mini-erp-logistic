package visits

type AddLoadInput struct {
	ItemID uint    `json:"item_id" validate:"required"`
	Qty    float64 `json:"qty" validate:"required,gt=0,lt=100000000000"`
}

type ReviseLoadInput struct {
	Qty    float64 `json:"qty" validate:"required,gt=0,lt=100000000000"`
	Reason string  `json:"reason" validate:"required,min=3,max=500"`
}

type WeighInput struct {
	Empty  float64 `json:"empty_weight" validate:"required,gt=0"`
	Loaded float64 `json:"loaded_weight" validate:"required,gtfield=Empty"`
}
