package dto

// ListQuery contains the cursor and filters for audit records.
type ListQuery struct {
	Limit        int    `form:"limit" json:"limit"`
	Cursor       string `form:"cursor" json:"cursor"`
	ActorAdminID string `form:"actorAdminId" json:"actorAdminId"`
	TargetID     string `form:"targetId" json:"targetId"`
	Action       string `form:"action" json:"action"`
	ResourceType string `form:"resourceType" json:"resourceType"`
	Succeeded    *bool  `form:"succeeded" json:"succeeded"`
	CreatedFrom  string `form:"createdFrom" query:"nonempty" json:"createdFrom"`
	CreatedTo    string `form:"createdTo" query:"nonempty" json:"createdTo"`
}

// Log is the public audit record representation.
type Log struct {
	ID            string         `json:"id"`
	ActorAdminID  *string        `json:"actorAdminId"`
	Action        string         `json:"action"`
	ActionLabel   string         `json:"actionLabel"`
	ResourceType  string         `json:"resourceType"`
	ResourceLabel string         `json:"resourceTypeLabel"`
	TargetID      *string        `json:"targetId"`
	Details       map[string]any `json:"details"`
	Succeeded     bool           `json:"succeeded"`
	CreatedAt     string         `json:"createdAt"`
	UpdatedAt     string         `json:"updatedAt"`
}

// Page is a cursor page of audit records.
type Page struct {
	Items      []Log   `json:"items"`
	NextCursor *string `json:"nextCursor"`
	HasMore    bool    `json:"hasMore"`
}

// Option is a selectable audit filter value.
type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// Options contains the supported audit filters.
type Options struct {
	Actions   []Option `json:"actions"`
	Resources []Option `json:"resources"`
	Results   []Option `json:"results"`
}
