package domain

type Owner struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	Firstname string `json:"firstname"`
	Lastname  string `json:"lastname"`
	Cars      []Car  `gorm:"foreignKey:OwnerID;constraint:OnDelete:CASCADE" json:"cars,omitempty"`
}
