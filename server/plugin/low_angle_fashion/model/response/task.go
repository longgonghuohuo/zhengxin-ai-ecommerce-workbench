package response

type Config struct {
	Available   bool     `json:"available"`
	Reason      string   `json:"reason"`
	MaxImages   int      `json:"maxImages"`
	VisionModel string   `json:"visionModel"`
	ImageModel  string   `json:"imageModel"`
	Categories  []Option `json:"categories"`
}
type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}
type Asset struct {
	ID   uint   `json:"ID"`
	Name string `json:"name"`
}
