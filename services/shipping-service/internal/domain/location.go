package domain

import "time"

// Province represents a province fetched from RajaOngkir.
type Province struct {
	ID         int       `gorm:"primaryKey;autoIncrement:false" json:"province_id"`
	Name       string    `gorm:"not null" json:"province"`
	CreatedAt  time.Time `gorm:"autoCreateTime" json:"-"`
	UpdatedAt  time.Time `gorm:"autoUpdateTime" json:"-"`
}

func (Province) TableName() string { return "shipping_provinces" }

// City represents a city fetched from RajaOngkir.
type City struct {
	ID         int       `gorm:"primaryKey;autoIncrement:false" json:"city_id"`
	ProvinceID int       `gorm:"not null;index" json:"province_id"`
	Province   string    `gorm:"not null" json:"province"`
	Type       string    `gorm:"not null" json:"type"`
	Name       string    `gorm:"not null" json:"city_name"`
	PostalCode string    `gorm:"not null" json:"postal_code"`
	CreatedAt  time.Time `gorm:"autoCreateTime" json:"-"`
	UpdatedAt  time.Time `gorm:"autoUpdateTime" json:"-"`
}

func (City) TableName() string { return "shipping_cities" }
