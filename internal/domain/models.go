package domain

import "time"

// User represents a registered user in the system.
// swagger:model User
type User struct {
	// ID example: 123e4567-e89b-12d3-a456-426614174000
	ID string `json:"id"`
	// Name example: John Doe
	Name string `json:"name"`
	// Email example: john.doe@example.com
	Email string `json:"email"`
	// PasswordHash swaggerignore:"true"
	PasswordHash string `json:"-" swaggerignore:"true"`
	// Role example: user
	Role string `json:"role"`
	// CreatedAt example: 2023-01-01T00:00:00Z
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt example: 2023-01-02T00:00:00Z
	UpdatedAt time.Time `json:"updated_at"`
	// DeletedAt example: 2023-01-03T00:00:00Z
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

// CreateUserInput input for creating a user.
// swagger:model CreateUserInput
type CreateUserInput struct {
	// Name example: John Doe
	Name string `json:"name"`
	// Email example: john.doe@example.com
	Email string `json:"email"`
}

// UpdateUserInput input for updating a user.
// swagger:model UpdateUserInput
type UpdateUserInput struct {
	// Name example: John Doe
	Name string `json:"name"`
	// Email example: john.doe@example.com
	Email string `json:"email"`
}

// RegisterInput input for user registration.
// swagger:model RegisterInput
type RegisterInput struct {
	// Name example: John Doe
	Name string `json:"name"`
	// Email example: john.doe@example.com
	Email string `json:"email"`
	// Password example: strongpassword123
	Password string `json:"password"`
}

// LoginInput input for user login.
// swagger:model LoginInput
type LoginInput struct {
	// Email example: john.doe@example.com
	Email string `json:"email"`
	// Password example: strongpassword123
	Password string `json:"password"`
}

// AuthTokens authentication tokens response.
// swagger:model AuthTokens
type AuthTokens struct {
	// AccessToken example: eyJhbGciOiJIUzI1NiIsInR5cCI6...
	AccessToken string `json:"access_token"`
	// RefreshToken example: dGhpc2lzYXJlZnJlc2h0b2tlbg==
	RefreshToken string `json:"refresh_token"`
}

// City represents a saved city for a user.
// swagger:model City
type City struct {
	// ID example: 123e4567-e89b-12d3-a456-426614174001
	ID string `json:"id"`
	// UserID example: 123e4567-e89b-12d3-a456-426614174000
	UserID string `json:"user_id"`
	// Name example: London
	Name string `json:"name"`
	// CreatedAt example: 2023-01-01T00:00:00Z
	CreatedAt time.Time `json:"created_at"`
}

// AddCityInput input for adding a city.
// swagger:model AddCityInput
type AddCityInput struct {
	// Name example: London
	Name string `json:"name"`
}

// WeatherCondition weather condition details.
// swagger:model WeatherCondition
type WeatherCondition struct {
	// Text example: Sunny
	Text string `json:"text"`
	// Icon example: //cdn.weather/api/icon.png
	Icon string `json:"icon"`
}

// CurrentWeather current weather data for a city.
// swagger:model CurrentWeather
type CurrentWeather struct {
	// City example: London
	City string `json:"city"`
	// TempC example: 21.5
	TempC float64 `json:"temp_c"`
	// FeelsLike example: 20.0
	FeelsLike float64 `json:"feels_like_c"`
	// Humidity example: 60
	Humidity int `json:"humidity"`
	// WindKph example: 5.5
	WindKph float64 `json:"wind_kph"`
	// Condition
	Condition WeatherCondition `json:"condition"`
}

// WeatherResponse response containing weather results.
// swagger:model WeatherResponse
type WeatherResponse struct {
	// UserID example: 123e4567-e89b-12d3-a456-426614174000
	UserID string `json:"user_id"`
	// Results
	Results []CurrentWeather `json:"results"`
}

// WeatherHistory stored weather request record.
// swagger:model WeatherHistory
type WeatherHistory struct {
	// ID example: 123e4567-e89b-12d3-a456-426614174002
	ID string `json:"id"`
	// UserID example: 123e4567-e89b-12d3-a456-426614174000"
	UserID string `json:"user_id"`
	// City example: London
	City string `json:"city"`
	// TempC example: 21.5
	TempC float64 `json:"temp_c"`
	// FeelsLike example: 20.0
	FeelsLike float64 `json:"feels_like_c"`
	// Humidity example: 60
	Humidity int `json:"humidity"`
	// WindKph example: 5.5
	WindKph float64 `json:"wind_kph"`
	// Condition example: Sunny
	Condition string `json:"condition"`
	// RequestedAt example: 2023-01-01T12:00:00Z
	RequestedAt time.Time `json:"requested_at"`
}

// HistoryFilter filter for querying history results.
// swagger:model HistoryFilter
type HistoryFilter struct {
	// City example: London
	City string
	// Limit example: 10
	Limit int
}
