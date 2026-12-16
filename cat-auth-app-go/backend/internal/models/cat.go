package models

// Breed representa una raza normalizada proveniente de The Cat API o Cat Facts API.
type Breed struct {
	ID             string  `json:"id"`
	Name           string  `json:"name"`
	Origin         *string `json:"origin"`
	Temperament    *string `json:"temperament"`
	Description    *string `json:"description"`
	LifeSpan       *string `json:"life_span"`
	WeightKg       *string `json:"weight_kg"`
	WikipediaURL   *string `json:"wikipedia_url"`
	ImageURL       *string `json:"image_url"`
	AffectionLevel *int    `json:"affection_level"`
	EnergyLevel    *int    `json:"energy_level"`
	Intelligence   *int    `json:"intelligence"`
	ChildFriendly  *int    `json:"child_friendly"`
	DogFriendly    *int    `json:"dog_friendly"`
	Coat           *string `json:"coat"`
	Pattern        *string `json:"pattern"`
}

type BreedSummary struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type CatImage struct {
	ID     string         `json:"id"`
	URL    string         `json:"url"`
	Width  *int           `json:"width"`
	Height *int           `json:"height"`
	Breeds []BreedSummary `json:"breeds"`
}

type CatFact struct {
	Fact string `json:"fact"`
}

type DataSource struct {
	BreedsProvider   string `json:"breeds_provider"`
	ImagesProvider   string `json:"images_provider"`
	APIKeyConfigured bool   `json:"api_key_configured"`
}
