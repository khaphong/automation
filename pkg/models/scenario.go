package models

type ActionType string

const (
	ActionClick    ActionType = "click"
	ActionInput    ActionType = "input"
	ActionScroll   ActionType = "scroll"
	ActionDragDrop ActionType = "dragdrop"
	ActionNavigate ActionType = "navigate"
	ActionKey      ActionType = "keydown"
)

type ActionData struct {
	Type     ActionType `json:"type"`
	Selector string     `json:"selector,omitempty"`
	Value    string     `json:"value,omitempty"` // For input
	X        float64    `json:"x,omitempty"`     // For scroll/drag
	Y        float64    `json:"y,omitempty"`     // For scroll/drag
	EndX     float64    `json:"end_x,omitempty"` // For drag
	EndY     float64    `json:"end_y,omitempty"` // For drag
	Delay    int        `json:"delay,omitempty"` // ms
}

type Scenario struct {
	Name    string       `json:"name"`
	URL     string       `json:"url"`
	Actions []ActionData `json:"actions"`
	Delay   int          `json:"delay,omitempty"` // ms
}
