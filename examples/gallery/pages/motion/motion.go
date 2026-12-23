package motion

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

var titles = [4]string{"Alpha", "Beta", "Gamma", "Delta"}

type impMaskMsg xent.MotionProps
type impStateMsg int
type themeKindMsg xent.ThemeTransitionKind
type itemOpMsg int
type frameKindMsg xent.NavTransitionKind
type frameStepMsg int
type connKindMsg xent.ConnectedKind
type connToggleMsg struct{}
type reducedMsg xent.Animations

const (
	itemAdd itemOpMsg = iota
	itemRemove
	itemShuffle
)

type State struct {
	impMask         xent.MotionProps
	impStep         int
	themeKind       xent.ThemeTransitionKind
	itemIDs         []int
	itemNext        int
	frameKind       xent.NavTransitionKind
	framePage       int
	frameBack       bool
	connKind        xent.ConnectedKind
	connDetail      bool
	reducedOverride xent.Animations
}

func New() *State {
	return &State{
		impMask:   xent.MotionAll,
		themeKind: xent.ThemeTransitionKindEntrance,
		itemIDs:   []int{1, 2, 3},
		itemNext:  4,
		frameKind: xent.NavTransitionKindSlideRight,
		connKind:  xent.ConnectedKindGravity,
	}
}

func (s *State) addItem() {
	if len(s.itemIDs) < 8 {
		s.itemIDs = append(s.itemIDs, s.itemNext)
		s.itemNext++
	}
}

func (s *State) removeItem() {
	if len(s.itemIDs) > 0 {
		s.itemIDs = s.itemIDs[:len(s.itemIDs)-1]
	}
}

func (s *State) shuffleItems() {
	if len(s.itemIDs) >= 2 {
		first := s.itemIDs[0]
		copy(s.itemIDs, s.itemIDs[1:])
		s.itemIDs[len(s.itemIDs)-1] = first
	}
}

func (s *State) updateItems(op itemOpMsg) {
	switch op {
	case itemAdd:
		s.addItem()
	case itemRemove:
		s.removeItem()
	case itemShuffle:
		s.shuffleItems()
	}
}

func (s *State) stepFrame(delta int) {
	s.frameBack = delta < 0
	step := 1
	if s.frameBack {
		step = 3
	}
	s.framePage = (s.framePage + step) % 4
}

func (s *State) updateBasic(msg xent.Msg) bool {
	switch m := msg.(type) {
	case impMaskMsg:
		s.impMask ^= xent.MotionProps(m)
	case impStateMsg:
		s.impStep = int(m)
	case themeKindMsg:
		s.themeKind = xent.ThemeTransitionKind(m)
	default:
		return false
	}
	return true
}

func (s *State) updateScene(msg xent.Msg) bool {
	switch m := msg.(type) {
	case frameKindMsg:
		s.frameKind = xent.NavTransitionKind(m)
	case frameStepMsg:
		s.stepFrame(int(m))
	case connKindMsg:
		s.connKind = xent.ConnectedKind(m)
	default:
		return false
	}
	return true
}

func (s *State) Update(msg xent.Msg) xent.Cmd {
	if s.updateBasic(msg) || s.updateScene(msg) {
		return nil
	}
	switch m := msg.(type) {
	case itemOpMsg:
		s.updateItems(m)
	case connToggleMsg:
		s.connDetail = !s.connDetail
	case reducedMsg:
		s.reducedOverride = xent.Animations(m)
		xent.SetAnimations(s.reducedOverride)
	}
	return nil
}

func pill(label string, active bool, msg xent.Msg) xent.Element {
	style := xent.ButtonStyleStandard
	if active {
		style = xent.ButtonStyleAccent
	}
	return xent.Button{Text: label, Style: style, OnClick: msg}
}

var implicitStates = [3]xent.Visual{
	{Background: 0x0078D4CC, BorderColor: 0x60CDFFFF, CornerRadius: 8},
	{
		Opacity: new(0.72), TranslateX: 110, ScaleX: 1.12, ScaleY: 1.12,
		Background: 0xC239B3CC, BorderColor: 0xFF8C00FF, CornerRadius: 18,
	},
	{
		Opacity: new(0.95), TranslateX: 210, TranslateY: 8, ScaleX: 0.92, ScaleY: 0.92, Rotation: 8,
		Background: 0x008272D8, BorderColor: 0x50E6FFFF, CornerRadius: 28,
	},
}

func (s *State) implicitSection() xent.Element {
	masks := xent.Row{Gap: 6, Wrap: true, Children: xent.Elements{
		pill("Opacity", s.impMask&xent.MotionOpacity != 0, impMaskMsg(xent.MotionOpacity)),
		pill("Translate", s.impMask&xent.MotionTranslateX != 0, impMaskMsg(xent.MotionTranslate)),
		pill("Scale", s.impMask&xent.MotionScaleX != 0, impMaskMsg(xent.MotionScale)),
		pill("Rotation", s.impMask&xent.MotionRotation != 0, impMaskMsg(xent.MotionRotation)),
		pill("Brush", s.impMask&xent.MotionBackground != 0, impMaskMsg(xent.MotionBackground|xent.MotionBorderColor)),
		pill("Radius", s.impMask&xent.MotionCornerRadius != 0, impMaskMsg(xent.MotionCornerRadius)),
	}}
	targets := xent.Row{Gap: 8, Children: xent.Elements{
		pill("State A", s.impStep == 0, impStateMsg(0)),
		pill("State B", s.impStep == 1, impStateMsg(1)),
		pill("State C", s.impStep == 2, impStateMsg(2)),
	}}
	target := xent.Card{
		Width: 180, Height: 64, AlignItems: xent.AlignCenter, Padding: new(xent.XY(14, 10)),
		Visual: &implicitStates[s.impStep],
		Motion: &xent.Motion{Implicit: s.impMask},
		Children: xent.Elements{
			xent.Text{Text: "Implicit Target", FontSize: 13, FontWeight: xent.FontWeightSemiBold},
		},
	}
	return common.Example(
		"Implicit Property Transitions (click states rapidly to verify mid-flight retargeting)",
		xent.Column{Gap: 10, Children: xent.Elements{
			masks,
			targets,
			target,
		}},
	)
}

func (s *State) enterExitSection() xent.Element {
	modes := xent.Row{Gap: 6, Wrap: true, Children: xent.Elements{
		pill("Entrance", s.themeKind == xent.ThemeTransitionKindEntrance, themeKindMsg(xent.ThemeTransitionKindEntrance)),
		pill("AddDelete", s.themeKind == xent.ThemeTransitionKindAddDelete, themeKindMsg(xent.ThemeTransitionKindAddDelete)),
		pill("Content", s.themeKind == xent.ThemeTransitionKindContent, themeKindMsg(xent.ThemeTransitionKindContent)),
		pill("Reorder", s.themeKind == xent.ThemeTransitionKindReorder, themeKindMsg(xent.ThemeTransitionKindReorder)),
		pill("Popup", s.themeKind == xent.ThemeTransitionKindPopup, themeKindMsg(xent.ThemeTransitionKindPopup)),
	}}
	actions := xent.Row{Gap: 8, Children: xent.Elements{
		xent.Button{Text: "Add item", OnClick: itemAdd},
		xent.Button{Text: "Remove last", OnClick: itemRemove},
		xent.Button{Text: "Shift order", OnClick: itemShuffle},
	}}
	items := make(xent.Elements, len(s.itemIDs))
	for i, id := range s.itemIDs {
		items[i] = xent.Card{
			Key: id, Padding: new(xent.XY(12, 8)), Motion: &xent.Motion{Transition: s.themeKind},
			Children: xent.Elements{xent.Text{Text: fmt.Sprintf("Item #%d", id), FontSize: 13}},
		}
	}
	return common.Example(
		"Enter, Exit & Reorder Theme Transitions (with PVL stagger & unloading ghost storage)",
		xent.Column{Gap: 10, Children: xent.Elements{
			modes,
			actions,
			xent.Row{Gap: 8, Wrap: true, Children: items},
		}},
	)
}

func (s *State) frameSection() xent.Element {
	kinds := xent.Row{Gap: 6, Wrap: true, Children: xent.Elements{
		pill("Entrance", s.frameKind == xent.NavTransitionKindEntrance, frameKindMsg(xent.NavTransitionKindEntrance)),
		pill("SlideRight", s.frameKind == xent.NavTransitionKindSlideRight, frameKindMsg(xent.NavTransitionKindSlideRight)),
		pill("SlideLeft", s.frameKind == xent.NavTransitionKindSlideLeft, frameKindMsg(xent.NavTransitionKindSlideLeft)),
		pill("SlideBottom", s.frameKind == xent.NavTransitionKindSlideBottom, frameKindMsg(xent.NavTransitionKindSlideBottom)),
		pill("DrillIn", s.frameKind == xent.NavTransitionKindDrillIn, frameKindMsg(xent.NavTransitionKindDrillIn)),
		pill("Suppress", s.frameKind == xent.NavTransitionKindSuppress, frameKindMsg(xent.NavTransitionKindSuppress)),
	}}
	nav := xent.Row{Gap: 8, Children: xent.Elements{
		xent.Button{Text: "Back", OnClick: frameStepMsg(-1)},
		xent.Button{Text: "Next page", Style: xent.ButtonStyleAccent, OnClick: frameStepMsg(1)},
	}}
	idx := s.framePage & 3
	dirText := "Direction: Forward"
	if s.frameBack {
		dirText = "Direction: Back"
	}
	subpage := xent.Card{
		Key: fmt.Sprintf("sub-%d", idx), Gap: new(4.0), Padding: new(xent.XY(16, 14)),
		Children: xent.Elements{
			xent.Text{Text: fmt.Sprintf("Subpage %s", titles[idx]), FontSize: 16, FontWeight: xent.FontWeightSemiBold},
			xent.Text{Text: dirText, FontSize: 12},
		},
	}
	frame := xent.Frame{
		Width: 480, Height: 90, Transition: s.frameKind, Back: s.frameBack, PageKey: idx + 1,
		Content: subpage,
	}
	return common.Example(
		"Frame NavigationTransitionInfo (all 6 WinUI transition kinds & Back direction)",
		xent.Column{Gap: 10, Children: xent.Elements{
			kinds,
			nav,
			frame,
		}},
	)
}

func (s *State) connectedSection() xent.Element {
	toggleLabel := "Expand detail"
	var w, h float64 = 96, 64
	if s.connDetail {
		toggleLabel = "Collapse"
		w, h = 200, 100
	}
	modes := xent.Row{Key: "conn-modes", Gap: 6, Children: xent.Elements{
		pill("Gravity", s.connKind == xent.ConnectedKindGravity, connKindMsg(xent.ConnectedKindGravity)),
		pill("Direct", s.connKind == xent.ConnectedKindDirect, connKindMsg(xent.ConnectedKindDirect)),
		pill("Basic", s.connKind == xent.ConnectedKindBasic, connKindMsg(xent.ConnectedKindBasic)),
		xent.Button{Text: toggleLabel, Style: xent.ButtonStyleAccent, OnClick: connToggleMsg{}},
	}}
	hero := xent.Card{
		Width: w, Height: h, Padding: new(xent.XY(12, 10)),
		Visual:    &xent.Visual{Background: 0x0078D4E0, CornerRadius: 10},
		Connected: &xent.Connected{Key: "motion-hero", Kind: s.connKind},
		Children:  xent.Elements{xent.Text{Text: "Hero", FontSize: 13, FontWeight: xent.FontWeightSemiBold}},
	}
	content := xent.Row{
		Key: "conn-thumb", Gap: 16, AlignItems: xent.AlignCenter, Padding: xent.XY(0, 18),
		Children: xent.Elements{
			hero,
			xent.Text{Text: "Thumbnail state - select a mode and click Expand detail", FontSize: 12},
		},
	}
	if s.connDetail {
		content = xent.Row{
			Key: "conn-detail", Gap: 24, AlignItems: xent.AlignCenter, Padding: xent.XY(0, 18),
			Children: xent.Elements{
				xent.Column{
					Width: 220, Gap: 4, Connected: &xent.Connected{Coordinate: "motion-hero"},
					Children: xent.Elements{
						xent.Text{Text: "Coordinated Details", FontSize: 15, FontWeight: xent.FontWeightSemiBold},
						xent.Text{Text: "Flies along alongside the hero element", FontSize: 12},
					},
				},
				hero,
			},
		}
	}
	return common.Example(
		"Connected Animation (Gravity dip & shadow, Direct, Basic + coordinated elements)",
		xent.Column{Gap: 10, Children: xent.Elements{
			modes,
			content,
		}},
	)
}

func (s *State) reducedSection() xent.Element {
	status := "Active: Reduced Motion (Disabled)"
	if xent.AnimationsEnabled() {
		status = "Active: Enabled"
	}
	return common.Example(
		"Reduced Motion (UISettings.AnimationsEnabled)",
		xent.Row{Gap: 8, AlignItems: xent.AlignCenter, Children: xent.Elements{
			pill("System", s.reducedOverride == xent.AnimationsSystem, reducedMsg(xent.AnimationsSystem)),
			pill("Force Off", s.reducedOverride == xent.AnimationsOff, reducedMsg(xent.AnimationsOff)),
			pill("Force On", s.reducedOverride == xent.AnimationsOn, reducedMsg(xent.AnimationsOn)),
			common.Output(status),
		}},
	)
}

func (s *State) View() xent.Element {
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"Motion",
			"Implicit property transitions, enter/exit/reorder theme transitions, Frame NavigationTransitionInfo, ConnectedAnimation, and UISettings.AnimationsEnabled.",
		),
		s.implicitSection(),
		s.enterExitSection(),
		s.frameSection(),
		s.connectedSection(),
		s.reducedSection(),
	}}
}
