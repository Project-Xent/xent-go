//go:build !hot

package xent

type Runner struct {
	run func() int
}

func Hot[A App](win Window, pkgDir string, init func() A) *Runner {
	_ = pkgDir
	return &Runner{
		run: func() int {
			return Run(win, init())
		},
	}
}

func (r *Runner) Run() int {
	return r.run()
}
