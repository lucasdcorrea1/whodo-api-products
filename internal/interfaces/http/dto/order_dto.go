package dto

// CreateCardDTO representa os dados para criação de um novo card.
type CreateCardDTO struct {
	Title             string  `json:"title" binding:"required"`
	CustomData        string  `json:"customData"`
	Comments          string  `json:"comments"`
	Status            string  `json:"status" binding:"required"`
	Priority          int     `json:"priority"`
	EstimatedDelivery *string `json:"estimatedDelivery"` // string no formato ISO8601
	DevelopmentHours  float64 `json:"developmentHours"`
	ProjectID         uint64  `json:"projectId" binding:"required"`
	IsRecurring       bool    `json:"isRecurring"`
	RecurrenceType    string  `json:"recurrenceType"`
	SyncRecurrence    bool    `json:"syncRecurrence"`
	RecurrenceID      string  `json:"recurrenceId"`
	TrackingStartedAt *string `json:"trackingStartedAt"`
	TotalTrackedTime  float64 `json:"totalTrackedTime"`
	ToggleCount       int     `json:"toggleCount"`
	StartDate         *string `json:"startDate"`
	EndDate           *string `json:"endDate"`
	TaskID            string  `json:"taskId"`
	Scheduled         bool    `json:"scheduled"`
}

// UpdateCardDTO representa os dados para atualização de um card.
type UpdateCardDTO struct {
	Title             *string  `json:"title"`
	CustomData        *string  `json:"customData"`
	Comments          *string  `json:"comments"`
	Status            *string  `json:"status"`
	Priority          *int     `json:"priority"`
	EstimatedDelivery *string  `json:"estimatedDelivery"`
	DevelopmentHours  *float64 `json:"developmentHours"`
	ProjectID         *uint64  `json:"projectId"`
	IsRecurring       *bool    `json:"isRecurring"`
	RecurrenceType    *string  `json:"recurrenceType"`
	SyncRecurrence    *bool    `json:"syncRecurrence"`
	RecurrenceID      *string  `json:"recurrenceId"`
	TrackingStartedAt *string  `json:"trackingStartedAt"`
	TotalTrackedTime  *float64 `json:"totalTrackedTime"`
	ToggleCount       *int     `json:"toggleCount"`
	StartDate         *string  `json:"startDate"`
	EndDate           *string  `json:"endDate"`
	TaskID            *string  `json:"taskId"`
	Scheduled         *bool    `json:"scheduled"`
}
