package models

type Art struct {
	ID          uint          `gorm:"primaryKey" json:"id"`
	Title       string        `json:"title"`
	Year        string        `json:"year"`
	ImageUrl    string        `json:"image_url"`
	Price       string        `json:"price"`
	Size        string        `json:"size"`
	Description string        `json:"description"`
	Framed      string        `json:"framed"`
	Hanged      string        `json:"hanged"`
	CategoryID  uint          `json:"-"`
	Category    *ArtCategory  `gorm:"foreignKey:CategoryID" json:"category"`
	MaterialID  uint          `json:"-"`
	Material    *ArtMaterial  `gorm:"foreignKey:MaterialID" json:"material"`
	MediumID    uint          `json:"-"`
	Medium      *ArtMedium    `gorm:"foreignKey:MediumID" json:"medium"`
	PackageID   uint          `json:"-"`
	Packaging   *ArtPackaging `gorm:"foreignKey:PackageID" json:"packaging"`
	RarityID    uint          `json:"-"`
	Rarity      *ArtRarity    `gorm:"foreignKey:RarityID" json:"rarity"`
	StyleID     uint          `json:"-"`
	Style       *ArtStyle     `gorm:"foreignKey:StyleID" json:"style"`
}

type ArtCategory struct {
	ID   uint   `gorm:"primaryKey" json:"id"`
	Name string `gorm:"unique;not null" json:"name"`
}

type ArtMaterial struct {
	ID   uint   `gorm:"primaryKey" json:"id"`
	Name string `gorm:"unique;not null" json:"name"`
}

type ArtMedium struct {
	ID   uint   `gorm:"primaryKey" json:"id"`
	Name string `gorm:"unique;not null" json:"name"`
}

type ArtPackaging struct {
	ID   uint   `gorm:"primaryKey" json:"id"`
	Name string `gorm:"unique;not null" json:"name"`
}

type ArtRarity struct {
	ID   uint   `gorm:"primaryKey" json:"id"`
	Name string `gorm:"unique;not null" json:"name"`
}

type ArtStyle struct {
	ID   uint   `gorm:"primaryKey" json:"id"`
	Name string `gorm:"unique;not null" json:"name"`
}
