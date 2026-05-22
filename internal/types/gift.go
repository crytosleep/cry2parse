package types

type Owner struct {
	Nickname       string `json:"nickname,omitempty"`
	Username       string `json:"username,omitempty"`
	BlockchainAddr string `json:"blockchain_address,omitempty"`
	Hidden         bool   `json:"hidden,omitempty"`
}

type Gift struct {
	ID               int    `json:"id"`
	ModelSlug        string `json:"model_slug"`
	GiftName         string `json:"gift_name,omitempty"`
	Model            string `json:"model,omitempty"`
	ModelRarity      string `json:"model_rarity,omitempty"`
	Pattern          string `json:"pattern,omitempty"`
	PatternRarity    string `json:"pattern_rarity,omitempty"`
	Background       string `json:"background,omitempty"`
	BackgroundRarity string `json:"background_rarity,omitempty"`
	GiftedFrom       string `json:"gifted_from,omitempty"`
	GiftedTo         string `json:"gifted_to,omitempty"`
	GiftedAt         string `json:"gifted_at,omitempty"`
	FullURL          string `json:"full_url"`
	AnimationURL     string `json:"animation_url"`
	Owner            Owner  `json:"owner"`
	ParsedAt         string `json:"parsed_at"`
}
