package input

import "github.com/Xlussov/ossp-exam-golang/internal/models"

const (
	vkSpace = 0x20
)

type State struct {
	dragging  bool
	lastX     int32
	lastY     int32
	rotationX float32
	rotationY float32
	paused    bool
	dirty     bool
}

func NewState() *State {
	return &State{}
}

func (s *State) OnMouseDown(x, y int32) {
	s.dragging = true
	s.lastX = x
	s.lastY = y
}

func (s *State) OnMouseUp() {
	s.dragging = false
}

func (s *State) OnMouseMove(x, y int32) {
	if !s.dragging {
		return
	}
	dx := x - s.lastX
	dy := y - s.lastY
	s.rotationY += float32(dx) * 0.5
	s.rotationX += float32(dy) * 0.5
	s.lastX = x
	s.lastY = y
	s.dirty = true
}

func (s *State) OnKeyDown(vk uint32) {
	if vk != vkSpace {
		return
	}
	s.paused = !s.paused
	s.dirty = true
}

func (s *State) Control() models.Control {
	return models.Control{
		Paused:    s.paused,
		RotationX: s.rotationX,
		RotationY: s.rotationY,
	}
}

func (s *State) ConsumeChanged() (models.Control, bool) {
	if !s.dirty {
		return s.Control(), false
	}
	s.dirty = false
	return s.Control(), true
}
