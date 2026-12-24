package visits

type AddLoadInput struct {
	ItemID uint    `json:"item_id" validate:"required"`
	Qty    float64 `json:"qty" validate:"required,gt=0,lt=100000000000"`
}

type ReviseLoadInput struct {
	Qty    float64 `json:"qty" validate:"required,gt=0,lt=100000000000"`
	Reason string  `json:"reason" validate:"required,min=3,max=500"`
}

type FirstWeighInput struct {
	Empty float64 `json:"empty_weight" validate:"required,gt=0"`
}

type WeighInput struct {
	// Empty is optional. Omit it when the empty weighing was skipped or is already recorded.
	Empty  *float64 `json:"empty_weight" validate:"omitempty,gt=0" extensions:"x-nullable"`
	Loaded float64  `json:"loaded_weight" validate:"required,gt=0"`
}

type VehicleTypeInput struct {
	VehicleTypeID uint `json:"vehicle_type_id" validate:"required"`
}
