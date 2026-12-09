package ui

import "github.com/r1cardohj/vuedraw/internal/text"

type Size struct {
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

type Measurer interface {
	Measure(content string, fontSize float64, weight any, lineHeight float64) Size
	Layout(content string, width float64, fontSize float64, weight any, spans string, lineHeight float64) *text.Layout
}

type Style struct {
	Width           any      `json:"width"`
	Height          any      `json:"height"`
	MinWidth        any      `json:"minWidth"`
	MaxWidth        any      `json:"maxWidth"`
	MinHeight       any      `json:"minHeight"`
	MaxHeight       any      `json:"maxHeight"`
	Padding         *float64 `json:"padding"`
	PaddingTop      *float64 `json:"paddingTop"`
	PaddingRight    *float64 `json:"paddingRight"`
	PaddingBottom   *float64 `json:"paddingBottom"`
	PaddingLeft     *float64 `json:"paddingLeft"`
	Margin          *float64 `json:"margin"`
	MarginTop       *float64 `json:"marginTop"`
	MarginRight     *float64 `json:"marginRight"`
	MarginBottom    *float64 `json:"marginBottom"`
	MarginLeft      *float64 `json:"marginLeft"`
	Gap             float64  `json:"gap"`
	FlexGrow        *float64 `json:"flexGrow"`
	FlexShrink      *float64 `json:"flexShrink"`
	FlexDirection   string   `json:"flexDirection"`
	AlignItems      string   `json:"alignItems"`
	JustifyContent  string   `json:"justifyContent"`
	Position        string   `json:"position"`
	Inset           any      `json:"inset"`
	Top             any      `json:"top"`
	Right           any      `json:"right"`
	Bottom          any      `json:"bottom"`
	Left            any      `json:"left"`
	ZIndex          float64  `json:"zIndex"`
	Opacity         *float64 `json:"opacity"`
	Transform       string   `json:"transform"`
	Transition      string   `json:"transition"`
	Indeterminate   bool     `json:"indeterminate"`
	ScrollBehavior  string   `json:"scrollBehavior"`
	OverflowY       string   `json:"overflowY"`
	BackgroundColor string   `json:"backgroundColor"`
	BorderRadius    float64  `json:"borderRadius"`
	BorderTopLeftRadius     *float64 `json:"borderTopLeftRadius"`
	BorderTopRightRadius    *float64 `json:"borderTopRightRadius"`
	BorderBottomLeftRadius  *float64 `json:"borderBottomLeftRadius"`
	BorderBottomRightRadius *float64 `json:"borderBottomRightRadius"`
	BorderWidth             float64  `json:"borderWidth"`
	BorderColor             string   `json:"borderColor"`
	BorderTopWidth          *float64 `json:"borderTopWidth"`
	BorderRightWidth        *float64 `json:"borderRightWidth"`
	BorderBottomWidth       *float64 `json:"borderBottomWidth"`
	BorderLeftWidth         *float64 `json:"borderLeftWidth"`
	PointerEvents   string   `json:"pointerEvents"`
	BoxShadow       string   `json:"boxShadow"`
	Color           string   `json:"color"`
	FontSize        float64  `json:"fontSize"`
	FontWeight      any      `json:"fontWeight"`
	// LineHeight is the line height as a multiple of FontSize; 0 takes the
	// font's own line spacing.
	LineHeight float64 `json:"lineHeight"`
	Wrap       bool    `json:"wrap"`
}

type Accessibility struct {
	Role        string `json:"role"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Value       string `json:"value"`
	Hidden      bool   `json:"hidden"`
	Disabled    bool   `json:"disabled"`
	Checked     *bool  `json:"checked"`
	Expanded    *bool  `json:"expanded"`
	Focusable   bool   `json:"focusable"`
	TabStop     bool   `json:"tabStop"`
}

type Node struct {
	ID              int     `json:"id"`
	Type            string  `json:"type"`
	Src             string  `json:"src"`
	Canvas          string  `json:"canvas"`
	Text            string  `json:"text"`
	Value           string  `json:"value"`
	Placeholder     string  `json:"placeholder"`
	Spans           string  `json:"spans"`
	Cursor          int     `json:"cursor"`
	SelectionStart  int     `json:"selectionStart"`
	SelectionEnd    int     `json:"selectionEnd"`
	Selectable      *bool   `json:"selectable"`
	Accessibility   *Accessibility `json:"accessibility"`
	ScrollTop       float64 `json:"scrollTop"`
	Style           Style   `json:"style"`
	Layout          bool    `json:"layout"`
	RangeItemHeight float64 `json:"rangeItemHeight"`
	RangeOverscan   int     `json:"rangeOverscan"`
	Drag            *DragConfig `json:"drag"`
	Attach          *AttachConfig `json:"attach"`
	Children        []*Node `json:"children"`
}

type ClipRect struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

type DragBounds struct {
	MinX float64 `json:"minX"`
	MaxX float64 `json:"maxX"`
	MinY float64 `json:"minY"`
	MaxY float64 `json:"maxY"`
}

type DragConfig struct {
	Axis     string     `json:"axis"`
	Bounds   *DragBounds `json:"bounds"`
	Snap     [][2]float64 `json:"snap"`
	Duration float64    `json:"duration"`
	Bounce   float64    `json:"bounce"`
}

type Command struct {
	Kind       string    `json:"kind"`
	Owner      int       `json:"owner"`
	Src        string    `json:"src"`
	Canvas     string    `json:"canvas"`
	HoverSpan  int       `json:"hoverSpan"`
	X          float64   `json:"x"`
	Y          float64   `json:"y"`
	Width      float64   `json:"width"`
	Height     float64   `json:"height"`
	Color      string    `json:"color"`
	Radius     float64   `json:"radius"`
	Radii      [4]float64 `json:"radii"`
	BorderWidth float64   `json:"borderWidth"`
	BorderColor string    `json:"borderColor"`
	BorderWidths [4]float64 `json:"borderWidths"`
	Shadow       [4]float64 `json:"shadow"`
	Text       string    `json:"text"`
	Spans      string    `json:"spans"`
	FontSize   float64   `json:"fontSize"`
	FontWeight any       `json:"fontWeight"`
	LineHeight float64   `json:"lineHeight"`
	Opaque     bool      `json:"opaque"`
	Background string    `json:"background"`
	SelectionBackground string `json:"selectionBackground"`
	SelStart   int       `json:"selStart"`
	SelEnd     int       `json:"selEnd"`
	Clip       *ClipRect `json:"clip"`
}

type Caret struct {
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
	Height   float64 `json:"height"`
	FontSize float64 `json:"fontSize"`
}

type Scrollbar struct {
	X           float64
	Y           float64
	Width       float64
	Height      float64
	HitX        float64
	HitWidth    float64
	ThumbY      float64
	ThumbHeight float64
	Color       string
}

type Box struct {
	Node       *Node
	X          float64
	Y          float64
	Width      float64
	Height     float64
	// AvailW/AvailH are the parent constraint space used for this box's
	// last layoutElement call; RenderPartial reuses them at a boundary.
	AvailW     float64
	AvailH     float64
	SX         float64
	SY         float64
	ScrollTop  float64
	MaxScrollY float64
	Scrollbar  *Scrollbar
	Children   []*Box
	Parent     *Box
}

type Frame struct {
	Viewport Size
	Boxes    []*Box
	Commands []Command
	Caret    *Caret
}

type Engine struct {
	measurer            Measurer
	viewport            Size
	roots               []*Node
	focusedID           int
	focusVisibleID      int
	pointerCapture      int
	inputPointerCapture int
	textPointerCapture  int
	selectedTextScope   int
	textSelectionAnchor textSelectionPoint
	textSelectionCaret  textSelectionPoint
	textSelectionShown  []textSelectionSnapshot
	suppressTextClick   bool
	boxes               []*Box
	states              map[int]*scrollState
	transitions         map[int]transitionState
	indeterminate       map[int]float64
	transitionEnds      []int
	active              map[int]bool
	requestFrame        func(func(float64)) (int, error)
	cancelFrame         func(int)
	now                 func() float64
	frameID             int
	framePending        bool
	onChange            func()
	hoverTextID         int
	hoverTextRune       int
	caretFocusedID      int
	caretValue          string
	caretCursor         int
	caretPhaseStart     *float64
	caretVisible        bool
	buttonStates        map[int]*buttonState
	buttonHoverID       int
	buttonPressID       int
	reduceMotion        bool
	dragStates          map[int]*dragState
	dragEvents          []DragEvent
	dragCapture         int
	dragPaint           bool
	worldSX             float64
	worldSY             float64
	lastBoxes           []*Box
	lastCommands        []Command
	lastCaret           *Caret
	laidOutViewport     Size
}

func NewEngine(measurer Measurer) *Engine {
	return &Engine{
		measurer:     measurer,
		viewport:     Size{Width: 800, Height: 600},
		states:       make(map[int]*scrollState),
		transitions:  make(map[int]transitionState),
		indeterminate: make(map[int]float64),
		dragStates:   make(map[int]*dragState),
		active:       make(map[int]bool),
		caretVisible: true,
		worldSX:      1,
		worldSY:      1,
		buttonStates: make(map[int]*buttonState),
	}
}

func (e *Engine) SetViewport(viewport Size) {
	e.viewport = viewport
}

func (e *Engine) SetFrameScheduler(request func(func(float64)) (int, error), cancel func(int), now func() float64) {
	e.requestFrame = request
	e.cancelFrame = cancel
	e.now = now
}

func (e *Engine) SetOnChange(callback func()) {
	e.onChange = callback
}

// SetReduceMotion makes transitions and smooth scrolling land immediately and
// stops indeterminate progress.
func (e *Engine) SetReduceMotion(value bool) {
	e.reduceMotion = value
}

func (e *Engine) ReduceMotion() bool {
	return e.reduceMotion
}

func (e *Engine) SetFocusVisible(id int) {
	e.focusVisibleID = id
}

func (e *Engine) Boxes() []*Box {
	return e.boxes
}

func (e *Engine) FindBox(id int) *Box {
	return findBox(e.boxes, id)
}

func findBox(boxes []*Box, id int) *Box {
	for _, box := range boxes {
		if box.Node.ID == id {
			return box
		}
		if found := findBox(box.Children, id); found != nil {
			return found
		}
	}
	return nil
}

func (e *Engine) HitTest(x, y float64) *Box {
	return hitBoxes(e.boxes, x, y)
}

func hitBoxes(boxes []*Box, x, y float64) *Box {
	return hitBoxesInherited(boxes, x, y, false)
}

func hitBoxesInherited(boxes []*Box, x, y float64, inheritedNone bool) *Box {
	for index := len(boxes) - 1; index >= 0; index-- {
		box := boxes[index]
		if x < box.X || y < box.Y || x > box.X+box.Width || y > box.Y+box.Height {
			continue
		}
		passThrough := inheritedNone
		switch box.Node.Style.PointerEvents {
		case "none":
			passThrough = true
		case "auto":
			passThrough = false
		}
		if !passThrough && box.Scrollbar != nil && x >= box.Scrollbar.HitX && x <= box.Scrollbar.HitX+box.Scrollbar.HitWidth && y >= box.Scrollbar.Y && y <= box.Scrollbar.Y+box.Scrollbar.Height {
			return box
		}
		if child := hitBoxesInherited(box.Children, x, y, passThrough); child != nil {
			return child
		}
		if passThrough {
			continue
		}
		return box
	}
	return nil
}
