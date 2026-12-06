package common

import (
	"strings"

	"github.com/Project-Xent/xent-go"
)

const SearchLimit = 8

func NavItems() []xent.NavItem {
	out := make([]xent.NavItem, len(Entries))
	for i, e := range Entries {
		out[i] = xent.NavItem{Kind: e.Kind, Icon: e.Icon, Label: e.Label}
	}
	return out
}

func Label(p Page) string {
	return Entries[p].Label
}

func Blurb(p Page) string {
	return Entries[p].Blurb
}

func IsCategory(p Page) bool {
	return Entries[p].Blurb != ""
}

func Header(title, text string) xent.Child {
	return xent.Column().Gap(8).Children(
		xent.Text(title).Fontsize(28).Fontweight(xent.FontWeightSemiBold),
		xent.Text(text).Fontsize(13),
	)
}

func Example(caption string, content xent.Child) xent.Child {
	return xent.Column().Gap(8).Items(xent.FlexAlignStretch).Children(
		xent.Text(caption).Fontsize(14),
		content,
	)
}

func Output(value string) xent.Child {
	return xent.Column().Gap(4).W(260).Children(
		xent.Text("Output:").Fontsize(12).Fontweight(xent.FontWeightSemiBold),
		xent.Text(value).Fontsize(14),
	)
}

func Card(kids ...xent.Child) xent.Child {
	return xent.Card().Children(kids...)
}

func Demo(controls []xent.Child, out string) xent.Child {
	return demoWith(controls, Output(out))
}

func Plain(controls ...xent.Child) xent.Child {
	return demoWith(controls, nil)
}

func demoWith(controls []xent.Child, out xent.Child) xent.Child {
	items := xent.Row().Gap(16).Items(xent.FlexAlignCenter).Wrap(xent.FlexWrapWrap).Extend(controls)
	return xent.Card().Items(xent.FlexAlignStretch).Fill(true).Child(
		xent.Row().Gap(16).Items(xent.FlexAlignCenter).Justify(xent.FlexJustifySpaceBetween).Fill(true).Wrap(xent.FlexWrapWrap).Children(items, out),
	)
}

func Category(p Page) xent.Child {
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		Header(Label(p), Blurb(p)),
		xent.Text("Expand this group in the navigation pane to pick a control.").Fontsize(13),
	)
}

func asciiAlnumLower(c byte) byte {
	if c >= 'a' && c <= 'z' || c >= '0' && c <= '9' {
		return c
	}
	if c >= 'A' && c <= 'Z' {
		return c + ('a' - 'A')
	}
	return 0
}

func searchKey(text string) string {
	buf := make([]byte, 0, len(text))
	for i := 0; i < len(text); i++ {
		if c := asciiAlnumLower(text[i]); c != 0 {
			buf = append(buf, c)
		}
	}
	return string(buf)
}

func rankOf(query, text string) int {
	k := searchKey(text)
	idx := strings.Index(k, query)
	if idx < 0 {
		return 0
	}
	if idx == 0 && k == query {
		return 3
	}
	if idx == 0 {
		return 2
	}
	return 1
}

func rankPage(query string, p Page) int {
	best := rankOf(query, Label(p))
	for _, a := range Aliases {
		if a.Page != p {
			continue
		}
		if r := rankOf(query, a.Label); r > best {
			best = r
		}
	}
	return best
}

func appendTier(out []string, query string, want int) []string {
	for _, e := range Entries {
		if len(out) == SearchLimit {
			return out
		}
		if e.Label != "" && rankPage(query, e.Page) == want {
			out = append(out, e.Label)
		}
	}
	return out
}

func Search(query string) []string {
	k := searchKey(query)
	if k == "" {
		return nil
	}
	var out []string
	for want := 3; want >= 1; want-- {
		out = appendTier(out, k, want)
	}
	return out
}

func Find(query string) (Page, bool) {
	k := searchKey(query)
	if k == "" {
		return 0, false
	}
	var found Page
	has := false
	for _, e := range Entries {
		if e.Label == "" {
			continue
		}
		r := rankPage(k, e.Page)
		if r == 3 {
			return e.Page, true
		}
		if r > 0 && has {
			return 0, false
		}
		if r > 0 {
			found, has = e.Page, true
		}
	}
	return found, has
}
