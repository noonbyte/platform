package api

type Error struct {
	Code        string `json:"code"`
	Description string `json:"description"`

	Details *map[string]any `json:"details,omitempty"`
}
