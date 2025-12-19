package factory

import (
	"fmt"
	"go_auto/pkg/actions"
	"go_auto/pkg/models"
)

func CreateAction(data models.ActionData) (actions.Action, error) {
	switch data.Type {
	case models.ActionClick:
		return &actions.ClickAction{
			Selector: data.Selector,
			Delay:    data.Delay,
		}, nil
	case models.ActionInput:
		return &actions.InputAction{
			Selector: data.Selector,
			Value:    data.Value,
			Delay:    data.Delay,
		}, nil
	case models.ActionScroll:
		return &actions.ScrollAction{
			Selector: data.Selector,
			X:        data.X,
			Y:        data.Y,
			Delay:    data.Delay,
		}, nil
	case models.ActionDragDrop:
		return &actions.DragDropAction{
			StartX: data.X,
			StartY: data.Y,
			EndX:   data.EndX,
			EndY:   data.EndY,
			Delay:  data.Delay,
		}, nil
	case models.ActionNavigate:
		return &actions.NavigateAction{
			URL:   data.Value,
			Delay: data.Delay,
		}, nil
	case models.ActionKey:
		return &actions.KeyAction{
			Selector: data.Selector,
			Value:    data.Value,
			Delay:    data.Delay,
		}, nil
	default:
		return nil, fmt.Errorf("unknown action type: %s", data.Type)
	}
}
