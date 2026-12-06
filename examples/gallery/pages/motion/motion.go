package motion

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

var titles = [4]string{"Alpha", "Beta", "Gamma", "Delta"}

const (
	maskOpacity      uint32 = 1 << 0
	maskTranslateX   uint32 = 1 << 1
	maskTranslateY   uint32 = 1 << 2
	maskScaleX       uint32 = 1 << 3
	maskScaleY       uint32 = 1 << 4
	maskRotation     uint32 = 1 << 5
	maskBackground   uint32 = 1 << 6
	maskBorderColor  uint32 = 1 << 7
	maskCornerRadius uint32 = 1 << 8
	maskTranslate           = maskTranslateX | maskTranslateY
	maskScale               = maskScaleX | maskScaleY
	maskAll          uint32 = 0x1FF
)

type impMaskMsg uint32
type impStateMsg int
type themeKindMsg xent.ThemeTransitionKind
type itemOpMsg int
type frameKindMsg xent.NavTransitionKind
type frameStepMsg int
type connKindMsg xent.ConnectedKind
type connToggleMsg struct{}
type reducedMsg int

const (
	itemAdd itemOpMsg = iota
	itemRemove
	itemShuffle
)

type State struct {
	impMask         uint32
	impStep         int
	themeKind       xent.ThemeTransitionKind
	itemIDs         []int
	itemNext        int
	frameKind       xent.NavTransitionKind
	framePage       int
	frameBack       bool
	connKind        xent.ConnectedKind
	connDetail      bool
	reducedOverride int
}

func New() *State {
	return &State{
		impMask:         maskAll,
		themeKind:       xent.ThemeTransitionKindEntrance,
		itemIDs:         []int{1, 2, 3},
		itemNext:        4,
		frameKind:       xent.NavTransitionKindSlideRight,
		connKind:        xent.ConnectedKindGravity,
		reducedOverride: -1,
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
		s.impMask ^= uint32(m)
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

func (s *State) Update(msg xent.Msg) {
	if s.updateBasic(msg) || s.updateScene(msg) {
		return
	}
	switch m := msg.(type) {
	case itemOpMsg:
		s.updateItems(m)
	case connToggleMsg:
		s.connDetail = !s.connDetail
	case reducedMsg:
		s.reducedOverride = int(m)
		xent.SetAnimations(int(m))
	}
}

func pill(label string, active bool, msg xent.Msg) xent.Child {
	style := xent.ButtonStyleStandard
	if active {
		style = xent.ButtonStyleAccent
	}
	return xent.Button(label).Style(style).OnInvoke(msg)
}

func rgba(r, g, b, a uint32) uint32 {
	return (r << 24) | (g << 16) | (b << 8) | a
}

func implicitStyle(step int) xent.Style {
	switch step {
	case 1:
		return xent.Style{
			Opacity: xent.OptF32(0.72),
			Tx:      xent.OptF32(110.0),
			Ty:      xent.OptF32(0.0),
			Sx:      xent.OptF32(1.12),
			Sy:      xent.OptF32(1.12),
			Rot:     xent.OptF32(0.0),
			Bg:      xent.OptU32(rgba(0xC2, 0x39, 0xB3, 0xCC)),
			Border:  xent.OptU32(rgba(0xFF, 0x8C, 0x00, 0xFF)),
			Radius:  xent.OptF32(18.0),
		}
	case 2:
		return xent.Style{
			Opacity: xent.OptF32(0.95),
			Tx:      xent.OptF32(210.0),
			Ty:      xent.OptF32(8.0),
			Sx:      xent.OptF32(0.92),
			Sy:      xent.OptF32(0.92),
			Rot:     xent.OptF32(8.0),
			Bg:      xent.OptU32(rgba(0x00, 0x82, 0x72, 0xD8)),
			Border:  xent.OptU32(rgba(0x50, 0xE6, 0xFF, 0xFF)),
			Radius:  xent.OptF32(28.0),
		}
	default:
		return xent.Style{
			Opacity: xent.OptF32(1.0),
			Tx:      xent.OptF32(0.0),
			Ty:      xent.OptF32(0.0),
			Sx:      xent.OptF32(1.0),
			Sy:      xent.OptF32(1.0),
			Rot:     xent.OptF32(0.0),
			Bg:      xent.OptU32(rgba(0x00, 0x78, 0xD4, 0xCC)),
			Border:  xent.OptU32(rgba(0x60, 0xCD, 0xFF, 0xFF)),
			Radius:  xent.OptF32(8.0),
		}
	}
}

func (s *State) implicitSection() xent.Child {
	masks := xent.Row().Gap(6).Wrap(xent.FlexWrapWrap).Children(
		pill("Opacity", s.impMask&maskOpacity != 0, impMaskMsg(maskOpacity)),
		pill("Translate", s.impMask&maskTranslateX != 0, impMaskMsg(maskTranslate)),
		pill("Scale", s.impMask&maskScaleX != 0, impMaskMsg(maskScale)),
		pill("Rotation", s.impMask&maskRotation != 0, impMaskMsg(maskRotation)),
		pill("Brush", s.impMask&maskBackground != 0, impMaskMsg(maskBackground|maskBorderColor)),
		pill("Radius", s.impMask&maskCornerRadius != 0, impMaskMsg(maskCornerRadius)),
	)
	targets := xent.Row().Gap(8).Children(
		pill("State A", s.impStep == 0, impStateMsg(0)),
		pill("State B", s.impStep == 1, impStateMsg(1)),
		pill("State C", s.impStep == 2, impStateMsg(2)),
	)
	target := xent.Motion(
		xent.Styled(
			xent.Card().
				W(180).
				H(64).
				Px(14).
				Py(10).
				Items(xent.FlexAlignCenter).
				Child(xent.Text("Implicit Target").Fontsize(13).Fontweight(xent.FontWeightSemiBold)),
			implicitStyle(s.impStep),
		),
		xent.MotionOpts{ImplicitMask: s.impMask},
	)
	return common.Example(
		"Implicit Property Transitions (click states rapidly to verify mid-flight retargeting)",
		xent.Column().Gap(10).Children(masks, targets, target),
	)
}

func (s *State) enterExitSection() xent.Child {
	modes := xent.Row().Gap(6).Wrap(xent.FlexWrapWrap).Children(
		pill("Entrance", s.themeKind == xent.ThemeTransitionKindEntrance, themeKindMsg(xent.ThemeTransitionKindEntrance)),
		pill("AddDelete", s.themeKind == xent.ThemeTransitionKindAddDelete, themeKindMsg(xent.ThemeTransitionKindAddDelete)),
		pill("Content", s.themeKind == xent.ThemeTransitionKindContent, themeKindMsg(xent.ThemeTransitionKindContent)),
		pill("Reorder", s.themeKind == xent.ThemeTransitionKindReorder, themeKindMsg(xent.ThemeTransitionKindReorder)),
		pill("Popup", s.themeKind == xent.ThemeTransitionKindPopup, themeKindMsg(xent.ThemeTransitionKindPopup)),
	)
	actions := xent.Row().Gap(8).Children(
		xent.Button("Add item").OnInvoke(itemAdd),
		xent.Button("Remove last").OnInvoke(itemRemove),
		xent.Button("Shift order").OnInvoke(itemShuffle),
	)
	items := xent.Each(s.itemIDs, func(id int) xent.Child {
		return xent.Motion(
			xent.Card().
				Key(fmt.Sprintf("motion-item-%d", id)).
				Px(12).
				Py(8).
				Child(xent.Text(fmt.Sprintf("Item #%d", id)).Fontsize(13)),
			xent.MotionOpts{EnterExit: xent.OptTransition(s.themeKind)},
		)
	})
	return common.Example(
		"Enter, Exit & Reorder Theme Transitions (with PVL stagger & unloading ghost storage)",
		xent.Column().Gap(10).Children(modes, actions, xent.Row().Gap(8).Wrap(xent.FlexWrapWrap).Extend(items)),
	)
}

func (s *State) frameSection() xent.Child {
	kinds := xent.Row().Gap(6).Wrap(xent.FlexWrapWrap).Children(
		pill("Entrance", s.frameKind == xent.NavTransitionKindEntrance, frameKindMsg(xent.NavTransitionKindEntrance)),
		pill("SlideRight", s.frameKind == xent.NavTransitionKindSlideRight, frameKindMsg(xent.NavTransitionKindSlideRight)),
		pill("SlideLeft", s.frameKind == xent.NavTransitionKindSlideLeft, frameKindMsg(xent.NavTransitionKindSlideLeft)),
		pill("SlideBottom", s.frameKind == xent.NavTransitionKindSlideBottom, frameKindMsg(xent.NavTransitionKindSlideBottom)),
		pill("DrillIn", s.frameKind == xent.NavTransitionKindDrillIn, frameKindMsg(xent.NavTransitionKindDrillIn)),
		pill("Suppress", s.frameKind == xent.NavTransitionKindSuppress, frameKindMsg(xent.NavTransitionKindSuppress)),
	)
	nav := xent.Row().Gap(8).Children(
		xent.Button("Back").OnInvoke(frameStepMsg(-1)),
		xent.Button("Next page").Style(xent.ButtonStyleAccent).OnInvoke(frameStepMsg(1)),
	)
	idx := s.framePage & 3
	dirText := "Direction: Forward"
	if s.frameBack {
		dirText = "Direction: Back"
	}
	subpage := xent.Card().Key(fmt.Sprintf("sub-%d", idx)).Gap(4).Px(16).Py(14).Children(
		xent.Text(fmt.Sprintf("Subpage %s", titles[idx])).Fontsize(16).Fontweight(xent.FontWeightSemiBold),
		xent.Text(dirText).Fontsize(12),
	)
	frame := xent.Frame().
		W(480).
		H(90).
		Transition(s.frameKind).
		IsBack(s.frameBack).
		PageKey(idx + 1).
		Child(subpage)
	return common.Example(
		"Frame NavigationTransitionInfo (all 6 WinUI transition kinds & Back direction)",
		xent.Column().Gap(10).Children(kinds, nav, frame),
	)
}

func (s *State) connectedSection() xent.Child {
	toggleLabel := "Expand detail"
	var w, h float32 = 96, 64
	if s.connDetail {
		toggleLabel = "Collapse"
		w, h = 200, 100
	}
	modes := xent.Row().Key("conn-modes").Gap(6).Children(
		pill("Gravity", s.connKind == xent.ConnectedKindGravity, connKindMsg(xent.ConnectedKindGravity)),
		pill("Direct", s.connKind == xent.ConnectedKindDirect, connKindMsg(xent.ConnectedKindDirect)),
		pill("Basic", s.connKind == xent.ConnectedKindBasic, connKindMsg(xent.ConnectedKindBasic)),
		xent.Button(toggleLabel).Style(xent.ButtonStyleAccent).OnInvoke(connToggleMsg{}),
	)
	hero := xent.Connected(
		xent.Styled(
			xent.Card().
				W(w).
				H(h).
				Px(12).
				Py(10).
				Child(xent.Text("Hero").Fontsize(13).Fontweight(xent.FontWeightSemiBold)),
			xent.Style{Bg: xent.OptU32(rgba(0x00, 0x78, 0xD4, 0xE0)), Radius: xent.OptF32(10.0)},
		),
		"motion-hero",
		s.connKind,
	)
	content := xent.Row().Key("conn-thumb").Gap(16).Py(18).Items(xent.FlexAlignCenter).Children(
		hero,
		xent.Text("Thumbnail state - select a mode and click Expand detail").Fontsize(12),
	)
	if s.connDetail {
		content = xent.Row().Key("conn-detail").Gap(24).Py(18).Items(xent.FlexAlignCenter).Children(
			xent.ConnectedCoord(
				xent.Column().W(220).Gap(4).Children(
					xent.Text("Coordinated Details").Fontsize(15).Fontweight(xent.FontWeightSemiBold),
					xent.Text("Flies along alongside the hero element").Fontsize(12),
				),
				"motion-hero",
			),
			hero,
		)
	}
	return common.Example(
		"Connected Animation (Gravity dip & shadow, Direct, Basic + coordinated elements)",
		xent.Column().Gap(10).Children(modes, content),
	)
}

func (s *State) reducedSection() xent.Child {
	status := "Active: Reduced Motion (Disabled)"
	if xent.AnimationsEnabled() {
		status = "Active: Enabled"
	}
	return common.Example(
		"Reduced Motion (UISettings.AnimationsEnabled)",
		xent.Row().Gap(8).Items(xent.FlexAlignCenter).Children(
			pill("System", s.reducedOverride < 0, reducedMsg(-1)),
			pill("Force Off", s.reducedOverride == 0, reducedMsg(0)),
			pill("Force On", s.reducedOverride == 1, reducedMsg(1)),
			common.Output(status),
		),
	)
}

func (s *State) View() xent.Child {
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"Motion",
			"Implicit property transitions, enter/exit/reorder theme transitions, Frame NavigationTransitionInfo, ConnectedAnimation, and UISettings.AnimationsEnabled.",
		),
		s.implicitSection(),
		s.enterExitSection(),
		s.frameSection(),
		s.connectedSection(),
		s.reducedSection(),
	)
}
