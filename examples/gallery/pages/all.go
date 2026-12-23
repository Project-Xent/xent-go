package pages

import (
	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/autosuggest"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/badge"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/breadcrumb"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/button"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/calendar"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/checkbox"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/color_picker"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/combo"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/commandbar"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/date_picker"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/details"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/dialog"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/drag_drop"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/expander"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/flipview"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/gridview"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/image"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/infobar"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/items_view"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/listbox"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/listview"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/looping"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/materials"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/menus"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/motion"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/navigation_view"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/numberbox"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/pager"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/person_picture"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/progress"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/pull_refresh"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/radio"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/radio_buttons"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/rating"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/scroll_bar"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/segmented"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/selector_bar"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/settings_controls"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/shapes"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/slider"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/split"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/split_view"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/tabview"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/teaching_tip"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/textbox"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/time_picker"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/title_bar"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/toggle"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/toggle_split"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/tooltip"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/tree_view"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/typography"
)

type Registry struct {
	Materials *materials.State
	apps      map[common.Page]xent.Model
}

func New(savedBackdrop int) *Registry {
	mats := materials.New()
	mats.Current = savedBackdrop
	return &Registry{
		Materials: mats,
		apps: map[common.Page]xent.Model{
			common.PageButton:           button.New(),
			common.PageSplit:            split.New(),
			common.PageToggleSplit:      toggle_split.New(),
			common.PageCheckbox:         checkbox.New(),
			common.PageColorPicker:      color_picker.New(),
			common.PageCombo:            combo.New(),
			common.PageRadio:            radio.New(),
			common.PageRadioButtons:     radio_buttons.New(),
			common.PageRating:           rating.New(),
			common.PageSlider:           slider.New(),
			common.PageToggle:           toggle.New(),
			common.PageFlipview:         flipview.New(),
			common.PageGridview:         gridview.New(),
			common.PageItemsView:        items_view.New(),
			common.PageListview:         listview.New(),
			common.PageListbox:          listbox.New(),
			common.PagePullRefresh:      pull_refresh.New(),
			common.PageDetails:          details.New(),
			common.PageTreeView:         tree_view.New(),
			common.PageCalendar:         calendar.New(),
			common.PageDatePicker:       date_picker.New(),
			common.PageTimePicker:       time_picker.New(),
			common.PageLooping:          looping.New(),
			common.PageExpander:         expander.New(),
			common.PageSplitView:        split_view.New(),
			common.PagePager:            pager.New(),
			common.PageScrollBar:        scroll_bar.New(),
			common.PageImage:            image.New(),
			common.PagePersonPicture:    person_picture.New(),
			common.PageShapes:           shapes.New(),
			common.PageMotion:           motion.New(),
			common.PageCommandbar:       commandbar.New(),
			common.PageMenus:            menus.New(),
			common.PageDialog:           dialog.New(),
			common.PageTeachingTip:      teaching_tip.New(),
			common.PageBreadcrumb:       breadcrumb.New(),
			common.PageNavigationView:   navigation_view.New(),
			common.PageSegmented:        segmented.New(),
			common.PageSelectorBar:      selector_bar.New(),
			common.PageSettingsControls: settings_controls.New(),
			common.PageTabview:          tabview.New(),
			common.PageBadge:            badge.New(),
			common.PageInfobar:          infobar.New(),
			common.PageProgress:         progress.New(),
			common.PageTooltip:          tooltip.New(),
			common.PageAutosuggest:      autosuggest.New(),
			common.PageNumberbox:        numberbox.New(),
			common.PageTypography:       typography.New(),
			common.PageTextbox:          textbox.New(),
			common.PageTitleBar:         title_bar.New(),
			common.PageMaterials:        mats,
			common.PageDragDrop:         drag_drop.New(),
		},
	}
}

func (r *Registry) Get(page common.Page) xent.Model {
	return r.apps[page]
}
