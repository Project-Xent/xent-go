package common

import "github.com/Project-Xent/xent-go"

type Page int

const (
	PageHome Page = iota
	PageSep
	PageCatBasic
	PageButton
	PageSplit
	PageToggleSplit
	PageCheckbox
	PageColorPicker
	PageCombo
	PageRadio
	PageRadioButtons
	PageRating
	PageSlider
	PageToggle
	PageCatCollections
	PageFlipview
	PageGridview
	PageItemsView
	PageListview
	PageListbox
	PagePullRefresh
	PageDetails
	PageTreeView
	PageCatDatetime
	PageCalendar
	PageDatePicker
	PageTimePicker
	PageLooping
	PageCatLayout
	PageExpander
	PageSettingsControls
	PageSplitView
	PagePager
	PageScrollBar
	PageCatMedia
	PageImage
	PagePersonPicture
	PageShapes
	PageMotion
	PageCatMenus
	PageCommandbar
	PageMenus
	PageDialog
	PageTeachingTip
	PageCatNavigation
	PageBreadcrumb
	PageNavigationView
	PageSegmented
	PageSelectorBar
	PageTabview
	PageCatStatus
	PageBadge
	PageInfobar
	PageProgress
	PageTooltip
	PageCatText
	PageAutosuggest
	PageNumberbox
	PageTypography
	PageTextbox
	PageCatWindowing
	PageTitleBar
	PageMaterials
	PageDragDrop
	PageSettings
)

type Entry struct {
	Page  Page
	Kind  xent.NavKind
	Icon  string
	Label string
	Blurb string
}

var Entries = []Entry{
	{Page: PageHome, Kind: xent.NavKindItem, Icon: "Home", Label: "Home", Blurb: ""},
	{Page: PageSep, Kind: xent.NavKindSeparator, Icon: "", Label: "", Blurb: ""},
	{Page: PageCatBasic, Kind: xent.NavKindItem, Icon: "CheckboxComposite", Label: "Basic input", Blurb: "Buttons, checkboxes, color picker, combos, radios, ratings, sliders, and switches."},
	{Page: PageButton, Kind: xent.NavKindChild, Icon: "", Label: "Button", Blurb: ""},
	{Page: PageSplit, Kind: xent.NavKindChild, Icon: "", Label: "SplitButton", Blurb: ""},
	{Page: PageToggleSplit, Kind: xent.NavKindChild, Icon: "", Label: "ToggleSplitButton", Blurb: ""},
	{Page: PageCheckbox, Kind: xent.NavKindChild, Icon: "", Label: "CheckBox", Blurb: ""},
	{Page: PageColorPicker, Kind: xent.NavKindChild, Icon: "", Label: "ColorPicker", Blurb: ""},
	{Page: PageCombo, Kind: xent.NavKindChild, Icon: "", Label: "ComboBox", Blurb: ""},
	{Page: PageRadio, Kind: xent.NavKindChild, Icon: "", Label: "RadioButton", Blurb: ""},
	{Page: PageRadioButtons, Kind: xent.NavKindChild, Icon: "", Label: "RadioButtons", Blurb: ""},
	{Page: PageRating, Kind: xent.NavKindChild, Icon: "", Label: "RatingControl", Blurb: ""},
	{Page: PageSlider, Kind: xent.NavKindChild, Icon: "", Label: "Slider", Blurb: ""},
	{Page: PageToggle, Kind: xent.NavKindChild, Icon: "", Label: "ToggleSwitch", Blurb: ""},
	{Page: PageCatCollections, Kind: xent.NavKindItem, Icon: "TiltDown", Label: "Collections", Blurb: "FlipView, GridView, ItemsView, ListView, ListBox, PullToRefresh, details header, and TreeView."},
	{Page: PageFlipview, Kind: xent.NavKindChild, Icon: "", Label: "FlipView", Blurb: ""},
	{Page: PageGridview, Kind: xent.NavKindChild, Icon: "", Label: "GridView", Blurb: ""},
	{Page: PageItemsView, Kind: xent.NavKindChild, Icon: "", Label: "ItemsView", Blurb: ""},
	{Page: PageListview, Kind: xent.NavKindChild, Icon: "", Label: "ListView", Blurb: ""},
	{Page: PageListbox, Kind: xent.NavKindChild, Icon: "", Label: "ListBox", Blurb: ""},
	{Page: PagePullRefresh, Kind: xent.NavKindChild, Icon: "", Label: "PullToRefresh", Blurb: ""},
	{Page: PageDetails, Kind: xent.NavKindChild, Icon: "", Label: "Details header", Blurb: ""},
	{Page: PageTreeView, Kind: xent.NavKindChild, Icon: "", Label: "TreeView", Blurb: ""},
	{Page: PageCatDatetime, Kind: xent.NavKindItem, Icon: "DateTime", Label: "Date & time", Blurb: "CalendarView, DatePicker, TimePicker, and the LoopingSelector beneath the pickers."},
	{Page: PageCalendar, Kind: xent.NavKindChild, Icon: "", Label: "CalendarView", Blurb: ""},
	{Page: PageDatePicker, Kind: xent.NavKindChild, Icon: "", Label: "DatePicker", Blurb: ""},
	{Page: PageTimePicker, Kind: xent.NavKindChild, Icon: "", Label: "TimePicker", Blurb: ""},
	{Page: PageLooping, Kind: xent.NavKindChild, Icon: "", Label: "LoopingSelector", Blurb: ""},
	{Page: PageCatLayout, Kind: xent.NavKindItem, Icon: "PreviewLink", Label: "Layout & scrolling", Blurb: "Expander, SettingsCard, SplitView, PagerControl, and ScrollBar."},
	{Page: PageExpander, Kind: xent.NavKindChild, Icon: "", Label: "Expander", Blurb: ""},
	{Page: PageSettingsControls, Kind: xent.NavKindChild, Icon: "", Label: "SettingsCard & Expander", Blurb: ""},
	{Page: PageSplitView, Kind: xent.NavKindChild, Icon: "", Label: "SplitView", Blurb: ""},
	{Page: PagePager, Kind: xent.NavKindChild, Icon: "", Label: "PagerControl", Blurb: ""},
	{Page: PageScrollBar, Kind: xent.NavKindChild, Icon: "", Label: "ScrollBar", Blurb: ""},
	{Page: PageCatMedia, Kind: xent.NavKindItem, Icon: "SlideShow", Label: "Media & motion", Blurb: "Images decoded through WIC, PersonPicture, vector shapes, Canvas, and motion."},
	{Page: PageImage, Kind: xent.NavKindChild, Icon: "", Label: "Image", Blurb: ""},
	{Page: PagePersonPicture, Kind: xent.NavKindChild, Icon: "", Label: "PersonPicture", Blurb: ""},
	{Page: PageShapes, Kind: xent.NavKindChild, Icon: "", Label: "Shapes & Canvas", Blurb: ""},
	{Page: PageMotion, Kind: xent.NavKindChild, Icon: "", Label: "Motion", Blurb: ""},
	{Page: PageCatMenus, Kind: xent.NavKindItem, Icon: "Save", Label: "Menus, dialogs & flyouts", Blurb: "CommandBar, menus and links, ContentDialog, and TeachingTip."},
	{Page: PageCommandbar, Kind: xent.NavKindChild, Icon: "", Label: "CommandBar", Blurb: ""},
	{Page: PageMenus, Kind: xent.NavKindChild, Icon: "", Label: "Menus & links", Blurb: ""},
	{Page: PageDialog, Kind: xent.NavKindChild, Icon: "", Label: "ContentDialog", Blurb: ""},
	{Page: PageTeachingTip, Kind: xent.NavKindChild, Icon: "", Label: "TeachingTip", Blurb: ""},
	{Page: PageCatNavigation, Kind: xent.NavKindItem, Icon: "GlobalNavButton", Label: "Navigation", Blurb: "BreadcrumbBar, NavigationView, Segmented, SelectorBar, and TabView."},
	{Page: PageBreadcrumb, Kind: xent.NavKindChild, Icon: "", Label: "BreadcrumbBar", Blurb: ""},
	{Page: PageNavigationView, Kind: xent.NavKindChild, Icon: "", Label: "NavigationView", Blurb: ""},
	{Page: PageSegmented, Kind: xent.NavKindChild, Icon: "", Label: "Segmented", Blurb: ""},
	{Page: PageSelectorBar, Kind: xent.NavKindChild, Icon: "", Label: "SelectorBar", Blurb: ""},
	{Page: PageTabview, Kind: xent.NavKindChild, Icon: "", Label: "TabView", Blurb: ""},
	{Page: PageCatStatus, Kind: xent.NavKindItem, Icon: "Info", Label: "Status & info", Blurb: "InfoBadge, InfoBar, progress, and tooltips."},
	{Page: PageBadge, Kind: xent.NavKindChild, Icon: "", Label: "InfoBadge", Blurb: ""},
	{Page: PageInfobar, Kind: xent.NavKindChild, Icon: "", Label: "InfoBar", Blurb: ""},
	{Page: PageProgress, Kind: xent.NavKindChild, Icon: "", Label: "Progress", Blurb: ""},
	{Page: PageTooltip, Kind: xent.NavKindChild, Icon: "", Label: "ToolTip", Blurb: ""},
	{Page: PageCatText, Kind: xent.NavKindItem, Icon: "Font", Label: "Text", Blurb: "AutoSuggestBox, NumberBox, typography, and TextBox."},
	{Page: PageAutosuggest, Kind: xent.NavKindChild, Icon: "", Label: "AutoSuggestBox", Blurb: ""},
	{Page: PageNumberbox, Kind: xent.NavKindChild, Icon: "", Label: "NumberBox", Blurb: ""},
	{Page: PageTypography, Kind: xent.NavKindChild, Icon: "", Label: "Typography", Blurb: ""},
	{Page: PageTextbox, Kind: xent.NavKindChild, Icon: "", Label: "TextBox", Blurb: ""},
	{Page: PageCatWindowing, Kind: xent.NavKindItem, Icon: "TaskView", Label: "Windowing & system", Blurb: "TitleBar, window materials, and drag and drop."},
	{Page: PageTitleBar, Kind: xent.NavKindChild, Icon: "", Label: "TitleBar", Blurb: ""},
	{Page: PageMaterials, Kind: xent.NavKindChild, Icon: "", Label: "Materials", Blurb: ""},
	{Page: PageDragDrop, Kind: xent.NavKindChild, Icon: "", Label: "Drag and drop", Blurb: ""},
	{Page: PageSettings, Kind: xent.NavKindFooter, Icon: "Settings", Label: "Settings", Blurb: ""},
}

type Alias struct {
	Page  Page
	Label string
}

var Aliases = []Alias{
	{Page: PageTextbox, Label: "PasswordBox"},
	{Page: PageProgress, Label: "ProgressBar"},
	{Page: PageProgress, Label: "ProgressRing"},
	{Page: PageFlipview, Label: "PipsPager"},
	{Page: PageMenus, Label: "HyperlinkButton"},
	{Page: PageMenus, Label: "MenuBar"},
	{Page: PageMenus, Label: "MenuFlyout"},
	{Page: PagePullRefresh, Label: "RefreshContainer"},
	{Page: PageSettingsControls, Label: "SettingsExpander"},
}
