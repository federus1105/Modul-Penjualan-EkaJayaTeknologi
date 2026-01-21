package model

type ResponFailed struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

type ResponSuccess struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}
