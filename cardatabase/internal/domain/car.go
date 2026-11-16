package domain

type Car struct {
	ID                 uint   `gorm:"primaryKey" json:"id"`
	Brand              string `json:"brand"`
	Model              string `json:"model"`
	Color              string `json:"color"`
	RegistrationNumber string `json:"registrationNumber"`
	ModelYear          int    `json:"modelYear"`
	Price              int    `json:"price"`
	OwnerID            *uint  `json:"ownerId,omitempty"`
	Owner              *Owner `json:"owner,omitempty"`
}
