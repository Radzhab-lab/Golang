package models

type Coworking struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Address  string  `json:"address"`
	Price    int     `json:"price"`
	Rating   float64 `json:"rating"`
	ImageURL string  `json:"imageUrl"`
}
