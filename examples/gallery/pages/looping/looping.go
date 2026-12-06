package looping

import (
	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

var months = []string{
	"January", "February", "March", "April", "May", "June",
	"July", "August", "September", "October", "November", "December",
}

var speeds = []string{"Slowest", "Slow", "Normal", "Fast", "Fastest"}

type selectMsg int

type State struct {
	sel int
}

func New() *State {
	return &State{sel: 3}
}

func (s *State) Update(msg xent.Msg) {
	if m, ok := msg.(selectMsg); ok {
		s.sel = int(m)
	}
}

func modIndex(i, n int) int {
	idx := i % n
	if idx < 0 {
		idx += n
	}
	return idx
}

func (s *State) View() xent.Child {
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"LoopingSelector",
			"A LoopingSelector is the wheel the date and time pickers spin. It snaps to whole items, so whichever item comes to rest in the middle is the selection.",
		),
		common.Example(
			"A looping wheel. Spinning past either end carries on from the other.",
			common.Demo(
				[]xent.Child{
					xent.Looping().W(140).H(200).Items(months).Sel(s.sel).Wrap(true).OnSelect(func(i int) xent.Msg { return selectMsg(i) }),
				},
				months[modIndex(s.sel, len(months))],
			),
		),
		common.Example(
			"Without looping the wheel stops at the first and last item.",
			common.Plain(xent.Looping().W(140).H(200).Items(speeds).Sel(2)),
		),
		common.Example(
			"A disabled LoopingSelector.",
			common.Plain(xent.Looping().W(140).H(200).Items(months).Sel(0).Wrap(true).Enabled(false)),
		),
	)
}
