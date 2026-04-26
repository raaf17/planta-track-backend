package model

type SettingResponse struct {
	Key         string `json:"key"`
	Value       string `json:"value"`
	Description string `json:"description"`
	GroupName   string `json:"group_name"`
	IsPublic    bool   `json:"is_public"`
}

type UpdateSettingRequest struct {
	Settings []SettingItem `json:"settings" validate:"required,min=1,dive"`
}

type SettingItem struct {
	Key   string `json:"key"   validate:"required"`
	Value string `json:"value" validate:"required"`
}
