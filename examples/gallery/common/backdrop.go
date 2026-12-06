package common

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Project-Xent/xent-go"
)

const BackdropDefault = 1

func backdropPath() string {
	dir := os.Getenv("LOCALAPPDATA")
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "fluxent-gallery.ini")
}

func BackdropLoad() int {
	p := backdropPath()
	if p == "" {
		return BackdropDefault
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		return BackdropDefault
	}
	digits, ok := strings.CutPrefix(string(raw), "backdrop=")
	if !ok {
		return BackdropDefault
	}
	v, err := strconv.Atoi(strings.TrimSpace(digits))
	if err != nil || v < 0 || v > 3 {
		return BackdropDefault
	}
	return v
}

func BackdropFromIndex(index int) xent.Backdrop {
	switch index {
	case 0:
		return xent.BackdropNone
	case 2:
		return xent.BackdropMicaAlt
	case 3:
		return xent.BackdropAcrylic
	default:
		return xent.BackdropMica
	}
}

func BackdropApply(index int) {
	xent.SetBackdrop(BackdropFromIndex(index))
	if p := backdropPath(); p != "" {
		_ = os.WriteFile(p, []byte(fmt.Sprintf("backdrop=%d\n", index)), 0o644)
	}
}
