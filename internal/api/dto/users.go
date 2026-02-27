package dto

type PayloadUsers struct {
	Username       string  `json:"username"`
	Email          string  `json:"email"`
	Name           string  `json:"name"`
	Phone          string  `json:"phone"`
	RoleName       string  `json:"role_name"`
	DivisionID     int     `json:"division_id"`
	SalesmanReffID int     `json:"salesman_reff_id"`
	StatusActive   int     `json:"status_active"`
	Password       *string `json:"password"`
}

type ResponseUsers struct {
	Message          string `json:"message"`
	ID               int64  `json:"id"`
	Username         string `json:"username"`
	Email            string `json:"email"`
	Name             string `json:"name"`
	RoleName         string `json:"role_name"`
	StatusActive     bool   `json:"status_active"`
	DivisionID       int    `json:"division_id"`
	DivisionName     string `json:"division_name"`
	SalesmanID       int    `json:"salesman_id"`
	SalesmanName     string `json:"salesman_name"`
	SalesmanReffID   int    `json:"salesman_reff_id"`
	SalesmanReffName string `json:"salesman_reff_name"`
}

type Users struct {
	ID               int64  `json:"id"`
	Username         string `json:"username"`
	Email            string `json:"email"`
	Name             string `json:"name"`
	Phone            string `json:"phone"`
	RoleName         string `json:"role_name"`
	StatusActive     bool   `json:"status_active"`
	DivisionID       int    `json:"division_id"`
	DivisionName     string `json:"division_name"`
	SalesmanID       int    `json:"salesman_id"`
	SalesmanName     string `json:"salesman_name"`
	SalesmanReffID   int    `json:"salesman_reff_id"`
	SalesmanReffName string `json:"salesman_reff_name"`
}

type PayloadUpdateStatusUsers struct {
	UserID       int64 `json:"user_id"`
	StatusActive int64 `json:"status_active"`
}

type ResponseUserBalance struct {
	Balance *float64 `json:"balance"`
}
