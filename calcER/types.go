package calcer

// CharERResult holds the calculated ER result for a single character.
type CharERResult struct {
	Name              string  `json:"name"`
	CharIndex         int     `json:"-"`
	AdditionalER      float64 `json:"additionalER"`
	RecommendedERSubs int     `json:"recommendedERSubs"`
	MaxExtraERSubs    float64 `json:"maxExtraERSubs"`
}
