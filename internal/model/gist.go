package model

type Gist struct {
	ID    string `json:"id"`
	URL   string `json:"url"`
	Files int    `json:"files"`
}
