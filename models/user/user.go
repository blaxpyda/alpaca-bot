package user

import "time"

type User struct {
	ID        int       `gorm:"primaryKey;autoIncrement"`
	UserID    string    `gorm:"uniqueIndex;not null"`
	AccessToken  string    `gorm:"not null"`
	RefreshToken string    `gorm:"not null"`
	TokenType    string    `gorm:"not null"`
	Expiry       time.Time `gorm:"not null"`
	CreatedAt    time.Time `gorm:"autoCreateTime"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime"`
}

type AlpacaAccount struct {
	ID               string    `gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	UserID           int       `gorm:"not null;index"`
	AlpacaAccountID  string    `gorm:"uniqueIndex;not null"`
	AccountNumber    string    `gorm:"not null"`
	Environment      string    `gorm:"not null"`
	AccessToken      string    `gorm:"not null"`
	RefreshToken     string    `gorm:"not null"`
	Scopes           []string  `gorm:"type:text[];not null"`
	Status           string    `gorm:"not null"`
	Expiry           time.Time `gorm:"not null"`
	CreatedAt        time.Time `gorm:"autoCreateTime"`
	UpdatedAt        time.Time `gorm:"autoUpdateTime"`
	LastTokenRefresh time.Time `gorm:"not null"`

	User User `gorm:"foreignKey:UserID;references:ID"`
}


type OAuthSession struct {
	ID string `gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	State string `gorm:"uniqueIndex;not null"`
	RedirectURI string `gorm:"not null"`
	Env string `gorm:"not null"`
	Scopes []string `gorm:"type:text[];not null"`
	UserID int `gorm:"not null;index"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	ExpiresAt time.Time `gorm:"not null"`
}


type BuildAuthURLRequest struct {
	RedirectURI  string   `json:"redirect_uri"`
	State        string   `json:"state"`
	Scope        []string `json:"scope"`
	Env          string   `json:"env"`
}

