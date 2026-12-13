package screen

import "github.com/chmenegatti/glazeminal/internal/vt"

type MouseTracking uint16

const (
	MouseOff    MouseTracking = 0
	MouseX10    MouseTracking = 9
	MouseNormal MouseTracking = 1000
	MouseButton MouseTracking = 1002
	MouseAny    MouseTracking = 1003
)

type MouseEncoding uint16

const (
	EncDefault   MouseEncoding = 0
	EncSGR       MouseEncoding = 1006
	EncSGRPixels MouseEncoding = 1016
)

type CursorStyle uint8

const (
	CursorBlock CursorStyle = iota
	CursorUnderline
	CursorBar
)

// Modes é um retrato dos modos que afetam entrada e desenho.
type Modes struct {
	AppCursor, AppKeypad, AutoWrap, Origin, Insert, ReverseVideo bool
	LineFeedNewLine                                              bool
	CursorVisible, CursorBlink                                   bool
	CursorStyle                                                  CursorStyle
	AltScreen, BracketedPaste, FocusEvents, SyncOutput           bool
	AltScroll                                                    bool
	Mouse                                                        MouseTracking
	MouseEnc                                                     MouseEncoding
	KittyFlags                                                   uint8
}

func defaultModes() Modes {
	return Modes{AutoWrap: true, CursorVisible: true, CursorBlink: true, AltScroll: true}
}

// Modes devolve uma cópia dos modos atuais.
func (s *Screen) Modes() Modes {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.modes
	m.Origin = s.cur.origin
	return m
}

func (s *Screen) leaveAlt() {}

func (s *Screen) csiPrivate(p *vt.Params, priv byte, final byte)             {}
func (s *Screen) csiInter(p *vt.Params, priv byte, inter []byte, final byte) {}
func (s *Screen) csiModesAndReports(p *vt.Params, final byte)                {}
