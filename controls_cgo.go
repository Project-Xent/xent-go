package xent

/* #include "shim.h" */
import "C"

const (
	cXENT_DIRECTION_INHERIT              uint32 = uint32(C.XENT_DIRECTION_INHERIT)
	cXENT_DIRECTION_LTR                  uint32 = uint32(C.XENT_DIRECTION_LTR)
	cXENT_DIRECTION_RTL                  uint32 = uint32(C.XENT_DIRECTION_RTL)
	cXENT_FLEX_ALIGN_AUTO                uint32 = uint32(C.XENT_FLEX_ALIGN_AUTO)
	cXENT_FLEX_ALIGN_BASELINE            uint32 = uint32(C.XENT_FLEX_ALIGN_BASELINE)
	cXENT_FLEX_ALIGN_CENTER              uint32 = uint32(C.XENT_FLEX_ALIGN_CENTER)
	cXENT_FLEX_ALIGN_END                 uint32 = uint32(C.XENT_FLEX_ALIGN_END)
	cXENT_FLEX_ALIGN_START               uint32 = uint32(C.XENT_FLEX_ALIGN_START)
	cXENT_FLEX_ALIGN_STRETCH             uint32 = uint32(C.XENT_FLEX_ALIGN_STRETCH)
	cXENT_FLEX_JUSTIFY_CENTER            uint32 = uint32(C.XENT_FLEX_JUSTIFY_CENTER)
	cXENT_FLEX_JUSTIFY_END               uint32 = uint32(C.XENT_FLEX_JUSTIFY_END)
	cXENT_FLEX_JUSTIFY_SPACE_AROUND      uint32 = uint32(C.XENT_FLEX_JUSTIFY_SPACE_AROUND)
	cXENT_FLEX_JUSTIFY_SPACE_BETWEEN     uint32 = uint32(C.XENT_FLEX_JUSTIFY_SPACE_BETWEEN)
	cXENT_FLEX_JUSTIFY_SPACE_EVENLY      uint32 = uint32(C.XENT_FLEX_JUSTIFY_SPACE_EVENLY)
	cXENT_FLEX_JUSTIFY_START             uint32 = uint32(C.XENT_FLEX_JUSTIFY_START)
	cXENT_FLEX_NO_WRAP                   uint32 = uint32(C.XENT_FLEX_NO_WRAP)
	cXENT_FLEX_WRAP                      uint32 = uint32(C.XENT_FLEX_WRAP)
	cXTK_ACCESS_VIEW_CONTENT             uint32 = uint32(C.XTK_ACCESS_VIEW_CONTENT)
	cXTK_ACCESS_VIEW_CONTROL             uint32 = uint32(C.XTK_ACCESS_VIEW_CONTROL)
	cXTK_ACCESS_VIEW_RAW                 uint32 = uint32(C.XTK_ACCESS_VIEW_RAW)
	cXTK_APPBAR_COMPACT                  uint32 = uint32(C.XTK_APPBAR_COMPACT)
	cXTK_APPBAR_HIDDEN                   uint32 = uint32(C.XTK_APPBAR_HIDDEN)
	cXTK_APPBAR_MINIMAL                  uint32 = uint32(C.XTK_APPBAR_MINIMAL)
	cXTK_BADGE_DOT                       uint32 = uint32(C.XTK_BADGE_DOT)
	cXTK_BADGE_ICON                      uint32 = uint32(C.XTK_BADGE_ICON)
	cXTK_BADGE_NUMBER                    uint32 = uint32(C.XTK_BADGE_NUMBER)
	cXTK_BUTTON_ACCENT                   uint32 = uint32(C.XTK_BUTTON_ACCENT)
	cXTK_BUTTON_STANDARD                 uint32 = uint32(C.XTK_BUTTON_STANDARD)
	cXTK_BUTTON_SUBTLE                   uint32 = uint32(C.XTK_BUTTON_SUBTLE)
	cXTK_BUTTON_TEXT                     uint32 = uint32(C.XTK_BUTTON_TEXT)
	cXTK_CALENDAR_MULTIPLE               uint32 = uint32(C.XTK_CALENDAR_MULTIPLE)
	cXTK_CALENDAR_NONE                   uint32 = uint32(C.XTK_CALENDAR_NONE)
	cXTK_CALENDAR_SINGLE                 uint32 = uint32(C.XTK_CALENDAR_SINGLE)
	cXTK_CLOCK_12H                       uint32 = uint32(C.XTK_CLOCK_12H)
	cXTK_CLOCK_24H                       uint32 = uint32(C.XTK_CLOCK_24H)
	cXTK_CLOCK_SYSTEM                    uint32 = uint32(C.XTK_CLOCK_SYSTEM)
	cXTK_CONNECTED_BASIC                 uint32 = uint32(C.XTK_CONNECTED_BASIC)
	cXTK_CONNECTED_DIRECT                uint32 = uint32(C.XTK_CONNECTED_DIRECT)
	cXTK_CONNECTED_GRAVITY               uint32 = uint32(C.XTK_CONNECTED_GRAVITY)
	cXTK_CTRL_APPBARBUTTON               uint32 = uint32(C.XTK_CTRL_APPBARBUTTON)
	cXTK_CTRL_APPBARSEP                  uint32 = uint32(C.XTK_CTRL_APPBARSEP)
	cXTK_CTRL_APPBARTOGGLE               uint32 = uint32(C.XTK_CTRL_APPBARTOGGLE)
	cXTK_CTRL_AVATAR                     uint32 = uint32(C.XTK_CTRL_AVATAR)
	cXTK_CTRL_BADGE                      uint32 = uint32(C.XTK_CTRL_BADGE)
	cXTK_CTRL_BREADCRUMB                 uint32 = uint32(C.XTK_CTRL_BREADCRUMB)
	cXTK_CTRL_BUTTON                     uint32 = uint32(C.XTK_CTRL_BUTTON)
	cXTK_CTRL_CALENDAR                   uint32 = uint32(C.XTK_CTRL_CALENDAR)
	cXTK_CTRL_CANVAS                     uint32 = uint32(C.XTK_CTRL_CANVAS)
	cXTK_CTRL_CARD                       uint32 = uint32(C.XTK_CTRL_CARD)
	cXTK_CTRL_CHECKBOX                   uint32 = uint32(C.XTK_CTRL_CHECKBOX)
	cXTK_CTRL_COLHEADER                  uint32 = uint32(C.XTK_CTRL_COLHEADER)
	cXTK_CTRL_COLITEM                    uint32 = uint32(C.XTK_CTRL_COLITEM)
	cXTK_CTRL_COLORPICKER                uint32 = uint32(C.XTK_CTRL_COLORPICKER)
	cXTK_CTRL_COMBO                      uint32 = uint32(C.XTK_CTRL_COMBO)
	cXTK_CTRL_COMMANDBAR                 uint32 = uint32(C.XTK_CTRL_COMMANDBAR)
	cXTK_CTRL_CONTAINER                  uint32 = uint32(C.XTK_CTRL_CONTAINER)
	cXTK_CTRL_CRUMB                      uint32 = uint32(C.XTK_CTRL_CRUMB)
	cXTK_CTRL_DATEPICKER                 uint32 = uint32(C.XTK_CTRL_DATEPICKER)
	cXTK_CTRL_DIALOG                     uint32 = uint32(C.XTK_CTRL_DIALOG)
	cXTK_CTRL_DIALOGBODY                 uint32 = uint32(C.XTK_CTRL_DIALOGBODY)
	cXTK_CTRL_DIVIDER                    uint32 = uint32(C.XTK_CTRL_DIVIDER)
	cXTK_CTRL_DROPDOWN                   uint32 = uint32(C.XTK_CTRL_DROPDOWN)
	cXTK_CTRL_EXPANDER                   uint32 = uint32(C.XTK_CTRL_EXPANDER)
	cXTK_CTRL_EXPBODY                    uint32 = uint32(C.XTK_CTRL_EXPBODY)
	cXTK_CTRL_EXPHEAD                    uint32 = uint32(C.XTK_CTRL_EXPHEAD)
	cXTK_CTRL_FLIP                       uint32 = uint32(C.XTK_CTRL_FLIP)
	cXTK_CTRL_FLYOUT                     uint32 = uint32(C.XTK_CTRL_FLYOUT)
	cXTK_CTRL_FONTICON                   uint32 = uint32(C.XTK_CTRL_FONTICON)
	cXTK_CTRL_FRAME                      uint32 = uint32(C.XTK_CTRL_FRAME)
	cXTK_CTRL_GRIDVIEW                   uint32 = uint32(C.XTK_CTRL_GRIDVIEW)
	cXTK_CTRL_GROUPHEADER                uint32 = uint32(C.XTK_CTRL_GROUPHEADER)
	cXTK_CTRL_IMAGE                      uint32 = uint32(C.XTK_CTRL_IMAGE)
	cXTK_CTRL_INFOBAR                    uint32 = uint32(C.XTK_CTRL_INFOBAR)
	cXTK_CTRL_ITEMSVIEW                  uint32 = uint32(C.XTK_CTRL_ITEMSVIEW)
	cXTK_CTRL_LINK                       uint32 = uint32(C.XTK_CTRL_LINK)
	cXTK_CTRL_LIST                       uint32 = uint32(C.XTK_CTRL_LIST)
	cXTK_CTRL_LISTBOX                    uint32 = uint32(C.XTK_CTRL_LISTBOX)
	cXTK_CTRL_LISTITEM                   uint32 = uint32(C.XTK_CTRL_LISTITEM)
	cXTK_CTRL_LOOPING                    uint32 = uint32(C.XTK_CTRL_LOOPING)
	cXTK_CTRL_MENUBAR                    uint32 = uint32(C.XTK_CTRL_MENUBAR)
	cXTK_CTRL_MENUFLY                    uint32 = uint32(C.XTK_CTRL_MENUFLY)
	cXTK_CTRL_MENUITEM                   uint32 = uint32(C.XTK_CTRL_MENUITEM)
	cXTK_CTRL_NAV                        uint32 = uint32(C.XTK_CTRL_NAV)
	cXTK_CTRL_NAVITEM                    uint32 = uint32(C.XTK_CTRL_NAVITEM)
	cXTK_CTRL_NAVSLOT                    uint32 = uint32(C.XTK_CTRL_NAVSLOT)
	cXTK_CTRL_NUMBER                     uint32 = uint32(C.XTK_CTRL_NUMBER)
	cXTK_CTRL_PAGER                      uint32 = uint32(C.XTK_CTRL_PAGER)
	cXTK_CTRL_PASSWORD                   uint32 = uint32(C.XTK_CTRL_PASSWORD)
	cXTK_CTRL_PIPS                       uint32 = uint32(C.XTK_CTRL_PIPS)
	cXTK_CTRL_PROGRESS                   uint32 = uint32(C.XTK_CTRL_PROGRESS)
	cXTK_CTRL_PROGRESSRING               uint32 = uint32(C.XTK_CTRL_PROGRESSRING)
	cXTK_CTRL_RADIO                      uint32 = uint32(C.XTK_CTRL_RADIO)
	cXTK_CTRL_RADIOGROUP                 uint32 = uint32(C.XTK_CTRL_RADIOGROUP)
	cXTK_CTRL_RATING                     uint32 = uint32(C.XTK_CTRL_RATING)
	cXTK_CTRL_REFRESH                    uint32 = uint32(C.XTK_CTRL_REFRESH)
	cXTK_CTRL_REPEAT                     uint32 = uint32(C.XTK_CTRL_REPEAT)
	cXTK_CTRL_REPEATER                   uint32 = uint32(C.XTK_CTRL_REPEATER)
	cXTK_CTRL_SCROLL                     uint32 = uint32(C.XTK_CTRL_SCROLL)
	cXTK_CTRL_SCROLLBAR                  uint32 = uint32(C.XTK_CTRL_SCROLLBAR)
	cXTK_CTRL_SELECTOR                   uint32 = uint32(C.XTK_CTRL_SELECTOR)
	cXTK_CTRL_SELECTORITEM               uint32 = uint32(C.XTK_CTRL_SELECTORITEM)
	cXTK_CTRL_SLIDER                     uint32 = uint32(C.XTK_CTRL_SLIDER)
	cXTK_CTRL_SPLIT                      uint32 = uint32(C.XTK_CTRL_SPLIT)
	cXTK_CTRL_SPLITBODY                  uint32 = uint32(C.XTK_CTRL_SPLITBODY)
	cXTK_CTRL_SPLITPANE                  uint32 = uint32(C.XTK_CTRL_SPLITPANE)
	cXTK_CTRL_SPLITVIEW                  uint32 = uint32(C.XTK_CTRL_SPLITVIEW)
	cXTK_CTRL_SUGGEST                    uint32 = uint32(C.XTK_CTRL_SUGGEST)
	cXTK_CTRL_SWITCH                     uint32 = uint32(C.XTK_CTRL_SWITCH)
	cXTK_CTRL_TAB                        uint32 = uint32(C.XTK_CTRL_TAB)
	cXTK_CTRL_TABITEM                    uint32 = uint32(C.XTK_CTRL_TABITEM)
	cXTK_CTRL_TABS                       uint32 = uint32(C.XTK_CTRL_TABS)
	cXTK_CTRL_TEACHTIP                   uint32 = uint32(C.XTK_CTRL_TEACHTIP)
	cXTK_CTRL_TEXT                       uint32 = uint32(C.XTK_CTRL_TEXT)
	cXTK_CTRL_TEXTBOX                    uint32 = uint32(C.XTK_CTRL_TEXTBOX)
	cXTK_CTRL_TIMEPICKER                 uint32 = uint32(C.XTK_CTRL_TIMEPICKER)
	cXTK_CTRL_TITLEBAR                   uint32 = uint32(C.XTK_CTRL_TITLEBAR)
	cXTK_CTRL_TOGGLE                     uint32 = uint32(C.XTK_CTRL_TOGGLE)
	cXTK_CTRL_TOGGLESPLIT                uint32 = uint32(C.XTK_CTRL_TOGGLESPLIT)
	cXTK_CTRL_TOOLTIP                    uint32 = uint32(C.XTK_CTRL_TOOLTIP)
	cXTK_CTRL_TREE                       uint32 = uint32(C.XTK_CTRL_TREE)
	cXTK_CTRL_TREEITEM                   uint32 = uint32(C.XTK_CTRL_TREEITEM)
	cXTK_DIALOG_BUTTON_CLOSE             uint32 = uint32(C.XTK_DIALOG_BUTTON_CLOSE)
	cXTK_DIALOG_BUTTON_NONE              uint32 = uint32(C.XTK_DIALOG_BUTTON_NONE)
	cXTK_DIALOG_BUTTON_PRIMARY           uint32 = uint32(C.XTK_DIALOG_BUTTON_PRIMARY)
	cXTK_DIALOG_BUTTON_SECONDARY         uint32 = uint32(C.XTK_DIALOG_BUTTON_SECONDARY)
	cXTK_DROP_COPY                       uint32 = uint32(C.XTK_DROP_COPY)
	cXTK_DROP_LINK                       uint32 = uint32(C.XTK_DROP_LINK)
	cXTK_DROP_MOVE                       uint32 = uint32(C.XTK_DROP_MOVE)
	cXTK_DROP_NONE                       uint32 = uint32(C.XTK_DROP_NONE)
	cXTK_ELEMENT_LABEL_COLLAPSED         uint32 = uint32(C.XTK_ELEMENT_LABEL_COLLAPSED)
	cXTK_ELEMENT_LABEL_DEFAULT           uint32 = uint32(C.XTK_ELEMENT_LABEL_DEFAULT)
	cXTK_EVENT_BACK_REQUESTED            uint32 = uint32(C.XTK_EVENT_BACK_REQUESTED)
	cXTK_EVENT_CHANGE_BOOL               uint32 = uint32(C.XTK_EVENT_CHANGE_BOOL)
	cXTK_EVENT_CHANGE_F32                uint32 = uint32(C.XTK_EVENT_CHANGE_F32)
	cXTK_EVENT_CHANGE_F64                uint32 = uint32(C.XTK_EVENT_CHANGE_F64)
	cXTK_EVENT_CHANGE_I32                uint32 = uint32(C.XTK_EVENT_CHANGE_I32)
	cXTK_EVENT_CHANGE_RANGE              uint32 = uint32(C.XTK_EVENT_CHANGE_RANGE)
	cXTK_EVENT_CHANGE_STRING             uint32 = uint32(C.XTK_EVENT_CHANGE_STRING)
	cXTK_EVENT_CLOSE                     uint32 = uint32(C.XTK_EVENT_CLOSE)
	cXTK_EVENT_DATE_SELECT               uint32 = uint32(C.XTK_EVENT_DATE_SELECT)
	cXTK_EVENT_DRAG_COMPLETED            uint32 = uint32(C.XTK_EVENT_DRAG_COMPLETED)
	cXTK_EVENT_DRAG_HOVER                uint32 = uint32(C.XTK_EVENT_DRAG_HOVER)
	cXTK_EVENT_DROP_FILES                uint32 = uint32(C.XTK_EVENT_DROP_FILES)
	cXTK_EVENT_DROP_TEXT                 uint32 = uint32(C.XTK_EVENT_DROP_TEXT)
	cXTK_EVENT_FIT                       uint32 = uint32(C.XTK_EVENT_FIT)
	cXTK_EVENT_IMAGE_FAILED              uint32 = uint32(C.XTK_EVENT_IMAGE_FAILED)
	cXTK_EVENT_IMAGE_OPENED              uint32 = uint32(C.XTK_EVENT_IMAGE_OPENED)
	cXTK_EVENT_INVOKE                    uint32 = uint32(C.XTK_EVENT_INVOKE)
	cXTK_EVENT_KEY_DOWN                  uint32 = uint32(C.XTK_EVENT_KEY_DOWN)
	cXTK_EVENT_KEY_UP                    uint32 = uint32(C.XTK_EVENT_KEY_UP)
	cXTK_EVENT_MOVE                      uint32 = uint32(C.XTK_EVENT_MOVE)
	cXTK_EVENT_OPEN                      uint32 = uint32(C.XTK_EVENT_OPEN)
	cXTK_EVENT_QUERY                     uint32 = uint32(C.XTK_EVENT_QUERY)
	cXTK_EVENT_RATING_CHANGED            uint32 = uint32(C.XTK_EVENT_RATING_CHANGED)
	cXTK_EVENT_REFRESH                   uint32 = uint32(C.XTK_EVENT_REFRESH)
	cXTK_EVENT_REORDER                   uint32 = uint32(C.XTK_EVENT_REORDER)
	cXTK_EVENT_RESIZE                    uint32 = uint32(C.XTK_EVENT_RESIZE)
	cXTK_EVENT_SCROLL                    uint32 = uint32(C.XTK_EVENT_SCROLL)
	cXTK_EVENT_SELECT                    uint32 = uint32(C.XTK_EVENT_SELECT)
	cXTK_EVENT_SUBMIT_STRING             uint32 = uint32(C.XTK_EVENT_SUBMIT_STRING)
	cXTK_EVENT_TOGGLE                    uint32 = uint32(C.XTK_EVENT_TOGGLE)
	cXTK_EVENT_TREE_EXPAND               uint32 = uint32(C.XTK_EVENT_TREE_EXPAND)
	cXTK_EVENT_TREE_SELECT               uint32 = uint32(C.XTK_EVENT_TREE_SELECT)
	cXTK_EVENT_VALUE_CHANGED             uint32 = uint32(C.XTK_EVENT_VALUE_CHANGED)
	cXTK_FONT_BLACK                      uint32 = uint32(C.XTK_FONT_BLACK)
	cXTK_FONT_BOLD                       uint32 = uint32(C.XTK_FONT_BOLD)
	cXTK_FONT_EXTRA_BOLD                 uint32 = uint32(C.XTK_FONT_EXTRA_BOLD)
	cXTK_FONT_EXTRA_LIGHT                uint32 = uint32(C.XTK_FONT_EXTRA_LIGHT)
	cXTK_FONT_INHERIT                    uint32 = uint32(C.XTK_FONT_INHERIT)
	cXTK_FONT_LIGHT                      uint32 = uint32(C.XTK_FONT_LIGHT)
	cXTK_FONT_MEDIUM                     uint32 = uint32(C.XTK_FONT_MEDIUM)
	cXTK_FONT_REGULAR                    uint32 = uint32(C.XTK_FONT_REGULAR)
	cXTK_FONT_SEMI_BOLD                  uint32 = uint32(C.XTK_FONT_SEMI_BOLD)
	cXTK_FONT_THIN                       uint32 = uint32(C.XTK_FONT_THIN)
	cXTK_HEADING_LEVEL1                  uint32 = uint32(C.XTK_HEADING_LEVEL1)
	cXTK_HEADING_LEVEL2                  uint32 = uint32(C.XTK_HEADING_LEVEL2)
	cXTK_HEADING_LEVEL3                  uint32 = uint32(C.XTK_HEADING_LEVEL3)
	cXTK_HEADING_LEVEL4                  uint32 = uint32(C.XTK_HEADING_LEVEL4)
	cXTK_HEADING_LEVEL5                  uint32 = uint32(C.XTK_HEADING_LEVEL5)
	cXTK_HEADING_LEVEL6                  uint32 = uint32(C.XTK_HEADING_LEVEL6)
	cXTK_HEADING_LEVEL7                  uint32 = uint32(C.XTK_HEADING_LEVEL7)
	cXTK_HEADING_LEVEL8                  uint32 = uint32(C.XTK_HEADING_LEVEL8)
	cXTK_HEADING_LEVEL9                  uint32 = uint32(C.XTK_HEADING_LEVEL9)
	cXTK_HEADING_NONE                    uint32 = uint32(C.XTK_HEADING_NONE)
	cXTK_IMAGE_FILL                      uint32 = uint32(C.XTK_IMAGE_FILL)
	cXTK_IMAGE_NONE                      uint32 = uint32(C.XTK_IMAGE_NONE)
	cXTK_IMAGE_UNIFORM                   uint32 = uint32(C.XTK_IMAGE_UNIFORM)
	cXTK_IMAGE_UNIFORM_TO_FILL           uint32 = uint32(C.XTK_IMAGE_UNIFORM_TO_FILL)
	cXTK_INFOBAR_ERROR                   uint32 = uint32(C.XTK_INFOBAR_ERROR)
	cXTK_INFOBAR_INFORMATIONAL           uint32 = uint32(C.XTK_INFOBAR_INFORMATIONAL)
	cXTK_INFOBAR_SUCCESS                 uint32 = uint32(C.XTK_INFOBAR_SUCCESS)
	cXTK_INFOBAR_WARNING                 uint32 = uint32(C.XTK_INFOBAR_WARNING)
	cXTK_KEY_CODE_A                      uint32 = uint32(C.XTK_KEY_CODE_A)
	cXTK_KEY_CODE_ADD                    uint32 = uint32(C.XTK_KEY_CODE_ADD)
	cXTK_KEY_CODE_ALT                    uint32 = uint32(C.XTK_KEY_CODE_ALT)
	cXTK_KEY_CODE_B                      uint32 = uint32(C.XTK_KEY_CODE_B)
	cXTK_KEY_CODE_BACKSLASH              uint32 = uint32(C.XTK_KEY_CODE_BACKSLASH)
	cXTK_KEY_CODE_BACKSPACE              uint32 = uint32(C.XTK_KEY_CODE_BACKSPACE)
	cXTK_KEY_CODE_BRACKET_LEFT           uint32 = uint32(C.XTK_KEY_CODE_BRACKET_LEFT)
	cXTK_KEY_CODE_BRACKET_RIGHT          uint32 = uint32(C.XTK_KEY_CODE_BRACKET_RIGHT)
	cXTK_KEY_CODE_C                      uint32 = uint32(C.XTK_KEY_CODE_C)
	cXTK_KEY_CODE_CAPS_LOCK              uint32 = uint32(C.XTK_KEY_CODE_CAPS_LOCK)
	cXTK_KEY_CODE_COMMA                  uint32 = uint32(C.XTK_KEY_CODE_COMMA)
	cXTK_KEY_CODE_CONTROL                uint32 = uint32(C.XTK_KEY_CODE_CONTROL)
	cXTK_KEY_CODE_D                      uint32 = uint32(C.XTK_KEY_CODE_D)
	cXTK_KEY_CODE_D0                     uint32 = uint32(C.XTK_KEY_CODE_D0)
	cXTK_KEY_CODE_D1                     uint32 = uint32(C.XTK_KEY_CODE_D1)
	cXTK_KEY_CODE_D2                     uint32 = uint32(C.XTK_KEY_CODE_D2)
	cXTK_KEY_CODE_D3                     uint32 = uint32(C.XTK_KEY_CODE_D3)
	cXTK_KEY_CODE_D4                     uint32 = uint32(C.XTK_KEY_CODE_D4)
	cXTK_KEY_CODE_D5                     uint32 = uint32(C.XTK_KEY_CODE_D5)
	cXTK_KEY_CODE_D6                     uint32 = uint32(C.XTK_KEY_CODE_D6)
	cXTK_KEY_CODE_D7                     uint32 = uint32(C.XTK_KEY_CODE_D7)
	cXTK_KEY_CODE_D8                     uint32 = uint32(C.XTK_KEY_CODE_D8)
	cXTK_KEY_CODE_D9                     uint32 = uint32(C.XTK_KEY_CODE_D9)
	cXTK_KEY_CODE_DECIMAL                uint32 = uint32(C.XTK_KEY_CODE_DECIMAL)
	cXTK_KEY_CODE_DELETE                 uint32 = uint32(C.XTK_KEY_CODE_DELETE)
	cXTK_KEY_CODE_DIVIDE                 uint32 = uint32(C.XTK_KEY_CODE_DIVIDE)
	cXTK_KEY_CODE_DOWN                   uint32 = uint32(C.XTK_KEY_CODE_DOWN)
	cXTK_KEY_CODE_E                      uint32 = uint32(C.XTK_KEY_CODE_E)
	cXTK_KEY_CODE_END                    uint32 = uint32(C.XTK_KEY_CODE_END)
	cXTK_KEY_CODE_ENTER                  uint32 = uint32(C.XTK_KEY_CODE_ENTER)
	cXTK_KEY_CODE_EQUAL                  uint32 = uint32(C.XTK_KEY_CODE_EQUAL)
	cXTK_KEY_CODE_ESCAPE                 uint32 = uint32(C.XTK_KEY_CODE_ESCAPE)
	cXTK_KEY_CODE_F                      uint32 = uint32(C.XTK_KEY_CODE_F)
	cXTK_KEY_CODE_F1                     uint32 = uint32(C.XTK_KEY_CODE_F1)
	cXTK_KEY_CODE_F10                    uint32 = uint32(C.XTK_KEY_CODE_F10)
	cXTK_KEY_CODE_F11                    uint32 = uint32(C.XTK_KEY_CODE_F11)
	cXTK_KEY_CODE_F12                    uint32 = uint32(C.XTK_KEY_CODE_F12)
	cXTK_KEY_CODE_F2                     uint32 = uint32(C.XTK_KEY_CODE_F2)
	cXTK_KEY_CODE_F3                     uint32 = uint32(C.XTK_KEY_CODE_F3)
	cXTK_KEY_CODE_F4                     uint32 = uint32(C.XTK_KEY_CODE_F4)
	cXTK_KEY_CODE_F5                     uint32 = uint32(C.XTK_KEY_CODE_F5)
	cXTK_KEY_CODE_F6                     uint32 = uint32(C.XTK_KEY_CODE_F6)
	cXTK_KEY_CODE_F7                     uint32 = uint32(C.XTK_KEY_CODE_F7)
	cXTK_KEY_CODE_F8                     uint32 = uint32(C.XTK_KEY_CODE_F8)
	cXTK_KEY_CODE_F9                     uint32 = uint32(C.XTK_KEY_CODE_F9)
	cXTK_KEY_CODE_G                      uint32 = uint32(C.XTK_KEY_CODE_G)
	cXTK_KEY_CODE_GRAVE                  uint32 = uint32(C.XTK_KEY_CODE_GRAVE)
	cXTK_KEY_CODE_H                      uint32 = uint32(C.XTK_KEY_CODE_H)
	cXTK_KEY_CODE_HOME                   uint32 = uint32(C.XTK_KEY_CODE_HOME)
	cXTK_KEY_CODE_I                      uint32 = uint32(C.XTK_KEY_CODE_I)
	cXTK_KEY_CODE_INSERT                 uint32 = uint32(C.XTK_KEY_CODE_INSERT)
	cXTK_KEY_CODE_J                      uint32 = uint32(C.XTK_KEY_CODE_J)
	cXTK_KEY_CODE_K                      uint32 = uint32(C.XTK_KEY_CODE_K)
	cXTK_KEY_CODE_L                      uint32 = uint32(C.XTK_KEY_CODE_L)
	cXTK_KEY_CODE_LEFT                   uint32 = uint32(C.XTK_KEY_CODE_LEFT)
	cXTK_KEY_CODE_M                      uint32 = uint32(C.XTK_KEY_CODE_M)
	cXTK_KEY_CODE_META                   uint32 = uint32(C.XTK_KEY_CODE_META)
	cXTK_KEY_CODE_MINUS                  uint32 = uint32(C.XTK_KEY_CODE_MINUS)
	cXTK_KEY_CODE_MULTIPLY               uint32 = uint32(C.XTK_KEY_CODE_MULTIPLY)
	cXTK_KEY_CODE_N                      uint32 = uint32(C.XTK_KEY_CODE_N)
	cXTK_KEY_CODE_NONE                   uint32 = uint32(C.XTK_KEY_CODE_NONE)
	cXTK_KEY_CODE_NUMPAD0                uint32 = uint32(C.XTK_KEY_CODE_NUMPAD0)
	cXTK_KEY_CODE_NUMPAD1                uint32 = uint32(C.XTK_KEY_CODE_NUMPAD1)
	cXTK_KEY_CODE_NUMPAD2                uint32 = uint32(C.XTK_KEY_CODE_NUMPAD2)
	cXTK_KEY_CODE_NUMPAD3                uint32 = uint32(C.XTK_KEY_CODE_NUMPAD3)
	cXTK_KEY_CODE_NUMPAD4                uint32 = uint32(C.XTK_KEY_CODE_NUMPAD4)
	cXTK_KEY_CODE_NUMPAD5                uint32 = uint32(C.XTK_KEY_CODE_NUMPAD5)
	cXTK_KEY_CODE_NUMPAD6                uint32 = uint32(C.XTK_KEY_CODE_NUMPAD6)
	cXTK_KEY_CODE_NUMPAD7                uint32 = uint32(C.XTK_KEY_CODE_NUMPAD7)
	cXTK_KEY_CODE_NUMPAD8                uint32 = uint32(C.XTK_KEY_CODE_NUMPAD8)
	cXTK_KEY_CODE_NUMPAD9                uint32 = uint32(C.XTK_KEY_CODE_NUMPAD9)
	cXTK_KEY_CODE_O                      uint32 = uint32(C.XTK_KEY_CODE_O)
	cXTK_KEY_CODE_P                      uint32 = uint32(C.XTK_KEY_CODE_P)
	cXTK_KEY_CODE_PAGE_DOWN              uint32 = uint32(C.XTK_KEY_CODE_PAGE_DOWN)
	cXTK_KEY_CODE_PAGE_UP                uint32 = uint32(C.XTK_KEY_CODE_PAGE_UP)
	cXTK_KEY_CODE_PERIOD                 uint32 = uint32(C.XTK_KEY_CODE_PERIOD)
	cXTK_KEY_CODE_Q                      uint32 = uint32(C.XTK_KEY_CODE_Q)
	cXTK_KEY_CODE_QUOTE                  uint32 = uint32(C.XTK_KEY_CODE_QUOTE)
	cXTK_KEY_CODE_R                      uint32 = uint32(C.XTK_KEY_CODE_R)
	cXTK_KEY_CODE_RIGHT                  uint32 = uint32(C.XTK_KEY_CODE_RIGHT)
	cXTK_KEY_CODE_S                      uint32 = uint32(C.XTK_KEY_CODE_S)
	cXTK_KEY_CODE_SEMICOLON              uint32 = uint32(C.XTK_KEY_CODE_SEMICOLON)
	cXTK_KEY_CODE_SHIFT                  uint32 = uint32(C.XTK_KEY_CODE_SHIFT)
	cXTK_KEY_CODE_SLASH                  uint32 = uint32(C.XTK_KEY_CODE_SLASH)
	cXTK_KEY_CODE_SPACE                  uint32 = uint32(C.XTK_KEY_CODE_SPACE)
	cXTK_KEY_CODE_SUBTRACT               uint32 = uint32(C.XTK_KEY_CODE_SUBTRACT)
	cXTK_KEY_CODE_T                      uint32 = uint32(C.XTK_KEY_CODE_T)
	cXTK_KEY_CODE_TAB                    uint32 = uint32(C.XTK_KEY_CODE_TAB)
	cXTK_KEY_CODE_U                      uint32 = uint32(C.XTK_KEY_CODE_U)
	cXTK_KEY_CODE_UP                     uint32 = uint32(C.XTK_KEY_CODE_UP)
	cXTK_KEY_CODE_V                      uint32 = uint32(C.XTK_KEY_CODE_V)
	cXTK_KEY_CODE_W                      uint32 = uint32(C.XTK_KEY_CODE_W)
	cXTK_KEY_CODE_X                      uint32 = uint32(C.XTK_KEY_CODE_X)
	cXTK_KEY_CODE_Y                      uint32 = uint32(C.XTK_KEY_CODE_Y)
	cXTK_KEY_CODE_Z                      uint32 = uint32(C.XTK_KEY_CODE_Z)
	cXTK_LABEL_BOTTOM                    uint32 = uint32(C.XTK_LABEL_BOTTOM)
	cXTK_LABEL_COLLAPSED                 uint32 = uint32(C.XTK_LABEL_COLLAPSED)
	cXTK_LABEL_RIGHT                     uint32 = uint32(C.XTK_LABEL_RIGHT)
	cXTK_LANDMARK_CUSTOM                 uint32 = uint32(C.XTK_LANDMARK_CUSTOM)
	cXTK_LANDMARK_FORM                   uint32 = uint32(C.XTK_LANDMARK_FORM)
	cXTK_LANDMARK_MAIN                   uint32 = uint32(C.XTK_LANDMARK_MAIN)
	cXTK_LANDMARK_NAVIGATION             uint32 = uint32(C.XTK_LANDMARK_NAVIGATION)
	cXTK_LANDMARK_NONE                   uint32 = uint32(C.XTK_LANDMARK_NONE)
	cXTK_LANDMARK_SEARCH                 uint32 = uint32(C.XTK_LANDMARK_SEARCH)
	cXTK_LIST_SELECT_EXTENDED            uint32 = uint32(C.XTK_LIST_SELECT_EXTENDED)
	cXTK_LIST_SELECT_MULTIPLE            uint32 = uint32(C.XTK_LIST_SELECT_MULTIPLE)
	cXTK_LIST_SELECT_NONE                uint32 = uint32(C.XTK_LIST_SELECT_NONE)
	cXTK_LIST_SELECT_SINGLE              uint32 = uint32(C.XTK_LIST_SELECT_SINGLE)
	cXTK_LIVE_ASSERTIVE                  uint32 = uint32(C.XTK_LIVE_ASSERTIVE)
	cXTK_LIVE_OFF                        uint32 = uint32(C.XTK_LIVE_OFF)
	cXTK_LIVE_POLITE                     uint32 = uint32(C.XTK_LIVE_POLITE)
	cXTK_NAV_BACK_AUTO                   uint32 = uint32(C.XTK_NAV_BACK_AUTO)
	cXTK_NAV_BACK_COLLAPSED              uint32 = uint32(C.XTK_NAV_BACK_COLLAPSED)
	cXTK_NAV_BACK_VISIBLE                uint32 = uint32(C.XTK_NAV_BACK_VISIBLE)
	cXTK_NAV_CHILD                       uint32 = uint32(C.XTK_NAV_CHILD)
	cXTK_NAV_FOOTER                      uint32 = uint32(C.XTK_NAV_FOOTER)
	cXTK_NAV_FOOTER_HEADER               uint32 = uint32(C.XTK_NAV_FOOTER_HEADER)
	cXTK_NAV_HEADER                      uint32 = uint32(C.XTK_NAV_HEADER)
	cXTK_NAV_ITEM                        uint32 = uint32(C.XTK_NAV_ITEM)
	cXTK_NAV_PANE_AUTO                   uint32 = uint32(C.XTK_NAV_PANE_AUTO)
	cXTK_NAV_PANE_LEFT                   uint32 = uint32(C.XTK_NAV_PANE_LEFT)
	cXTK_NAV_PANE_LEFT_COMPACT           uint32 = uint32(C.XTK_NAV_PANE_LEFT_COMPACT)
	cXTK_NAV_PANE_LEFT_MINIMAL           uint32 = uint32(C.XTK_NAV_PANE_LEFT_MINIMAL)
	cXTK_NAV_PANE_TOP                    uint32 = uint32(C.XTK_NAV_PANE_TOP)
	cXTK_NAV_SEPARATOR                   uint32 = uint32(C.XTK_NAV_SEPARATOR)
	cXTK_NAV_SLOT_CONTENT                uint32 = uint32(C.XTK_NAV_SLOT_CONTENT)
	cXTK_NAV_SLOT_CONTENT_OVERLAY        uint32 = uint32(C.XTK_NAV_SLOT_CONTENT_OVERLAY)
	cXTK_NAV_SLOT_CUSTOM                 uint32 = uint32(C.XTK_NAV_SLOT_CUSTOM)
	cXTK_NAV_SLOT_FOOTER                 uint32 = uint32(C.XTK_NAV_SLOT_FOOTER)
	cXTK_NAV_SLOT_HEADER                 uint32 = uint32(C.XTK_NAV_SLOT_HEADER)
	cXTK_NAV_SLOT_PAGE_HEADER            uint32 = uint32(C.XTK_NAV_SLOT_PAGE_HEADER)
	cXTK_NAV_SLOT_SEARCH                 uint32 = uint32(C.XTK_NAV_SLOT_SEARCH)
	cXTK_NAV_TITLE_BAR_COMPACT           uint32 = uint32(C.XTK_NAV_TITLE_BAR_COMPACT)
	cXTK_NAV_TITLE_BAR_NONE              uint32 = uint32(C.XTK_NAV_TITLE_BAR_NONE)
	cXTK_NAV_TITLE_BAR_TALL              uint32 = uint32(C.XTK_NAV_TITLE_BAR_TALL)
	cXTK_NAV_TRANSITION_DRILL_IN         uint32 = uint32(C.XTK_NAV_TRANSITION_DRILL_IN)
	cXTK_NAV_TRANSITION_ENTRANCE         uint32 = uint32(C.XTK_NAV_TRANSITION_ENTRANCE)
	cXTK_NAV_TRANSITION_SLIDE_BOTTOM     uint32 = uint32(C.XTK_NAV_TRANSITION_SLIDE_BOTTOM)
	cXTK_NAV_TRANSITION_SLIDE_LEFT       uint32 = uint32(C.XTK_NAV_TRANSITION_SLIDE_LEFT)
	cXTK_NAV_TRANSITION_SLIDE_RIGHT      uint32 = uint32(C.XTK_NAV_TRANSITION_SLIDE_RIGHT)
	cXTK_NAV_TRANSITION_SUPPRESS         uint32 = uint32(C.XTK_NAV_TRANSITION_SUPPRESS)
	cXTK_OVERFLOW_BUTTON_AUTO            uint32 = uint32(C.XTK_OVERFLOW_BUTTON_AUTO)
	cXTK_OVERFLOW_BUTTON_COLLAPSED       uint32 = uint32(C.XTK_OVERFLOW_BUTTON_COLLAPSED)
	cXTK_OVERFLOW_BUTTON_VISIBLE         uint32 = uint32(C.XTK_OVERFLOW_BUTTON_VISIBLE)
	cXTK_PAGER_BUTTON_HIDDEN             uint32 = uint32(C.XTK_PAGER_BUTTON_HIDDEN)
	cXTK_PAGER_BUTTON_HIDDEN_ON_EDGE     uint32 = uint32(C.XTK_PAGER_BUTTON_HIDDEN_ON_EDGE)
	cXTK_PAGER_BUTTON_VISIBLE            uint32 = uint32(C.XTK_PAGER_BUTTON_VISIBLE)
	cXTK_PAGER_DISPLAY_AUTO              uint32 = uint32(C.XTK_PAGER_DISPLAY_AUTO)
	cXTK_PAGER_DISPLAY_BUTTON_PANEL      uint32 = uint32(C.XTK_PAGER_DISPLAY_BUTTON_PANEL)
	cXTK_PAGER_DISPLAY_COMBO_BOX         uint32 = uint32(C.XTK_PAGER_DISPLAY_COMBO_BOX)
	cXTK_PAGER_DISPLAY_NUMBER_BOX        uint32 = uint32(C.XTK_PAGER_DISPLAY_NUMBER_BOX)
	cXTK_PIPS_NAV_COLLAPSED              uint32 = uint32(C.XTK_PIPS_NAV_COLLAPSED)
	cXTK_PIPS_NAV_ON_HOVER               uint32 = uint32(C.XTK_PIPS_NAV_ON_HOVER)
	cXTK_PIPS_NAV_VISIBLE                uint32 = uint32(C.XTK_PIPS_NAV_VISIBLE)
	cXTK_PROGRESS_ERROR                  uint32 = uint32(C.XTK_PROGRESS_ERROR)
	cXTK_PROGRESS_NORMAL                 uint32 = uint32(C.XTK_PROGRESS_NORMAL)
	cXTK_PROGRESS_PAUSED                 uint32 = uint32(C.XTK_PROGRESS_PAUSED)
	cXTK_PROP_A11Y_ACCELERATOR           uint32 = uint32(C.XTK_PROP_A11Y_ACCELERATOR)
	cXTK_PROP_A11Y_ACCESS_KEY            uint32 = uint32(C.XTK_PROP_A11Y_ACCESS_KEY)
	cXTK_PROP_A11Y_CONTROLLED            uint32 = uint32(C.XTK_PROP_A11Y_CONTROLLED)
	cXTK_PROP_A11Y_CONTROL_TYPE          uint32 = uint32(C.XTK_PROP_A11Y_CONTROL_TYPE)
	cXTK_PROP_A11Y_CULTURE               uint32 = uint32(C.XTK_PROP_A11Y_CULTURE)
	cXTK_PROP_A11Y_DATA_VALID            uint32 = uint32(C.XTK_PROP_A11Y_DATA_VALID)
	cXTK_PROP_A11Y_DESCRIBED_BY          uint32 = uint32(C.XTK_PROP_A11Y_DESCRIBED_BY)
	cXTK_PROP_A11Y_DESCRIPTION           uint32 = uint32(C.XTK_PROP_A11Y_DESCRIPTION)
	cXTK_PROP_A11Y_DIALOG                uint32 = uint32(C.XTK_PROP_A11Y_DIALOG)
	cXTK_PROP_A11Y_FLOWS_FROM            uint32 = uint32(C.XTK_PROP_A11Y_FLOWS_FROM)
	cXTK_PROP_A11Y_FLOWS_TO              uint32 = uint32(C.XTK_PROP_A11Y_FLOWS_TO)
	cXTK_PROP_A11Y_HEADING               uint32 = uint32(C.XTK_PROP_A11Y_HEADING)
	cXTK_PROP_A11Y_HELP                  uint32 = uint32(C.XTK_PROP_A11Y_HELP)
	cXTK_PROP_A11Y_ID                    uint32 = uint32(C.XTK_PROP_A11Y_ID)
	cXTK_PROP_A11Y_ITEM_STATUS           uint32 = uint32(C.XTK_PROP_A11Y_ITEM_STATUS)
	cXTK_PROP_A11Y_ITEM_TYPE             uint32 = uint32(C.XTK_PROP_A11Y_ITEM_TYPE)
	cXTK_PROP_A11Y_LABELED_BY            uint32 = uint32(C.XTK_PROP_A11Y_LABELED_BY)
	cXTK_PROP_A11Y_LANDMARK              uint32 = uint32(C.XTK_PROP_A11Y_LANDMARK)
	cXTK_PROP_A11Y_LANDMARK_NAME         uint32 = uint32(C.XTK_PROP_A11Y_LANDMARK_NAME)
	cXTK_PROP_A11Y_LEVEL                 uint32 = uint32(C.XTK_PROP_A11Y_LEVEL)
	cXTK_PROP_A11Y_LIVE                  uint32 = uint32(C.XTK_PROP_A11Y_LIVE)
	cXTK_PROP_A11Y_NAME                  uint32 = uint32(C.XTK_PROP_A11Y_NAME)
	cXTK_PROP_A11Y_PERIPHERAL            uint32 = uint32(C.XTK_PROP_A11Y_PERIPHERAL)
	cXTK_PROP_A11Y_POSITION              uint32 = uint32(C.XTK_PROP_A11Y_POSITION)
	cXTK_PROP_A11Y_REQUIRED              uint32 = uint32(C.XTK_PROP_A11Y_REQUIRED)
	cXTK_PROP_A11Y_SIZE                  uint32 = uint32(C.XTK_PROP_A11Y_SIZE)
	cXTK_PROP_A11Y_VIEW                  uint32 = uint32(C.XTK_PROP_A11Y_VIEW)
	cXTK_PROP_ACCELERATOR_TEXT           uint32 = uint32(C.XTK_PROP_ACCELERATOR_TEXT)
	cXTK_PROP_ACTION_ACCENT              uint32 = uint32(C.XTK_PROP_ACTION_ACCENT)
	cXTK_PROP_ACTION_TEXT                uint32 = uint32(C.XTK_PROP_ACTION_TEXT)
	cXTK_PROP_ADD_VISIBLE                uint32 = uint32(C.XTK_PROP_ADD_VISIBLE)
	cXTK_PROP_ALIGN_ITEMS                uint32 = uint32(C.XTK_PROP_ALIGN_ITEMS)
	cXTK_PROP_ALIGN_SELF                 uint32 = uint32(C.XTK_PROP_ALIGN_SELF)
	cXTK_PROP_ALPHA_ENABLED              uint32 = uint32(C.XTK_PROP_ALPHA_ENABLED)
	cXTK_PROP_ALWAYS_SHOW_HEADER         uint32 = uint32(C.XTK_PROP_ALWAYS_SHOW_HEADER)
	cXTK_PROP_BACK_DISABLED              uint32 = uint32(C.XTK_PROP_BACK_DISABLED)
	cXTK_PROP_BADGE_GLYPH                uint32 = uint32(C.XTK_PROP_BADGE_GLYPH)
	cXTK_PROP_BADGE_IMAGE_SOURCE         uint32 = uint32(C.XTK_PROP_BADGE_IMAGE_SOURCE)
	cXTK_PROP_BADGE_MODE                 uint32 = uint32(C.XTK_PROP_BADGE_MODE)
	cXTK_PROP_BADGE_TEXT                 uint32 = uint32(C.XTK_PROP_BADGE_TEXT)
	cXTK_PROP_BADGE_VALUE                uint32 = uint32(C.XTK_PROP_BADGE_VALUE)
	cXTK_PROP_BUTTON_STYLE               uint32 = uint32(C.XTK_PROP_BUTTON_STYLE)
	cXTK_PROP_CHECKED                    uint32 = uint32(C.XTK_PROP_CHECKED)
	cXTK_PROP_CLEAR_ENABLED              uint32 = uint32(C.XTK_PROP_CLEAR_ENABLED)
	cXTK_PROP_CLOCK                      uint32 = uint32(C.XTK_PROP_CLOCK)
	cXTK_PROP_CLOSABLE                   uint32 = uint32(C.XTK_PROP_CLOSABLE)
	cXTK_PROP_CLOSED_DISPLAY_MODE        uint32 = uint32(C.XTK_PROP_CLOSED_DISPLAY_MODE)
	cXTK_PROP_CLOSE_TEXT                 uint32 = uint32(C.XTK_PROP_CLOSE_TEXT)
	cXTK_PROP_COLOR                      uint32 = uint32(C.XTK_PROP_COLOR)
	cXTK_PROP_COLUMN_COUNT               uint32 = uint32(C.XTK_PROP_COLUMN_COUNT)
	cXTK_PROP_COMPACT_PANE_LENGTH        uint32 = uint32(C.XTK_PROP_COMPACT_PANE_LENGTH)
	cXTK_PROP_CONTENT_HEIGHT             uint32 = uint32(C.XTK_PROP_CONTENT_HEIGHT)
	cXTK_PROP_DATE                       uint32 = uint32(C.XTK_PROP_DATE)
	cXTK_PROP_DEFAULT_LABEL_POSITION     uint32 = uint32(C.XTK_PROP_DEFAULT_LABEL_POSITION)
	cXTK_PROP_DIALOG_DEFAULT_BUTTON      uint32 = uint32(C.XTK_PROP_DIALOG_DEFAULT_BUTTON)
	cXTK_PROP_DISPLAY_MODE               uint32 = uint32(C.XTK_PROP_DISPLAY_MODE)
	cXTK_PROP_DRAG_FILES                 uint32 = uint32(C.XTK_PROP_DRAG_FILES)
	cXTK_PROP_DRAG_TEXT                  uint32 = uint32(C.XTK_PROP_DRAG_TEXT)
	cXTK_PROP_DROP_OPERATION             uint32 = uint32(C.XTK_PROP_DROP_OPERATION)
	cXTK_PROP_DYNAMIC_OVERFLOW           uint32 = uint32(C.XTK_PROP_DYNAMIC_OVERFLOW)
	cXTK_PROP_DYNAMIC_OVERFLOW_ORDER     uint32 = uint32(C.XTK_PROP_DYNAMIC_OVERFLOW_ORDER)
	cXTK_PROP_ENABLED                    uint32 = uint32(C.XTK_PROP_ENABLED)
	cXTK_PROP_EXPANDED                   uint32 = uint32(C.XTK_PROP_EXPANDED)
	cXTK_PROP_FILL                       uint32 = uint32(C.XTK_PROP_FILL)
	cXTK_PROP_FIRST_BUTTON               uint32 = uint32(C.XTK_PROP_FIRST_BUTTON)
	cXTK_PROP_FIRST_DAY                  uint32 = uint32(C.XTK_PROP_FIRST_DAY)
	cXTK_PROP_FIT_HEIGHT                 uint32 = uint32(C.XTK_PROP_FIT_HEIGHT)
	cXTK_PROP_FIT_WIDTH                  uint32 = uint32(C.XTK_PROP_FIT_WIDTH)
	cXTK_PROP_FLOW_DIRECTION             uint32 = uint32(C.XTK_PROP_FLOW_DIRECTION)
	cXTK_PROP_FONT_FAMILY                uint32 = uint32(C.XTK_PROP_FONT_FAMILY)
	cXTK_PROP_FONT_SIZE                  uint32 = uint32(C.XTK_PROP_FONT_SIZE)
	cXTK_PROP_FONT_WEIGHT                uint32 = uint32(C.XTK_PROP_FONT_WEIGHT)
	cXTK_PROP_FOREGROUND                 uint32 = uint32(C.XTK_PROP_FOREGROUND)
	cXTK_PROP_FRAME_BACK                 uint32 = uint32(C.XTK_PROP_FRAME_BACK)
	cXTK_PROP_FRAME_PAGE_KEY             uint32 = uint32(C.XTK_PROP_FRAME_PAGE_KEY)
	cXTK_PROP_FRAME_TRANSITION           uint32 = uint32(C.XTK_PROP_FRAME_TRANSITION)
	cXTK_PROP_GAP                        uint32 = uint32(C.XTK_PROP_GAP)
	cXTK_PROP_GROW                       uint32 = uint32(C.XTK_PROP_GROW)
	cXTK_PROP_HEADER                     uint32 = uint32(C.XTK_PROP_HEADER)
	cXTK_PROP_HEIGHT                     uint32 = uint32(C.XTK_PROP_HEIGHT)
	cXTK_PROP_HIDE_ENDS                  uint32 = uint32(C.XTK_PROP_HIDE_ENDS)
	cXTK_PROP_HIDE_SPIN                  uint32 = uint32(C.XTK_PROP_HIDE_SPIN)
	cXTK_PROP_ICON                       uint32 = uint32(C.XTK_PROP_ICON)
	cXTK_PROP_IMAGE_SOURCE               uint32 = uint32(C.XTK_PROP_IMAGE_SOURCE)
	cXTK_PROP_IMAGE_STRETCH              uint32 = uint32(C.XTK_PROP_IMAGE_STRETCH)
	cXTK_PROP_INDETERMINATE              uint32 = uint32(C.XTK_PROP_INDETERMINATE)
	cXTK_PROP_INDICATOR_MODE             uint32 = uint32(C.XTK_PROP_INDICATOR_MODE)
	cXTK_PROP_INITIALS                   uint32 = uint32(C.XTK_PROP_INITIALS)
	cXTK_PROP_INITIAL_VALUE              uint32 = uint32(C.XTK_PROP_INITIAL_VALUE)
	cXTK_PROP_INTEGRATE_WINDOW           uint32 = uint32(C.XTK_PROP_INTEGRATE_WINDOW)
	cXTK_PROP_IS_EDITABLE                uint32 = uint32(C.XTK_PROP_IS_EDITABLE)
	cXTK_PROP_IS_GROUP                   uint32 = uint32(C.XTK_PROP_IS_GROUP)
	cXTK_PROP_IS_RANGE                   uint32 = uint32(C.XTK_PROP_IS_RANGE)
	cXTK_PROP_IS_STICKY                  uint32 = uint32(C.XTK_PROP_IS_STICKY)
	cXTK_PROP_IS_THREE_STATE             uint32 = uint32(C.XTK_PROP_IS_THREE_STATE)
	cXTK_PROP_ITEM_COUNT                 uint32 = uint32(C.XTK_PROP_ITEM_COUNT)
	cXTK_PROP_ITEM_HEIGHT                uint32 = uint32(C.XTK_PROP_ITEM_HEIGHT)
	cXTK_PROP_ITEM_INVOKED_ENABLED       uint32 = uint32(C.XTK_PROP_ITEM_INVOKED_ENABLED)
	cXTK_PROP_ITEM_WIDTH                 uint32 = uint32(C.XTK_PROP_ITEM_WIDTH)
	cXTK_PROP_JUSTIFY_CONTENT            uint32 = uint32(C.XTK_PROP_JUSTIFY_CONTENT)
	cXTK_PROP_LABEL_POSITION             uint32 = uint32(C.XTK_PROP_LABEL_POSITION)
	cXTK_PROP_LANG                       uint32 = uint32(C.XTK_PROP_LANG)
	cXTK_PROP_LARGE_CHANGE               uint32 = uint32(C.XTK_PROP_LARGE_CHANGE)
	cXTK_PROP_LAST_BUTTON                uint32 = uint32(C.XTK_PROP_LAST_BUTTON)
	cXTK_PROP_LIGHT_DISMISS              uint32 = uint32(C.XTK_PROP_LIGHT_DISMISS)
	cXTK_PROP_MARGIN_BOTTOM              uint32 = uint32(C.XTK_PROP_MARGIN_BOTTOM)
	cXTK_PROP_MARGIN_LEFT                uint32 = uint32(C.XTK_PROP_MARGIN_LEFT)
	cXTK_PROP_MARGIN_RIGHT               uint32 = uint32(C.XTK_PROP_MARGIN_RIGHT)
	cXTK_PROP_MARGIN_TOP                 uint32 = uint32(C.XTK_PROP_MARGIN_TOP)
	cXTK_PROP_MAX_DATE                   uint32 = uint32(C.XTK_PROP_MAX_DATE)
	cXTK_PROP_MAX_F32                    uint32 = uint32(C.XTK_PROP_MAX_F32)
	cXTK_PROP_MAX_F64                    uint32 = uint32(C.XTK_PROP_MAX_F64)
	cXTK_PROP_MAX_LINES                  uint32 = uint32(C.XTK_PROP_MAX_LINES)
	cXTK_PROP_MAX_VISIBLE                uint32 = uint32(C.XTK_PROP_MAX_VISIBLE)
	cXTK_PROP_MAX_WIDTH                  uint32 = uint32(C.XTK_PROP_MAX_WIDTH)
	cXTK_PROP_MAX_YEAR                   uint32 = uint32(C.XTK_PROP_MAX_YEAR)
	cXTK_PROP_MESSAGE                    uint32 = uint32(C.XTK_PROP_MESSAGE)
	cXTK_PROP_MINUTE_INCREMENT           uint32 = uint32(C.XTK_PROP_MINUTE_INCREMENT)
	cXTK_PROP_MIN_DATE                   uint32 = uint32(C.XTK_PROP_MIN_DATE)
	cXTK_PROP_MIN_F32                    uint32 = uint32(C.XTK_PROP_MIN_F32)
	cXTK_PROP_MIN_F64                    uint32 = uint32(C.XTK_PROP_MIN_F64)
	cXTK_PROP_MIN_WIDTH                  uint32 = uint32(C.XTK_PROP_MIN_WIDTH)
	cXTK_PROP_MIN_YEAR                   uint32 = uint32(C.XTK_PROP_MIN_YEAR)
	cXTK_PROP_MIRROR_RTL                 uint32 = uint32(C.XTK_PROP_MIRROR_RTL)
	cXTK_PROP_MORE_BUTTON_VISIBLE        uint32 = uint32(C.XTK_PROP_MORE_BUTTON_VISIBLE)
	cXTK_PROP_MULTILINE                  uint32 = uint32(C.XTK_PROP_MULTILINE)
	cXTK_PROP_NAV_BACK_BUTTON            uint32 = uint32(C.XTK_PROP_NAV_BACK_BUTTON)
	cXTK_PROP_NAV_BACK_ENABLED           uint32 = uint32(C.XTK_PROP_NAV_BACK_ENABLED)
	cXTK_PROP_NAV_SLOT                   uint32 = uint32(C.XTK_PROP_NAV_SLOT)
	cXTK_PROP_NAV_VISIBILITY             uint32 = uint32(C.XTK_PROP_NAV_VISIBILITY)
	cXTK_PROP_NEXT_BUTTON                uint32 = uint32(C.XTK_PROP_NEXT_BUTTON)
	cXTK_PROP_NINE_GRID_BOTTOM           uint32 = uint32(C.XTK_PROP_NINE_GRID_BOTTOM)
	cXTK_PROP_NINE_GRID_LEFT             uint32 = uint32(C.XTK_PROP_NINE_GRID_LEFT)
	cXTK_PROP_NINE_GRID_RIGHT            uint32 = uint32(C.XTK_PROP_NINE_GRID_RIGHT)
	cXTK_PROP_NINE_GRID_TOP              uint32 = uint32(C.XTK_PROP_NINE_GRID_TOP)
	cXTK_PROP_OPEN                       uint32 = uint32(C.XTK_PROP_OPEN)
	cXTK_PROP_OPEN_PANE_LENGTH           uint32 = uint32(C.XTK_PROP_OPEN_PANE_LENGTH)
	cXTK_PROP_ORIENTATION                uint32 = uint32(C.XTK_PROP_ORIENTATION)
	cXTK_PROP_OVERFLOW_BUTTON_VISIBILITY uint32 = uint32(C.XTK_PROP_OVERFLOW_BUTTON_VISIBILITY)
	cXTK_PROP_PADDING_BOTTOM             uint32 = uint32(C.XTK_PROP_PADDING_BOTTOM)
	cXTK_PROP_PADDING_LEFT               uint32 = uint32(C.XTK_PROP_PADDING_LEFT)
	cXTK_PROP_PADDING_RIGHT              uint32 = uint32(C.XTK_PROP_PADDING_RIGHT)
	cXTK_PROP_PADDING_TOP                uint32 = uint32(C.XTK_PROP_PADDING_TOP)
	cXTK_PROP_PANE_PLACEMENT             uint32 = uint32(C.XTK_PROP_PANE_PLACEMENT)
	cXTK_PROP_PANE_TITLE                 uint32 = uint32(C.XTK_PROP_PANE_TITLE)
	cXTK_PROP_PLACEHOLDER                uint32 = uint32(C.XTK_PROP_PLACEHOLDER)
	cXTK_PROP_PLACEHOLDER_F64            uint32 = uint32(C.XTK_PROP_PLACEHOLDER_F64)
	cXTK_PROP_PLACEMENT                  uint32 = uint32(C.XTK_PROP_PLACEMENT)
	cXTK_PROP_PLACEMENT_MARGIN           uint32 = uint32(C.XTK_PROP_PLACEMENT_MARGIN)
	cXTK_PROP_PREFIX                     uint32 = uint32(C.XTK_PROP_PREFIX)
	cXTK_PROP_PREVIOUS_BUTTON            uint32 = uint32(C.XTK_PROP_PREVIOUS_BUTTON)
	cXTK_PROP_PRIMARY_TEXT               uint32 = uint32(C.XTK_PROP_PRIMARY_TEXT)
	cXTK_PROP_PROGRESS_ACTIVE            uint32 = uint32(C.XTK_PROP_PROGRESS_ACTIVE)
	cXTK_PROP_PROGRESS_BORDER_WIDTH      uint32 = uint32(C.XTK_PROP_PROGRESS_BORDER_WIDTH)
	cXTK_PROP_PROGRESS_STATE             uint32 = uint32(C.XTK_PROP_PROGRESS_STATE)
	cXTK_PROP_PULL_DIRECTION             uint32 = uint32(C.XTK_PROP_PULL_DIRECTION)
	cXTK_PROP_RANGE_END                  uint32 = uint32(C.XTK_PROP_RANGE_END)
	cXTK_PROP_RANGE_START                uint32 = uint32(C.XTK_PROP_RANGE_START)
	cXTK_PROP_READ_ONLY                  uint32 = uint32(C.XTK_PROP_READ_ONLY)
	cXTK_PROP_REALIZED_FIRST             uint32 = uint32(C.XTK_PROP_REALIZED_FIRST)
	cXTK_PROP_RECTANGLE_SELECTION        uint32 = uint32(C.XTK_PROP_RECTANGLE_SELECTION)
	cXTK_PROP_REFRESHING                 uint32 = uint32(C.XTK_PROP_REFRESHING)
	cXTK_PROP_RESIZABLE                  uint32 = uint32(C.XTK_PROP_RESIZABLE)
	cXTK_PROP_SCROLL_X                   uint32 = uint32(C.XTK_PROP_SCROLL_X)
	cXTK_PROP_SCROLL_Y                   uint32 = uint32(C.XTK_PROP_SCROLL_Y)
	cXTK_PROP_SECONDARY                  uint32 = uint32(C.XTK_PROP_SECONDARY)
	cXTK_PROP_SECONDARY_TEXT             uint32 = uint32(C.XTK_PROP_SECONDARY_TEXT)
	cXTK_PROP_SELECTABLE                 uint32 = uint32(C.XTK_PROP_SELECTABLE)
	cXTK_PROP_SELECTED                   uint32 = uint32(C.XTK_PROP_SELECTED)
	cXTK_PROP_SELECTED_INDEX             uint32 = uint32(C.XTK_PROP_SELECTED_INDEX)
	cXTK_PROP_SELECTION_MODE             uint32 = uint32(C.XTK_PROP_SELECTION_MODE)
	cXTK_PROP_SETTINGS_VISIBLE           uint32 = uint32(C.XTK_PROP_SETTINGS_VISIBLE)
	cXTK_PROP_SEVERITY                   uint32 = uint32(C.XTK_PROP_SEVERITY)
	cXTK_PROP_SHOULD_LOOP                uint32 = uint32(C.XTK_PROP_SHOULD_LOOP)
	cXTK_PROP_SHOW_BACK                  uint32 = uint32(C.XTK_PROP_SHOW_BACK)
	cXTK_PROP_SHOW_PANE_TOGGLE           uint32 = uint32(C.XTK_PROP_SHOW_PANE_TOGGLE)
	cXTK_PROP_SHRINK                     uint32 = uint32(C.XTK_PROP_SHRINK)
	cXTK_PROP_SLIDER_SNAPS_TO            uint32 = uint32(C.XTK_PROP_SLIDER_SNAPS_TO)
	cXTK_PROP_SMALL_CHANGE               uint32 = uint32(C.XTK_PROP_SMALL_CHANGE)
	cXTK_PROP_SORT_DIRECTION             uint32 = uint32(C.XTK_PROP_SORT_DIRECTION)
	cXTK_PROP_SPECTRUM                   uint32 = uint32(C.XTK_PROP_SPECTRUM)
	cXTK_PROP_STEP_F32                   uint32 = uint32(C.XTK_PROP_STEP_F32)
	cXTK_PROP_STEP_F64                   uint32 = uint32(C.XTK_PROP_STEP_F64)
	cXTK_PROP_SUBTITLE                   uint32 = uint32(C.XTK_PROP_SUBTITLE)
	cXTK_PROP_SUFFIX                     uint32 = uint32(C.XTK_PROP_SUFFIX)
	cXTK_PROP_TAB_INDEX                  uint32 = uint32(C.XTK_PROP_TAB_INDEX)
	cXTK_PROP_TAB_NAV                    uint32 = uint32(C.XTK_PROP_TAB_NAV)
	cXTK_PROP_TAB_STOP                   uint32 = uint32(C.XTK_PROP_TAB_STOP)
	cXTK_PROP_TAIL_VISIBILITY            uint32 = uint32(C.XTK_PROP_TAIL_VISIBILITY)
	cXTK_PROP_TEXT                       uint32 = uint32(C.XTK_PROP_TEXT)
	cXTK_PROP_TEXT_ALIGN                 uint32 = uint32(C.XTK_PROP_TEXT_ALIGN)
	cXTK_PROP_TEXT_TRIM                  uint32 = uint32(C.XTK_PROP_TEXT_TRIM)
	cXTK_PROP_TEXT_WRAP                  uint32 = uint32(C.XTK_PROP_TEXT_WRAP)
	cXTK_PROP_THRESHOLD_RATIO            uint32 = uint32(C.XTK_PROP_THRESHOLD_RATIO)
	cXTK_PROP_TICK_FREQUENCY             uint32 = uint32(C.XTK_PROP_TICK_FREQUENCY)
	cXTK_PROP_TICK_PLACEMENT             uint32 = uint32(C.XTK_PROP_TICK_PLACEMENT)
	cXTK_PROP_TIME                       uint32 = uint32(C.XTK_PROP_TIME)
	cXTK_PROP_TOOLTIP                    uint32 = uint32(C.XTK_PROP_TOOLTIP)
	cXTK_PROP_UNTARGETED                 uint32 = uint32(C.XTK_PROP_UNTARGETED)
	cXTK_PROP_URL                        uint32 = uint32(C.XTK_PROP_URL)
	cXTK_PROP_VALUE_F32                  uint32 = uint32(C.XTK_PROP_VALUE_F32)
	cXTK_PROP_VALUE_F64                  uint32 = uint32(C.XTK_PROP_VALUE_F64)
	cXTK_PROP_VIEWPORT_SIZE              uint32 = uint32(C.XTK_PROP_VIEWPORT_SIZE)
	cXTK_PROP_VISUALIZER_SIZE            uint32 = uint32(C.XTK_PROP_VISUALIZER_SIZE)
	cXTK_PROP_WIDTH                      uint32 = uint32(C.XTK_PROP_WIDTH)
	cXTK_PROP_WRAP                       uint32 = uint32(C.XTK_PROP_WRAP)
	cXTK_PULL_BOTTOM_TO_TOP              uint32 = uint32(C.XTK_PULL_BOTTOM_TO_TOP)
	cXTK_PULL_LEFT_TO_RIGHT              uint32 = uint32(C.XTK_PULL_LEFT_TO_RIGHT)
	cXTK_PULL_RIGHT_TO_LEFT              uint32 = uint32(C.XTK_PULL_RIGHT_TO_LEFT)
	cXTK_PULL_TOP_TO_BOTTOM              uint32 = uint32(C.XTK_PULL_TOP_TO_BOTTOM)
	cXTK_SCROLLBAR_INDICATOR_MOUSE       uint32 = uint32(C.XTK_SCROLLBAR_INDICATOR_MOUSE)
	cXTK_SCROLLBAR_INDICATOR_NONE        uint32 = uint32(C.XTK_SCROLLBAR_INDICATOR_NONE)
	cXTK_SCROLLBAR_INDICATOR_TOUCH       uint32 = uint32(C.XTK_SCROLLBAR_INDICATOR_TOUCH)
	cXTK_SLIDER_SNAP_STEP                uint32 = uint32(C.XTK_SLIDER_SNAP_STEP)
	cXTK_SLIDER_SNAP_TICKS               uint32 = uint32(C.XTK_SLIDER_SNAP_TICKS)
	cXTK_SORT_ASCENDING                  uint32 = uint32(C.XTK_SORT_ASCENDING)
	cXTK_SORT_DESCENDING                 uint32 = uint32(C.XTK_SORT_DESCENDING)
	cXTK_SORT_NONE                       uint32 = uint32(C.XTK_SORT_NONE)
	cXTK_SPECTRUM_HUE_SATURATION         uint32 = uint32(C.XTK_SPECTRUM_HUE_SATURATION)
	cXTK_SPECTRUM_HUE_VALUE              uint32 = uint32(C.XTK_SPECTRUM_HUE_VALUE)
	cXTK_SPECTRUM_SATURATION_VALUE       uint32 = uint32(C.XTK_SPECTRUM_SATURATION_VALUE)
	cXTK_SPLITVIEW_COMPACT_INLINE        uint32 = uint32(C.XTK_SPLITVIEW_COMPACT_INLINE)
	cXTK_SPLITVIEW_COMPACT_OVERLAY       uint32 = uint32(C.XTK_SPLITVIEW_COMPACT_OVERLAY)
	cXTK_SPLITVIEW_INLINE                uint32 = uint32(C.XTK_SPLITVIEW_INLINE)
	cXTK_SPLITVIEW_LEFT                  uint32 = uint32(C.XTK_SPLITVIEW_LEFT)
	cXTK_SPLITVIEW_OVERLAY               uint32 = uint32(C.XTK_SPLITVIEW_OVERLAY)
	cXTK_SPLITVIEW_RIGHT                 uint32 = uint32(C.XTK_SPLITVIEW_RIGHT)
	cXTK_STACK_COLUMN                    uint32 = uint32(C.XTK_STACK_COLUMN)
	cXTK_STACK_ROW                       uint32 = uint32(C.XTK_STACK_ROW)
	cXTK_TAB_NAV_CYCLE                   uint32 = uint32(C.XTK_TAB_NAV_CYCLE)
	cXTK_TAB_NAV_LOCAL                   uint32 = uint32(C.XTK_TAB_NAV_LOCAL)
	cXTK_TAB_NAV_ONCE                    uint32 = uint32(C.XTK_TAB_NAV_ONCE)
	cXTK_TEXT_CENTER                     uint32 = uint32(C.XTK_TEXT_CENTER)
	cXTK_TEXT_JUSTIFY                    uint32 = uint32(C.XTK_TEXT_JUSTIFY)
	cXTK_TEXT_LEFT                       uint32 = uint32(C.XTK_TEXT_LEFT)
	cXTK_TEXT_RIGHT                      uint32 = uint32(C.XTK_TEXT_RIGHT)
	cXTK_THEME_TRANSITION_ADD_DELETE     uint32 = uint32(C.XTK_THEME_TRANSITION_ADD_DELETE)
	cXTK_THEME_TRANSITION_CONTENT        uint32 = uint32(C.XTK_THEME_TRANSITION_CONTENT)
	cXTK_THEME_TRANSITION_ENTRANCE       uint32 = uint32(C.XTK_THEME_TRANSITION_ENTRANCE)
	cXTK_THEME_TRANSITION_NONE           uint32 = uint32(C.XTK_THEME_TRANSITION_NONE)
	cXTK_THEME_TRANSITION_POPUP          uint32 = uint32(C.XTK_THEME_TRANSITION_POPUP)
	cXTK_THEME_TRANSITION_REORDER        uint32 = uint32(C.XTK_THEME_TRANSITION_REORDER)
	cXTK_TICK_BOTTOM_RIGHT               uint32 = uint32(C.XTK_TICK_BOTTOM_RIGHT)
	cXTK_TICK_INLINE                     uint32 = uint32(C.XTK_TICK_INLINE)
	cXTK_TICK_NONE                       uint32 = uint32(C.XTK_TICK_NONE)
	cXTK_TICK_OUTSIDE                    uint32 = uint32(C.XTK_TICK_OUTSIDE)
	cXTK_TICK_TOP_LEFT                   uint32 = uint32(C.XTK_TICK_TOP_LEFT)
	cXTK_TIP_PLACE_AUTO                  uint32 = uint32(C.XTK_TIP_PLACE_AUTO)
	cXTK_TIP_PLACE_BOTTOM                uint32 = uint32(C.XTK_TIP_PLACE_BOTTOM)
	cXTK_TIP_PLACE_BOTTOM_LEFT           uint32 = uint32(C.XTK_TIP_PLACE_BOTTOM_LEFT)
	cXTK_TIP_PLACE_BOTTOM_RIGHT          uint32 = uint32(C.XTK_TIP_PLACE_BOTTOM_RIGHT)
	cXTK_TIP_PLACE_CENTER                uint32 = uint32(C.XTK_TIP_PLACE_CENTER)
	cXTK_TIP_PLACE_LEFT                  uint32 = uint32(C.XTK_TIP_PLACE_LEFT)
	cXTK_TIP_PLACE_LEFT_BOTTOM           uint32 = uint32(C.XTK_TIP_PLACE_LEFT_BOTTOM)
	cXTK_TIP_PLACE_LEFT_TOP              uint32 = uint32(C.XTK_TIP_PLACE_LEFT_TOP)
	cXTK_TIP_PLACE_RIGHT                 uint32 = uint32(C.XTK_TIP_PLACE_RIGHT)
	cXTK_TIP_PLACE_RIGHT_BOTTOM          uint32 = uint32(C.XTK_TIP_PLACE_RIGHT_BOTTOM)
	cXTK_TIP_PLACE_RIGHT_TOP             uint32 = uint32(C.XTK_TIP_PLACE_RIGHT_TOP)
	cXTK_TIP_PLACE_TOP                   uint32 = uint32(C.XTK_TIP_PLACE_TOP)
	cXTK_TIP_PLACE_TOP_LEFT              uint32 = uint32(C.XTK_TIP_PLACE_TOP_LEFT)
	cXTK_TIP_PLACE_TOP_RIGHT             uint32 = uint32(C.XTK_TIP_PLACE_TOP_RIGHT)
	cXTK_TIP_TAIL_AUTO                   uint32 = uint32(C.XTK_TIP_TAIL_AUTO)
	cXTK_TIP_TAIL_COLLAPSED              uint32 = uint32(C.XTK_TIP_TAIL_COLLAPSED)
	cXTK_TIP_TAIL_VISIBLE                uint32 = uint32(C.XTK_TIP_TAIL_VISIBLE)
	cXTK_TITLE_BAR_SLOT_CONTENT          uint32 = uint32(C.XTK_TITLE_BAR_SLOT_CONTENT)
	cXTK_TITLE_BAR_SLOT_LEFT_HEADER      uint32 = uint32(C.XTK_TITLE_BAR_SLOT_LEFT_HEADER)
	cXTK_TITLE_BAR_SLOT_RIGHT_HEADER     uint32 = uint32(C.XTK_TITLE_BAR_SLOT_RIGHT_HEADER)
	cXTK_TREE_SELECT_MULTIPLE            uint32 = uint32(C.XTK_TREE_SELECT_MULTIPLE)
	cXTK_TREE_SELECT_NONE                uint32 = uint32(C.XTK_TREE_SELECT_NONE)
	cXTK_TREE_SELECT_SINGLE              uint32 = uint32(C.XTK_TREE_SELECT_SINGLE)
	cXTK_TRIM_CHAR                       uint32 = uint32(C.XTK_TRIM_CHAR)
	cXTK_TRIM_CHAR_ELLIPSIS              uint32 = uint32(C.XTK_TRIM_CHAR_ELLIPSIS)
	cXTK_TRIM_NONE                       uint32 = uint32(C.XTK_TRIM_NONE)
	cXTK_TRIM_PATH_ELLIPSIS              uint32 = uint32(C.XTK_TRIM_PATH_ELLIPSIS)
	cXTK_TRIM_WORD                       uint32 = uint32(C.XTK_TRIM_WORD)
	cXTK_TRIM_WORD_ELLIPSIS              uint32 = uint32(C.XTK_TRIM_WORD_ELLIPSIS)
)

func use_appbarbutton() { C.gx_use_module(&C.flux_ctrl_appbarbutton) }

func use_appbarsep() { C.gx_use_module(&C.flux_ctrl_appbarsep) }

func use_appbartoggle() { C.gx_use_module(&C.flux_ctrl_appbartoggle) }

func use_avatar() { C.gx_use_module(&C.flux_ctrl_avatar) }

func use_badge() { C.gx_use_module(&C.flux_ctrl_badge) }

func use_breadcrumb() { C.gx_use_module(&C.flux_ctrl_breadcrumb) }

func use_button() { C.gx_use_module(&C.flux_ctrl_button) }

func use_calendar() { C.gx_use_module(&C.flux_ctrl_calendar) }

func use_canvas() { C.gx_use_module(&C.flux_ctrl_canvas) }

func use_card() { C.gx_use_module(&C.flux_ctrl_card) }

func use_checkbox() { C.gx_use_module(&C.flux_ctrl_checkbox) }

func use_colheader() { C.gx_use_module(&C.flux_ctrl_colheader) }

func use_colitem() { C.gx_use_module(&C.flux_ctrl_colitem) }

func use_colorpicker() { C.gx_use_module(&C.flux_ctrl_colorpicker) }

func use_combo() { C.gx_use_module(&C.flux_ctrl_combo) }

func use_commandbar() { C.gx_use_module(&C.flux_ctrl_commandbar) }

func use_container() { C.gx_use_module(&C.flux_ctrl_container) }

func use_crumb() { C.gx_use_module(&C.flux_ctrl_crumb) }

func use_datepicker() { C.gx_use_module(&C.flux_ctrl_datepicker) }

func use_dialog() { C.gx_use_module(&C.flux_ctrl_dialog) }

func use_dialogbody() { C.gx_use_module(&C.flux_ctrl_dialogbody) }

func use_divider() { C.gx_use_module(&C.flux_ctrl_divider) }

func use_dropdown() { C.gx_use_module(&C.flux_ctrl_dropdown) }

func use_expander() { C.gx_use_module(&C.flux_ctrl_expander) }

func use_expbody() { C.gx_use_module(&C.flux_ctrl_expbody) }

func use_exphead() { C.gx_use_module(&C.flux_ctrl_exphead) }

func use_flip() { C.gx_use_module(&C.flux_ctrl_flip) }

func use_flyout() { C.gx_use_module(&C.flux_ctrl_flyout) }

func use_fonticon() { C.gx_use_module(&C.flux_ctrl_fonticon) }

func use_frame() { C.gx_use_module(&C.flux_ctrl_frame) }

func use_gridview() { C.gx_use_module(&C.flux_ctrl_gridview) }

func use_groupheader() { C.gx_use_module(&C.flux_ctrl_groupheader) }

func use_image() { C.gx_use_module(&C.flux_ctrl_image) }

func use_infobar() { C.gx_use_module(&C.flux_ctrl_infobar) }

func use_itemsview() { C.gx_use_module(&C.flux_ctrl_itemsview) }

func use_link() { C.gx_use_module(&C.flux_ctrl_link) }

func use_list() { C.gx_use_module(&C.flux_ctrl_list) }

func use_listbox() { C.gx_use_module(&C.flux_ctrl_listbox) }

func use_listitem() { C.gx_use_module(&C.flux_ctrl_listitem) }

func use_looping() { C.gx_use_module(&C.flux_ctrl_looping) }

func use_menubar() { C.gx_use_module(&C.flux_ctrl_menubar) }

func use_menufly() { C.gx_use_module(&C.flux_ctrl_menufly) }

func use_menuitem() { C.gx_use_module(&C.flux_ctrl_menuitem) }

func use_nav() { C.gx_use_module(&C.flux_ctrl_nav) }

func use_navitem() { C.gx_use_module(&C.flux_ctrl_navitem) }

func use_navslot() { C.gx_use_module(&C.flux_ctrl_navslot) }

func use_number() { C.gx_use_module(&C.flux_ctrl_number) }

func use_pager() { C.gx_use_module(&C.flux_ctrl_pager) }

func use_password() { C.gx_use_module(&C.flux_ctrl_password) }

func use_pips() { C.gx_use_module(&C.flux_ctrl_pips) }

func use_progress() { C.gx_use_module(&C.flux_ctrl_progress) }

func use_progressring() { C.gx_use_module(&C.flux_ctrl_progressring) }

func use_radio() { C.gx_use_module(&C.flux_ctrl_radio) }

func use_radiogroup() { C.gx_use_module(&C.flux_ctrl_radiogroup) }

func use_rating() { C.gx_use_module(&C.flux_ctrl_rating) }

func use_refresh() { C.gx_use_module(&C.flux_ctrl_refresh) }

func use_repeat() { C.gx_use_module(&C.flux_ctrl_repeat) }

func use_repeater() { C.gx_use_module(&C.flux_ctrl_repeater) }

func use_scroll() { C.gx_use_module(&C.flux_ctrl_scroll) }

func use_scrollbar() { C.gx_use_module(&C.flux_ctrl_scrollbar) }

func use_selector() { C.gx_use_module(&C.flux_ctrl_selector) }

func use_selectoritem() { C.gx_use_module(&C.flux_ctrl_selectoritem) }

func use_slider() { C.gx_use_module(&C.flux_ctrl_slider) }

func use_split() { C.gx_use_module(&C.flux_ctrl_split) }

func use_splitbody() { C.gx_use_module(&C.flux_ctrl_splitbody) }

func use_splitpane() { C.gx_use_module(&C.flux_ctrl_splitpane) }

func use_splitview() { C.gx_use_module(&C.flux_ctrl_splitview) }

func use_suggest() { C.gx_use_module(&C.flux_ctrl_suggest) }

func use_switch() { C.gx_use_module(&C.flux_ctrl_switch) }

func use_tab() { C.gx_use_module(&C.flux_ctrl_tab) }

func use_tabitem() { C.gx_use_module(&C.flux_ctrl_tabitem) }

func use_tabs() { C.gx_use_module(&C.flux_ctrl_tabs) }

func use_teachtip() { C.gx_use_module(&C.flux_ctrl_teachtip) }

func use_text() { C.gx_use_module(&C.flux_ctrl_text) }

func use_textbox() { C.gx_use_module(&C.flux_ctrl_textbox) }

func use_timepicker() { C.gx_use_module(&C.flux_ctrl_timepicker) }

func use_titlebar() { C.gx_use_module(&C.flux_ctrl_titlebar) }

func use_toggle() { C.gx_use_module(&C.flux_ctrl_toggle) }

func use_togglesplit() { C.gx_use_module(&C.flux_ctrl_togglesplit) }

func use_tooltip() { C.gx_use_module(&C.flux_ctrl_tooltip) }

func use_tree() { C.gx_use_module(&C.flux_ctrl_tree) }

func use_treeitem() { C.gx_use_module(&C.flux_ctrl_treeitem) }
