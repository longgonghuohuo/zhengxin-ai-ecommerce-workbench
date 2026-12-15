package response

type Config struct {
	Available   bool   `json:"available"`
	Reason      string `json:"reason"`
	MaxImages   int    `json:"maxImages"`
	VisionModel string `json:"visionModel"`
	ImageModel  string `json:"imageModel"`
}
type Asset struct {
	ID   uint   `json:"ID"`
	Name string `json:"name"`
}
