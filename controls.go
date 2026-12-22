package xent

const (
	cXENT_DIRECTION_INHERIT              uint32 = 0
	cXENT_DIRECTION_LTR                  uint32 = 1
	cXENT_DIRECTION_RTL                  uint32 = 2
	cXENT_FLEX_ALIGN_AUTO                uint32 = 0
	cXENT_FLEX_ALIGN_BASELINE            uint32 = 5
	cXENT_FLEX_ALIGN_CENTER              uint32 = 3
	cXENT_FLEX_ALIGN_END                 uint32 = 2
	cXENT_FLEX_ALIGN_START               uint32 = 1
	cXENT_FLEX_ALIGN_STRETCH             uint32 = 4
	cXENT_FLEX_JUSTIFY_CENTER            uint32 = 2
	cXENT_FLEX_JUSTIFY_END               uint32 = 1
	cXENT_FLEX_JUSTIFY_SPACE_AROUND      uint32 = 4
	cXENT_FLEX_JUSTIFY_SPACE_BETWEEN     uint32 = 3
	cXENT_FLEX_JUSTIFY_SPACE_EVENLY      uint32 = 5
	cXENT_FLEX_JUSTIFY_START             uint32 = 0
	cXENT_FLEX_NO_WRAP                   uint32 = 0
	cXENT_FLEX_WRAP                      uint32 = 1
	cXTK_ACCESS_VIEW_CONTENT             uint32 = 0
	cXTK_ACCESS_VIEW_CONTROL             uint32 = 1
	cXTK_ACCESS_VIEW_RAW                 uint32 = 2
	cXTK_APPBAR_COMPACT                  uint32 = 0
	cXTK_APPBAR_HIDDEN                   uint32 = 2
	cXTK_APPBAR_MINIMAL                  uint32 = 1
	cXTK_BADGE_DOT                       uint32 = 0
	cXTK_BADGE_ICON                      uint32 = 2
	cXTK_BADGE_NUMBER                    uint32 = 1
	cXTK_BUTTON_ACCENT                   uint32 = 3
	cXTK_BUTTON_STANDARD                 uint32 = 0
	cXTK_BUTTON_SUBTLE                   uint32 = 1
	cXTK_BUTTON_TEXT                     uint32 = 2
	cXTK_CALENDAR_MULTIPLE               uint32 = 2
	cXTK_CALENDAR_NONE                   uint32 = 1
	cXTK_CALENDAR_SINGLE                 uint32 = 0
	cXTK_CAP_FLAT                        uint32 = 0
	cXTK_CAP_ROUND                       uint32 = 1
	cXTK_CAP_SQUARE                      uint32 = 2
	cXTK_CAP_TRIANGLE                    uint32 = 3
	cXTK_CLOCK_12H                       uint32 = 1
	cXTK_CLOCK_24H                       uint32 = 2
	cXTK_CLOCK_SYSTEM                    uint32 = 0
	cXTK_CONNECTED_BASIC                 uint32 = 2
	cXTK_CONNECTED_DIRECT                uint32 = 1
	cXTK_CONNECTED_GRAVITY               uint32 = 0
	cXTK_CTRL_APPBARBUTTON               uint32 = 81
	cXTK_CTRL_APPBARSEP                  uint32 = 83
	cXTK_CTRL_APPBARTOGGLE               uint32 = 82
	cXTK_CTRL_AVATAR                     uint32 = 61
	cXTK_CTRL_BADGE                      uint32 = 23
	cXTK_CTRL_BREADCRUMB                 uint32 = 55
	cXTK_CTRL_BUTTON                     uint32 = 3
	cXTK_CTRL_CALENDAR                   uint32 = 73
	cXTK_CTRL_CANVAS                     uint32 = 17
	cXTK_CTRL_CARD                       uint32 = 15
	cXTK_CTRL_CHECKBOX                   uint32 = 5
	cXTK_CTRL_COLHEADER                  uint32 = 78
	cXTK_CTRL_COLITEM                    uint32 = 79
	cXTK_CTRL_COLORPICKER                uint32 = 75
	cXTK_CTRL_COMBO                      uint32 = 29
	cXTK_CTRL_COMMANDBAR                 uint32 = 80
	cXTK_CTRL_CONTAINER                  uint32 = 1
	cXTK_CTRL_CRUMB                      uint32 = 56
	cXTK_CTRL_DATEPICKER                 uint32 = 70
	cXTK_CTRL_DIALOG                     uint32 = 34
	cXTK_CTRL_DIALOGBODY                 uint32 = 35
	cXTK_CTRL_DIVIDER                    uint32 = 16
	cXTK_CTRL_DROPDOWN                   uint32 = 27
	cXTK_CTRL_ELLIPSE                    uint32 = 97
	cXTK_CTRL_EXPANDER                   uint32 = 30
	cXTK_CTRL_EXPBODY                    uint32 = 32
	cXTK_CTRL_EXPHEAD                    uint32 = 31
	cXTK_CTRL_FLIP                       uint32 = 47
	cXTK_CTRL_FLYOUT                     uint32 = 25
	cXTK_CTRL_FONTICON                   uint32 = 95
	cXTK_CTRL_FRAME                      uint32 = 94
	cXTK_CTRL_GRIDVIEW                   uint32 = 44
	cXTK_CTRL_GROUPHEADER                uint32 = 86
	cXTK_CTRL_IMAGE                      uint32 = 11
	cXTK_CTRL_INFOBAR                    uint32 = 33
	cXTK_CTRL_ITEMSVIEW                  uint32 = 46
	cXTK_CTRL_LINE                       uint32 = 98
	cXTK_CTRL_LINK                       uint32 = 20
	cXTK_CTRL_LIST                       uint32 = 13
	cXTK_CTRL_LISTBOX                    uint32 = 43
	cXTK_CTRL_LISTITEM                   uint32 = 42
	cXTK_CTRL_LOOPING                    uint32 = 68
	cXTK_CTRL_MENUBAR                    uint32 = 36
	cXTK_CTRL_MENUFLY                    uint32 = 26
	cXTK_CTRL_MENUITEM                   uint32 = 37
	cXTK_CTRL_NAV                        uint32 = 38
	cXTK_CTRL_NAVITEM                    uint32 = 39
	cXTK_CTRL_NAVSLOT                    uint32 = 93
	cXTK_CTRL_NUMBER                     uint32 = 19
	cXTK_CTRL_PAGER                      uint32 = 62
	cXTK_CTRL_PASSWORD                   uint32 = 18
	cXTK_CTRL_PATH                       uint32 = 101
	cXTK_CTRL_PIPS                       uint32 = 48
	cXTK_CTRL_POLYGON                    uint32 = 100
	cXTK_CTRL_POLYLINE                   uint32 = 99
	cXTK_CTRL_PROGRESS                   uint32 = 12
	cXTK_CTRL_PROGRESSRING               uint32 = 22
	cXTK_CTRL_RADIO                      uint32 = 6
	cXTK_CTRL_RADIOGROUP                 uint32 = 51
	cXTK_CTRL_RATING                     uint32 = 52
	cXTK_CTRL_RECTANGLE                  uint32 = 96
	cXTK_CTRL_REFRESH                    uint32 = 60
	cXTK_CTRL_REPEAT                     uint32 = 21
	cXTK_CTRL_REPEATER                   uint32 = 45
	cXTK_CTRL_SCROLL                     uint32 = 10
	cXTK_CTRL_SCROLLBAR                  uint32 = 67
	cXTK_CTRL_SELECTOR                   uint32 = 53
	cXTK_CTRL_SELECTORITEM               uint32 = 54
	cXTK_CTRL_SLIDER                     uint32 = 8
	cXTK_CTRL_SPLIT                      uint32 = 28
	cXTK_CTRL_SPLITBODY                  uint32 = 65
	cXTK_CTRL_SPLITPANE                  uint32 = 64
	cXTK_CTRL_SPLITVIEW                  uint32 = 63
	cXTK_CTRL_SUGGEST                    uint32 = 49
	cXTK_CTRL_SWITCH                     uint32 = 7
	cXTK_CTRL_TAB                        uint32 = 14
	cXTK_CTRL_TABITEM                    uint32 = 41
	cXTK_CTRL_TABS                       uint32 = 40
	cXTK_CTRL_TEACHTIP                   uint32 = 57
	cXTK_CTRL_TEXT                       uint32 = 2
	cXTK_CTRL_TEXTBOX                    uint32 = 9
	cXTK_CTRL_TIMEPICKER                 uint32 = 71
	cXTK_CTRL_TITLEBAR                   uint32 = 66
	cXTK_CTRL_TOGGLE                     uint32 = 4
	cXTK_CTRL_TOGGLESPLIT                uint32 = 50
	cXTK_CTRL_TOOLTIP                    uint32 = 24
	cXTK_CTRL_TREE                       uint32 = 58
	cXTK_CTRL_TREEITEM                   uint32 = 59
	cXTK_DIALOG_BUTTON_CLOSE             uint32 = 3
	cXTK_DIALOG_BUTTON_NONE              uint32 = 0
	cXTK_DIALOG_BUTTON_PRIMARY           uint32 = 1
	cXTK_DIALOG_BUTTON_SECONDARY         uint32 = 2
	cXTK_DROP_COPY                       uint32 = 1
	cXTK_DROP_LINK                       uint32 = 3
	cXTK_DROP_MOVE                       uint32 = 2
	cXTK_DROP_NONE                       uint32 = 0
	cXTK_ELEMENT_LABEL_COLLAPSED         uint32 = 1
	cXTK_ELEMENT_LABEL_DEFAULT           uint32 = 0
	cXTK_EVENT_BACK_REQUESTED            uint32 = 29
	cXTK_EVENT_CHANGE_BOOL               uint32 = 2
	cXTK_EVENT_CHANGE_F32                uint32 = 3
	cXTK_EVENT_CHANGE_F64                uint32 = 4
	cXTK_EVENT_CHANGE_I32                uint32 = 14
	cXTK_EVENT_CHANGE_RANGE              uint32 = 15
	cXTK_EVENT_CHANGE_STRING             uint32 = 5
	cXTK_EVENT_CLOSE                     uint32 = 7
	cXTK_EVENT_DATE_SELECT               uint32 = 18
	cXTK_EVENT_DRAG_COMPLETED            uint32 = 28
	cXTK_EVENT_DRAG_HOVER                uint32 = 25
	cXTK_EVENT_DROP_FILES                uint32 = 26
	cXTK_EVENT_DROP_TEXT                 uint32 = 27
	cXTK_EVENT_FIT                       uint32 = 22
	cXTK_EVENT_IMAGE_FAILED              uint32 = 31
	cXTK_EVENT_IMAGE_OPENED              uint32 = 30
	cXTK_EVENT_INVOKE                    uint32 = 1
	cXTK_EVENT_KEY_DOWN                  uint32 = 33
	cXTK_EVENT_KEY_UP                    uint32 = 34
	cXTK_EVENT_MOVE                      uint32 = 32
	cXTK_EVENT_OPEN                      uint32 = 24
	cXTK_EVENT_QUERY                     uint32 = 9
	cXTK_EVENT_RATING_CHANGED            uint32 = 10
	cXTK_EVENT_REFRESH                   uint32 = 11
	cXTK_EVENT_REORDER                   uint32 = 23
	cXTK_EVENT_RESIZE                    uint32 = 21
	cXTK_EVENT_SCROLL                    uint32 = 20
	cXTK_EVENT_SELECT                    uint32 = 6
	cXTK_EVENT_SELECT_RANGES             uint32 = 35
	cXTK_EVENT_SUBMIT_STRING             uint32 = 16
	cXTK_EVENT_TOGGLE                    uint32 = 8
	cXTK_EVENT_TREE_EXPAND               uint32 = 12
	cXTK_EVENT_TREE_SELECT               uint32 = 13
	cXTK_EVENT_VALUE_CHANGED             uint32 = 17
	cXTK_FILL_EVENODD                    uint32 = 0
	cXTK_FILL_NONZERO                    uint32 = 1
	cXTK_FONT_BLACK                      uint32 = 900
	cXTK_FONT_BOLD                       uint32 = 700
	cXTK_FONT_EXTRA_BOLD                 uint32 = 800
	cXTK_FONT_EXTRA_LIGHT                uint32 = 200
	cXTK_FONT_INHERIT                    uint32 = 0
	cXTK_FONT_LIGHT                      uint32 = 300
	cXTK_FONT_MEDIUM                     uint32 = 500
	cXTK_FONT_REGULAR                    uint32 = 400
	cXTK_FONT_SEMI_BOLD                  uint32 = 600
	cXTK_FONT_THIN                       uint32 = 100
	cXTK_HEADING_LEVEL1                  uint32 = 1
	cXTK_HEADING_LEVEL2                  uint32 = 2
	cXTK_HEADING_LEVEL3                  uint32 = 3
	cXTK_HEADING_LEVEL4                  uint32 = 4
	cXTK_HEADING_LEVEL5                  uint32 = 5
	cXTK_HEADING_LEVEL6                  uint32 = 6
	cXTK_HEADING_LEVEL7                  uint32 = 7
	cXTK_HEADING_LEVEL8                  uint32 = 8
	cXTK_HEADING_LEVEL9                  uint32 = 9
	cXTK_HEADING_NONE                    uint32 = 0
	cXTK_IMAGE_FILL                      uint32 = 1
	cXTK_IMAGE_NONE                      uint32 = 0
	cXTK_IMAGE_UNIFORM                   uint32 = 2
	cXTK_IMAGE_UNIFORM_TO_FILL           uint32 = 3
	cXTK_INFOBAR_ERROR                   uint32 = 3
	cXTK_INFOBAR_INFORMATIONAL           uint32 = 0
	cXTK_INFOBAR_SUCCESS                 uint32 = 1
	cXTK_INFOBAR_WARNING                 uint32 = 2
	cXTK_JOIN_BEVEL                      uint32 = 1
	cXTK_JOIN_MITER                      uint32 = 0
	cXTK_JOIN_ROUND                      uint32 = 2
	cXTK_KEY_CODE_A                      uint32 = 31
	cXTK_KEY_CODE_ADD                    uint32 = 68
	cXTK_KEY_CODE_ALT                    uint32 = 6
	cXTK_KEY_CODE_B                      uint32 = 32
	cXTK_KEY_CODE_BACKSLASH              uint32 = 88
	cXTK_KEY_CODE_BACKSPACE              uint32 = 1
	cXTK_KEY_CODE_BRACKET_LEFT           uint32 = 86
	cXTK_KEY_CODE_BRACKET_RIGHT          uint32 = 87
	cXTK_KEY_CODE_C                      uint32 = 33
	cXTK_KEY_CODE_CAPS_LOCK              uint32 = 8
	cXTK_KEY_CODE_COMMA                  uint32 = 91
	cXTK_KEY_CODE_CONTROL                uint32 = 5
	cXTK_KEY_CODE_D                      uint32 = 34
	cXTK_KEY_CODE_D0                     uint32 = 21
	cXTK_KEY_CODE_D1                     uint32 = 22
	cXTK_KEY_CODE_D2                     uint32 = 23
	cXTK_KEY_CODE_D3                     uint32 = 24
	cXTK_KEY_CODE_D4                     uint32 = 25
	cXTK_KEY_CODE_D5                     uint32 = 26
	cXTK_KEY_CODE_D6                     uint32 = 27
	cXTK_KEY_CODE_D7                     uint32 = 28
	cXTK_KEY_CODE_D8                     uint32 = 29
	cXTK_KEY_CODE_D9                     uint32 = 30
	cXTK_KEY_CODE_DECIMAL                uint32 = 70
	cXTK_KEY_CODE_DELETE                 uint32 = 20
	cXTK_KEY_CODE_DIVIDE                 uint32 = 71
	cXTK_KEY_CODE_DOWN                   uint32 = 18
	cXTK_KEY_CODE_E                      uint32 = 35
	cXTK_KEY_CODE_END                    uint32 = 13
	cXTK_KEY_CODE_ENTER                  uint32 = 3
	cXTK_KEY_CODE_EQUAL                  uint32 = 85
	cXTK_KEY_CODE_ESCAPE                 uint32 = 9
	cXTK_KEY_CODE_F                      uint32 = 36
	cXTK_KEY_CODE_F1                     uint32 = 72
	cXTK_KEY_CODE_F10                    uint32 = 81
	cXTK_KEY_CODE_F11                    uint32 = 82
	cXTK_KEY_CODE_F12                    uint32 = 83
	cXTK_KEY_CODE_F2                     uint32 = 73
	cXTK_KEY_CODE_F3                     uint32 = 74
	cXTK_KEY_CODE_F4                     uint32 = 75
	cXTK_KEY_CODE_F5                     uint32 = 76
	cXTK_KEY_CODE_F6                     uint32 = 77
	cXTK_KEY_CODE_F7                     uint32 = 78
	cXTK_KEY_CODE_F8                     uint32 = 79
	cXTK_KEY_CODE_F9                     uint32 = 80
	cXTK_KEY_CODE_G                      uint32 = 37
	cXTK_KEY_CODE_GRAVE                  uint32 = 94
	cXTK_KEY_CODE_H                      uint32 = 38
	cXTK_KEY_CODE_HOME                   uint32 = 14
	cXTK_KEY_CODE_I                      uint32 = 39
	cXTK_KEY_CODE_INSERT                 uint32 = 19
	cXTK_KEY_CODE_J                      uint32 = 40
	cXTK_KEY_CODE_K                      uint32 = 41
	cXTK_KEY_CODE_L                      uint32 = 42
	cXTK_KEY_CODE_LEFT                   uint32 = 15
	cXTK_KEY_CODE_M                      uint32 = 43
	cXTK_KEY_CODE_META                   uint32 = 7
	cXTK_KEY_CODE_MINUS                  uint32 = 84
	cXTK_KEY_CODE_MULTIPLY               uint32 = 67
	cXTK_KEY_CODE_N                      uint32 = 44
	cXTK_KEY_CODE_NONE                   uint32 = 0
	cXTK_KEY_CODE_NUMPAD0                uint32 = 57
	cXTK_KEY_CODE_NUMPAD1                uint32 = 58
	cXTK_KEY_CODE_NUMPAD2                uint32 = 59
	cXTK_KEY_CODE_NUMPAD3                uint32 = 60
	cXTK_KEY_CODE_NUMPAD4                uint32 = 61
	cXTK_KEY_CODE_NUMPAD5                uint32 = 62
	cXTK_KEY_CODE_NUMPAD6                uint32 = 63
	cXTK_KEY_CODE_NUMPAD7                uint32 = 64
	cXTK_KEY_CODE_NUMPAD8                uint32 = 65
	cXTK_KEY_CODE_NUMPAD9                uint32 = 66
	cXTK_KEY_CODE_O                      uint32 = 45
	cXTK_KEY_CODE_P                      uint32 = 46
	cXTK_KEY_CODE_PAGE_DOWN              uint32 = 12
	cXTK_KEY_CODE_PAGE_UP                uint32 = 11
	cXTK_KEY_CODE_PERIOD                 uint32 = 92
	cXTK_KEY_CODE_Q                      uint32 = 47
	cXTK_KEY_CODE_QUOTE                  uint32 = 90
	cXTK_KEY_CODE_R                      uint32 = 48
	cXTK_KEY_CODE_RIGHT                  uint32 = 17
	cXTK_KEY_CODE_S                      uint32 = 49
	cXTK_KEY_CODE_SEMICOLON              uint32 = 89
	cXTK_KEY_CODE_SHIFT                  uint32 = 4
	cXTK_KEY_CODE_SLASH                  uint32 = 93
	cXTK_KEY_CODE_SPACE                  uint32 = 10
	cXTK_KEY_CODE_SUBTRACT               uint32 = 69
	cXTK_KEY_CODE_T                      uint32 = 50
	cXTK_KEY_CODE_TAB                    uint32 = 2
	cXTK_KEY_CODE_U                      uint32 = 51
	cXTK_KEY_CODE_UP                     uint32 = 16
	cXTK_KEY_CODE_V                      uint32 = 52
	cXTK_KEY_CODE_W                      uint32 = 53
	cXTK_KEY_CODE_X                      uint32 = 54
	cXTK_KEY_CODE_Y                      uint32 = 55
	cXTK_KEY_CODE_Z                      uint32 = 56
	cXTK_LABEL_BOTTOM                    uint32 = 0
	cXTK_LABEL_COLLAPSED                 uint32 = 2
	cXTK_LABEL_RIGHT                     uint32 = 1
	cXTK_LANDMARK_CUSTOM                 uint32 = 1
	cXTK_LANDMARK_FORM                   uint32 = 2
	cXTK_LANDMARK_MAIN                   uint32 = 3
	cXTK_LANDMARK_NAVIGATION             uint32 = 4
	cXTK_LANDMARK_NONE                   uint32 = 0
	cXTK_LANDMARK_SEARCH                 uint32 = 5
	cXTK_LIST_SELECT_EXTENDED            uint32 = 3
	cXTK_LIST_SELECT_MULTIPLE            uint32 = 2
	cXTK_LIST_SELECT_NONE                uint32 = 1
	cXTK_LIST_SELECT_SINGLE              uint32 = 0
	cXTK_LIVE_ASSERTIVE                  uint32 = 2
	cXTK_LIVE_OFF                        uint32 = 0
	cXTK_LIVE_POLITE                     uint32 = 1
	cXTK_NAV_BACK_AUTO                   uint32 = 0
	cXTK_NAV_BACK_COLLAPSED              uint32 = 2
	cXTK_NAV_BACK_VISIBLE                uint32 = 1
	cXTK_NAV_CHILD                       uint32 = 4
	cXTK_NAV_FOOTER                      uint32 = 3
	cXTK_NAV_FOOTER_HEADER               uint32 = 5
	cXTK_NAV_HEADER                      uint32 = 1
	cXTK_NAV_ITEM                        uint32 = 0
	cXTK_NAV_PANE_AUTO                   uint32 = 0
	cXTK_NAV_PANE_LEFT                   uint32 = 1
	cXTK_NAV_PANE_LEFT_COMPACT           uint32 = 3
	cXTK_NAV_PANE_LEFT_MINIMAL           uint32 = 4
	cXTK_NAV_PANE_TOP                    uint32 = 2
	cXTK_NAV_SEPARATOR                   uint32 = 2
	cXTK_NAV_SLOT_CONTENT                uint32 = 0
	cXTK_NAV_SLOT_CONTENT_OVERLAY        uint32 = 9
	cXTK_NAV_SLOT_CUSTOM                 uint32 = 2
	cXTK_NAV_SLOT_FOOTER                 uint32 = 3
	cXTK_NAV_SLOT_HEADER                 uint32 = 1
	cXTK_NAV_SLOT_PAGE_HEADER            uint32 = 8
	cXTK_NAV_SLOT_SEARCH                 uint32 = 4
	cXTK_NAV_TITLE_BAR_COMPACT           uint32 = 1
	cXTK_NAV_TITLE_BAR_NONE              uint32 = 0
	cXTK_NAV_TITLE_BAR_TALL              uint32 = 2
	cXTK_NAV_TRANSITION_DRILL_IN         uint32 = 4
	cXTK_NAV_TRANSITION_ENTRANCE         uint32 = 0
	cXTK_NAV_TRANSITION_SLIDE_BOTTOM     uint32 = 3
	cXTK_NAV_TRANSITION_SLIDE_LEFT       uint32 = 2
	cXTK_NAV_TRANSITION_SLIDE_RIGHT      uint32 = 1
	cXTK_NAV_TRANSITION_SUPPRESS         uint32 = 5
	cXTK_OVERFLOW_BUTTON_AUTO            uint32 = 0
	cXTK_OVERFLOW_BUTTON_COLLAPSED       uint32 = 2
	cXTK_OVERFLOW_BUTTON_VISIBLE         uint32 = 1
	cXTK_PAGER_BUTTON_HIDDEN             uint32 = 2
	cXTK_PAGER_BUTTON_HIDDEN_ON_EDGE     uint32 = 1
	cXTK_PAGER_BUTTON_VISIBLE            uint32 = 0
	cXTK_PAGER_DISPLAY_AUTO              uint32 = 0
	cXTK_PAGER_DISPLAY_BUTTON_PANEL      uint32 = 3
	cXTK_PAGER_DISPLAY_COMBO_BOX         uint32 = 1
	cXTK_PAGER_DISPLAY_NUMBER_BOX        uint32 = 2
	cXTK_PIPS_NAV_COLLAPSED              uint32 = 0
	cXTK_PIPS_NAV_ON_HOVER               uint32 = 2
	cXTK_PIPS_NAV_VISIBLE                uint32 = 1
	cXTK_PROGRESS_ERROR                  uint32 = 2
	cXTK_PROGRESS_NORMAL                 uint32 = 0
	cXTK_PROGRESS_PAUSED                 uint32 = 1
	cXTK_PROP_A11Y_ACCELERATOR           uint32 = 174
	cXTK_PROP_A11Y_ACCESS_KEY            uint32 = 175
	cXTK_PROP_A11Y_CONTROLLED            uint32 = 193
	cXTK_PROP_A11Y_CONTROL_TYPE          uint32 = 173
	cXTK_PROP_A11Y_CULTURE               uint32 = 188
	cXTK_PROP_A11Y_DATA_VALID            uint32 = 182
	cXTK_PROP_A11Y_DESCRIBED_BY          uint32 = 190
	cXTK_PROP_A11Y_DESCRIPTION           uint32 = 170
	cXTK_PROP_A11Y_DIALOG                uint32 = 184
	cXTK_PROP_A11Y_FLOWS_FROM            uint32 = 192
	cXTK_PROP_A11Y_FLOWS_TO              uint32 = 191
	cXTK_PROP_A11Y_HEADING               uint32 = 179
	cXTK_PROP_A11Y_HELP                  uint32 = 169
	cXTK_PROP_A11Y_ID                    uint32 = 168
	cXTK_PROP_A11Y_ITEM_STATUS           uint32 = 171
	cXTK_PROP_A11Y_ITEM_TYPE             uint32 = 172
	cXTK_PROP_A11Y_LABELED_BY            uint32 = 189
	cXTK_PROP_A11Y_LANDMARK              uint32 = 176
	cXTK_PROP_A11Y_LANDMARK_NAME         uint32 = 177
	cXTK_PROP_A11Y_LEVEL                 uint32 = 187
	cXTK_PROP_A11Y_LIVE                  uint32 = 178
	cXTK_PROP_A11Y_NAME                  uint32 = 167
	cXTK_PROP_A11Y_PERIPHERAL            uint32 = 183
	cXTK_PROP_A11Y_POSITION              uint32 = 185
	cXTK_PROP_A11Y_REQUIRED              uint32 = 181
	cXTK_PROP_A11Y_SIZE                  uint32 = 186
	cXTK_PROP_A11Y_VIEW                  uint32 = 180
	cXTK_PROP_ACCELERATOR_TEXT           uint32 = 156
	cXTK_PROP_ACTION_ACCENT              uint32 = 92
	cXTK_PROP_ACTION_TEXT                uint32 = 77
	cXTK_PROP_ADD_VISIBLE                uint32 = 109
	cXTK_PROP_ALIGN_ITEMS                uint32 = 15
	cXTK_PROP_ALIGN_SELF                 uint32 = 5
	cXTK_PROP_ALPHA_ENABLED              uint32 = 130
	cXTK_PROP_ALWAYS_SHOW_HEADER         uint32 = 201
	cXTK_PROP_BACK_DISABLED              uint32 = 98
	cXTK_PROP_BADGE_GLYPH                uint32 = 81
	cXTK_PROP_BADGE_IMAGE_SOURCE         uint32 = 196
	cXTK_PROP_BADGE_MODE                 uint32 = 82
	cXTK_PROP_BADGE_TEXT                 uint32 = 197
	cXTK_PROP_BADGE_VALUE                uint32 = 83
	cXTK_PROP_BUTTON_STYLE               uint32 = 29
	cXTK_PROP_CANVAS_DL                  uint32 = 229
	cXTK_PROP_CHECKED                    uint32 = 30
	cXTK_PROP_CLEAR_ENABLED              uint32 = 97
	cXTK_PROP_CLOCK                      uint32 = 127
	cXTK_PROP_CLOSABLE                   uint32 = 60
	cXTK_PROP_CLOSED_DISPLAY_MODE        uint32 = 148
	cXTK_PROP_CLOSE_TEXT                 uint32 = 76
	cXTK_PROP_COLOR                      uint32 = 129
	cXTK_PROP_COLUMN_COUNT               uint32 = 49
	cXTK_PROP_COMPACT_PANE_LENGTH        uint32 = 104
	cXTK_PROP_CONTENT_HEIGHT             uint32 = 56
	cXTK_PROP_CONTENT_WIDTH              uint32 = 55
	cXTK_PROP_DATE                       uint32 = 120
	cXTK_PROP_DEFAULT_LABEL_POSITION     uint32 = 149
	cXTK_PROP_DIALOG_DEFAULT_BUTTON      uint32 = 195
	cXTK_PROP_DISPLAY_MODE               uint32 = 84
	cXTK_PROP_DRAG_FILES                 uint32 = 159
	cXTK_PROP_DRAG_TEXT                  uint32 = 158
	cXTK_PROP_DROP_OPERATION             uint32 = 157
	cXTK_PROP_DYNAMIC_OVERFLOW           uint32 = 151
	cXTK_PROP_DYNAMIC_OVERFLOW_ORDER     uint32 = 154
	cXTK_PROP_ENABLED                    uint32 = 12
	cXTK_PROP_EXPANDED                   uint32 = 54
	cXTK_PROP_FILL                       uint32 = 22
	cXTK_PROP_FILL_RULE                  uint32 = 250
	cXTK_PROP_FIRST_BUTTON               uint32 = 87
	cXTK_PROP_FIRST_DAY                  uint32 = 126
	cXTK_PROP_FIT_HEIGHT                 uint32 = 24
	cXTK_PROP_FIT_WIDTH                  uint32 = 23
	cXTK_PROP_FLAT                       uint32 = 152
	cXTK_PROP_FLOW_DIRECTION             uint32 = 166
	cXTK_PROP_FONT_FAMILY                uint32 = 222
	cXTK_PROP_FONT_SIZE                  uint32 = 25
	cXTK_PROP_FONT_WEIGHT                uint32 = 26
	cXTK_PROP_FOREGROUND                 uint32 = 28
	cXTK_PROP_FRAME_BACK                 uint32 = 220
	cXTK_PROP_FRAME_PAGE_KEY             uint32 = 221
	cXTK_PROP_FRAME_TRANSITION           uint32 = 219
	cXTK_PROP_GAP                        uint32 = 17
	cXTK_PROP_GROW                       uint32 = 3
	cXTK_PROP_HEADER                     uint32 = 119
	cXTK_PROP_HEIGHT                     uint32 = 2
	cXTK_PROP_HIDE_ENDS                  uint32 = 194
	cXTK_PROP_HIDE_SPIN                  uint32 = 100
	cXTK_PROP_ICON                       uint32 = 13
	cXTK_PROP_IMAGE_SOURCE               uint32 = 36
	cXTK_PROP_IMAGE_STRETCH              uint32 = 37
	cXTK_PROP_INDETERMINATE              uint32 = 38
	cXTK_PROP_INDICATOR_MODE             uint32 = 111
	cXTK_PROP_INITIALS                   uint32 = 80
	cXTK_PROP_INITIAL_VALUE              uint32 = 107
	cXTK_PROP_INTEGRATE_WINDOW           uint32 = 99
	cXTK_PROP_IS_EDITABLE                uint32 = 118
	cXTK_PROP_IS_GROUP                   uint32 = 95
	cXTK_PROP_IS_RANGE                   uint32 = 115
	cXTK_PROP_IS_STICKY                  uint32 = 147
	cXTK_PROP_IS_THREE_STATE             uint32 = 113
	cXTK_PROP_ITEM_COUNT                 uint32 = 45
	cXTK_PROP_ITEM_HEIGHT                uint32 = 47
	cXTK_PROP_ITEM_INVOKED_ENABLED       uint32 = 51
	cXTK_PROP_ITEM_WIDTH                 uint32 = 48
	cXTK_PROP_JUSTIFY_CONTENT            uint32 = 16
	cXTK_PROP_LABEL_POSITION             uint32 = 155
	cXTK_PROP_LANG                       uint32 = 224
	cXTK_PROP_LARGE_CHANGE               uint32 = 71
	cXTK_PROP_LAST_BUTTON                uint32 = 90
	cXTK_PROP_LIGHT_DISMISS              uint32 = 94
	cXTK_PROP_LINE_X1                    uint32 = 245
	cXTK_PROP_LINE_X2                    uint32 = 247
	cXTK_PROP_LINE_Y1                    uint32 = 246
	cXTK_PROP_LINE_Y2                    uint32 = 248
	cXTK_PROP_MARGIN_BOTTOM              uint32 = 9
	cXTK_PROP_MARGIN_LEFT                uint32 = 6
	cXTK_PROP_MARGIN_RIGHT               uint32 = 8
	cXTK_PROP_MARGIN_TOP                 uint32 = 7
	cXTK_PROP_MAX_DATE                   uint32 = 125
	cXTK_PROP_MAX_F32                    uint32 = 32
	cXTK_PROP_MAX_F64                    uint32 = 41
	cXTK_PROP_MAX_LINES                  uint32 = 136
	cXTK_PROP_MAX_VISIBLE                uint32 = 52
	cXTK_PROP_MAX_WIDTH                  uint32 = 144
	cXTK_PROP_MAX_YEAR                   uint32 = 123
	cXTK_PROP_MESSAGE                    uint32 = 58
	cXTK_PROP_MINUTE_INCREMENT           uint32 = 128
	cXTK_PROP_MIN_DATE                   uint32 = 124
	cXTK_PROP_MIN_F32                    uint32 = 31
	cXTK_PROP_MIN_F64                    uint32 = 40
	cXTK_PROP_MIN_WIDTH                  uint32 = 143
	cXTK_PROP_MIN_YEAR                   uint32 = 122
	cXTK_PROP_MIRROR_RTL                 uint32 = 223
	cXTK_PROP_MORE_BUTTON_VISIBLE        uint32 = 131
	cXTK_PROP_MULTILINE                  uint32 = 135
	cXTK_PROP_NAV_BACK_BUTTON            uint32 = 202
	cXTK_PROP_NAV_BACK_ENABLED           uint32 = 203
	cXTK_PROP_NAV_SLOT                   uint32 = 200
	cXTK_PROP_NAV_VISIBILITY             uint32 = 53
	cXTK_PROP_NEXT_BUTTON                uint32 = 89
	cXTK_PROP_NINE_GRID_BOTTOM           uint32 = 165
	cXTK_PROP_NINE_GRID_LEFT             uint32 = 162
	cXTK_PROP_NINE_GRID_RIGHT            uint32 = 164
	cXTK_PROP_NINE_GRID_TOP              uint32 = 163
	cXTK_PROP_OPEN                       uint32 = 57
	cXTK_PROP_OPEN_PANE_LENGTH           uint32 = 103
	cXTK_PROP_ORIENTATION                uint32 = 14
	cXTK_PROP_OVERFLOW_BUTTON_VISIBILITY uint32 = 150
	cXTK_PROP_PADDING_BOTTOM             uint32 = 21
	cXTK_PROP_PADDING_LEFT               uint32 = 18
	cXTK_PROP_PADDING_RIGHT              uint32 = 20
	cXTK_PROP_PADDING_TOP                uint32 = 19
	cXTK_PROP_PANE_PLACEMENT             uint32 = 91
	cXTK_PROP_PANE_TITLE                 uint32 = 199
	cXTK_PROP_PATH_DATA                  uint32 = 251
	cXTK_PROP_PLACEHOLDER                uint32 = 35
	cXTK_PROP_PLACEHOLDER_F64            uint32 = 106
	cXTK_PROP_PLACEMENT                  uint32 = 85
	cXTK_PROP_PLACEMENT_MARGIN           uint32 = 105
	cXTK_PROP_PREFIX                     uint32 = 78
	cXTK_PROP_PREVIOUS_BUTTON            uint32 = 88
	cXTK_PROP_PRIMARY_TEXT               uint32 = 74
	cXTK_PROP_PROGRESS_ACTIVE            uint32 = 133
	cXTK_PROP_PROGRESS_BORDER_WIDTH      uint32 = 134
	cXTK_PROP_PROGRESS_STATE             uint32 = 114
	cXTK_PROP_PULL_DIRECTION             uint32 = 61
	cXTK_PROP_RADIUS_X                   uint32 = 243
	cXTK_PROP_RADIUS_Y                   uint32 = 244
	cXTK_PROP_RANGE_END                  uint32 = 117
	cXTK_PROP_RANGE_START                uint32 = 116
	cXTK_PROP_READ_ONLY                  uint32 = 96
	cXTK_PROP_REALIZED_FIRST             uint32 = 140
	cXTK_PROP_RECTANGLE_SELECTION        uint32 = 161
	cXTK_PROP_REFRESHING                 uint32 = 64
	cXTK_PROP_RESIZABLE                  uint32 = 145
	cXTK_PROP_SCROLL_X                   uint32 = 141
	cXTK_PROP_SCROLL_Y                   uint32 = 142
	cXTK_PROP_SECONDARY                  uint32 = 153
	cXTK_PROP_SECONDARY_TEXT             uint32 = 75
	cXTK_PROP_SELECTABLE                 uint32 = 139
	cXTK_PROP_SELECTED                   uint32 = 44
	cXTK_PROP_SELECTED_INDEX             uint32 = 43
	cXTK_PROP_SELECTED_RANGES            uint32 = 228
	cXTK_PROP_SELECTION_MODE             uint32 = 50
	cXTK_PROP_SETTINGS_VISIBLE           uint32 = 198
	cXTK_PROP_SEVERITY                   uint32 = 59
	cXTK_PROP_SHAPE_FILL                 uint32 = 230
	cXTK_PROP_SHAPE_FILL_GRAD            uint32 = 231
	cXTK_PROP_SHAPE_POINTS               uint32 = 249
	cXTK_PROP_SHAPE_STRETCH              uint32 = 242
	cXTK_PROP_SHAPE_STROKE               uint32 = 232
	cXTK_PROP_SHAPE_STROKE_GRAD          uint32 = 233
	cXTK_PROP_SHOULD_LOOP                uint32 = 112
	cXTK_PROP_SHOW_BACK                  uint32 = 101
	cXTK_PROP_SHOW_PANE_TOGGLE           uint32 = 102
	cXTK_PROP_SHRINK                     uint32 = 4
	cXTK_PROP_SLIDER_SNAPS_TO            uint32 = 69
	cXTK_PROP_SMALL_CHANGE               uint32 = 70
	cXTK_PROP_SORT_DIRECTION             uint32 = 146
	cXTK_PROP_SPECTRUM                   uint32 = 132
	cXTK_PROP_STEP_F32                   uint32 = 34
	cXTK_PROP_STEP_F64                   uint32 = 42
	cXTK_PROP_STROKE_DASH_ARRAY          uint32 = 241
	cXTK_PROP_STROKE_DASH_CAP            uint32 = 238
	cXTK_PROP_STROKE_DASH_OFFSET         uint32 = 240
	cXTK_PROP_STROKE_END_CAP             uint32 = 237
	cXTK_PROP_STROKE_JOIN                uint32 = 239
	cXTK_PROP_STROKE_MITER_LIMIT         uint32 = 235
	cXTK_PROP_STROKE_START_CAP           uint32 = 236
	cXTK_PROP_STROKE_WIDTH               uint32 = 234
	cXTK_PROP_SUBTITLE                   uint32 = 73
	cXTK_PROP_SUFFIX                     uint32 = 79
	cXTK_PROP_TAB_INDEX                  uint32 = 226
	cXTK_PROP_TAB_NAV                    uint32 = 227
	cXTK_PROP_TAB_STOP                   uint32 = 225
	cXTK_PROP_TAIL_VISIBILITY            uint32 = 86
	cXTK_PROP_TEXT                       uint32 = 10
	cXTK_PROP_TEXT_ALIGN                 uint32 = 27
	cXTK_PROP_TEXT_TRIM                  uint32 = 137
	cXTK_PROP_TEXT_WRAP                  uint32 = 138
	cXTK_PROP_THRESHOLD_RATIO            uint32 = 63
	cXTK_PROP_TICK_FREQUENCY             uint32 = 67
	cXTK_PROP_TICK_PLACEMENT             uint32 = 68
	cXTK_PROP_TIME                       uint32 = 121
	cXTK_PROP_TOOLTIP                    uint32 = 11
	cXTK_PROP_UNTARGETED                 uint32 = 93
	cXTK_PROP_URL                        uint32 = 108
	cXTK_PROP_VALUE_F32                  uint32 = 33
	cXTK_PROP_VALUE_F64                  uint32 = 39
	cXTK_PROP_VIEWPORT_SIZE              uint32 = 110
	cXTK_PROP_VISUALIZER_SIZE            uint32 = 62
	cXTK_PROP_WIDTH                      uint32 = 1
	cXTK_PROP_WRAP                       uint32 = 72
	cXTK_PULL_BOTTOM_TO_TOP              uint32 = 3
	cXTK_PULL_LEFT_TO_RIGHT              uint32 = 1
	cXTK_PULL_RIGHT_TO_LEFT              uint32 = 2
	cXTK_PULL_TOP_TO_BOTTOM              uint32 = 0
	cXTK_SCROLLBAR_INDICATOR_MOUSE       uint32 = 2
	cXTK_SCROLLBAR_INDICATOR_NONE        uint32 = 0
	cXTK_SCROLLBAR_INDICATOR_TOUCH       uint32 = 1
	cXTK_SLIDER_SNAP_STEP                uint32 = 0
	cXTK_SLIDER_SNAP_TICKS               uint32 = 1
	cXTK_SORT_ASCENDING                  uint32 = 1
	cXTK_SORT_DESCENDING                 uint32 = 2
	cXTK_SORT_NONE                       uint32 = 0
	cXTK_SPECTRUM_HUE_SATURATION         uint32 = 0
	cXTK_SPECTRUM_HUE_VALUE              uint32 = 1
	cXTK_SPECTRUM_SATURATION_VALUE       uint32 = 2
	cXTK_SPLITVIEW_COMPACT_INLINE        uint32 = 1
	cXTK_SPLITVIEW_COMPACT_OVERLAY       uint32 = 3
	cXTK_SPLITVIEW_INLINE                uint32 = 0
	cXTK_SPLITVIEW_LEFT                  uint32 = 0
	cXTK_SPLITVIEW_OVERLAY               uint32 = 2
	cXTK_SPLITVIEW_RIGHT                 uint32 = 1
	cXTK_STACK_COLUMN                    uint32 = 0
	cXTK_STACK_ROW                       uint32 = 1
	cXTK_STRETCH_FILL                    uint32 = 1
	cXTK_STRETCH_NONE                    uint32 = 0
	cXTK_STRETCH_UNIFORM                 uint32 = 2
	cXTK_STRETCH_UNIFORM_TO_FILL         uint32 = 3
	cXTK_TAB_NAV_CYCLE                   uint32 = 1
	cXTK_TAB_NAV_LOCAL                   uint32 = 0
	cXTK_TAB_NAV_ONCE                    uint32 = 2
	cXTK_TEXT_CENTER                     uint32 = 1
	cXTK_TEXT_JUSTIFY                    uint32 = 3
	cXTK_TEXT_LEFT                       uint32 = 0
	cXTK_TEXT_RIGHT                      uint32 = 2
	cXTK_THEME_TRANSITION_ADD_DELETE     uint32 = 2
	cXTK_THEME_TRANSITION_CONTENT        uint32 = 3
	cXTK_THEME_TRANSITION_ENTRANCE       uint32 = 1
	cXTK_THEME_TRANSITION_NONE           uint32 = 0
	cXTK_THEME_TRANSITION_POPUP          uint32 = 5
	cXTK_THEME_TRANSITION_REORDER        uint32 = 4
	cXTK_TICK_BOTTOM_RIGHT               uint32 = 2
	cXTK_TICK_INLINE                     uint32 = 0
	cXTK_TICK_NONE                       uint32 = 4
	cXTK_TICK_OUTSIDE                    uint32 = 3
	cXTK_TICK_TOP_LEFT                   uint32 = 1
	cXTK_TIP_PLACE_AUTO                  uint32 = 0
	cXTK_TIP_PLACE_BOTTOM                uint32 = 2
	cXTK_TIP_PLACE_BOTTOM_LEFT           uint32 = 8
	cXTK_TIP_PLACE_BOTTOM_RIGHT          uint32 = 7
	cXTK_TIP_PLACE_CENTER                uint32 = 13
	cXTK_TIP_PLACE_LEFT                  uint32 = 3
	cXTK_TIP_PLACE_LEFT_BOTTOM           uint32 = 10
	cXTK_TIP_PLACE_LEFT_TOP              uint32 = 9
	cXTK_TIP_PLACE_RIGHT                 uint32 = 4
	cXTK_TIP_PLACE_RIGHT_BOTTOM          uint32 = 12
	cXTK_TIP_PLACE_RIGHT_TOP             uint32 = 11
	cXTK_TIP_PLACE_TOP                   uint32 = 1
	cXTK_TIP_PLACE_TOP_LEFT              uint32 = 6
	cXTK_TIP_PLACE_TOP_RIGHT             uint32 = 5
	cXTK_TIP_TAIL_AUTO                   uint32 = 0
	cXTK_TIP_TAIL_COLLAPSED              uint32 = 2
	cXTK_TIP_TAIL_VISIBLE                uint32 = 1
	cXTK_TITLE_BAR_SLOT_CONTENT          uint32 = 6
	cXTK_TITLE_BAR_SLOT_LEFT_HEADER      uint32 = 5
	cXTK_TITLE_BAR_SLOT_RIGHT_HEADER     uint32 = 7
	cXTK_TREE_SELECT_MULTIPLE            uint32 = 2
	cXTK_TREE_SELECT_NONE                uint32 = 1
	cXTK_TREE_SELECT_SINGLE              uint32 = 0
	cXTK_TRIM_CHAR                       uint32 = 1
	cXTK_TRIM_CHAR_ELLIPSIS              uint32 = 2
	cXTK_TRIM_NONE                       uint32 = 0
	cXTK_TRIM_PATH_ELLIPSIS              uint32 = 5
	cXTK_TRIM_WORD                       uint32 = 3
	cXTK_TRIM_WORD_ELLIPSIS              uint32 = 4
)

type Direction uint32

const (
	DirectionInherit Direction = Direction(cXENT_DIRECTION_INHERIT)
	DirectionLtr     Direction = Direction(cXENT_DIRECTION_LTR)
	DirectionRtl     Direction = Direction(cXENT_DIRECTION_RTL)
)

type FlexAlign uint32

const (
	FlexAlignAuto     FlexAlign = FlexAlign(cXENT_FLEX_ALIGN_AUTO)
	FlexAlignStart    FlexAlign = FlexAlign(cXENT_FLEX_ALIGN_START)
	FlexAlignEnd      FlexAlign = FlexAlign(cXENT_FLEX_ALIGN_END)
	FlexAlignCenter   FlexAlign = FlexAlign(cXENT_FLEX_ALIGN_CENTER)
	FlexAlignStretch  FlexAlign = FlexAlign(cXENT_FLEX_ALIGN_STRETCH)
	FlexAlignBaseline FlexAlign = FlexAlign(cXENT_FLEX_ALIGN_BASELINE)
)

type FlexJustify uint32

const (
	FlexJustifyStart        FlexJustify = FlexJustify(cXENT_FLEX_JUSTIFY_START)
	FlexJustifyEnd          FlexJustify = FlexJustify(cXENT_FLEX_JUSTIFY_END)
	FlexJustifyCenter       FlexJustify = FlexJustify(cXENT_FLEX_JUSTIFY_CENTER)
	FlexJustifySpaceBetween FlexJustify = FlexJustify(cXENT_FLEX_JUSTIFY_SPACE_BETWEEN)
	FlexJustifySpaceAround  FlexJustify = FlexJustify(cXENT_FLEX_JUSTIFY_SPACE_AROUND)
	FlexJustifySpaceEvenly  FlexJustify = FlexJustify(cXENT_FLEX_JUSTIFY_SPACE_EVENLY)
)

type FlexWrap uint32

const (
	FlexWrapNoWrap FlexWrap = FlexWrap(cXENT_FLEX_NO_WRAP)
	FlexWrapWrap   FlexWrap = FlexWrap(cXENT_FLEX_WRAP)
)

type AccessView uint32

const (
	AccessViewContent AccessView = AccessView(cXTK_ACCESS_VIEW_CONTENT)
	AccessViewControl AccessView = AccessView(cXTK_ACCESS_VIEW_CONTROL)
	AccessViewRaw     AccessView = AccessView(cXTK_ACCESS_VIEW_RAW)
)

type AppBarMode uint32

const (
	AppBarModeCompact AppBarMode = AppBarMode(cXTK_APPBAR_COMPACT)
	AppBarModeMinimal AppBarMode = AppBarMode(cXTK_APPBAR_MINIMAL)
	AppBarModeHidden  AppBarMode = AppBarMode(cXTK_APPBAR_HIDDEN)
)

type BadgeMode uint32

const (
	BadgeModeDot    BadgeMode = BadgeMode(cXTK_BADGE_DOT)
	BadgeModeNumber BadgeMode = BadgeMode(cXTK_BADGE_NUMBER)
	BadgeModeIcon   BadgeMode = BadgeMode(cXTK_BADGE_ICON)
)

type ButtonStyle uint32

const (
	ButtonStyleStandard ButtonStyle = ButtonStyle(cXTK_BUTTON_STANDARD)
	ButtonStyleSubtle   ButtonStyle = ButtonStyle(cXTK_BUTTON_SUBTLE)
	ButtonStyleText     ButtonStyle = ButtonStyle(cXTK_BUTTON_TEXT)
	ButtonStyleAccent   ButtonStyle = ButtonStyle(cXTK_BUTTON_ACCENT)
)

type CalendarMode uint32

const (
	CalendarModeSingle   CalendarMode = CalendarMode(cXTK_CALENDAR_SINGLE)
	CalendarModeNone     CalendarMode = CalendarMode(cXTK_CALENDAR_NONE)
	CalendarModeMultiple CalendarMode = CalendarMode(cXTK_CALENDAR_MULTIPLE)
)

type Clock uint32

const (
	ClockSystem Clock = Clock(cXTK_CLOCK_SYSTEM)
	ClockH12    Clock = Clock(cXTK_CLOCK_12H)
	ClockH24    Clock = Clock(cXTK_CLOCK_24H)
)

type ConnectedKind uint32

const (
	ConnectedKindGravity ConnectedKind = ConnectedKind(cXTK_CONNECTED_GRAVITY)
	ConnectedKindDirect  ConnectedKind = ConnectedKind(cXTK_CONNECTED_DIRECT)
	ConnectedKindBasic   ConnectedKind = ConnectedKind(cXTK_CONNECTED_BASIC)
)

type DialogButton uint32

const (
	DialogButtonNone      DialogButton = DialogButton(cXTK_DIALOG_BUTTON_NONE)
	DialogButtonPrimary   DialogButton = DialogButton(cXTK_DIALOG_BUTTON_PRIMARY)
	DialogButtonSecondary DialogButton = DialogButton(cXTK_DIALOG_BUTTON_SECONDARY)
	DialogButtonClose     DialogButton = DialogButton(cXTK_DIALOG_BUTTON_CLOSE)
)

type DropOperation uint32

const (
	DropOperationNone DropOperation = DropOperation(cXTK_DROP_NONE)
	DropOperationCopy DropOperation = DropOperation(cXTK_DROP_COPY)
	DropOperationMove DropOperation = DropOperation(cXTK_DROP_MOVE)
	DropOperationLink DropOperation = DropOperation(cXTK_DROP_LINK)
)

type ElementLabel uint32

const (
	ElementLabelDefault   ElementLabel = ElementLabel(cXTK_ELEMENT_LABEL_DEFAULT)
	ElementLabelCollapsed ElementLabel = ElementLabel(cXTK_ELEMENT_LABEL_COLLAPSED)
)

type FillRule uint32

const (
	FillRuleEvenodd FillRule = FillRule(cXTK_FILL_EVENODD)
	FillRuleNonzero FillRule = FillRule(cXTK_FILL_NONZERO)
)

type FontWeight uint32

const (
	FontWeightInherit    FontWeight = FontWeight(cXTK_FONT_INHERIT)
	FontWeightThin       FontWeight = FontWeight(cXTK_FONT_THIN)
	FontWeightExtraLight FontWeight = FontWeight(cXTK_FONT_EXTRA_LIGHT)
	FontWeightLight      FontWeight = FontWeight(cXTK_FONT_LIGHT)
	FontWeightRegular    FontWeight = FontWeight(cXTK_FONT_REGULAR)
	FontWeightMedium     FontWeight = FontWeight(cXTK_FONT_MEDIUM)
	FontWeightSemiBold   FontWeight = FontWeight(cXTK_FONT_SEMI_BOLD)
	FontWeightBold       FontWeight = FontWeight(cXTK_FONT_BOLD)
	FontWeightExtraBold  FontWeight = FontWeight(cXTK_FONT_EXTRA_BOLD)
	FontWeightBlack      FontWeight = FontWeight(cXTK_FONT_BLACK)
)

type HeadingLevel uint32

const (
	HeadingLevelNone   HeadingLevel = HeadingLevel(cXTK_HEADING_NONE)
	HeadingLevelLevel1 HeadingLevel = HeadingLevel(cXTK_HEADING_LEVEL1)
	HeadingLevelLevel2 HeadingLevel = HeadingLevel(cXTK_HEADING_LEVEL2)
	HeadingLevelLevel3 HeadingLevel = HeadingLevel(cXTK_HEADING_LEVEL3)
	HeadingLevelLevel4 HeadingLevel = HeadingLevel(cXTK_HEADING_LEVEL4)
	HeadingLevelLevel5 HeadingLevel = HeadingLevel(cXTK_HEADING_LEVEL5)
	HeadingLevelLevel6 HeadingLevel = HeadingLevel(cXTK_HEADING_LEVEL6)
	HeadingLevelLevel7 HeadingLevel = HeadingLevel(cXTK_HEADING_LEVEL7)
	HeadingLevelLevel8 HeadingLevel = HeadingLevel(cXTK_HEADING_LEVEL8)
	HeadingLevelLevel9 HeadingLevel = HeadingLevel(cXTK_HEADING_LEVEL9)
)

type ImageStretch uint32

const (
	ImageStretchNone          ImageStretch = ImageStretch(cXTK_IMAGE_NONE)
	ImageStretchFill          ImageStretch = ImageStretch(cXTK_IMAGE_FILL)
	ImageStretchUniform       ImageStretch = ImageStretch(cXTK_IMAGE_UNIFORM)
	ImageStretchUniformToFill ImageStretch = ImageStretch(cXTK_IMAGE_UNIFORM_TO_FILL)
)

type InfoBarSeverity uint32

const (
	InfoBarSeverityInformational InfoBarSeverity = InfoBarSeverity(cXTK_INFOBAR_INFORMATIONAL)
	InfoBarSeveritySuccess       InfoBarSeverity = InfoBarSeverity(cXTK_INFOBAR_SUCCESS)
	InfoBarSeverityWarning       InfoBarSeverity = InfoBarSeverity(cXTK_INFOBAR_WARNING)
	InfoBarSeverityError         InfoBarSeverity = InfoBarSeverity(cXTK_INFOBAR_ERROR)
)

type KeyCode uint32

const (
	KeyCodeNone         KeyCode = KeyCode(cXTK_KEY_CODE_NONE)
	KeyCodeBackspace    KeyCode = KeyCode(cXTK_KEY_CODE_BACKSPACE)
	KeyCodeTab          KeyCode = KeyCode(cXTK_KEY_CODE_TAB)
	KeyCodeEnter        KeyCode = KeyCode(cXTK_KEY_CODE_ENTER)
	KeyCodeShift        KeyCode = KeyCode(cXTK_KEY_CODE_SHIFT)
	KeyCodeControl      KeyCode = KeyCode(cXTK_KEY_CODE_CONTROL)
	KeyCodeAlt          KeyCode = KeyCode(cXTK_KEY_CODE_ALT)
	KeyCodeMeta         KeyCode = KeyCode(cXTK_KEY_CODE_META)
	KeyCodeCapsLock     KeyCode = KeyCode(cXTK_KEY_CODE_CAPS_LOCK)
	KeyCodeEscape       KeyCode = KeyCode(cXTK_KEY_CODE_ESCAPE)
	KeyCodeSpace        KeyCode = KeyCode(cXTK_KEY_CODE_SPACE)
	KeyCodePageUp       KeyCode = KeyCode(cXTK_KEY_CODE_PAGE_UP)
	KeyCodePageDown     KeyCode = KeyCode(cXTK_KEY_CODE_PAGE_DOWN)
	KeyCodeEnd          KeyCode = KeyCode(cXTK_KEY_CODE_END)
	KeyCodeHome         KeyCode = KeyCode(cXTK_KEY_CODE_HOME)
	KeyCodeLeft         KeyCode = KeyCode(cXTK_KEY_CODE_LEFT)
	KeyCodeUp           KeyCode = KeyCode(cXTK_KEY_CODE_UP)
	KeyCodeRight        KeyCode = KeyCode(cXTK_KEY_CODE_RIGHT)
	KeyCodeDown         KeyCode = KeyCode(cXTK_KEY_CODE_DOWN)
	KeyCodeInsert       KeyCode = KeyCode(cXTK_KEY_CODE_INSERT)
	KeyCodeDelete       KeyCode = KeyCode(cXTK_KEY_CODE_DELETE)
	KeyCodeD0           KeyCode = KeyCode(cXTK_KEY_CODE_D0)
	KeyCodeD1           KeyCode = KeyCode(cXTK_KEY_CODE_D1)
	KeyCodeD2           KeyCode = KeyCode(cXTK_KEY_CODE_D2)
	KeyCodeD3           KeyCode = KeyCode(cXTK_KEY_CODE_D3)
	KeyCodeD4           KeyCode = KeyCode(cXTK_KEY_CODE_D4)
	KeyCodeD5           KeyCode = KeyCode(cXTK_KEY_CODE_D5)
	KeyCodeD6           KeyCode = KeyCode(cXTK_KEY_CODE_D6)
	KeyCodeD7           KeyCode = KeyCode(cXTK_KEY_CODE_D7)
	KeyCodeD8           KeyCode = KeyCode(cXTK_KEY_CODE_D8)
	KeyCodeD9           KeyCode = KeyCode(cXTK_KEY_CODE_D9)
	KeyCodeA            KeyCode = KeyCode(cXTK_KEY_CODE_A)
	KeyCodeB            KeyCode = KeyCode(cXTK_KEY_CODE_B)
	KeyCodeC            KeyCode = KeyCode(cXTK_KEY_CODE_C)
	KeyCodeD            KeyCode = KeyCode(cXTK_KEY_CODE_D)
	KeyCodeE            KeyCode = KeyCode(cXTK_KEY_CODE_E)
	KeyCodeF            KeyCode = KeyCode(cXTK_KEY_CODE_F)
	KeyCodeG            KeyCode = KeyCode(cXTK_KEY_CODE_G)
	KeyCodeH            KeyCode = KeyCode(cXTK_KEY_CODE_H)
	KeyCodeI            KeyCode = KeyCode(cXTK_KEY_CODE_I)
	KeyCodeJ            KeyCode = KeyCode(cXTK_KEY_CODE_J)
	KeyCodeK            KeyCode = KeyCode(cXTK_KEY_CODE_K)
	KeyCodeL            KeyCode = KeyCode(cXTK_KEY_CODE_L)
	KeyCodeM            KeyCode = KeyCode(cXTK_KEY_CODE_M)
	KeyCodeN            KeyCode = KeyCode(cXTK_KEY_CODE_N)
	KeyCodeO            KeyCode = KeyCode(cXTK_KEY_CODE_O)
	KeyCodeP            KeyCode = KeyCode(cXTK_KEY_CODE_P)
	KeyCodeQ            KeyCode = KeyCode(cXTK_KEY_CODE_Q)
	KeyCodeR            KeyCode = KeyCode(cXTK_KEY_CODE_R)
	KeyCodeS            KeyCode = KeyCode(cXTK_KEY_CODE_S)
	KeyCodeT            KeyCode = KeyCode(cXTK_KEY_CODE_T)
	KeyCodeU            KeyCode = KeyCode(cXTK_KEY_CODE_U)
	KeyCodeV            KeyCode = KeyCode(cXTK_KEY_CODE_V)
	KeyCodeW            KeyCode = KeyCode(cXTK_KEY_CODE_W)
	KeyCodeX            KeyCode = KeyCode(cXTK_KEY_CODE_X)
	KeyCodeY            KeyCode = KeyCode(cXTK_KEY_CODE_Y)
	KeyCodeZ            KeyCode = KeyCode(cXTK_KEY_CODE_Z)
	KeyCodeNumpad0      KeyCode = KeyCode(cXTK_KEY_CODE_NUMPAD0)
	KeyCodeNumpad1      KeyCode = KeyCode(cXTK_KEY_CODE_NUMPAD1)
	KeyCodeNumpad2      KeyCode = KeyCode(cXTK_KEY_CODE_NUMPAD2)
	KeyCodeNumpad3      KeyCode = KeyCode(cXTK_KEY_CODE_NUMPAD3)
	KeyCodeNumpad4      KeyCode = KeyCode(cXTK_KEY_CODE_NUMPAD4)
	KeyCodeNumpad5      KeyCode = KeyCode(cXTK_KEY_CODE_NUMPAD5)
	KeyCodeNumpad6      KeyCode = KeyCode(cXTK_KEY_CODE_NUMPAD6)
	KeyCodeNumpad7      KeyCode = KeyCode(cXTK_KEY_CODE_NUMPAD7)
	KeyCodeNumpad8      KeyCode = KeyCode(cXTK_KEY_CODE_NUMPAD8)
	KeyCodeNumpad9      KeyCode = KeyCode(cXTK_KEY_CODE_NUMPAD9)
	KeyCodeMultiply     KeyCode = KeyCode(cXTK_KEY_CODE_MULTIPLY)
	KeyCodeAdd          KeyCode = KeyCode(cXTK_KEY_CODE_ADD)
	KeyCodeSubtract     KeyCode = KeyCode(cXTK_KEY_CODE_SUBTRACT)
	KeyCodeDecimal      KeyCode = KeyCode(cXTK_KEY_CODE_DECIMAL)
	KeyCodeDivide       KeyCode = KeyCode(cXTK_KEY_CODE_DIVIDE)
	KeyCodeF1           KeyCode = KeyCode(cXTK_KEY_CODE_F1)
	KeyCodeF2           KeyCode = KeyCode(cXTK_KEY_CODE_F2)
	KeyCodeF3           KeyCode = KeyCode(cXTK_KEY_CODE_F3)
	KeyCodeF4           KeyCode = KeyCode(cXTK_KEY_CODE_F4)
	KeyCodeF5           KeyCode = KeyCode(cXTK_KEY_CODE_F5)
	KeyCodeF6           KeyCode = KeyCode(cXTK_KEY_CODE_F6)
	KeyCodeF7           KeyCode = KeyCode(cXTK_KEY_CODE_F7)
	KeyCodeF8           KeyCode = KeyCode(cXTK_KEY_CODE_F8)
	KeyCodeF9           KeyCode = KeyCode(cXTK_KEY_CODE_F9)
	KeyCodeF10          KeyCode = KeyCode(cXTK_KEY_CODE_F10)
	KeyCodeF11          KeyCode = KeyCode(cXTK_KEY_CODE_F11)
	KeyCodeF12          KeyCode = KeyCode(cXTK_KEY_CODE_F12)
	KeyCodeMinus        KeyCode = KeyCode(cXTK_KEY_CODE_MINUS)
	KeyCodeEqual        KeyCode = KeyCode(cXTK_KEY_CODE_EQUAL)
	KeyCodeBracketLeft  KeyCode = KeyCode(cXTK_KEY_CODE_BRACKET_LEFT)
	KeyCodeBracketRight KeyCode = KeyCode(cXTK_KEY_CODE_BRACKET_RIGHT)
	KeyCodeBackslash    KeyCode = KeyCode(cXTK_KEY_CODE_BACKSLASH)
	KeyCodeSemicolon    KeyCode = KeyCode(cXTK_KEY_CODE_SEMICOLON)
	KeyCodeQuote        KeyCode = KeyCode(cXTK_KEY_CODE_QUOTE)
	KeyCodeComma        KeyCode = KeyCode(cXTK_KEY_CODE_COMMA)
	KeyCodePeriod       KeyCode = KeyCode(cXTK_KEY_CODE_PERIOD)
	KeyCodeSlash        KeyCode = KeyCode(cXTK_KEY_CODE_SLASH)
	KeyCodeGrave        KeyCode = KeyCode(cXTK_KEY_CODE_GRAVE)
)

type LabelPosition uint32

const (
	LabelPositionBottom    LabelPosition = LabelPosition(cXTK_LABEL_BOTTOM)
	LabelPositionRight     LabelPosition = LabelPosition(cXTK_LABEL_RIGHT)
	LabelPositionCollapsed LabelPosition = LabelPosition(cXTK_LABEL_COLLAPSED)
)

type Landmark uint32

const (
	LandmarkNone       Landmark = Landmark(cXTK_LANDMARK_NONE)
	LandmarkCustom     Landmark = Landmark(cXTK_LANDMARK_CUSTOM)
	LandmarkForm       Landmark = Landmark(cXTK_LANDMARK_FORM)
	LandmarkMain       Landmark = Landmark(cXTK_LANDMARK_MAIN)
	LandmarkNavigation Landmark = Landmark(cXTK_LANDMARK_NAVIGATION)
	LandmarkSearch     Landmark = Landmark(cXTK_LANDMARK_SEARCH)
)

type LineCap uint32

const (
	LineCapFlat     LineCap = LineCap(cXTK_CAP_FLAT)
	LineCapRound    LineCap = LineCap(cXTK_CAP_ROUND)
	LineCapSquare   LineCap = LineCap(cXTK_CAP_SQUARE)
	LineCapTriangle LineCap = LineCap(cXTK_CAP_TRIANGLE)
)

type LineJoin uint32

const (
	LineJoinMiter LineJoin = LineJoin(cXTK_JOIN_MITER)
	LineJoinBevel LineJoin = LineJoin(cXTK_JOIN_BEVEL)
	LineJoinRound LineJoin = LineJoin(cXTK_JOIN_ROUND)
)

type ListSelMode uint32

const (
	ListSelModeSingle   ListSelMode = ListSelMode(cXTK_LIST_SELECT_SINGLE)
	ListSelModeNone     ListSelMode = ListSelMode(cXTK_LIST_SELECT_NONE)
	ListSelModeMultiple ListSelMode = ListSelMode(cXTK_LIST_SELECT_MULTIPLE)
	ListSelModeExtended ListSelMode = ListSelMode(cXTK_LIST_SELECT_EXTENDED)
)

type LiveSetting uint32

const (
	LiveSettingOff       LiveSetting = LiveSetting(cXTK_LIVE_OFF)
	LiveSettingPolite    LiveSetting = LiveSetting(cXTK_LIVE_POLITE)
	LiveSettingAssertive LiveSetting = LiveSetting(cXTK_LIVE_ASSERTIVE)
)

type NavBackButton uint32

const (
	NavBackButtonAuto      NavBackButton = NavBackButton(cXTK_NAV_BACK_AUTO)
	NavBackButtonVisible   NavBackButton = NavBackButton(cXTK_NAV_BACK_VISIBLE)
	NavBackButtonCollapsed NavBackButton = NavBackButton(cXTK_NAV_BACK_COLLAPSED)
)

type NavKind uint32

const (
	NavKindItem         NavKind = NavKind(cXTK_NAV_ITEM)
	NavKindHeader       NavKind = NavKind(cXTK_NAV_HEADER)
	NavKindSeparator    NavKind = NavKind(cXTK_NAV_SEPARATOR)
	NavKindFooter       NavKind = NavKind(cXTK_NAV_FOOTER)
	NavKindChild        NavKind = NavKind(cXTK_NAV_CHILD)
	NavKindFooterHeader NavKind = NavKind(cXTK_NAV_FOOTER_HEADER)
)

type NavPaneMode uint32

const (
	NavPaneModeAuto        NavPaneMode = NavPaneMode(cXTK_NAV_PANE_AUTO)
	NavPaneModeLeft        NavPaneMode = NavPaneMode(cXTK_NAV_PANE_LEFT)
	NavPaneModeTop         NavPaneMode = NavPaneMode(cXTK_NAV_PANE_TOP)
	NavPaneModeLeftCompact NavPaneMode = NavPaneMode(cXTK_NAV_PANE_LEFT_COMPACT)
	NavPaneModeLeftMinimal NavPaneMode = NavPaneMode(cXTK_NAV_PANE_LEFT_MINIMAL)
)

type NavSlot uint32

const (
	NavSlotContent        NavSlot = NavSlot(cXTK_NAV_SLOT_CONTENT)
	NavSlotHeader         NavSlot = NavSlot(cXTK_NAV_SLOT_HEADER)
	NavSlotCustom         NavSlot = NavSlot(cXTK_NAV_SLOT_CUSTOM)
	NavSlotFooter         NavSlot = NavSlot(cXTK_NAV_SLOT_FOOTER)
	NavSlotSearch         NavSlot = NavSlot(cXTK_NAV_SLOT_SEARCH)
	NavSlotPageHeader     NavSlot = NavSlot(cXTK_NAV_SLOT_PAGE_HEADER)
	NavSlotContentOverlay NavSlot = NavSlot(cXTK_NAV_SLOT_CONTENT_OVERLAY)
)

type NavTitleBar uint32

const (
	NavTitleBarNone    NavTitleBar = NavTitleBar(cXTK_NAV_TITLE_BAR_NONE)
	NavTitleBarCompact NavTitleBar = NavTitleBar(cXTK_NAV_TITLE_BAR_COMPACT)
	NavTitleBarTall    NavTitleBar = NavTitleBar(cXTK_NAV_TITLE_BAR_TALL)
)

type NavTransitionKind uint32

const (
	NavTransitionKindEntrance    NavTransitionKind = NavTransitionKind(cXTK_NAV_TRANSITION_ENTRANCE)
	NavTransitionKindSlideRight  NavTransitionKind = NavTransitionKind(cXTK_NAV_TRANSITION_SLIDE_RIGHT)
	NavTransitionKindSlideLeft   NavTransitionKind = NavTransitionKind(cXTK_NAV_TRANSITION_SLIDE_LEFT)
	NavTransitionKindSlideBottom NavTransitionKind = NavTransitionKind(cXTK_NAV_TRANSITION_SLIDE_BOTTOM)
	NavTransitionKindDrillIn     NavTransitionKind = NavTransitionKind(cXTK_NAV_TRANSITION_DRILL_IN)
	NavTransitionKindSuppress    NavTransitionKind = NavTransitionKind(cXTK_NAV_TRANSITION_SUPPRESS)
)

type OverflowButton uint32

const (
	OverflowButtonAuto      OverflowButton = OverflowButton(cXTK_OVERFLOW_BUTTON_AUTO)
	OverflowButtonVisible   OverflowButton = OverflowButton(cXTK_OVERFLOW_BUTTON_VISIBLE)
	OverflowButtonCollapsed OverflowButton = OverflowButton(cXTK_OVERFLOW_BUTTON_COLLAPSED)
)

type PagerButtonVis uint32

const (
	PagerButtonVisVisible      PagerButtonVis = PagerButtonVis(cXTK_PAGER_BUTTON_VISIBLE)
	PagerButtonVisHiddenOnEdge PagerButtonVis = PagerButtonVis(cXTK_PAGER_BUTTON_HIDDEN_ON_EDGE)
	PagerButtonVisHidden       PagerButtonVis = PagerButtonVis(cXTK_PAGER_BUTTON_HIDDEN)
)

type PagerDisplayMode uint32

const (
	PagerDisplayModeAuto        PagerDisplayMode = PagerDisplayMode(cXTK_PAGER_DISPLAY_AUTO)
	PagerDisplayModeComboBox    PagerDisplayMode = PagerDisplayMode(cXTK_PAGER_DISPLAY_COMBO_BOX)
	PagerDisplayModeNumberBox   PagerDisplayMode = PagerDisplayMode(cXTK_PAGER_DISPLAY_NUMBER_BOX)
	PagerDisplayModeButtonPanel PagerDisplayMode = PagerDisplayMode(cXTK_PAGER_DISPLAY_BUTTON_PANEL)
)

type PipsNavVis uint32

const (
	PipsNavVisCollapsed PipsNavVis = PipsNavVis(cXTK_PIPS_NAV_COLLAPSED)
	PipsNavVisVisible   PipsNavVis = PipsNavVis(cXTK_PIPS_NAV_VISIBLE)
	PipsNavVisOnHover   PipsNavVis = PipsNavVis(cXTK_PIPS_NAV_ON_HOVER)
)

type ProgressState uint32

const (
	ProgressStateNormal ProgressState = ProgressState(cXTK_PROGRESS_NORMAL)
	ProgressStatePaused ProgressState = ProgressState(cXTK_PROGRESS_PAUSED)
	ProgressStateError  ProgressState = ProgressState(cXTK_PROGRESS_ERROR)
)

type PullDirection uint32

const (
	PullDirectionTopToBottom PullDirection = PullDirection(cXTK_PULL_TOP_TO_BOTTOM)
	PullDirectionLeftToRight PullDirection = PullDirection(cXTK_PULL_LEFT_TO_RIGHT)
	PullDirectionRightToLeft PullDirection = PullDirection(cXTK_PULL_RIGHT_TO_LEFT)
	PullDirectionBottomToTop PullDirection = PullDirection(cXTK_PULL_BOTTOM_TO_TOP)
)

type ScrollBarIndicator uint32

const (
	ScrollBarIndicatorNone  ScrollBarIndicator = ScrollBarIndicator(cXTK_SCROLLBAR_INDICATOR_NONE)
	ScrollBarIndicatorTouch ScrollBarIndicator = ScrollBarIndicator(cXTK_SCROLLBAR_INDICATOR_TOUCH)
	ScrollBarIndicatorMouse ScrollBarIndicator = ScrollBarIndicator(cXTK_SCROLLBAR_INDICATOR_MOUSE)
)

type SliderSnap uint32

const (
	SliderSnapStep  SliderSnap = SliderSnap(cXTK_SLIDER_SNAP_STEP)
	SliderSnapTicks SliderSnap = SliderSnap(cXTK_SLIDER_SNAP_TICKS)
)

type SortDirection uint32

const (
	SortDirectionNone       SortDirection = SortDirection(cXTK_SORT_NONE)
	SortDirectionAscending  SortDirection = SortDirection(cXTK_SORT_ASCENDING)
	SortDirectionDescending SortDirection = SortDirection(cXTK_SORT_DESCENDING)
)

type Spectrum uint32

const (
	SpectrumHueSaturation   Spectrum = Spectrum(cXTK_SPECTRUM_HUE_SATURATION)
	SpectrumHueValue        Spectrum = Spectrum(cXTK_SPECTRUM_HUE_VALUE)
	SpectrumSaturationValue Spectrum = Spectrum(cXTK_SPECTRUM_SATURATION_VALUE)
)

type SplitViewDisplayMode uint32

const (
	SplitViewDisplayModeInline         SplitViewDisplayMode = SplitViewDisplayMode(cXTK_SPLITVIEW_INLINE)
	SplitViewDisplayModeCompactInline  SplitViewDisplayMode = SplitViewDisplayMode(cXTK_SPLITVIEW_COMPACT_INLINE)
	SplitViewDisplayModeOverlay        SplitViewDisplayMode = SplitViewDisplayMode(cXTK_SPLITVIEW_OVERLAY)
	SplitViewDisplayModeCompactOverlay SplitViewDisplayMode = SplitViewDisplayMode(cXTK_SPLITVIEW_COMPACT_OVERLAY)
)

type SplitViewPanePlacement uint32

const (
	SplitViewPanePlacementLeft  SplitViewPanePlacement = SplitViewPanePlacement(cXTK_SPLITVIEW_LEFT)
	SplitViewPanePlacementRight SplitViewPanePlacement = SplitViewPanePlacement(cXTK_SPLITVIEW_RIGHT)
)

type StackDirection uint32

const (
	StackDirectionColumn StackDirection = StackDirection(cXTK_STACK_COLUMN)
	StackDirectionRow    StackDirection = StackDirection(cXTK_STACK_ROW)
)

type Stretch uint32

const (
	StretchNone          Stretch = Stretch(cXTK_STRETCH_NONE)
	StretchFill          Stretch = Stretch(cXTK_STRETCH_FILL)
	StretchUniform       Stretch = Stretch(cXTK_STRETCH_UNIFORM)
	StretchUniformToFill Stretch = Stretch(cXTK_STRETCH_UNIFORM_TO_FILL)
)

type TabNav uint32

const (
	TabNavLocal TabNav = TabNav(cXTK_TAB_NAV_LOCAL)
	TabNavCycle TabNav = TabNav(cXTK_TAB_NAV_CYCLE)
	TabNavOnce  TabNav = TabNav(cXTK_TAB_NAV_ONCE)
)

type TeachingTipPlacement uint32

const (
	TeachingTipPlacementAuto        TeachingTipPlacement = TeachingTipPlacement(cXTK_TIP_PLACE_AUTO)
	TeachingTipPlacementTop         TeachingTipPlacement = TeachingTipPlacement(cXTK_TIP_PLACE_TOP)
	TeachingTipPlacementBottom      TeachingTipPlacement = TeachingTipPlacement(cXTK_TIP_PLACE_BOTTOM)
	TeachingTipPlacementLeft        TeachingTipPlacement = TeachingTipPlacement(cXTK_TIP_PLACE_LEFT)
	TeachingTipPlacementRight       TeachingTipPlacement = TeachingTipPlacement(cXTK_TIP_PLACE_RIGHT)
	TeachingTipPlacementTopRight    TeachingTipPlacement = TeachingTipPlacement(cXTK_TIP_PLACE_TOP_RIGHT)
	TeachingTipPlacementTopLeft     TeachingTipPlacement = TeachingTipPlacement(cXTK_TIP_PLACE_TOP_LEFT)
	TeachingTipPlacementBottomRight TeachingTipPlacement = TeachingTipPlacement(cXTK_TIP_PLACE_BOTTOM_RIGHT)
	TeachingTipPlacementBottomLeft  TeachingTipPlacement = TeachingTipPlacement(cXTK_TIP_PLACE_BOTTOM_LEFT)
	TeachingTipPlacementLeftTop     TeachingTipPlacement = TeachingTipPlacement(cXTK_TIP_PLACE_LEFT_TOP)
	TeachingTipPlacementLeftBottom  TeachingTipPlacement = TeachingTipPlacement(cXTK_TIP_PLACE_LEFT_BOTTOM)
	TeachingTipPlacementRightTop    TeachingTipPlacement = TeachingTipPlacement(cXTK_TIP_PLACE_RIGHT_TOP)
	TeachingTipPlacementRightBottom TeachingTipPlacement = TeachingTipPlacement(cXTK_TIP_PLACE_RIGHT_BOTTOM)
	TeachingTipPlacementCenter      TeachingTipPlacement = TeachingTipPlacement(cXTK_TIP_PLACE_CENTER)
)

type TeachingTipTail uint32

const (
	TeachingTipTailAuto      TeachingTipTail = TeachingTipTail(cXTK_TIP_TAIL_AUTO)
	TeachingTipTailVisible   TeachingTipTail = TeachingTipTail(cXTK_TIP_TAIL_VISIBLE)
	TeachingTipTailCollapsed TeachingTipTail = TeachingTipTail(cXTK_TIP_TAIL_COLLAPSED)
)

type TextAlign uint32

const (
	TextAlignLeft    TextAlign = TextAlign(cXTK_TEXT_LEFT)
	TextAlignCenter  TextAlign = TextAlign(cXTK_TEXT_CENTER)
	TextAlignRight   TextAlign = TextAlign(cXTK_TEXT_RIGHT)
	TextAlignJustify TextAlign = TextAlign(cXTK_TEXT_JUSTIFY)
)

type TextTrim uint32

const (
	TextTrimNone         TextTrim = TextTrim(cXTK_TRIM_NONE)
	TextTrimChar         TextTrim = TextTrim(cXTK_TRIM_CHAR)
	TextTrimCharEllipsis TextTrim = TextTrim(cXTK_TRIM_CHAR_ELLIPSIS)
	TextTrimWord         TextTrim = TextTrim(cXTK_TRIM_WORD)
	TextTrimWordEllipsis TextTrim = TextTrim(cXTK_TRIM_WORD_ELLIPSIS)
	TextTrimPathEllipsis TextTrim = TextTrim(cXTK_TRIM_PATH_ELLIPSIS)
)

type ThemeTransitionKind uint32

const (
	ThemeTransitionKindNone      ThemeTransitionKind = ThemeTransitionKind(cXTK_THEME_TRANSITION_NONE)
	ThemeTransitionKindEntrance  ThemeTransitionKind = ThemeTransitionKind(cXTK_THEME_TRANSITION_ENTRANCE)
	ThemeTransitionKindAddDelete ThemeTransitionKind = ThemeTransitionKind(cXTK_THEME_TRANSITION_ADD_DELETE)
	ThemeTransitionKindContent   ThemeTransitionKind = ThemeTransitionKind(cXTK_THEME_TRANSITION_CONTENT)
	ThemeTransitionKindReorder   ThemeTransitionKind = ThemeTransitionKind(cXTK_THEME_TRANSITION_REORDER)
	ThemeTransitionKindPopup     ThemeTransitionKind = ThemeTransitionKind(cXTK_THEME_TRANSITION_POPUP)
)

type TickPlacement uint32

const (
	TickPlacementInline      TickPlacement = TickPlacement(cXTK_TICK_INLINE)
	TickPlacementTopLeft     TickPlacement = TickPlacement(cXTK_TICK_TOP_LEFT)
	TickPlacementBottomRight TickPlacement = TickPlacement(cXTK_TICK_BOTTOM_RIGHT)
	TickPlacementOutside     TickPlacement = TickPlacement(cXTK_TICK_OUTSIDE)
	TickPlacementNone        TickPlacement = TickPlacement(cXTK_TICK_NONE)
)

type TitleBarSlot uint32

const (
	TitleBarSlotLeftHeader  TitleBarSlot = TitleBarSlot(cXTK_TITLE_BAR_SLOT_LEFT_HEADER)
	TitleBarSlotContent     TitleBarSlot = TitleBarSlot(cXTK_TITLE_BAR_SLOT_CONTENT)
	TitleBarSlotRightHeader TitleBarSlot = TitleBarSlot(cXTK_TITLE_BAR_SLOT_RIGHT_HEADER)
)

type TreeSelMode uint32

const (
	TreeSelModeSingle   TreeSelMode = TreeSelMode(cXTK_TREE_SELECT_SINGLE)
	TreeSelModeNone     TreeSelMode = TreeSelMode(cXTK_TREE_SELECT_NONE)
	TreeSelModeMultiple TreeSelMode = TreeSelMode(cXTK_TREE_SELECT_MULTIPLE)
)

func (a A11y) Name(v string) A11y {
	return a.with(cXTK_PROP_A11Y_NAME, strValue(v))
}
func (a A11y) Id(v string) A11y {
	return a.with(cXTK_PROP_A11Y_ID, strValue(v))
}
func (a A11y) Help(v string) A11y {
	return a.with(cXTK_PROP_A11Y_HELP, strValue(v))
}
func (a A11y) Desc(v string) A11y {
	return a.with(cXTK_PROP_A11Y_DESCRIPTION, strValue(v))
}
func (a A11y) Status(v string) A11y {
	return a.with(cXTK_PROP_A11Y_ITEM_STATUS, strValue(v))
}
func (a A11y) Item(v string) A11y {
	return a.with(cXTK_PROP_A11Y_ITEM_TYPE, strValue(v))
}
func (a A11y) Ctype(v string) A11y {
	return a.with(cXTK_PROP_A11Y_CONTROL_TYPE, strValue(v))
}
func (a A11y) Accel(v string) A11y {
	return a.with(cXTK_PROP_A11Y_ACCELERATOR, strValue(v))
}
func (a A11y) Key(v string) A11y {
	return a.with(cXTK_PROP_A11Y_ACCESS_KEY, strValue(v))
}
func (a A11y) Landmark(v Landmark) A11y {
	return a.with(cXTK_PROP_A11Y_LANDMARK, enumValue(uint32(v)))
}
func (a A11y) Landname(v string) A11y {
	return a.with(cXTK_PROP_A11Y_LANDMARK_NAME, strValue(v))
}
func (a A11y) Live(v LiveSetting) A11y {
	return a.with(cXTK_PROP_A11Y_LIVE, enumValue(uint32(v)))
}
func (a A11y) Heading(v HeadingLevel) A11y {
	return a.with(cXTK_PROP_A11Y_HEADING, enumValue(uint32(v)))
}
func (a A11y) View(v AccessView) A11y {
	return a.with(cXTK_PROP_A11Y_VIEW, enumValue(uint32(v)))
}
func (a A11y) Required(v bool) A11y {
	return a.with(cXTK_PROP_A11Y_REQUIRED, boolValue(v))
}
func (a A11y) Valid(v bool) A11y {
	return a.with(cXTK_PROP_A11Y_DATA_VALID, boolValue(v))
}
func (a A11y) Peripheral(v bool) A11y {
	return a.with(cXTK_PROP_A11Y_PERIPHERAL, boolValue(v))
}
func (a A11y) Dialog(v bool) A11y {
	return a.with(cXTK_PROP_A11Y_DIALOG, boolValue(v))
}
func (a A11y) Pos(v int) A11y {
	return a.with(cXTK_PROP_A11Y_POSITION, i32Value(int32(v)))
}
func (a A11y) Size(v int) A11y {
	return a.with(cXTK_PROP_A11Y_SIZE, i32Value(int32(v)))
}
func (a A11y) Level(v int) A11y {
	return a.with(cXTK_PROP_A11Y_LEVEL, i32Value(int32(v)))
}
func (a A11y) Culture(v int) A11y {
	return a.with(cXTK_PROP_A11Y_CULTURE, i32Value(int32(v)))
}
func (a A11y) Label(v string) A11y {
	return a.with(cXTK_PROP_A11Y_LABELED_BY, strValue(v))
}
func (a A11y) Described(v string) A11y {
	return a.with(cXTK_PROP_A11Y_DESCRIBED_BY, strValue(v))
}
func (a A11y) Flowsto(v string) A11y {
	return a.with(cXTK_PROP_A11Y_FLOWS_TO, strValue(v))
}
func (a A11y) Flowsfrom(v string) A11y {
	return a.with(cXTK_PROP_A11Y_FLOWS_FROM, strValue(v))
}
func (a A11y) Controls(v string) A11y {
	return a.with(cXTK_PROP_A11Y_CONTROLLED, strValue(v))
}

type ContainerEl struct{ el El }

func (c ContainerEl) asEl() El { return c.el }

func Container() ContainerEl {
	c := ContainerEl{el: newEl(cXTK_CTRL_CONTAINER)}
	return c
}
func (c ContainerEl) Key(key any) ContainerEl {
	c.el.key(hashAny(key))
	return c
}
func (c ContainerEl) Focus(token any) ContainerEl {
	c.el.focus(hashAny(token))
	return c
}
func (c ContainerEl) Child(kids ...Child) ContainerEl {
	c.el.attach(kids...)
	return c
}
func (c ContainerEl) Children(kids ...Child) ContainerEl {
	c.el.attach(kids...)
	return c
}
func (c ContainerEl) Extend(kids []Child) ContainerEl {
	c.el.attach(kids...)
	return c
}
func (c ContainerEl) ContextMenu(items ...Child) ContainerEl {
	c.el.ContextMenu(items...)
	return c
}
func (c ContainerEl) W(v float32) ContainerEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c ContainerEl) H(v float32) ContainerEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c ContainerEl) Grow(v float32) ContainerEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c ContainerEl) Shrink(v float32) ContainerEl {
	c.el.setF32(cXTK_PROP_SHRINK, v)
	return c
}
func (c ContainerEl) Alignself(v FlexAlign) ContainerEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c ContainerEl) Ml(v float32) ContainerEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c ContainerEl) Mt(v float32) ContainerEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c ContainerEl) Mr(v float32) ContainerEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ContainerEl) Mb(v float32) ContainerEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ContainerEl) Tip(v string) ContainerEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c ContainerEl) Lang(v string) ContainerEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c ContainerEl) Dir(v StackDirection) ContainerEl {
	c.el.setEnum(cXTK_PROP_ORIENTATION, uint32(v))
	return c
}
func (c ContainerEl) Items(v FlexAlign) ContainerEl {
	c.el.setEnum(cXTK_PROP_ALIGN_ITEMS, uint32(v))
	return c
}
func (c ContainerEl) Justify(v FlexJustify) ContainerEl {
	c.el.setEnum(cXTK_PROP_JUSTIFY_CONTENT, uint32(v))
	return c
}
func (c ContainerEl) Gap(v float32) ContainerEl {
	c.el.setF32(cXTK_PROP_GAP, v)
	return c
}
func (c ContainerEl) Pl(v float32) ContainerEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, v)
	return c
}
func (c ContainerEl) Pt(v float32) ContainerEl {
	c.el.setF32(cXTK_PROP_PADDING_TOP, v)
	return c
}
func (c ContainerEl) Pr(v float32) ContainerEl {
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, v)
	return c
}
func (c ContainerEl) Pb(v float32) ContainerEl {
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, v)
	return c
}
func (c ContainerEl) Fill(v bool) ContainerEl {
	c.el.setBool(cXTK_PROP_FILL, v)
	return c
}
func (c ContainerEl) Fitw(v bool) ContainerEl {
	c.el.setBool(cXTK_PROP_FIT_WIDTH, v)
	return c
}
func (c ContainerEl) Fith(v bool) ContainerEl {
	c.el.setBool(cXTK_PROP_FIT_HEIGHT, v)
	return c
}
func (c ContainerEl) Wrap(v FlexWrap) ContainerEl {
	c.el.setEnum(cXTK_PROP_WRAP, uint32(v))
	return c
}
func (c ContainerEl) Drop(v DropOperation) ContainerEl {
	c.el.setEnum(cXTK_PROP_DROP_OPERATION, uint32(v))
	return c
}
func (c ContainerEl) Dragtext(v string) ContainerEl {
	c.el.setStr(cXTK_PROP_DRAG_TEXT, v)
	return c
}
func (c ContainerEl) Dragfiles(v string) ContainerEl {
	c.el.setStr(cXTK_PROP_DRAG_FILES, v)
	return c
}
func (c ContainerEl) Flow(v Direction) ContainerEl {
	c.el.setEnum(cXTK_PROP_FLOW_DIRECTION, uint32(v))
	return c
}
func (c ContainerEl) Tabstop(v bool) ContainerEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c ContainerEl) Tabindex(v int) ContainerEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c ContainerEl) Tabnav(v TabNav) ContainerEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c ContainerEl) P(v float32) ContainerEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, v)
	c.el.setF32(cXTK_PROP_PADDING_TOP, v)
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, v)
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, v)
	return c
}
func (c ContainerEl) Px(v float32) ContainerEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, v)
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, v)
	return c
}
func (c ContainerEl) Py(v float32) ContainerEl {
	c.el.setF32(cXTK_PROP_PADDING_TOP, v)
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, v)
	return c
}
func (c ContainerEl) M(v float32) ContainerEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ContainerEl) Mx(v float32) ContainerEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ContainerEl) My(v float32) ContainerEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ContainerEl) Padding(l, t, r, b float32) ContainerEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, l)
	c.el.setF32(cXTK_PROP_PADDING_TOP, t)
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, r)
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, b)
	return c
}
func (c ContainerEl) Margin(l, t, r, b float32) ContainerEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c ContainerEl) A11y(a A11y) ContainerEl {
	c.el.a11y(a)
	return c
}
func (c ContainerEl) OnDraghover(f func(bool) Msg) ContainerEl {
	c.el.onBool(cXTK_EVENT_DRAG_HOVER, f)
	return c
}
func (c ContainerEl) OnDropfiles(f func(string) Msg) ContainerEl {
	c.el.onStr(cXTK_EVENT_DROP_FILES, f)
	return c
}
func (c ContainerEl) OnDroptext(f func(string) Msg) ContainerEl {
	c.el.onStr(cXTK_EVENT_DROP_TEXT, f)
	return c
}
func (c ContainerEl) OnDragcompleted(f func(int) Msg) ContainerEl {
	c.el.onI32(cXTK_EVENT_DRAG_COMPLETED, f)
	return c
}
func (c ContainerEl) OnKeydown(f func(KeyEvent) Msg) ContainerEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c ContainerEl) OnKeyup(f func(KeyEvent) Msg) ContainerEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type TextEl struct{ el El }

func (c TextEl) asEl() El { return c.el }

func Text(text string) TextEl {
	c := TextEl{el: newEl(cXTK_CTRL_TEXT)}
	c.el.setStr(cXTK_PROP_TEXT, text)
	return c
}
func (c TextEl) Key(key any) TextEl {
	c.el.key(hashAny(key))
	return c
}
func (c TextEl) Focus(token any) TextEl {
	c.el.focus(hashAny(token))
	return c
}
func (c TextEl) Child(kids ...Child) TextEl {
	c.el.attach(kids...)
	return c
}
func (c TextEl) Children(kids ...Child) TextEl {
	c.el.attach(kids...)
	return c
}
func (c TextEl) Extend(kids []Child) TextEl {
	c.el.attach(kids...)
	return c
}
func (c TextEl) ContextMenu(items ...Child) TextEl {
	c.el.ContextMenu(items...)
	return c
}
func (c TextEl) W(v float32) TextEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c TextEl) H(v float32) TextEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c TextEl) Grow(v float32) TextEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c TextEl) Alignself(v FlexAlign) TextEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c TextEl) Ml(v float32) TextEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c TextEl) Mt(v float32) TextEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c TextEl) Mr(v float32) TextEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c TextEl) Mb(v float32) TextEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TextEl) Tip(v string) TextEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c TextEl) Lang(v string) TextEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c TextEl) Fontsize(v float32) TextEl {
	c.el.setF32(cXTK_PROP_FONT_SIZE, v)
	return c
}
func (c TextEl) Fontweight(v FontWeight) TextEl {
	c.el.setEnum(cXTK_PROP_FONT_WEIGHT, uint32(v))
	return c
}
func (c TextEl) Textalign(v TextAlign) TextEl {
	c.el.setEnum(cXTK_PROP_TEXT_ALIGN, uint32(v))
	return c
}
func (c TextEl) Fg(v uint32) TextEl {
	c.el.setColor(cXTK_PROP_FOREGROUND, v)
	return c
}
func (c TextEl) Maxlines(v int) TextEl {
	c.el.setI32(cXTK_PROP_MAX_LINES, int32(v))
	return c
}
func (c TextEl) Trim(v TextTrim) TextEl {
	c.el.setEnum(cXTK_PROP_TEXT_TRIM, uint32(v))
	return c
}
func (c TextEl) Textwrap(v bool) TextEl {
	c.el.setBool(cXTK_PROP_TEXT_WRAP, v)
	return c
}
func (c TextEl) Selectable(v bool) TextEl {
	c.el.setBool(cXTK_PROP_SELECTABLE, v)
	return c
}
func (c TextEl) Fontfamily(v string) TextEl {
	c.el.setStr(cXTK_PROP_FONT_FAMILY, v)
	return c
}
func (c TextEl) Tabstop(v bool) TextEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c TextEl) Tabindex(v int) TextEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c TextEl) Tabnav(v TabNav) TextEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c TextEl) M(v float32) TextEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TextEl) Mx(v float32) TextEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c TextEl) My(v float32) TextEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TextEl) Margin(l, t, r, b float32) TextEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c TextEl) A11y(a A11y) TextEl {
	c.el.a11y(a)
	return c
}
func (c TextEl) OnKeydown(f func(KeyEvent) Msg) TextEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c TextEl) OnKeyup(f func(KeyEvent) Msg) TextEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type ButtonEl struct{ el El }

func (c ButtonEl) asEl() El { return c.el }

func Button(text string) ButtonEl {
	c := ButtonEl{el: newEl(cXTK_CTRL_BUTTON)}
	c.el.setStr(cXTK_PROP_TEXT, text)
	return c
}
func (c ButtonEl) Key(key any) ButtonEl {
	c.el.key(hashAny(key))
	return c
}
func (c ButtonEl) Focus(token any) ButtonEl {
	c.el.focus(hashAny(token))
	return c
}
func (c ButtonEl) Child(kids ...Child) ButtonEl {
	c.el.attach(kids...)
	return c
}
func (c ButtonEl) Children(kids ...Child) ButtonEl {
	c.el.attach(kids...)
	return c
}
func (c ButtonEl) Extend(kids []Child) ButtonEl {
	c.el.attach(kids...)
	return c
}
func (c ButtonEl) ContextMenu(items ...Child) ButtonEl {
	c.el.ContextMenu(items...)
	return c
}
func (c ButtonEl) W(v float32) ButtonEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c ButtonEl) H(v float32) ButtonEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c ButtonEl) Grow(v float32) ButtonEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c ButtonEl) Alignself(v FlexAlign) ButtonEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c ButtonEl) Ml(v float32) ButtonEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c ButtonEl) Mt(v float32) ButtonEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c ButtonEl) Mr(v float32) ButtonEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ButtonEl) Mb(v float32) ButtonEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ButtonEl) Tip(v string) ButtonEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c ButtonEl) Lang(v string) ButtonEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c ButtonEl) Enabled(v bool) ButtonEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c ButtonEl) Icon(v string) ButtonEl {
	c.el.setStr(cXTK_PROP_ICON, v)
	return c
}
func (c ButtonEl) Style(v ButtonStyle) ButtonEl {
	c.el.setEnum(cXTK_PROP_BUTTON_STYLE, uint32(v))
	return c
}
func (c ButtonEl) Tabstop(v bool) ButtonEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c ButtonEl) Tabindex(v int) ButtonEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c ButtonEl) Tabnav(v TabNav) ButtonEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c ButtonEl) M(v float32) ButtonEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ButtonEl) Mx(v float32) ButtonEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ButtonEl) My(v float32) ButtonEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ButtonEl) Margin(l, t, r, b float32) ButtonEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c ButtonEl) A11y(a A11y) ButtonEl {
	c.el.a11y(a)
	return c
}
func (c ButtonEl) OnInvoke(msg Msg) ButtonEl {
	c.el.onValue(cXTK_EVENT_INVOKE, msg)
	return c
}
func (c ButtonEl) OnKeydown(f func(KeyEvent) Msg) ButtonEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c ButtonEl) OnKeyup(f func(KeyEvent) Msg) ButtonEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type ToggleEl struct{ el El }

func (c ToggleEl) asEl() El { return c.el }

func Toggle(text string) ToggleEl {
	c := ToggleEl{el: newEl(cXTK_CTRL_TOGGLE)}
	c.el.setStr(cXTK_PROP_TEXT, text)
	return c
}
func (c ToggleEl) Key(key any) ToggleEl {
	c.el.key(hashAny(key))
	return c
}
func (c ToggleEl) Focus(token any) ToggleEl {
	c.el.focus(hashAny(token))
	return c
}
func (c ToggleEl) Child(kids ...Child) ToggleEl {
	c.el.attach(kids...)
	return c
}
func (c ToggleEl) Children(kids ...Child) ToggleEl {
	c.el.attach(kids...)
	return c
}
func (c ToggleEl) Extend(kids []Child) ToggleEl {
	c.el.attach(kids...)
	return c
}
func (c ToggleEl) ContextMenu(items ...Child) ToggleEl {
	c.el.ContextMenu(items...)
	return c
}
func (c ToggleEl) W(v float32) ToggleEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c ToggleEl) H(v float32) ToggleEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c ToggleEl) Grow(v float32) ToggleEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c ToggleEl) Alignself(v FlexAlign) ToggleEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c ToggleEl) Ml(v float32) ToggleEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c ToggleEl) Mt(v float32) ToggleEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c ToggleEl) Mr(v float32) ToggleEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ToggleEl) Mb(v float32) ToggleEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ToggleEl) Tip(v string) ToggleEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c ToggleEl) Lang(v string) ToggleEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c ToggleEl) Enabled(v bool) ToggleEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c ToggleEl) Checked(v bool) ToggleEl {
	c.el.setBool(cXTK_PROP_CHECKED, v)
	return c
}
func (c ToggleEl) Tabstop(v bool) ToggleEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c ToggleEl) Tabindex(v int) ToggleEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c ToggleEl) Tabnav(v TabNav) ToggleEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c ToggleEl) Icon(v string) ToggleEl {
	c.el.setStr(cXTK_PROP_ICON, v)
	return c
}
func (c ToggleEl) M(v float32) ToggleEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ToggleEl) Mx(v float32) ToggleEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ToggleEl) My(v float32) ToggleEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ToggleEl) Margin(l, t, r, b float32) ToggleEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c ToggleEl) A11y(a A11y) ToggleEl {
	c.el.a11y(a)
	return c
}
func (c ToggleEl) OnChange(f func(bool) Msg) ToggleEl {
	c.el.onBool(cXTK_EVENT_CHANGE_BOOL, f)
	return c
}
func (c ToggleEl) OnKeydown(f func(KeyEvent) Msg) ToggleEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c ToggleEl) OnKeyup(f func(KeyEvent) Msg) ToggleEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type CheckboxEl struct{ el El }

func (c CheckboxEl) asEl() El { return c.el }

func Checkbox(text string) CheckboxEl {
	c := CheckboxEl{el: newEl(cXTK_CTRL_CHECKBOX)}
	c.el.setStr(cXTK_PROP_TEXT, text)
	return c
}
func (c CheckboxEl) Key(key any) CheckboxEl {
	c.el.key(hashAny(key))
	return c
}
func (c CheckboxEl) Focus(token any) CheckboxEl {
	c.el.focus(hashAny(token))
	return c
}
func (c CheckboxEl) Child(kids ...Child) CheckboxEl {
	c.el.attach(kids...)
	return c
}
func (c CheckboxEl) Children(kids ...Child) CheckboxEl {
	c.el.attach(kids...)
	return c
}
func (c CheckboxEl) Extend(kids []Child) CheckboxEl {
	c.el.attach(kids...)
	return c
}
func (c CheckboxEl) ContextMenu(items ...Child) CheckboxEl {
	c.el.ContextMenu(items...)
	return c
}
func (c CheckboxEl) W(v float32) CheckboxEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c CheckboxEl) H(v float32) CheckboxEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c CheckboxEl) Grow(v float32) CheckboxEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c CheckboxEl) Alignself(v FlexAlign) CheckboxEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c CheckboxEl) Ml(v float32) CheckboxEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c CheckboxEl) Mt(v float32) CheckboxEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c CheckboxEl) Mr(v float32) CheckboxEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c CheckboxEl) Mb(v float32) CheckboxEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c CheckboxEl) Tip(v string) CheckboxEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c CheckboxEl) Lang(v string) CheckboxEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c CheckboxEl) Enabled(v bool) CheckboxEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c CheckboxEl) Checked(v bool) CheckboxEl {
	c.el.setBool(cXTK_PROP_CHECKED, v)
	return c
}
func (c CheckboxEl) Indeterminate(v bool) CheckboxEl {
	c.el.setBool(cXTK_PROP_INDETERMINATE, v)
	return c
}
func (c CheckboxEl) Threestate(v bool) CheckboxEl {
	c.el.setBool(cXTK_PROP_IS_THREE_STATE, v)
	return c
}
func (c CheckboxEl) Tabstop(v bool) CheckboxEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c CheckboxEl) Tabindex(v int) CheckboxEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c CheckboxEl) Tabnav(v TabNav) CheckboxEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c CheckboxEl) Icon(v string) CheckboxEl {
	c.el.setStr(cXTK_PROP_ICON, v)
	return c
}
func (c CheckboxEl) M(v float32) CheckboxEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c CheckboxEl) Mx(v float32) CheckboxEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c CheckboxEl) My(v float32) CheckboxEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c CheckboxEl) Margin(l, t, r, b float32) CheckboxEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c CheckboxEl) A11y(a A11y) CheckboxEl {
	c.el.a11y(a)
	return c
}
func (c CheckboxEl) OnChange(f func(bool) Msg) CheckboxEl {
	c.el.onBool(cXTK_EVENT_CHANGE_BOOL, f)
	return c
}
func (c CheckboxEl) OnState(f func(int) Msg) CheckboxEl {
	c.el.onI32(cXTK_EVENT_CHANGE_I32, f)
	return c
}
func (c CheckboxEl) OnKeydown(f func(KeyEvent) Msg) CheckboxEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c CheckboxEl) OnKeyup(f func(KeyEvent) Msg) CheckboxEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type RadioEl struct{ el El }

func (c RadioEl) asEl() El { return c.el }

func Radio(text string) RadioEl {
	c := RadioEl{el: newEl(cXTK_CTRL_RADIO)}
	c.el.setStr(cXTK_PROP_TEXT, text)
	return c
}
func (c RadioEl) Key(key any) RadioEl {
	c.el.key(hashAny(key))
	return c
}
func (c RadioEl) Focus(token any) RadioEl {
	c.el.focus(hashAny(token))
	return c
}
func (c RadioEl) Child(kids ...Child) RadioEl {
	c.el.attach(kids...)
	return c
}
func (c RadioEl) Children(kids ...Child) RadioEl {
	c.el.attach(kids...)
	return c
}
func (c RadioEl) Extend(kids []Child) RadioEl {
	c.el.attach(kids...)
	return c
}
func (c RadioEl) ContextMenu(items ...Child) RadioEl {
	c.el.ContextMenu(items...)
	return c
}
func (c RadioEl) W(v float32) RadioEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c RadioEl) H(v float32) RadioEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c RadioEl) Grow(v float32) RadioEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c RadioEl) Alignself(v FlexAlign) RadioEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c RadioEl) Ml(v float32) RadioEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c RadioEl) Mt(v float32) RadioEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c RadioEl) Mr(v float32) RadioEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c RadioEl) Mb(v float32) RadioEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c RadioEl) Tip(v string) RadioEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c RadioEl) Lang(v string) RadioEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c RadioEl) Enabled(v bool) RadioEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c RadioEl) Checked(v bool) RadioEl {
	c.el.setBool(cXTK_PROP_CHECKED, v)
	return c
}
func (c RadioEl) Tabstop(v bool) RadioEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c RadioEl) Tabindex(v int) RadioEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c RadioEl) Tabnav(v TabNav) RadioEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c RadioEl) Icon(v string) RadioEl {
	c.el.setStr(cXTK_PROP_ICON, v)
	return c
}
func (c RadioEl) M(v float32) RadioEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c RadioEl) Mx(v float32) RadioEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c RadioEl) My(v float32) RadioEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c RadioEl) Margin(l, t, r, b float32) RadioEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c RadioEl) A11y(a A11y) RadioEl {
	c.el.a11y(a)
	return c
}
func (c RadioEl) OnChange(f func(bool) Msg) RadioEl {
	c.el.onBool(cXTK_EVENT_CHANGE_BOOL, f)
	return c
}
func (c RadioEl) OnKeydown(f func(KeyEvent) Msg) RadioEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c RadioEl) OnKeyup(f func(KeyEvent) Msg) RadioEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type SwitchEl struct{ el El }

func (c SwitchEl) asEl() El { return c.el }

func Toggleswitch() SwitchEl {
	c := SwitchEl{el: newEl(cXTK_CTRL_SWITCH)}
	return c
}
func (c SwitchEl) Key(key any) SwitchEl {
	c.el.key(hashAny(key))
	return c
}
func (c SwitchEl) Focus(token any) SwitchEl {
	c.el.focus(hashAny(token))
	return c
}
func (c SwitchEl) Child(kids ...Child) SwitchEl {
	c.el.attach(kids...)
	return c
}
func (c SwitchEl) Children(kids ...Child) SwitchEl {
	c.el.attach(kids...)
	return c
}
func (c SwitchEl) Extend(kids []Child) SwitchEl {
	c.el.attach(kids...)
	return c
}
func (c SwitchEl) ContextMenu(items ...Child) SwitchEl {
	c.el.ContextMenu(items...)
	return c
}
func (c SwitchEl) W(v float32) SwitchEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c SwitchEl) H(v float32) SwitchEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c SwitchEl) Grow(v float32) SwitchEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c SwitchEl) Alignself(v FlexAlign) SwitchEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c SwitchEl) Ml(v float32) SwitchEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c SwitchEl) Mt(v float32) SwitchEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c SwitchEl) Mr(v float32) SwitchEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c SwitchEl) Mb(v float32) SwitchEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c SwitchEl) Text(v string) SwitchEl {
	c.el.setStr(cXTK_PROP_TEXT, v)
	return c
}
func (c SwitchEl) Tip(v string) SwitchEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c SwitchEl) Lang(v string) SwitchEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c SwitchEl) Enabled(v bool) SwitchEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c SwitchEl) Checked(v bool) SwitchEl {
	c.el.setBool(cXTK_PROP_CHECKED, v)
	return c
}
func (c SwitchEl) Tabstop(v bool) SwitchEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c SwitchEl) Tabindex(v int) SwitchEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c SwitchEl) Tabnav(v TabNav) SwitchEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c SwitchEl) Icon(v string) SwitchEl {
	c.el.setStr(cXTK_PROP_ICON, v)
	return c
}
func (c SwitchEl) M(v float32) SwitchEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c SwitchEl) Mx(v float32) SwitchEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c SwitchEl) My(v float32) SwitchEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c SwitchEl) Margin(l, t, r, b float32) SwitchEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c SwitchEl) A11y(a A11y) SwitchEl {
	c.el.a11y(a)
	return c
}
func (c SwitchEl) OnChange(f func(bool) Msg) SwitchEl {
	c.el.onBool(cXTK_EVENT_CHANGE_BOOL, f)
	return c
}
func (c SwitchEl) OnKeydown(f func(KeyEvent) Msg) SwitchEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c SwitchEl) OnKeyup(f func(KeyEvent) Msg) SwitchEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type SliderEl struct{ el El }

func (c SliderEl) asEl() El { return c.el }

func Slider() SliderEl {
	c := SliderEl{el: newEl(cXTK_CTRL_SLIDER)}
	return c
}
func (c SliderEl) Key(key any) SliderEl {
	c.el.key(hashAny(key))
	return c
}
func (c SliderEl) Focus(token any) SliderEl {
	c.el.focus(hashAny(token))
	return c
}
func (c SliderEl) Child(kids ...Child) SliderEl {
	c.el.attach(kids...)
	return c
}
func (c SliderEl) Children(kids ...Child) SliderEl {
	c.el.attach(kids...)
	return c
}
func (c SliderEl) Extend(kids []Child) SliderEl {
	c.el.attach(kids...)
	return c
}
func (c SliderEl) ContextMenu(items ...Child) SliderEl {
	c.el.ContextMenu(items...)
	return c
}
func (c SliderEl) W(v float32) SliderEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c SliderEl) H(v float32) SliderEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c SliderEl) Grow(v float32) SliderEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c SliderEl) Alignself(v FlexAlign) SliderEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c SliderEl) Ml(v float32) SliderEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c SliderEl) Mt(v float32) SliderEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c SliderEl) Mr(v float32) SliderEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c SliderEl) Mb(v float32) SliderEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c SliderEl) Tip(v string) SliderEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c SliderEl) Lang(v string) SliderEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c SliderEl) Enabled(v bool) SliderEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c SliderEl) Min(v float32) SliderEl {
	c.el.setF32(cXTK_PROP_MIN_F32, v)
	return c
}
func (c SliderEl) Max(v float32) SliderEl {
	c.el.setF32(cXTK_PROP_MAX_F32, v)
	return c
}
func (c SliderEl) Value(v float32) SliderEl {
	c.el.setF32(cXTK_PROP_VALUE_F32, v)
	return c
}
func (c SliderEl) Step(v float32) SliderEl {
	c.el.setF32(cXTK_PROP_STEP_F32, v)
	return c
}
func (c SliderEl) Tick(v float32) SliderEl {
	c.el.setF32(cXTK_PROP_TICK_FREQUENCY, v)
	return c
}
func (c SliderEl) Tickplace(v TickPlacement) SliderEl {
	c.el.setEnum(cXTK_PROP_TICK_PLACEMENT, uint32(v))
	return c
}
func (c SliderEl) Snapsto(v SliderSnap) SliderEl {
	c.el.setEnum(cXTK_PROP_SLIDER_SNAPS_TO, uint32(v))
	return c
}
func (c SliderEl) Smallchange(v float32) SliderEl {
	c.el.setF32(cXTK_PROP_SMALL_CHANGE, v)
	return c
}
func (c SliderEl) Largechange(v float32) SliderEl {
	c.el.setF32(cXTK_PROP_LARGE_CHANGE, v)
	return c
}
func (c SliderEl) Dir(v StackDirection) SliderEl {
	c.el.setEnum(cXTK_PROP_ORIENTATION, uint32(v))
	return c
}
func (c SliderEl) Range(v bool) SliderEl {
	c.el.setBool(cXTK_PROP_IS_RANGE, v)
	return c
}
func (c SliderEl) Rangestart(v float32) SliderEl {
	c.el.setF32(cXTK_PROP_RANGE_START, v)
	return c
}
func (c SliderEl) Rangeend(v float32) SliderEl {
	c.el.setF32(cXTK_PROP_RANGE_END, v)
	return c
}
func (c SliderEl) Tabstop(v bool) SliderEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c SliderEl) Tabindex(v int) SliderEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c SliderEl) Tabnav(v TabNav) SliderEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c SliderEl) M(v float32) SliderEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c SliderEl) Mx(v float32) SliderEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c SliderEl) My(v float32) SliderEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c SliderEl) Margin(l, t, r, b float32) SliderEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c SliderEl) A11y(a A11y) SliderEl {
	c.el.a11y(a)
	return c
}
func (c SliderEl) OnChange(f func(float32) Msg) SliderEl {
	c.el.onF32(cXTK_EVENT_CHANGE_F32, f)
	return c
}
func (c SliderEl) OnRange(f func(float32, float32) Msg) SliderEl {
	c.el.onRange(cXTK_EVENT_CHANGE_RANGE, f)
	return c
}
func (c SliderEl) OnKeydown(f func(KeyEvent) Msg) SliderEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c SliderEl) OnKeyup(f func(KeyEvent) Msg) SliderEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type TextboxEl struct{ el El }

func (c TextboxEl) asEl() El { return c.el }

func Textbox(text string) TextboxEl {
	c := TextboxEl{el: newEl(cXTK_CTRL_TEXTBOX)}
	c.el.setStr(cXTK_PROP_PLACEHOLDER, text)
	return c
}
func (c TextboxEl) Key(key any) TextboxEl {
	c.el.key(hashAny(key))
	return c
}
func (c TextboxEl) Focus(token any) TextboxEl {
	c.el.focus(hashAny(token))
	return c
}
func (c TextboxEl) Child(kids ...Child) TextboxEl {
	c.el.attach(kids...)
	return c
}
func (c TextboxEl) Children(kids ...Child) TextboxEl {
	c.el.attach(kids...)
	return c
}
func (c TextboxEl) Extend(kids []Child) TextboxEl {
	c.el.attach(kids...)
	return c
}
func (c TextboxEl) ContextMenu(items ...Child) TextboxEl {
	c.el.ContextMenu(items...)
	return c
}
func (c TextboxEl) W(v float32) TextboxEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c TextboxEl) H(v float32) TextboxEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c TextboxEl) Grow(v float32) TextboxEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c TextboxEl) Alignself(v FlexAlign) TextboxEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c TextboxEl) Ml(v float32) TextboxEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c TextboxEl) Mt(v float32) TextboxEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c TextboxEl) Mr(v float32) TextboxEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c TextboxEl) Mb(v float32) TextboxEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TextboxEl) Text(v string) TextboxEl {
	c.el.setStr(cXTK_PROP_TEXT, v)
	return c
}
func (c TextboxEl) Tip(v string) TextboxEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c TextboxEl) Lang(v string) TextboxEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c TextboxEl) Enabled(v bool) TextboxEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c TextboxEl) Multiline(v bool) TextboxEl {
	c.el.setBool(cXTK_PROP_MULTILINE, v)
	return c
}
func (c TextboxEl) Readonly(v bool) TextboxEl {
	c.el.setBool(cXTK_PROP_READ_ONLY, v)
	return c
}
func (c TextboxEl) Tabstop(v bool) TextboxEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c TextboxEl) Tabindex(v int) TextboxEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c TextboxEl) Tabnav(v TabNav) TextboxEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c TextboxEl) M(v float32) TextboxEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TextboxEl) Mx(v float32) TextboxEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c TextboxEl) My(v float32) TextboxEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TextboxEl) Margin(l, t, r, b float32) TextboxEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c TextboxEl) A11y(a A11y) TextboxEl {
	c.el.a11y(a)
	return c
}
func (c TextboxEl) OnChange(f func(string) Msg) TextboxEl {
	c.el.onStr(cXTK_EVENT_CHANGE_STRING, f)
	return c
}
func (c TextboxEl) OnKeydown(f func(KeyEvent) Msg) TextboxEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c TextboxEl) OnKeyup(f func(KeyEvent) Msg) TextboxEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type ScrollEl struct{ el El }

func (c ScrollEl) asEl() El { return c.el }

func Scroll() ScrollEl {
	c := ScrollEl{el: newEl(cXTK_CTRL_SCROLL)}
	c.el.setBool(cXTK_PROP_FILL, true)
	c.el.setEnum(cXTK_PROP_ALIGN_ITEMS, cXENT_FLEX_ALIGN_STRETCH)
	return c
}
func (c ScrollEl) Key(key any) ScrollEl {
	c.el.key(hashAny(key))
	return c
}
func (c ScrollEl) Focus(token any) ScrollEl {
	c.el.focus(hashAny(token))
	return c
}
func (c ScrollEl) Child(kids ...Child) ScrollEl {
	c.el.attach(kids...)
	return c
}
func (c ScrollEl) Children(kids ...Child) ScrollEl {
	c.el.attach(kids...)
	return c
}
func (c ScrollEl) Extend(kids []Child) ScrollEl {
	c.el.attach(kids...)
	return c
}
func (c ScrollEl) ContextMenu(items ...Child) ScrollEl {
	c.el.ContextMenu(items...)
	return c
}
func (c ScrollEl) W(v float32) ScrollEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c ScrollEl) H(v float32) ScrollEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c ScrollEl) Grow(v float32) ScrollEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c ScrollEl) Shrink(v float32) ScrollEl {
	c.el.setF32(cXTK_PROP_SHRINK, v)
	return c
}
func (c ScrollEl) Alignself(v FlexAlign) ScrollEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c ScrollEl) Ml(v float32) ScrollEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c ScrollEl) Mt(v float32) ScrollEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c ScrollEl) Mr(v float32) ScrollEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ScrollEl) Mb(v float32) ScrollEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ScrollEl) Tip(v string) ScrollEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c ScrollEl) Lang(v string) ScrollEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c ScrollEl) Dir(v StackDirection) ScrollEl {
	c.el.setEnum(cXTK_PROP_ORIENTATION, uint32(v))
	return c
}
func (c ScrollEl) Items(v FlexAlign) ScrollEl {
	c.el.setEnum(cXTK_PROP_ALIGN_ITEMS, uint32(v))
	return c
}
func (c ScrollEl) Justify(v FlexJustify) ScrollEl {
	c.el.setEnum(cXTK_PROP_JUSTIFY_CONTENT, uint32(v))
	return c
}
func (c ScrollEl) Gap(v float32) ScrollEl {
	c.el.setF32(cXTK_PROP_GAP, v)
	return c
}
func (c ScrollEl) Pl(v float32) ScrollEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, v)
	return c
}
func (c ScrollEl) Pt(v float32) ScrollEl {
	c.el.setF32(cXTK_PROP_PADDING_TOP, v)
	return c
}
func (c ScrollEl) Pr(v float32) ScrollEl {
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, v)
	return c
}
func (c ScrollEl) Pb(v float32) ScrollEl {
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, v)
	return c
}
func (c ScrollEl) Fill(v bool) ScrollEl {
	c.el.setBool(cXTK_PROP_FILL, v)
	return c
}
func (c ScrollEl) Fitw(v bool) ScrollEl {
	c.el.setBool(cXTK_PROP_FIT_WIDTH, v)
	return c
}
func (c ScrollEl) Fith(v bool) ScrollEl {
	c.el.setBool(cXTK_PROP_FIT_HEIGHT, v)
	return c
}
func (c ScrollEl) Wrap(v FlexWrap) ScrollEl {
	c.el.setEnum(cXTK_PROP_WRAP, uint32(v))
	return c
}
func (c ScrollEl) X(v float32) ScrollEl {
	c.el.setF32(cXTK_PROP_SCROLL_X, v)
	return c
}
func (c ScrollEl) Y(v float32) ScrollEl {
	c.el.setF32(cXTK_PROP_SCROLL_Y, v)
	return c
}
func (c ScrollEl) Tabstop(v bool) ScrollEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c ScrollEl) Tabindex(v int) ScrollEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c ScrollEl) Tabnav(v TabNav) ScrollEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c ScrollEl) P(v float32) ScrollEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, v)
	c.el.setF32(cXTK_PROP_PADDING_TOP, v)
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, v)
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, v)
	return c
}
func (c ScrollEl) Px(v float32) ScrollEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, v)
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, v)
	return c
}
func (c ScrollEl) Py(v float32) ScrollEl {
	c.el.setF32(cXTK_PROP_PADDING_TOP, v)
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, v)
	return c
}
func (c ScrollEl) M(v float32) ScrollEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ScrollEl) Mx(v float32) ScrollEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ScrollEl) My(v float32) ScrollEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ScrollEl) Padding(l, t, r, b float32) ScrollEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, l)
	c.el.setF32(cXTK_PROP_PADDING_TOP, t)
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, r)
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, b)
	return c
}
func (c ScrollEl) Margin(l, t, r, b float32) ScrollEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c ScrollEl) A11y(a A11y) ScrollEl {
	c.el.a11y(a)
	return c
}
func (c ScrollEl) OnScroll(f func(ScrollPos) Msg) ScrollEl {
	c.el.onScroll(cXTK_EVENT_SCROLL, f)
	return c
}
func (c ScrollEl) OnKeydown(f func(KeyEvent) Msg) ScrollEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c ScrollEl) OnKeyup(f func(KeyEvent) Msg) ScrollEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type ImageEl struct{ el El }

func (c ImageEl) asEl() El { return c.el }

func Image() ImageEl {
	c := ImageEl{el: newEl(cXTK_CTRL_IMAGE)}
	return c
}
func (c ImageEl) Key(key any) ImageEl {
	c.el.key(hashAny(key))
	return c
}
func (c ImageEl) Focus(token any) ImageEl {
	c.el.focus(hashAny(token))
	return c
}
func (c ImageEl) Child(kids ...Child) ImageEl {
	c.el.attach(kids...)
	return c
}
func (c ImageEl) Children(kids ...Child) ImageEl {
	c.el.attach(kids...)
	return c
}
func (c ImageEl) Extend(kids []Child) ImageEl {
	c.el.attach(kids...)
	return c
}
func (c ImageEl) ContextMenu(items ...Child) ImageEl {
	c.el.ContextMenu(items...)
	return c
}
func (c ImageEl) W(v float32) ImageEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c ImageEl) H(v float32) ImageEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c ImageEl) Grow(v float32) ImageEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c ImageEl) Alignself(v FlexAlign) ImageEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c ImageEl) Ml(v float32) ImageEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c ImageEl) Mt(v float32) ImageEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c ImageEl) Mr(v float32) ImageEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ImageEl) Mb(v float32) ImageEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ImageEl) Tip(v string) ImageEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c ImageEl) Lang(v string) ImageEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c ImageEl) Src(v uint64) ImageEl {
	c.el.setResource(cXTK_PROP_IMAGE_SOURCE, v)
	return c
}
func (c ImageEl) Fit(v ImageStretch) ImageEl {
	c.el.setEnum(cXTK_PROP_IMAGE_STRETCH, uint32(v))
	return c
}
func (c ImageEl) Nl(v float32) ImageEl {
	c.el.setF32(cXTK_PROP_NINE_GRID_LEFT, v)
	return c
}
func (c ImageEl) Nt(v float32) ImageEl {
	c.el.setF32(cXTK_PROP_NINE_GRID_TOP, v)
	return c
}
func (c ImageEl) Nr(v float32) ImageEl {
	c.el.setF32(cXTK_PROP_NINE_GRID_RIGHT, v)
	return c
}
func (c ImageEl) Nb(v float32) ImageEl {
	c.el.setF32(cXTK_PROP_NINE_GRID_BOTTOM, v)
	return c
}
func (c ImageEl) Tabstop(v bool) ImageEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c ImageEl) Tabindex(v int) ImageEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c ImageEl) Tabnav(v TabNav) ImageEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c ImageEl) M(v float32) ImageEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ImageEl) Mx(v float32) ImageEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ImageEl) My(v float32) ImageEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ImageEl) Margin(l, t, r, b float32) ImageEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c ImageEl) A11y(a A11y) ImageEl {
	c.el.a11y(a)
	return c
}
func (c ImageEl) OnOpened(msg Msg) ImageEl {
	c.el.onValue(cXTK_EVENT_IMAGE_OPENED, msg)
	return c
}
func (c ImageEl) OnFailed(msg Msg) ImageEl {
	c.el.onValue(cXTK_EVENT_IMAGE_FAILED, msg)
	return c
}
func (c ImageEl) OnKeydown(f func(KeyEvent) Msg) ImageEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c ImageEl) OnKeyup(f func(KeyEvent) Msg) ImageEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type ProgressEl struct{ el El }

func (c ProgressEl) asEl() El { return c.el }

func Progress() ProgressEl {
	c := ProgressEl{el: newEl(cXTK_CTRL_PROGRESS)}
	return c
}
func (c ProgressEl) Key(key any) ProgressEl {
	c.el.key(hashAny(key))
	return c
}
func (c ProgressEl) Focus(token any) ProgressEl {
	c.el.focus(hashAny(token))
	return c
}
func (c ProgressEl) Child(kids ...Child) ProgressEl {
	c.el.attach(kids...)
	return c
}
func (c ProgressEl) Children(kids ...Child) ProgressEl {
	c.el.attach(kids...)
	return c
}
func (c ProgressEl) Extend(kids []Child) ProgressEl {
	c.el.attach(kids...)
	return c
}
func (c ProgressEl) ContextMenu(items ...Child) ProgressEl {
	c.el.ContextMenu(items...)
	return c
}
func (c ProgressEl) W(v float32) ProgressEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c ProgressEl) H(v float32) ProgressEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c ProgressEl) Grow(v float32) ProgressEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c ProgressEl) Alignself(v FlexAlign) ProgressEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c ProgressEl) Ml(v float32) ProgressEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c ProgressEl) Mt(v float32) ProgressEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c ProgressEl) Mr(v float32) ProgressEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ProgressEl) Mb(v float32) ProgressEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ProgressEl) Tip(v string) ProgressEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c ProgressEl) Lang(v string) ProgressEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c ProgressEl) Min(v float32) ProgressEl {
	c.el.setF32(cXTK_PROP_MIN_F32, v)
	return c
}
func (c ProgressEl) Max(v float32) ProgressEl {
	c.el.setF32(cXTK_PROP_MAX_F32, v)
	return c
}
func (c ProgressEl) Value(v float32) ProgressEl {
	c.el.setF32(cXTK_PROP_VALUE_F32, v)
	return c
}
func (c ProgressEl) Indeterminate(v bool) ProgressEl {
	c.el.setBool(cXTK_PROP_INDETERMINATE, v)
	return c
}
func (c ProgressEl) State(v ProgressState) ProgressEl {
	c.el.setEnum(cXTK_PROP_PROGRESS_STATE, uint32(v))
	return c
}
func (c ProgressEl) Pl(v float32) ProgressEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, v)
	return c
}
func (c ProgressEl) Pt(v float32) ProgressEl {
	c.el.setF32(cXTK_PROP_PADDING_TOP, v)
	return c
}
func (c ProgressEl) Pr(v float32) ProgressEl {
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, v)
	return c
}
func (c ProgressEl) Pb(v float32) ProgressEl {
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, v)
	return c
}
func (c ProgressEl) BorderWidth(v float32) ProgressEl {
	c.el.setF32(cXTK_PROP_PROGRESS_BORDER_WIDTH, v)
	return c
}
func (c ProgressEl) Tabstop(v bool) ProgressEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c ProgressEl) Tabindex(v int) ProgressEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c ProgressEl) Tabnav(v TabNav) ProgressEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c ProgressEl) P(v float32) ProgressEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, v)
	c.el.setF32(cXTK_PROP_PADDING_TOP, v)
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, v)
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, v)
	return c
}
func (c ProgressEl) Px(v float32) ProgressEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, v)
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, v)
	return c
}
func (c ProgressEl) Py(v float32) ProgressEl {
	c.el.setF32(cXTK_PROP_PADDING_TOP, v)
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, v)
	return c
}
func (c ProgressEl) M(v float32) ProgressEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ProgressEl) Mx(v float32) ProgressEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ProgressEl) My(v float32) ProgressEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ProgressEl) Padding(l, t, r, b float32) ProgressEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, l)
	c.el.setF32(cXTK_PROP_PADDING_TOP, t)
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, r)
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, b)
	return c
}
func (c ProgressEl) Margin(l, t, r, b float32) ProgressEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c ProgressEl) A11y(a A11y) ProgressEl {
	c.el.a11y(a)
	return c
}
func (c ProgressEl) OnKeydown(f func(KeyEvent) Msg) ProgressEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c ProgressEl) OnKeyup(f func(KeyEvent) Msg) ProgressEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type ListEl struct{ el El }

func (c ListEl) asEl() El { return c.el }

func List() ListEl {
	c := ListEl{el: newEl(cXTK_CTRL_LIST)}
	return c
}
func (c ListEl) Key(key any) ListEl {
	c.el.key(hashAny(key))
	return c
}
func (c ListEl) Focus(token any) ListEl {
	c.el.focus(hashAny(token))
	return c
}
func (c ListEl) Child(kids ...Child) ListEl {
	c.el.attach(kids...)
	return c
}
func (c ListEl) Children(kids ...Child) ListEl {
	c.el.attach(kids...)
	return c
}
func (c ListEl) Extend(kids []Child) ListEl {
	c.el.attach(kids...)
	return c
}
func (c ListEl) ContextMenu(items ...Child) ListEl {
	c.el.ContextMenu(items...)
	return c
}
func (c ListEl) W(v float32) ListEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c ListEl) H(v float32) ListEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c ListEl) Grow(v float32) ListEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c ListEl) Alignself(v FlexAlign) ListEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c ListEl) Ml(v float32) ListEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c ListEl) Mt(v float32) ListEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c ListEl) Mr(v float32) ListEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ListEl) Mb(v float32) ListEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ListEl) Tip(v string) ListEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c ListEl) Lang(v string) ListEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c ListEl) Enabled(v bool) ListEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c ListEl) Sel(v int) ListEl {
	c.el.setI32(cXTK_PROP_SELECTED_INDEX, int32(v))
	return c
}
func (c ListEl) Nitem(v int) ListEl {
	c.el.setI32(cXTK_PROP_ITEM_COUNT, int32(v))
	return c
}
func (c ListEl) Itemh(v float32) ListEl {
	c.el.setF32(cXTK_PROP_ITEM_HEIGHT, v)
	return c
}
func (c ListEl) Itemw(v float32) ListEl {
	c.el.setF32(cXTK_PROP_ITEM_WIDTH, v)
	return c
}
func (c ListEl) Ncol(v int) ListEl {
	c.el.setI32(cXTK_PROP_COLUMN_COUNT, int32(v))
	return c
}
func (c ListEl) Mode(v ListSelMode) ListEl {
	c.el.setEnum(cXTK_PROP_SELECTION_MODE, uint32(v))
	return c
}
func (c ListEl) First(v int) ListEl {
	c.el.setI32(cXTK_PROP_REALIZED_FIRST, int32(v))
	return c
}
func (c ListEl) Rectsel(v bool) ListEl {
	c.el.setBool(cXTK_PROP_RECTANGLE_SELECTION, v)
	return c
}
func (c ListEl) Contentw(v float32) ListEl {
	c.el.setF32(cXTK_PROP_CONTENT_WIDTH, v)
	return c
}
func (c ListEl) X(v float32) ListEl {
	c.el.setF32(cXTK_PROP_SCROLL_X, v)
	return c
}
func (c ListEl) Y(v float32) ListEl {
	c.el.setF32(cXTK_PROP_SCROLL_Y, v)
	return c
}
func (c ListEl) Tabstop(v bool) ListEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c ListEl) Tabindex(v int) ListEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c ListEl) Tabnav(v TabNav) ListEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c ListEl) Selranges(v []SelRange) ListEl {
	c.el.setSelRanges(cXTK_PROP_SELECTED_RANGES, v)
	return c
}
func (c ListEl) M(v float32) ListEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ListEl) Mx(v float32) ListEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ListEl) My(v float32) ListEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ListEl) Margin(l, t, r, b float32) ListEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c ListEl) A11y(a A11y) ListEl {
	c.el.a11y(a)
	return c
}
func (c ListEl) OnSelect(f func(int) Msg) ListEl {
	c.el.onI32(cXTK_EVENT_SELECT, f)
	return c
}
func (c ListEl) OnSelectranges(f func([]SelRange, int) Msg) ListEl {
	c.el.onRanges(cXTK_EVENT_SELECT_RANGES, f)
	return c
}
func (c ListEl) OnInvoke(f func(int) Msg) ListEl {
	c.el.onI32(cXTK_EVENT_INVOKE, f)
	return c
}
func (c ListEl) OnScroll(f func(ScrollPos) Msg) ListEl {
	c.el.onScroll(cXTK_EVENT_SCROLL, f)
	return c
}
func (c ListEl) OnKeydown(f func(KeyEvent) Msg) ListEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c ListEl) OnKeyup(f func(KeyEvent) Msg) ListEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}
func (c ListEl) Items(count int, item func(int) Child) ListEl {
	c.el.items(count, item)
	return c
}
func (c ListEl) Groups(counts []int, header func(int) Child) ListEl {
	c.el.groups(counts, header)
	return c
}
func (c ListEl) Names(names []string) ListEl {
	c.el.setModelStrings(names)
	return c
}

type TabEl struct{ el El }

func (c TabEl) asEl() El { return c.el }

func Tab() TabEl {
	c := TabEl{el: newEl(cXTK_CTRL_TAB)}
	return c
}
func (c TabEl) Key(key any) TabEl {
	c.el.key(hashAny(key))
	return c
}
func (c TabEl) Focus(token any) TabEl {
	c.el.focus(hashAny(token))
	return c
}
func (c TabEl) Child(kids ...Child) TabEl {
	c.el.attach(kids...)
	return c
}
func (c TabEl) Children(kids ...Child) TabEl {
	c.el.attach(kids...)
	return c
}
func (c TabEl) Extend(kids []Child) TabEl {
	c.el.attach(kids...)
	return c
}
func (c TabEl) ContextMenu(items ...Child) TabEl {
	c.el.ContextMenu(items...)
	return c
}
func (c TabEl) W(v float32) TabEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c TabEl) H(v float32) TabEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c TabEl) Grow(v float32) TabEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c TabEl) Shrink(v float32) TabEl {
	c.el.setF32(cXTK_PROP_SHRINK, v)
	return c
}
func (c TabEl) Alignself(v FlexAlign) TabEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c TabEl) Ml(v float32) TabEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c TabEl) Mt(v float32) TabEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c TabEl) Mr(v float32) TabEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c TabEl) Mb(v float32) TabEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TabEl) Tip(v string) TabEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c TabEl) Lang(v string) TabEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c TabEl) Tabstop(v bool) TabEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c TabEl) Tabindex(v int) TabEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c TabEl) Tabnav(v TabNav) TabEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c TabEl) M(v float32) TabEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TabEl) Mx(v float32) TabEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c TabEl) My(v float32) TabEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TabEl) Margin(l, t, r, b float32) TabEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c TabEl) A11y(a A11y) TabEl {
	c.el.a11y(a)
	return c
}
func (c TabEl) OnKeydown(f func(KeyEvent) Msg) TabEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c TabEl) OnKeyup(f func(KeyEvent) Msg) TabEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type CardEl struct{ el El }

func (c CardEl) asEl() El { return c.el }

func Card() CardEl {
	c := CardEl{el: newEl(cXTK_CTRL_CARD)}
	c.el.setBool(cXTK_PROP_FILL, false)
	return c
}
func (c CardEl) Key(key any) CardEl {
	c.el.key(hashAny(key))
	return c
}
func (c CardEl) Focus(token any) CardEl {
	c.el.focus(hashAny(token))
	return c
}
func (c CardEl) Child(kids ...Child) CardEl {
	c.el.attach(kids...)
	return c
}
func (c CardEl) Children(kids ...Child) CardEl {
	c.el.attach(kids...)
	return c
}
func (c CardEl) Extend(kids []Child) CardEl {
	c.el.attach(kids...)
	return c
}
func (c CardEl) ContextMenu(items ...Child) CardEl {
	c.el.ContextMenu(items...)
	return c
}
func (c CardEl) W(v float32) CardEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c CardEl) H(v float32) CardEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c CardEl) Grow(v float32) CardEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c CardEl) Shrink(v float32) CardEl {
	c.el.setF32(cXTK_PROP_SHRINK, v)
	return c
}
func (c CardEl) Alignself(v FlexAlign) CardEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c CardEl) Ml(v float32) CardEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c CardEl) Mt(v float32) CardEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c CardEl) Mr(v float32) CardEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c CardEl) Mb(v float32) CardEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c CardEl) Tip(v string) CardEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c CardEl) Lang(v string) CardEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c CardEl) Dir(v StackDirection) CardEl {
	c.el.setEnum(cXTK_PROP_ORIENTATION, uint32(v))
	return c
}
func (c CardEl) Items(v FlexAlign) CardEl {
	c.el.setEnum(cXTK_PROP_ALIGN_ITEMS, uint32(v))
	return c
}
func (c CardEl) Justify(v FlexJustify) CardEl {
	c.el.setEnum(cXTK_PROP_JUSTIFY_CONTENT, uint32(v))
	return c
}
func (c CardEl) Gap(v float32) CardEl {
	c.el.setF32(cXTK_PROP_GAP, v)
	return c
}
func (c CardEl) Pl(v float32) CardEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, v)
	return c
}
func (c CardEl) Pt(v float32) CardEl {
	c.el.setF32(cXTK_PROP_PADDING_TOP, v)
	return c
}
func (c CardEl) Pr(v float32) CardEl {
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, v)
	return c
}
func (c CardEl) Pb(v float32) CardEl {
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, v)
	return c
}
func (c CardEl) Fill(v bool) CardEl {
	c.el.setBool(cXTK_PROP_FILL, v)
	return c
}
func (c CardEl) Fitw(v bool) CardEl {
	c.el.setBool(cXTK_PROP_FIT_WIDTH, v)
	return c
}
func (c CardEl) Fith(v bool) CardEl {
	c.el.setBool(cXTK_PROP_FIT_HEIGHT, v)
	return c
}
func (c CardEl) Wrap(v FlexWrap) CardEl {
	c.el.setEnum(cXTK_PROP_WRAP, uint32(v))
	return c
}
func (c CardEl) Drop(v DropOperation) CardEl {
	c.el.setEnum(cXTK_PROP_DROP_OPERATION, uint32(v))
	return c
}
func (c CardEl) Dragtext(v string) CardEl {
	c.el.setStr(cXTK_PROP_DRAG_TEXT, v)
	return c
}
func (c CardEl) Dragfiles(v string) CardEl {
	c.el.setStr(cXTK_PROP_DRAG_FILES, v)
	return c
}
func (c CardEl) Flow(v Direction) CardEl {
	c.el.setEnum(cXTK_PROP_FLOW_DIRECTION, uint32(v))
	return c
}
func (c CardEl) Tabstop(v bool) CardEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c CardEl) Tabindex(v int) CardEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c CardEl) Tabnav(v TabNav) CardEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c CardEl) P(v float32) CardEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, v)
	c.el.setF32(cXTK_PROP_PADDING_TOP, v)
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, v)
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, v)
	return c
}
func (c CardEl) Px(v float32) CardEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, v)
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, v)
	return c
}
func (c CardEl) Py(v float32) CardEl {
	c.el.setF32(cXTK_PROP_PADDING_TOP, v)
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, v)
	return c
}
func (c CardEl) M(v float32) CardEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c CardEl) Mx(v float32) CardEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c CardEl) My(v float32) CardEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c CardEl) Padding(l, t, r, b float32) CardEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, l)
	c.el.setF32(cXTK_PROP_PADDING_TOP, t)
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, r)
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, b)
	return c
}
func (c CardEl) Margin(l, t, r, b float32) CardEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c CardEl) A11y(a A11y) CardEl {
	c.el.a11y(a)
	return c
}
func (c CardEl) OnDraghover(f func(bool) Msg) CardEl {
	c.el.onBool(cXTK_EVENT_DRAG_HOVER, f)
	return c
}
func (c CardEl) OnDropfiles(f func(string) Msg) CardEl {
	c.el.onStr(cXTK_EVENT_DROP_FILES, f)
	return c
}
func (c CardEl) OnDroptext(f func(string) Msg) CardEl {
	c.el.onStr(cXTK_EVENT_DROP_TEXT, f)
	return c
}
func (c CardEl) OnDragcompleted(f func(int) Msg) CardEl {
	c.el.onI32(cXTK_EVENT_DRAG_COMPLETED, f)
	return c
}
func (c CardEl) OnKeydown(f func(KeyEvent) Msg) CardEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c CardEl) OnKeyup(f func(KeyEvent) Msg) CardEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type DividerEl struct{ el El }

func (c DividerEl) asEl() El { return c.el }

func Divider() DividerEl {
	c := DividerEl{el: newEl(cXTK_CTRL_DIVIDER)}
	return c
}
func (c DividerEl) Key(key any) DividerEl {
	c.el.key(hashAny(key))
	return c
}
func (c DividerEl) Focus(token any) DividerEl {
	c.el.focus(hashAny(token))
	return c
}
func (c DividerEl) Child(kids ...Child) DividerEl {
	c.el.attach(kids...)
	return c
}
func (c DividerEl) Children(kids ...Child) DividerEl {
	c.el.attach(kids...)
	return c
}
func (c DividerEl) Extend(kids []Child) DividerEl {
	c.el.attach(kids...)
	return c
}
func (c DividerEl) ContextMenu(items ...Child) DividerEl {
	c.el.ContextMenu(items...)
	return c
}
func (c DividerEl) W(v float32) DividerEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c DividerEl) H(v float32) DividerEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c DividerEl) Grow(v float32) DividerEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c DividerEl) Shrink(v float32) DividerEl {
	c.el.setF32(cXTK_PROP_SHRINK, v)
	return c
}
func (c DividerEl) Alignself(v FlexAlign) DividerEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c DividerEl) Ml(v float32) DividerEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c DividerEl) Mt(v float32) DividerEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c DividerEl) Mr(v float32) DividerEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c DividerEl) Mb(v float32) DividerEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c DividerEl) Tip(v string) DividerEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c DividerEl) Lang(v string) DividerEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c DividerEl) Tabstop(v bool) DividerEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c DividerEl) Tabindex(v int) DividerEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c DividerEl) Tabnav(v TabNav) DividerEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c DividerEl) M(v float32) DividerEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c DividerEl) Mx(v float32) DividerEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c DividerEl) My(v float32) DividerEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c DividerEl) Margin(l, t, r, b float32) DividerEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c DividerEl) A11y(a A11y) DividerEl {
	c.el.a11y(a)
	return c
}
func (c DividerEl) OnKeydown(f func(KeyEvent) Msg) DividerEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c DividerEl) OnKeyup(f func(KeyEvent) Msg) DividerEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type CanvasEl struct{ el El }

func (c CanvasEl) asEl() El { return c.el }

func Canvas() CanvasEl {
	c := CanvasEl{el: newEl(cXTK_CTRL_CANVAS)}
	return c
}
func (c CanvasEl) Key(key any) CanvasEl {
	c.el.key(hashAny(key))
	return c
}
func (c CanvasEl) Focus(token any) CanvasEl {
	c.el.focus(hashAny(token))
	return c
}
func (c CanvasEl) Child(kids ...Child) CanvasEl {
	c.el.attach(kids...)
	return c
}
func (c CanvasEl) Children(kids ...Child) CanvasEl {
	c.el.attach(kids...)
	return c
}
func (c CanvasEl) Extend(kids []Child) CanvasEl {
	c.el.attach(kids...)
	return c
}
func (c CanvasEl) ContextMenu(items ...Child) CanvasEl {
	c.el.ContextMenu(items...)
	return c
}
func (c CanvasEl) W(v float32) CanvasEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c CanvasEl) H(v float32) CanvasEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c CanvasEl) Grow(v float32) CanvasEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c CanvasEl) Shrink(v float32) CanvasEl {
	c.el.setF32(cXTK_PROP_SHRINK, v)
	return c
}
func (c CanvasEl) Alignself(v FlexAlign) CanvasEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c CanvasEl) Ml(v float32) CanvasEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c CanvasEl) Mt(v float32) CanvasEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c CanvasEl) Mr(v float32) CanvasEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c CanvasEl) Mb(v float32) CanvasEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c CanvasEl) Tip(v string) CanvasEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c CanvasEl) Lang(v string) CanvasEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c CanvasEl) Tabstop(v bool) CanvasEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c CanvasEl) Tabindex(v int) CanvasEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c CanvasEl) Tabnav(v TabNav) CanvasEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c CanvasEl) Dl(v []byte) CanvasEl {
	c.el.setBytes(cXTK_PROP_CANVAS_DL, v)
	return c
}
func (c CanvasEl) M(v float32) CanvasEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c CanvasEl) Mx(v float32) CanvasEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c CanvasEl) My(v float32) CanvasEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c CanvasEl) Margin(l, t, r, b float32) CanvasEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c CanvasEl) A11y(a A11y) CanvasEl {
	c.el.a11y(a)
	return c
}
func (c CanvasEl) OnKeydown(f func(KeyEvent) Msg) CanvasEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c CanvasEl) OnKeyup(f func(KeyEvent) Msg) CanvasEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type PasswordEl struct{ el El }

func (c PasswordEl) asEl() El { return c.el }

func Password(text string) PasswordEl {
	c := PasswordEl{el: newEl(cXTK_CTRL_PASSWORD)}
	c.el.setStr(cXTK_PROP_PLACEHOLDER, text)
	return c
}
func (c PasswordEl) Key(key any) PasswordEl {
	c.el.key(hashAny(key))
	return c
}
func (c PasswordEl) Focus(token any) PasswordEl {
	c.el.focus(hashAny(token))
	return c
}
func (c PasswordEl) Child(kids ...Child) PasswordEl {
	c.el.attach(kids...)
	return c
}
func (c PasswordEl) Children(kids ...Child) PasswordEl {
	c.el.attach(kids...)
	return c
}
func (c PasswordEl) Extend(kids []Child) PasswordEl {
	c.el.attach(kids...)
	return c
}
func (c PasswordEl) ContextMenu(items ...Child) PasswordEl {
	c.el.ContextMenu(items...)
	return c
}
func (c PasswordEl) W(v float32) PasswordEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c PasswordEl) H(v float32) PasswordEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c PasswordEl) Grow(v float32) PasswordEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c PasswordEl) Alignself(v FlexAlign) PasswordEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c PasswordEl) Ml(v float32) PasswordEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c PasswordEl) Mt(v float32) PasswordEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c PasswordEl) Mr(v float32) PasswordEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c PasswordEl) Mb(v float32) PasswordEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c PasswordEl) Text(v string) PasswordEl {
	c.el.setStr(cXTK_PROP_TEXT, v)
	return c
}
func (c PasswordEl) Tip(v string) PasswordEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c PasswordEl) Lang(v string) PasswordEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c PasswordEl) Enabled(v bool) PasswordEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c PasswordEl) Tabstop(v bool) PasswordEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c PasswordEl) Tabindex(v int) PasswordEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c PasswordEl) Tabnav(v TabNav) PasswordEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c PasswordEl) M(v float32) PasswordEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c PasswordEl) Mx(v float32) PasswordEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c PasswordEl) My(v float32) PasswordEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c PasswordEl) Margin(l, t, r, b float32) PasswordEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c PasswordEl) A11y(a A11y) PasswordEl {
	c.el.a11y(a)
	return c
}
func (c PasswordEl) OnChange(f func(string) Msg) PasswordEl {
	c.el.onStr(cXTK_EVENT_CHANGE_STRING, f)
	return c
}
func (c PasswordEl) OnKeydown(f func(KeyEvent) Msg) PasswordEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c PasswordEl) OnKeyup(f func(KeyEvent) Msg) PasswordEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type NumberEl struct{ el El }

func (c NumberEl) asEl() El { return c.el }

func Number() NumberEl {
	c := NumberEl{el: newEl(cXTK_CTRL_NUMBER)}
	return c
}
func (c NumberEl) Key(key any) NumberEl {
	c.el.key(hashAny(key))
	return c
}
func (c NumberEl) Focus(token any) NumberEl {
	c.el.focus(hashAny(token))
	return c
}
func (c NumberEl) Child(kids ...Child) NumberEl {
	c.el.attach(kids...)
	return c
}
func (c NumberEl) Children(kids ...Child) NumberEl {
	c.el.attach(kids...)
	return c
}
func (c NumberEl) Extend(kids []Child) NumberEl {
	c.el.attach(kids...)
	return c
}
func (c NumberEl) ContextMenu(items ...Child) NumberEl {
	c.el.ContextMenu(items...)
	return c
}
func (c NumberEl) W(v float32) NumberEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c NumberEl) H(v float32) NumberEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c NumberEl) Grow(v float32) NumberEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c NumberEl) Alignself(v FlexAlign) NumberEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c NumberEl) Ml(v float32) NumberEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c NumberEl) Mt(v float32) NumberEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c NumberEl) Mr(v float32) NumberEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c NumberEl) Mb(v float32) NumberEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c NumberEl) Tip(v string) NumberEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c NumberEl) Lang(v string) NumberEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c NumberEl) Enabled(v bool) NumberEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c NumberEl) Value(v float64) NumberEl {
	c.el.setF64(cXTK_PROP_VALUE_F64, v)
	return c
}
func (c NumberEl) Min(v float64) NumberEl {
	c.el.setF64(cXTK_PROP_MIN_F64, v)
	return c
}
func (c NumberEl) Max(v float64) NumberEl {
	c.el.setF64(cXTK_PROP_MAX_F64, v)
	return c
}
func (c NumberEl) Step(v float64) NumberEl {
	c.el.setF64(cXTK_PROP_STEP_F64, v)
	return c
}
func (c NumberEl) Hidespin(v bool) NumberEl {
	c.el.setBool(cXTK_PROP_HIDE_SPIN, v)
	return c
}
func (c NumberEl) Tabstop(v bool) NumberEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c NumberEl) Tabindex(v int) NumberEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c NumberEl) Tabnav(v TabNav) NumberEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c NumberEl) M(v float32) NumberEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c NumberEl) Mx(v float32) NumberEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c NumberEl) My(v float32) NumberEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c NumberEl) Margin(l, t, r, b float32) NumberEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c NumberEl) A11y(a A11y) NumberEl {
	c.el.a11y(a)
	return c
}
func (c NumberEl) OnChange(f func(float64) Msg) NumberEl {
	c.el.onF64(cXTK_EVENT_CHANGE_F64, f)
	return c
}
func (c NumberEl) OnKeydown(f func(KeyEvent) Msg) NumberEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c NumberEl) OnKeyup(f func(KeyEvent) Msg) NumberEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type LinkEl struct{ el El }

func (c LinkEl) asEl() El { return c.el }

func Link(text string) LinkEl {
	c := LinkEl{el: newEl(cXTK_CTRL_LINK)}
	c.el.setStr(cXTK_PROP_TEXT, text)
	return c
}
func (c LinkEl) Key(key any) LinkEl {
	c.el.key(hashAny(key))
	return c
}
func (c LinkEl) Focus(token any) LinkEl {
	c.el.focus(hashAny(token))
	return c
}
func (c LinkEl) Child(kids ...Child) LinkEl {
	c.el.attach(kids...)
	return c
}
func (c LinkEl) Children(kids ...Child) LinkEl {
	c.el.attach(kids...)
	return c
}
func (c LinkEl) Extend(kids []Child) LinkEl {
	c.el.attach(kids...)
	return c
}
func (c LinkEl) ContextMenu(items ...Child) LinkEl {
	c.el.ContextMenu(items...)
	return c
}
func (c LinkEl) W(v float32) LinkEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c LinkEl) H(v float32) LinkEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c LinkEl) Grow(v float32) LinkEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c LinkEl) Alignself(v FlexAlign) LinkEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c LinkEl) Ml(v float32) LinkEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c LinkEl) Mt(v float32) LinkEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c LinkEl) Mr(v float32) LinkEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c LinkEl) Mb(v float32) LinkEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c LinkEl) Tip(v string) LinkEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c LinkEl) Lang(v string) LinkEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c LinkEl) Enabled(v bool) LinkEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c LinkEl) Url(v string) LinkEl {
	c.el.setStr(cXTK_PROP_URL, v)
	return c
}
func (c LinkEl) Tabstop(v bool) LinkEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c LinkEl) Tabindex(v int) LinkEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c LinkEl) Tabnav(v TabNav) LinkEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c LinkEl) M(v float32) LinkEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c LinkEl) Mx(v float32) LinkEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c LinkEl) My(v float32) LinkEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c LinkEl) Margin(l, t, r, b float32) LinkEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c LinkEl) A11y(a A11y) LinkEl {
	c.el.a11y(a)
	return c
}
func (c LinkEl) OnInvoke(msg Msg) LinkEl {
	c.el.onValue(cXTK_EVENT_INVOKE, msg)
	return c
}
func (c LinkEl) OnKeydown(f func(KeyEvent) Msg) LinkEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c LinkEl) OnKeyup(f func(KeyEvent) Msg) LinkEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type RepeatEl struct{ el El }

func (c RepeatEl) asEl() El { return c.el }

func Repeat(text string) RepeatEl {
	c := RepeatEl{el: newEl(cXTK_CTRL_REPEAT)}
	c.el.setStr(cXTK_PROP_TEXT, text)
	return c
}
func (c RepeatEl) Key(key any) RepeatEl {
	c.el.key(hashAny(key))
	return c
}
func (c RepeatEl) Focus(token any) RepeatEl {
	c.el.focus(hashAny(token))
	return c
}
func (c RepeatEl) Child(kids ...Child) RepeatEl {
	c.el.attach(kids...)
	return c
}
func (c RepeatEl) Children(kids ...Child) RepeatEl {
	c.el.attach(kids...)
	return c
}
func (c RepeatEl) Extend(kids []Child) RepeatEl {
	c.el.attach(kids...)
	return c
}
func (c RepeatEl) ContextMenu(items ...Child) RepeatEl {
	c.el.ContextMenu(items...)
	return c
}
func (c RepeatEl) W(v float32) RepeatEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c RepeatEl) H(v float32) RepeatEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c RepeatEl) Grow(v float32) RepeatEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c RepeatEl) Alignself(v FlexAlign) RepeatEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c RepeatEl) Ml(v float32) RepeatEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c RepeatEl) Mt(v float32) RepeatEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c RepeatEl) Mr(v float32) RepeatEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c RepeatEl) Mb(v float32) RepeatEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c RepeatEl) Tip(v string) RepeatEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c RepeatEl) Lang(v string) RepeatEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c RepeatEl) Enabled(v bool) RepeatEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c RepeatEl) Icon(v string) RepeatEl {
	c.el.setStr(cXTK_PROP_ICON, v)
	return c
}
func (c RepeatEl) Style(v ButtonStyle) RepeatEl {
	c.el.setEnum(cXTK_PROP_BUTTON_STYLE, uint32(v))
	return c
}
func (c RepeatEl) Tabstop(v bool) RepeatEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c RepeatEl) Tabindex(v int) RepeatEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c RepeatEl) Tabnav(v TabNav) RepeatEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c RepeatEl) M(v float32) RepeatEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c RepeatEl) Mx(v float32) RepeatEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c RepeatEl) My(v float32) RepeatEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c RepeatEl) Margin(l, t, r, b float32) RepeatEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c RepeatEl) A11y(a A11y) RepeatEl {
	c.el.a11y(a)
	return c
}
func (c RepeatEl) OnInvoke(msg Msg) RepeatEl {
	c.el.onValue(cXTK_EVENT_INVOKE, msg)
	return c
}
func (c RepeatEl) OnKeydown(f func(KeyEvent) Msg) RepeatEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c RepeatEl) OnKeyup(f func(KeyEvent) Msg) RepeatEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type ProgressringEl struct{ el El }

func (c ProgressringEl) asEl() El { return c.el }

func Progressring() ProgressringEl {
	c := ProgressringEl{el: newEl(cXTK_CTRL_PROGRESSRING)}
	return c
}
func (c ProgressringEl) Key(key any) ProgressringEl {
	c.el.key(hashAny(key))
	return c
}
func (c ProgressringEl) Focus(token any) ProgressringEl {
	c.el.focus(hashAny(token))
	return c
}
func (c ProgressringEl) Child(kids ...Child) ProgressringEl {
	c.el.attach(kids...)
	return c
}
func (c ProgressringEl) Children(kids ...Child) ProgressringEl {
	c.el.attach(kids...)
	return c
}
func (c ProgressringEl) Extend(kids []Child) ProgressringEl {
	c.el.attach(kids...)
	return c
}
func (c ProgressringEl) ContextMenu(items ...Child) ProgressringEl {
	c.el.ContextMenu(items...)
	return c
}
func (c ProgressringEl) W(v float32) ProgressringEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c ProgressringEl) H(v float32) ProgressringEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c ProgressringEl) Grow(v float32) ProgressringEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c ProgressringEl) Alignself(v FlexAlign) ProgressringEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c ProgressringEl) Ml(v float32) ProgressringEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c ProgressringEl) Mt(v float32) ProgressringEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c ProgressringEl) Mr(v float32) ProgressringEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ProgressringEl) Mb(v float32) ProgressringEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ProgressringEl) Tip(v string) ProgressringEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c ProgressringEl) Lang(v string) ProgressringEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c ProgressringEl) Min(v float32) ProgressringEl {
	c.el.setF32(cXTK_PROP_MIN_F32, v)
	return c
}
func (c ProgressringEl) Max(v float32) ProgressringEl {
	c.el.setF32(cXTK_PROP_MAX_F32, v)
	return c
}
func (c ProgressringEl) Value(v float32) ProgressringEl {
	c.el.setF32(cXTK_PROP_VALUE_F32, v)
	return c
}
func (c ProgressringEl) Indeterminate(v bool) ProgressringEl {
	c.el.setBool(cXTK_PROP_INDETERMINATE, v)
	return c
}
func (c ProgressringEl) State(v ProgressState) ProgressringEl {
	c.el.setEnum(cXTK_PROP_PROGRESS_STATE, uint32(v))
	return c
}
func (c ProgressringEl) Active(v bool) ProgressringEl {
	c.el.setBool(cXTK_PROP_PROGRESS_ACTIVE, v)
	return c
}
func (c ProgressringEl) Tabstop(v bool) ProgressringEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c ProgressringEl) Tabindex(v int) ProgressringEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c ProgressringEl) Tabnav(v TabNav) ProgressringEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c ProgressringEl) M(v float32) ProgressringEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ProgressringEl) Mx(v float32) ProgressringEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ProgressringEl) My(v float32) ProgressringEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ProgressringEl) Margin(l, t, r, b float32) ProgressringEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c ProgressringEl) A11y(a A11y) ProgressringEl {
	c.el.a11y(a)
	return c
}
func (c ProgressringEl) OnKeydown(f func(KeyEvent) Msg) ProgressringEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c ProgressringEl) OnKeyup(f func(KeyEvent) Msg) ProgressringEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type BadgeEl struct{ el El }

func (c BadgeEl) asEl() El { return c.el }

func Badge() BadgeEl {
	c := BadgeEl{el: newEl(cXTK_CTRL_BADGE)}
	return c
}
func (c BadgeEl) Key(key any) BadgeEl {
	c.el.key(hashAny(key))
	return c
}
func (c BadgeEl) Focus(token any) BadgeEl {
	c.el.focus(hashAny(token))
	return c
}
func (c BadgeEl) Child(kids ...Child) BadgeEl {
	c.el.attach(kids...)
	return c
}
func (c BadgeEl) Children(kids ...Child) BadgeEl {
	c.el.attach(kids...)
	return c
}
func (c BadgeEl) Extend(kids []Child) BadgeEl {
	c.el.attach(kids...)
	return c
}
func (c BadgeEl) ContextMenu(items ...Child) BadgeEl {
	c.el.ContextMenu(items...)
	return c
}
func (c BadgeEl) W(v float32) BadgeEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c BadgeEl) H(v float32) BadgeEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c BadgeEl) Grow(v float32) BadgeEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c BadgeEl) Shrink(v float32) BadgeEl {
	c.el.setF32(cXTK_PROP_SHRINK, v)
	return c
}
func (c BadgeEl) Alignself(v FlexAlign) BadgeEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c BadgeEl) Ml(v float32) BadgeEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c BadgeEl) Mt(v float32) BadgeEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c BadgeEl) Mr(v float32) BadgeEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c BadgeEl) Mb(v float32) BadgeEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c BadgeEl) Tip(v string) BadgeEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c BadgeEl) Lang(v string) BadgeEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c BadgeEl) Badgemode(v BadgeMode) BadgeEl {
	c.el.setEnum(cXTK_PROP_BADGE_MODE, uint32(v))
	return c
}
func (c BadgeEl) Value(v int) BadgeEl {
	c.el.setI32(cXTK_PROP_BADGE_VALUE, int32(v))
	return c
}
func (c BadgeEl) Icon(v string) BadgeEl {
	c.el.setStr(cXTK_PROP_ICON, v)
	return c
}
func (c BadgeEl) Tabstop(v bool) BadgeEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c BadgeEl) Tabindex(v int) BadgeEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c BadgeEl) Tabnav(v TabNav) BadgeEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c BadgeEl) M(v float32) BadgeEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c BadgeEl) Mx(v float32) BadgeEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c BadgeEl) My(v float32) BadgeEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c BadgeEl) Margin(l, t, r, b float32) BadgeEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c BadgeEl) A11y(a A11y) BadgeEl {
	c.el.a11y(a)
	return c
}
func (c BadgeEl) OnKeydown(f func(KeyEvent) Msg) BadgeEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c BadgeEl) OnKeyup(f func(KeyEvent) Msg) BadgeEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type TooltipEl struct{ el El }

func (c TooltipEl) asEl() El { return c.el }

func Tooltip() TooltipEl {
	c := TooltipEl{el: newEl(cXTK_CTRL_TOOLTIP)}
	return c
}
func (c TooltipEl) Key(key any) TooltipEl {
	c.el.key(hashAny(key))
	return c
}
func (c TooltipEl) Focus(token any) TooltipEl {
	c.el.focus(hashAny(token))
	return c
}
func (c TooltipEl) Child(kids ...Child) TooltipEl {
	c.el.attach(kids...)
	return c
}
func (c TooltipEl) Children(kids ...Child) TooltipEl {
	c.el.attach(kids...)
	return c
}
func (c TooltipEl) Extend(kids []Child) TooltipEl {
	c.el.attach(kids...)
	return c
}
func (c TooltipEl) ContextMenu(items ...Child) TooltipEl {
	c.el.ContextMenu(items...)
	return c
}
func (c TooltipEl) W(v float32) TooltipEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c TooltipEl) H(v float32) TooltipEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c TooltipEl) Grow(v float32) TooltipEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c TooltipEl) Alignself(v FlexAlign) TooltipEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c TooltipEl) Ml(v float32) TooltipEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c TooltipEl) Mt(v float32) TooltipEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c TooltipEl) Mr(v float32) TooltipEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c TooltipEl) Mb(v float32) TooltipEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TooltipEl) Text(v string) TooltipEl {
	c.el.setStr(cXTK_PROP_TEXT, v)
	return c
}
func (c TooltipEl) Tip(v string) TooltipEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c TooltipEl) Lang(v string) TooltipEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c TooltipEl) Open(v bool) TooltipEl {
	c.el.setBool(cXTK_PROP_OPEN, v)
	return c
}
func (c TooltipEl) Enabled(v bool) TooltipEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c TooltipEl) Tabstop(v bool) TooltipEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c TooltipEl) Tabindex(v int) TooltipEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c TooltipEl) Tabnav(v TabNav) TooltipEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c TooltipEl) M(v float32) TooltipEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TooltipEl) Mx(v float32) TooltipEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c TooltipEl) My(v float32) TooltipEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TooltipEl) Margin(l, t, r, b float32) TooltipEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c TooltipEl) A11y(a A11y) TooltipEl {
	c.el.a11y(a)
	return c
}
func (c TooltipEl) OnKeydown(f func(KeyEvent) Msg) TooltipEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c TooltipEl) OnKeyup(f func(KeyEvent) Msg) TooltipEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type FlyoutEl struct{ el El }

func (c FlyoutEl) asEl() El { return c.el }

func Flyout() FlyoutEl {
	c := FlyoutEl{el: newEl(cXTK_CTRL_FLYOUT)}
	return c
}
func (c FlyoutEl) Key(key any) FlyoutEl {
	c.el.key(hashAny(key))
	return c
}
func (c FlyoutEl) Focus(token any) FlyoutEl {
	c.el.focus(hashAny(token))
	return c
}
func (c FlyoutEl) Child(kids ...Child) FlyoutEl {
	c.el.attach(kids...)
	return c
}
func (c FlyoutEl) Children(kids ...Child) FlyoutEl {
	c.el.attach(kids...)
	return c
}
func (c FlyoutEl) Extend(kids []Child) FlyoutEl {
	c.el.attach(kids...)
	return c
}
func (c FlyoutEl) ContextMenu(items ...Child) FlyoutEl {
	c.el.ContextMenu(items...)
	return c
}
func (c FlyoutEl) W(v float32) FlyoutEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c FlyoutEl) H(v float32) FlyoutEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c FlyoutEl) Grow(v float32) FlyoutEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c FlyoutEl) Alignself(v FlexAlign) FlyoutEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c FlyoutEl) Ml(v float32) FlyoutEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c FlyoutEl) Mt(v float32) FlyoutEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c FlyoutEl) Mr(v float32) FlyoutEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c FlyoutEl) Mb(v float32) FlyoutEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c FlyoutEl) Text(v string) FlyoutEl {
	c.el.setStr(cXTK_PROP_TEXT, v)
	return c
}
func (c FlyoutEl) Tip(v string) FlyoutEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c FlyoutEl) Lang(v string) FlyoutEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c FlyoutEl) Open(v bool) FlyoutEl {
	c.el.setBool(cXTK_PROP_OPEN, v)
	return c
}
func (c FlyoutEl) Enabled(v bool) FlyoutEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c FlyoutEl) Tabstop(v bool) FlyoutEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c FlyoutEl) Tabindex(v int) FlyoutEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c FlyoutEl) Tabnav(v TabNav) FlyoutEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c FlyoutEl) M(v float32) FlyoutEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c FlyoutEl) Mx(v float32) FlyoutEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c FlyoutEl) My(v float32) FlyoutEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c FlyoutEl) Margin(l, t, r, b float32) FlyoutEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c FlyoutEl) A11y(a A11y) FlyoutEl {
	c.el.a11y(a)
	return c
}
func (c FlyoutEl) OnKeydown(f func(KeyEvent) Msg) FlyoutEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c FlyoutEl) OnKeyup(f func(KeyEvent) Msg) FlyoutEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type MenuflyEl struct{ el El }

func (c MenuflyEl) asEl() El { return c.el }

func Menufly() MenuflyEl {
	c := MenuflyEl{el: newEl(cXTK_CTRL_MENUFLY)}
	return c
}
func (c MenuflyEl) Key(key any) MenuflyEl {
	c.el.key(hashAny(key))
	return c
}
func (c MenuflyEl) Focus(token any) MenuflyEl {
	c.el.focus(hashAny(token))
	return c
}
func (c MenuflyEl) Child(kids ...Child) MenuflyEl {
	c.el.attach(kids...)
	return c
}
func (c MenuflyEl) Children(kids ...Child) MenuflyEl {
	c.el.attach(kids...)
	return c
}
func (c MenuflyEl) Extend(kids []Child) MenuflyEl {
	c.el.attach(kids...)
	return c
}
func (c MenuflyEl) ContextMenu(items ...Child) MenuflyEl {
	c.el.ContextMenu(items...)
	return c
}
func (c MenuflyEl) W(v float32) MenuflyEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c MenuflyEl) H(v float32) MenuflyEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c MenuflyEl) Grow(v float32) MenuflyEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c MenuflyEl) Alignself(v FlexAlign) MenuflyEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c MenuflyEl) Ml(v float32) MenuflyEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c MenuflyEl) Mt(v float32) MenuflyEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c MenuflyEl) Mr(v float32) MenuflyEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c MenuflyEl) Mb(v float32) MenuflyEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c MenuflyEl) Text(v string) MenuflyEl {
	c.el.setStr(cXTK_PROP_TEXT, v)
	return c
}
func (c MenuflyEl) Tip(v string) MenuflyEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c MenuflyEl) Lang(v string) MenuflyEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c MenuflyEl) Open(v bool) MenuflyEl {
	c.el.setBool(cXTK_PROP_OPEN, v)
	return c
}
func (c MenuflyEl) Enabled(v bool) MenuflyEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c MenuflyEl) Tabstop(v bool) MenuflyEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c MenuflyEl) Tabindex(v int) MenuflyEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c MenuflyEl) Tabnav(v TabNav) MenuflyEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c MenuflyEl) M(v float32) MenuflyEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c MenuflyEl) Mx(v float32) MenuflyEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c MenuflyEl) My(v float32) MenuflyEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c MenuflyEl) Margin(l, t, r, b float32) MenuflyEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c MenuflyEl) A11y(a A11y) MenuflyEl {
	c.el.a11y(a)
	return c
}
func (c MenuflyEl) OnKeydown(f func(KeyEvent) Msg) MenuflyEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c MenuflyEl) OnKeyup(f func(KeyEvent) Msg) MenuflyEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type DropdownEl struct{ el El }

func (c DropdownEl) asEl() El { return c.el }

func Dropdown(text string) DropdownEl {
	c := DropdownEl{el: newEl(cXTK_CTRL_DROPDOWN)}
	c.el.setStr(cXTK_PROP_TEXT, text)
	return c
}
func (c DropdownEl) Key(key any) DropdownEl {
	c.el.key(hashAny(key))
	return c
}
func (c DropdownEl) Focus(token any) DropdownEl {
	c.el.focus(hashAny(token))
	return c
}
func (c DropdownEl) Child(kids ...Child) DropdownEl {
	c.el.attach(kids...)
	return c
}
func (c DropdownEl) Children(kids ...Child) DropdownEl {
	c.el.attach(kids...)
	return c
}
func (c DropdownEl) Extend(kids []Child) DropdownEl {
	c.el.attach(kids...)
	return c
}
func (c DropdownEl) ContextMenu(items ...Child) DropdownEl {
	c.el.ContextMenu(items...)
	return c
}
func (c DropdownEl) W(v float32) DropdownEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c DropdownEl) H(v float32) DropdownEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c DropdownEl) Grow(v float32) DropdownEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c DropdownEl) Alignself(v FlexAlign) DropdownEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c DropdownEl) Ml(v float32) DropdownEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c DropdownEl) Mt(v float32) DropdownEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c DropdownEl) Mr(v float32) DropdownEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c DropdownEl) Mb(v float32) DropdownEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c DropdownEl) Tip(v string) DropdownEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c DropdownEl) Lang(v string) DropdownEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c DropdownEl) Enabled(v bool) DropdownEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c DropdownEl) Icon(v string) DropdownEl {
	c.el.setStr(cXTK_PROP_ICON, v)
	return c
}
func (c DropdownEl) Style(v ButtonStyle) DropdownEl {
	c.el.setEnum(cXTK_PROP_BUTTON_STYLE, uint32(v))
	return c
}
func (c DropdownEl) Tabstop(v bool) DropdownEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c DropdownEl) Tabindex(v int) DropdownEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c DropdownEl) Tabnav(v TabNav) DropdownEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c DropdownEl) M(v float32) DropdownEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c DropdownEl) Mx(v float32) DropdownEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c DropdownEl) My(v float32) DropdownEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c DropdownEl) Margin(l, t, r, b float32) DropdownEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c DropdownEl) A11y(a A11y) DropdownEl {
	c.el.a11y(a)
	return c
}
func (c DropdownEl) OnInvoke(msg Msg) DropdownEl {
	c.el.onValue(cXTK_EVENT_INVOKE, msg)
	return c
}
func (c DropdownEl) OnKeydown(f func(KeyEvent) Msg) DropdownEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c DropdownEl) OnKeyup(f func(KeyEvent) Msg) DropdownEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}
func (c DropdownEl) Menu(items ...Child) DropdownEl {
	fly := newEl(cXTK_CTRL_MENUFLY)
	for _, item := range items {
		if item != nil {
			fly.kid(item.asEl().id)
		}
	}
	c.el.kid(fly.id)
	return c
}

type SplitEl struct{ el El }

func (c SplitEl) asEl() El { return c.el }

func Split(text string) SplitEl {
	c := SplitEl{el: newEl(cXTK_CTRL_SPLIT)}
	c.el.setStr(cXTK_PROP_TEXT, text)
	return c
}
func (c SplitEl) Key(key any) SplitEl {
	c.el.key(hashAny(key))
	return c
}
func (c SplitEl) Focus(token any) SplitEl {
	c.el.focus(hashAny(token))
	return c
}
func (c SplitEl) Child(kids ...Child) SplitEl {
	c.el.attach(kids...)
	return c
}
func (c SplitEl) Children(kids ...Child) SplitEl {
	c.el.attach(kids...)
	return c
}
func (c SplitEl) Extend(kids []Child) SplitEl {
	c.el.attach(kids...)
	return c
}
func (c SplitEl) ContextMenu(items ...Child) SplitEl {
	c.el.ContextMenu(items...)
	return c
}
func (c SplitEl) W(v float32) SplitEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c SplitEl) H(v float32) SplitEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c SplitEl) Grow(v float32) SplitEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c SplitEl) Alignself(v FlexAlign) SplitEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c SplitEl) Ml(v float32) SplitEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c SplitEl) Mt(v float32) SplitEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c SplitEl) Mr(v float32) SplitEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c SplitEl) Mb(v float32) SplitEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c SplitEl) Tip(v string) SplitEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c SplitEl) Lang(v string) SplitEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c SplitEl) Enabled(v bool) SplitEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c SplitEl) Icon(v string) SplitEl {
	c.el.setStr(cXTK_PROP_ICON, v)
	return c
}
func (c SplitEl) Style(v ButtonStyle) SplitEl {
	c.el.setEnum(cXTK_PROP_BUTTON_STYLE, uint32(v))
	return c
}
func (c SplitEl) Tabstop(v bool) SplitEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c SplitEl) Tabindex(v int) SplitEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c SplitEl) Tabnav(v TabNav) SplitEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c SplitEl) M(v float32) SplitEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c SplitEl) Mx(v float32) SplitEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c SplitEl) My(v float32) SplitEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c SplitEl) Margin(l, t, r, b float32) SplitEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c SplitEl) A11y(a A11y) SplitEl {
	c.el.a11y(a)
	return c
}
func (c SplitEl) OnInvoke(msg Msg) SplitEl {
	c.el.onValue(cXTK_EVENT_INVOKE, msg)
	return c
}
func (c SplitEl) OnKeydown(f func(KeyEvent) Msg) SplitEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c SplitEl) OnKeyup(f func(KeyEvent) Msg) SplitEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}
func (c SplitEl) Menu(items ...Child) SplitEl {
	fly := newEl(cXTK_CTRL_MENUFLY)
	for _, item := range items {
		if item != nil {
			fly.kid(item.asEl().id)
		}
	}
	c.el.kid(fly.id)
	return c
}

type ComboEl struct{ el El }

func (c ComboEl) asEl() El { return c.el }

func Combo(text string) ComboEl {
	c := ComboEl{el: newEl(cXTK_CTRL_COMBO)}
	c.el.setStr(cXTK_PROP_PLACEHOLDER, text)
	return c
}
func (c ComboEl) Key(key any) ComboEl {
	c.el.key(hashAny(key))
	return c
}
func (c ComboEl) Focus(token any) ComboEl {
	c.el.focus(hashAny(token))
	return c
}
func (c ComboEl) Child(kids ...Child) ComboEl {
	c.el.attach(kids...)
	return c
}
func (c ComboEl) Children(kids ...Child) ComboEl {
	c.el.attach(kids...)
	return c
}
func (c ComboEl) Extend(kids []Child) ComboEl {
	c.el.attach(kids...)
	return c
}
func (c ComboEl) ContextMenu(items ...Child) ComboEl {
	c.el.ContextMenu(items...)
	return c
}
func (c ComboEl) W(v float32) ComboEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c ComboEl) H(v float32) ComboEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c ComboEl) Grow(v float32) ComboEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c ComboEl) Alignself(v FlexAlign) ComboEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c ComboEl) Ml(v float32) ComboEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c ComboEl) Mt(v float32) ComboEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c ComboEl) Mr(v float32) ComboEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ComboEl) Mb(v float32) ComboEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ComboEl) Tip(v string) ComboEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c ComboEl) Lang(v string) ComboEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c ComboEl) Enabled(v bool) ComboEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c ComboEl) Sel(v int) ComboEl {
	c.el.setI32(cXTK_PROP_SELECTED_INDEX, int32(v))
	return c
}
func (c ComboEl) Text(v string) ComboEl {
	c.el.setStr(cXTK_PROP_TEXT, v)
	return c
}
func (c ComboEl) Editable(v bool) ComboEl {
	c.el.setBool(cXTK_PROP_IS_EDITABLE, v)
	return c
}
func (c ComboEl) Tabstop(v bool) ComboEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c ComboEl) Tabindex(v int) ComboEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c ComboEl) Tabnav(v TabNav) ComboEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c ComboEl) M(v float32) ComboEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ComboEl) Mx(v float32) ComboEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ComboEl) My(v float32) ComboEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ComboEl) Margin(l, t, r, b float32) ComboEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c ComboEl) A11y(a A11y) ComboEl {
	c.el.a11y(a)
	return c
}
func (c ComboEl) OnSelect(f func(int) Msg) ComboEl {
	c.el.onI32(cXTK_EVENT_SELECT, f)
	return c
}
func (c ComboEl) OnInvoke(msg Msg) ComboEl {
	c.el.onValue(cXTK_EVENT_INVOKE, msg)
	return c
}
func (c ComboEl) OnSubmit(f func(string) Msg) ComboEl {
	c.el.onStr(cXTK_EVENT_SUBMIT_STRING, f)
	return c
}
func (c ComboEl) OnKeydown(f func(KeyEvent) Msg) ComboEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c ComboEl) OnKeyup(f func(KeyEvent) Msg) ComboEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}
func (c ComboEl) Items(items []string) ComboEl {
	c.el.setModelStrings(items)
	return c
}

type ExpanderEl struct{ el El }

func (c ExpanderEl) asEl() El { return c.el }

func Expander(text string) ExpanderEl {
	c := ExpanderEl{el: newEl(cXTK_CTRL_EXPANDER)}
	c.el.setStr(cXTK_PROP_TEXT, text)
	return c
}
func (c ExpanderEl) Key(key any) ExpanderEl {
	c.el.key(hashAny(key))
	return c
}
func (c ExpanderEl) Focus(token any) ExpanderEl {
	c.el.focus(hashAny(token))
	return c
}
func (c ExpanderEl) Child(kids ...Child) ExpanderEl {
	c.el.attach(kids...)
	return c
}
func (c ExpanderEl) Children(kids ...Child) ExpanderEl {
	c.el.attach(kids...)
	return c
}
func (c ExpanderEl) Extend(kids []Child) ExpanderEl {
	c.el.attach(kids...)
	return c
}
func (c ExpanderEl) ContextMenu(items ...Child) ExpanderEl {
	c.el.ContextMenu(items...)
	return c
}
func (c ExpanderEl) W(v float32) ExpanderEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c ExpanderEl) H(v float32) ExpanderEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c ExpanderEl) Grow(v float32) ExpanderEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c ExpanderEl) Alignself(v FlexAlign) ExpanderEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c ExpanderEl) Ml(v float32) ExpanderEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c ExpanderEl) Mt(v float32) ExpanderEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c ExpanderEl) Mr(v float32) ExpanderEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ExpanderEl) Mb(v float32) ExpanderEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ExpanderEl) Tip(v string) ExpanderEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c ExpanderEl) Lang(v string) ExpanderEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c ExpanderEl) Expanded(v bool) ExpanderEl {
	c.el.setBool(cXTK_PROP_EXPANDED, v)
	return c
}
func (c ExpanderEl) Contenth(v float32) ExpanderEl {
	c.el.setF32(cXTK_PROP_CONTENT_HEIGHT, v)
	return c
}
func (c ExpanderEl) Tabstop(v bool) ExpanderEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c ExpanderEl) Tabindex(v int) ExpanderEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c ExpanderEl) Tabnav(v TabNav) ExpanderEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c ExpanderEl) M(v float32) ExpanderEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ExpanderEl) Mx(v float32) ExpanderEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ExpanderEl) My(v float32) ExpanderEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ExpanderEl) Margin(l, t, r, b float32) ExpanderEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c ExpanderEl) A11y(a A11y) ExpanderEl {
	c.el.a11y(a)
	return c
}
func (c ExpanderEl) OnToggle(f func(bool) Msg) ExpanderEl {
	c.el.onBool(cXTK_EVENT_TOGGLE, f)
	return c
}
func (c ExpanderEl) OnKeydown(f func(KeyEvent) Msg) ExpanderEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c ExpanderEl) OnKeyup(f func(KeyEvent) Msg) ExpanderEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type ExpheadEl struct{ el El }

func (c ExpheadEl) asEl() El { return c.el }

func Exphead() ExpheadEl {
	c := ExpheadEl{el: newEl(cXTK_CTRL_EXPHEAD)}
	return c
}
func (c ExpheadEl) Key(key any) ExpheadEl {
	c.el.key(hashAny(key))
	return c
}
func (c ExpheadEl) Focus(token any) ExpheadEl {
	c.el.focus(hashAny(token))
	return c
}
func (c ExpheadEl) Child(kids ...Child) ExpheadEl {
	c.el.attach(kids...)
	return c
}
func (c ExpheadEl) Children(kids ...Child) ExpheadEl {
	c.el.attach(kids...)
	return c
}
func (c ExpheadEl) Extend(kids []Child) ExpheadEl {
	c.el.attach(kids...)
	return c
}
func (c ExpheadEl) ContextMenu(items ...Child) ExpheadEl {
	c.el.ContextMenu(items...)
	return c
}
func (c ExpheadEl) W(v float32) ExpheadEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c ExpheadEl) H(v float32) ExpheadEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c ExpheadEl) Grow(v float32) ExpheadEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c ExpheadEl) Alignself(v FlexAlign) ExpheadEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c ExpheadEl) Ml(v float32) ExpheadEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c ExpheadEl) Mt(v float32) ExpheadEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c ExpheadEl) Mr(v float32) ExpheadEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ExpheadEl) Mb(v float32) ExpheadEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ExpheadEl) Text(v string) ExpheadEl {
	c.el.setStr(cXTK_PROP_TEXT, v)
	return c
}
func (c ExpheadEl) Tip(v string) ExpheadEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c ExpheadEl) Lang(v string) ExpheadEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c ExpheadEl) Icon(v string) ExpheadEl {
	c.el.setStr(cXTK_PROP_ICON, v)
	return c
}
func (c ExpheadEl) Enabled(v bool) ExpheadEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c ExpheadEl) Selected(v bool) ExpheadEl {
	c.el.setBool(cXTK_PROP_SELECTED, v)
	return c
}
func (c ExpheadEl) Expanded(v bool) ExpheadEl {
	c.el.setBool(cXTK_PROP_EXPANDED, v)
	return c
}
func (c ExpheadEl) Tabstop(v bool) ExpheadEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c ExpheadEl) Tabindex(v int) ExpheadEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c ExpheadEl) Tabnav(v TabNav) ExpheadEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c ExpheadEl) M(v float32) ExpheadEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ExpheadEl) Mx(v float32) ExpheadEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ExpheadEl) My(v float32) ExpheadEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ExpheadEl) Margin(l, t, r, b float32) ExpheadEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c ExpheadEl) A11y(a A11y) ExpheadEl {
	c.el.a11y(a)
	return c
}
func (c ExpheadEl) OnKeydown(f func(KeyEvent) Msg) ExpheadEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c ExpheadEl) OnKeyup(f func(KeyEvent) Msg) ExpheadEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type ExpbodyEl struct{ el El }

func (c ExpbodyEl) asEl() El { return c.el }

func Expbody() ExpbodyEl {
	c := ExpbodyEl{el: newEl(cXTK_CTRL_EXPBODY)}
	return c
}
func (c ExpbodyEl) Key(key any) ExpbodyEl {
	c.el.key(hashAny(key))
	return c
}
func (c ExpbodyEl) Focus(token any) ExpbodyEl {
	c.el.focus(hashAny(token))
	return c
}
func (c ExpbodyEl) Child(kids ...Child) ExpbodyEl {
	c.el.attach(kids...)
	return c
}
func (c ExpbodyEl) Children(kids ...Child) ExpbodyEl {
	c.el.attach(kids...)
	return c
}
func (c ExpbodyEl) Extend(kids []Child) ExpbodyEl {
	c.el.attach(kids...)
	return c
}
func (c ExpbodyEl) ContextMenu(items ...Child) ExpbodyEl {
	c.el.ContextMenu(items...)
	return c
}
func (c ExpbodyEl) W(v float32) ExpbodyEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c ExpbodyEl) H(v float32) ExpbodyEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c ExpbodyEl) Grow(v float32) ExpbodyEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c ExpbodyEl) Shrink(v float32) ExpbodyEl {
	c.el.setF32(cXTK_PROP_SHRINK, v)
	return c
}
func (c ExpbodyEl) Alignself(v FlexAlign) ExpbodyEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c ExpbodyEl) Ml(v float32) ExpbodyEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c ExpbodyEl) Mt(v float32) ExpbodyEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c ExpbodyEl) Mr(v float32) ExpbodyEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ExpbodyEl) Mb(v float32) ExpbodyEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ExpbodyEl) Tip(v string) ExpbodyEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c ExpbodyEl) Lang(v string) ExpbodyEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c ExpbodyEl) Dir(v StackDirection) ExpbodyEl {
	c.el.setEnum(cXTK_PROP_ORIENTATION, uint32(v))
	return c
}
func (c ExpbodyEl) Items(v FlexAlign) ExpbodyEl {
	c.el.setEnum(cXTK_PROP_ALIGN_ITEMS, uint32(v))
	return c
}
func (c ExpbodyEl) Justify(v FlexJustify) ExpbodyEl {
	c.el.setEnum(cXTK_PROP_JUSTIFY_CONTENT, uint32(v))
	return c
}
func (c ExpbodyEl) Gap(v float32) ExpbodyEl {
	c.el.setF32(cXTK_PROP_GAP, v)
	return c
}
func (c ExpbodyEl) Pl(v float32) ExpbodyEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, v)
	return c
}
func (c ExpbodyEl) Pt(v float32) ExpbodyEl {
	c.el.setF32(cXTK_PROP_PADDING_TOP, v)
	return c
}
func (c ExpbodyEl) Pr(v float32) ExpbodyEl {
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, v)
	return c
}
func (c ExpbodyEl) Pb(v float32) ExpbodyEl {
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, v)
	return c
}
func (c ExpbodyEl) Fill(v bool) ExpbodyEl {
	c.el.setBool(cXTK_PROP_FILL, v)
	return c
}
func (c ExpbodyEl) Fitw(v bool) ExpbodyEl {
	c.el.setBool(cXTK_PROP_FIT_WIDTH, v)
	return c
}
func (c ExpbodyEl) Fith(v bool) ExpbodyEl {
	c.el.setBool(cXTK_PROP_FIT_HEIGHT, v)
	return c
}
func (c ExpbodyEl) Wrap(v FlexWrap) ExpbodyEl {
	c.el.setEnum(cXTK_PROP_WRAP, uint32(v))
	return c
}
func (c ExpbodyEl) Drop(v DropOperation) ExpbodyEl {
	c.el.setEnum(cXTK_PROP_DROP_OPERATION, uint32(v))
	return c
}
func (c ExpbodyEl) Dragtext(v string) ExpbodyEl {
	c.el.setStr(cXTK_PROP_DRAG_TEXT, v)
	return c
}
func (c ExpbodyEl) Dragfiles(v string) ExpbodyEl {
	c.el.setStr(cXTK_PROP_DRAG_FILES, v)
	return c
}
func (c ExpbodyEl) Flow(v Direction) ExpbodyEl {
	c.el.setEnum(cXTK_PROP_FLOW_DIRECTION, uint32(v))
	return c
}
func (c ExpbodyEl) Tabstop(v bool) ExpbodyEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c ExpbodyEl) Tabindex(v int) ExpbodyEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c ExpbodyEl) Tabnav(v TabNav) ExpbodyEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c ExpbodyEl) P(v float32) ExpbodyEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, v)
	c.el.setF32(cXTK_PROP_PADDING_TOP, v)
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, v)
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, v)
	return c
}
func (c ExpbodyEl) Px(v float32) ExpbodyEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, v)
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, v)
	return c
}
func (c ExpbodyEl) Py(v float32) ExpbodyEl {
	c.el.setF32(cXTK_PROP_PADDING_TOP, v)
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, v)
	return c
}
func (c ExpbodyEl) M(v float32) ExpbodyEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ExpbodyEl) Mx(v float32) ExpbodyEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ExpbodyEl) My(v float32) ExpbodyEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ExpbodyEl) Padding(l, t, r, b float32) ExpbodyEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, l)
	c.el.setF32(cXTK_PROP_PADDING_TOP, t)
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, r)
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, b)
	return c
}
func (c ExpbodyEl) Margin(l, t, r, b float32) ExpbodyEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c ExpbodyEl) A11y(a A11y) ExpbodyEl {
	c.el.a11y(a)
	return c
}
func (c ExpbodyEl) OnDraghover(f func(bool) Msg) ExpbodyEl {
	c.el.onBool(cXTK_EVENT_DRAG_HOVER, f)
	return c
}
func (c ExpbodyEl) OnDropfiles(f func(string) Msg) ExpbodyEl {
	c.el.onStr(cXTK_EVENT_DROP_FILES, f)
	return c
}
func (c ExpbodyEl) OnDroptext(f func(string) Msg) ExpbodyEl {
	c.el.onStr(cXTK_EVENT_DROP_TEXT, f)
	return c
}
func (c ExpbodyEl) OnDragcompleted(f func(int) Msg) ExpbodyEl {
	c.el.onI32(cXTK_EVENT_DRAG_COMPLETED, f)
	return c
}
func (c ExpbodyEl) OnKeydown(f func(KeyEvent) Msg) ExpbodyEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c ExpbodyEl) OnKeyup(f func(KeyEvent) Msg) ExpbodyEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type InfobarEl struct{ el El }

func (c InfobarEl) asEl() El { return c.el }

func Infobar(text string) InfobarEl {
	c := InfobarEl{el: newEl(cXTK_CTRL_INFOBAR)}
	c.el.setStr(cXTK_PROP_TEXT, text)
	return c
}
func (c InfobarEl) Key(key any) InfobarEl {
	c.el.key(hashAny(key))
	return c
}
func (c InfobarEl) Focus(token any) InfobarEl {
	c.el.focus(hashAny(token))
	return c
}
func (c InfobarEl) Child(kids ...Child) InfobarEl {
	c.el.attach(kids...)
	return c
}
func (c InfobarEl) Children(kids ...Child) InfobarEl {
	c.el.attach(kids...)
	return c
}
func (c InfobarEl) Extend(kids []Child) InfobarEl {
	c.el.attach(kids...)
	return c
}
func (c InfobarEl) ContextMenu(items ...Child) InfobarEl {
	c.el.ContextMenu(items...)
	return c
}
func (c InfobarEl) W(v float32) InfobarEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c InfobarEl) H(v float32) InfobarEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c InfobarEl) Grow(v float32) InfobarEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c InfobarEl) Alignself(v FlexAlign) InfobarEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c InfobarEl) Ml(v float32) InfobarEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c InfobarEl) Mt(v float32) InfobarEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c InfobarEl) Mr(v float32) InfobarEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c InfobarEl) Mb(v float32) InfobarEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c InfobarEl) Message(v string) InfobarEl {
	c.el.setStr(cXTK_PROP_MESSAGE, v)
	return c
}
func (c InfobarEl) Tip(v string) InfobarEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c InfobarEl) Lang(v string) InfobarEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c InfobarEl) Severity(v InfoBarSeverity) InfobarEl {
	c.el.setEnum(cXTK_PROP_SEVERITY, uint32(v))
	return c
}
func (c InfobarEl) Closable(v bool) InfobarEl {
	c.el.setBool(cXTK_PROP_CLOSABLE, v)
	return c
}
func (c InfobarEl) Tabstop(v bool) InfobarEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c InfobarEl) Tabindex(v int) InfobarEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c InfobarEl) Tabnav(v TabNav) InfobarEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c InfobarEl) M(v float32) InfobarEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c InfobarEl) Mx(v float32) InfobarEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c InfobarEl) My(v float32) InfobarEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c InfobarEl) Margin(l, t, r, b float32) InfobarEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c InfobarEl) A11y(a A11y) InfobarEl {
	c.el.a11y(a)
	return c
}
func (c InfobarEl) OnClose(f func(int) Msg) InfobarEl {
	c.el.onI32(cXTK_EVENT_CLOSE, f)
	return c
}
func (c InfobarEl) OnKeydown(f func(KeyEvent) Msg) InfobarEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c InfobarEl) OnKeyup(f func(KeyEvent) Msg) InfobarEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type DialogEl struct{ el El }

func (c DialogEl) asEl() El { return c.el }

func Dialog(text string) DialogEl {
	c := DialogEl{el: newEl(cXTK_CTRL_DIALOG)}
	c.el.setStr(cXTK_PROP_TEXT, text)
	return c
}
func (c DialogEl) Key(key any) DialogEl {
	c.el.key(hashAny(key))
	return c
}
func (c DialogEl) Focus(token any) DialogEl {
	c.el.focus(hashAny(token))
	return c
}
func (c DialogEl) Child(kids ...Child) DialogEl {
	c.el.attach(kids...)
	return c
}
func (c DialogEl) Children(kids ...Child) DialogEl {
	c.el.attach(kids...)
	return c
}
func (c DialogEl) Extend(kids []Child) DialogEl {
	c.el.attach(kids...)
	return c
}
func (c DialogEl) ContextMenu(items ...Child) DialogEl {
	c.el.ContextMenu(items...)
	return c
}
func (c DialogEl) W(v float32) DialogEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c DialogEl) H(v float32) DialogEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c DialogEl) Grow(v float32) DialogEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c DialogEl) Shrink(v float32) DialogEl {
	c.el.setF32(cXTK_PROP_SHRINK, v)
	return c
}
func (c DialogEl) Alignself(v FlexAlign) DialogEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c DialogEl) Ml(v float32) DialogEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c DialogEl) Mt(v float32) DialogEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c DialogEl) Mr(v float32) DialogEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c DialogEl) Mb(v float32) DialogEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c DialogEl) Tip(v string) DialogEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c DialogEl) Lang(v string) DialogEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c DialogEl) Primary(v string) DialogEl {
	c.el.setStr(cXTK_PROP_PRIMARY_TEXT, v)
	return c
}
func (c DialogEl) Secondary(v string) DialogEl {
	c.el.setStr(cXTK_PROP_SECONDARY_TEXT, v)
	return c
}
func (c DialogEl) Close(v string) DialogEl {
	c.el.setStr(cXTK_PROP_CLOSE_TEXT, v)
	return c
}
func (c DialogEl) Contenth(v float32) DialogEl {
	c.el.setF32(cXTK_PROP_CONTENT_HEIGHT, v)
	return c
}
func (c DialogEl) DefaultButton(v DialogButton) DialogEl {
	c.el.setEnum(cXTK_PROP_DIALOG_DEFAULT_BUTTON, uint32(v))
	return c
}
func (c DialogEl) Open(v bool) DialogEl {
	c.el.setBool(cXTK_PROP_OPEN, v)
	return c
}
func (c DialogEl) Tabstop(v bool) DialogEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c DialogEl) Tabindex(v int) DialogEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c DialogEl) Tabnav(v TabNav) DialogEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c DialogEl) M(v float32) DialogEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c DialogEl) Mx(v float32) DialogEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c DialogEl) My(v float32) DialogEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c DialogEl) Margin(l, t, r, b float32) DialogEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c DialogEl) A11y(a A11y) DialogEl {
	c.el.a11y(a)
	return c
}
func (c DialogEl) OnClose(f func(int) Msg) DialogEl {
	c.el.onI32(cXTK_EVENT_CLOSE, f)
	return c
}
func (c DialogEl) OnInvoke(msg Msg) DialogEl {
	c.el.onValue(cXTK_EVENT_INVOKE, msg)
	return c
}
func (c DialogEl) OnKeydown(f func(KeyEvent) Msg) DialogEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c DialogEl) OnKeyup(f func(KeyEvent) Msg) DialogEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type DialogbodyEl struct{ el El }

func (c DialogbodyEl) asEl() El { return c.el }

func Dialogbody() DialogbodyEl {
	c := DialogbodyEl{el: newEl(cXTK_CTRL_DIALOGBODY)}
	return c
}
func (c DialogbodyEl) Key(key any) DialogbodyEl {
	c.el.key(hashAny(key))
	return c
}
func (c DialogbodyEl) Focus(token any) DialogbodyEl {
	c.el.focus(hashAny(token))
	return c
}
func (c DialogbodyEl) Child(kids ...Child) DialogbodyEl {
	c.el.attach(kids...)
	return c
}
func (c DialogbodyEl) Children(kids ...Child) DialogbodyEl {
	c.el.attach(kids...)
	return c
}
func (c DialogbodyEl) Extend(kids []Child) DialogbodyEl {
	c.el.attach(kids...)
	return c
}
func (c DialogbodyEl) ContextMenu(items ...Child) DialogbodyEl {
	c.el.ContextMenu(items...)
	return c
}
func (c DialogbodyEl) W(v float32) DialogbodyEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c DialogbodyEl) H(v float32) DialogbodyEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c DialogbodyEl) Grow(v float32) DialogbodyEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c DialogbodyEl) Shrink(v float32) DialogbodyEl {
	c.el.setF32(cXTK_PROP_SHRINK, v)
	return c
}
func (c DialogbodyEl) Alignself(v FlexAlign) DialogbodyEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c DialogbodyEl) Ml(v float32) DialogbodyEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c DialogbodyEl) Mt(v float32) DialogbodyEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c DialogbodyEl) Mr(v float32) DialogbodyEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c DialogbodyEl) Mb(v float32) DialogbodyEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c DialogbodyEl) Tip(v string) DialogbodyEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c DialogbodyEl) Lang(v string) DialogbodyEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c DialogbodyEl) Dir(v StackDirection) DialogbodyEl {
	c.el.setEnum(cXTK_PROP_ORIENTATION, uint32(v))
	return c
}
func (c DialogbodyEl) Items(v FlexAlign) DialogbodyEl {
	c.el.setEnum(cXTK_PROP_ALIGN_ITEMS, uint32(v))
	return c
}
func (c DialogbodyEl) Justify(v FlexJustify) DialogbodyEl {
	c.el.setEnum(cXTK_PROP_JUSTIFY_CONTENT, uint32(v))
	return c
}
func (c DialogbodyEl) Gap(v float32) DialogbodyEl {
	c.el.setF32(cXTK_PROP_GAP, v)
	return c
}
func (c DialogbodyEl) Pl(v float32) DialogbodyEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, v)
	return c
}
func (c DialogbodyEl) Pt(v float32) DialogbodyEl {
	c.el.setF32(cXTK_PROP_PADDING_TOP, v)
	return c
}
func (c DialogbodyEl) Pr(v float32) DialogbodyEl {
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, v)
	return c
}
func (c DialogbodyEl) Pb(v float32) DialogbodyEl {
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, v)
	return c
}
func (c DialogbodyEl) Fill(v bool) DialogbodyEl {
	c.el.setBool(cXTK_PROP_FILL, v)
	return c
}
func (c DialogbodyEl) Fitw(v bool) DialogbodyEl {
	c.el.setBool(cXTK_PROP_FIT_WIDTH, v)
	return c
}
func (c DialogbodyEl) Fith(v bool) DialogbodyEl {
	c.el.setBool(cXTK_PROP_FIT_HEIGHT, v)
	return c
}
func (c DialogbodyEl) Wrap(v FlexWrap) DialogbodyEl {
	c.el.setEnum(cXTK_PROP_WRAP, uint32(v))
	return c
}
func (c DialogbodyEl) Drop(v DropOperation) DialogbodyEl {
	c.el.setEnum(cXTK_PROP_DROP_OPERATION, uint32(v))
	return c
}
func (c DialogbodyEl) Dragtext(v string) DialogbodyEl {
	c.el.setStr(cXTK_PROP_DRAG_TEXT, v)
	return c
}
func (c DialogbodyEl) Dragfiles(v string) DialogbodyEl {
	c.el.setStr(cXTK_PROP_DRAG_FILES, v)
	return c
}
func (c DialogbodyEl) Flow(v Direction) DialogbodyEl {
	c.el.setEnum(cXTK_PROP_FLOW_DIRECTION, uint32(v))
	return c
}
func (c DialogbodyEl) Tabstop(v bool) DialogbodyEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c DialogbodyEl) Tabindex(v int) DialogbodyEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c DialogbodyEl) Tabnav(v TabNav) DialogbodyEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c DialogbodyEl) P(v float32) DialogbodyEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, v)
	c.el.setF32(cXTK_PROP_PADDING_TOP, v)
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, v)
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, v)
	return c
}
func (c DialogbodyEl) Px(v float32) DialogbodyEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, v)
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, v)
	return c
}
func (c DialogbodyEl) Py(v float32) DialogbodyEl {
	c.el.setF32(cXTK_PROP_PADDING_TOP, v)
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, v)
	return c
}
func (c DialogbodyEl) M(v float32) DialogbodyEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c DialogbodyEl) Mx(v float32) DialogbodyEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c DialogbodyEl) My(v float32) DialogbodyEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c DialogbodyEl) Padding(l, t, r, b float32) DialogbodyEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, l)
	c.el.setF32(cXTK_PROP_PADDING_TOP, t)
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, r)
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, b)
	return c
}
func (c DialogbodyEl) Margin(l, t, r, b float32) DialogbodyEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c DialogbodyEl) A11y(a A11y) DialogbodyEl {
	c.el.a11y(a)
	return c
}
func (c DialogbodyEl) OnDraghover(f func(bool) Msg) DialogbodyEl {
	c.el.onBool(cXTK_EVENT_DRAG_HOVER, f)
	return c
}
func (c DialogbodyEl) OnDropfiles(f func(string) Msg) DialogbodyEl {
	c.el.onStr(cXTK_EVENT_DROP_FILES, f)
	return c
}
func (c DialogbodyEl) OnDroptext(f func(string) Msg) DialogbodyEl {
	c.el.onStr(cXTK_EVENT_DROP_TEXT, f)
	return c
}
func (c DialogbodyEl) OnDragcompleted(f func(int) Msg) DialogbodyEl {
	c.el.onI32(cXTK_EVENT_DRAG_COMPLETED, f)
	return c
}
func (c DialogbodyEl) OnKeydown(f func(KeyEvent) Msg) DialogbodyEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c DialogbodyEl) OnKeyup(f func(KeyEvent) Msg) DialogbodyEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type MenubarEl struct{ el El }

func (c MenubarEl) asEl() El { return c.el }

func Menubar() MenubarEl {
	c := MenubarEl{el: newEl(cXTK_CTRL_MENUBAR)}
	return c
}
func (c MenubarEl) Key(key any) MenubarEl {
	c.el.key(hashAny(key))
	return c
}
func (c MenubarEl) Focus(token any) MenubarEl {
	c.el.focus(hashAny(token))
	return c
}
func (c MenubarEl) Child(kids ...Child) MenubarEl {
	c.el.attach(kids...)
	return c
}
func (c MenubarEl) Children(kids ...Child) MenubarEl {
	c.el.attach(kids...)
	return c
}
func (c MenubarEl) Extend(kids []Child) MenubarEl {
	c.el.attach(kids...)
	return c
}
func (c MenubarEl) ContextMenu(items ...Child) MenubarEl {
	c.el.ContextMenu(items...)
	return c
}
func (c MenubarEl) W(v float32) MenubarEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c MenubarEl) H(v float32) MenubarEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c MenubarEl) Grow(v float32) MenubarEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c MenubarEl) Shrink(v float32) MenubarEl {
	c.el.setF32(cXTK_PROP_SHRINK, v)
	return c
}
func (c MenubarEl) Alignself(v FlexAlign) MenubarEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c MenubarEl) Ml(v float32) MenubarEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c MenubarEl) Mt(v float32) MenubarEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c MenubarEl) Mr(v float32) MenubarEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c MenubarEl) Mb(v float32) MenubarEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c MenubarEl) Tip(v string) MenubarEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c MenubarEl) Lang(v string) MenubarEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c MenubarEl) Tabstop(v bool) MenubarEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c MenubarEl) Tabindex(v int) MenubarEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c MenubarEl) Tabnav(v TabNav) MenubarEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c MenubarEl) M(v float32) MenubarEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c MenubarEl) Mx(v float32) MenubarEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c MenubarEl) My(v float32) MenubarEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c MenubarEl) Margin(l, t, r, b float32) MenubarEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c MenubarEl) A11y(a A11y) MenubarEl {
	c.el.a11y(a)
	return c
}
func (c MenubarEl) OnKeydown(f func(KeyEvent) Msg) MenubarEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c MenubarEl) OnKeyup(f func(KeyEvent) Msg) MenubarEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type MenuitemEl struct{ el El }

func (c MenuitemEl) asEl() El { return c.el }

func Menuitem(text string) MenuitemEl {
	c := MenuitemEl{el: newEl(cXTK_CTRL_MENUITEM)}
	c.el.setStr(cXTK_PROP_TEXT, text)
	return c
}
func (c MenuitemEl) Key(key any) MenuitemEl {
	c.el.key(hashAny(key))
	return c
}
func (c MenuitemEl) Focus(token any) MenuitemEl {
	c.el.focus(hashAny(token))
	return c
}
func (c MenuitemEl) Child(kids ...Child) MenuitemEl {
	c.el.attach(kids...)
	return c
}
func (c MenuitemEl) Children(kids ...Child) MenuitemEl {
	c.el.attach(kids...)
	return c
}
func (c MenuitemEl) Extend(kids []Child) MenuitemEl {
	c.el.attach(kids...)
	return c
}
func (c MenuitemEl) ContextMenu(items ...Child) MenuitemEl {
	c.el.ContextMenu(items...)
	return c
}
func (c MenuitemEl) W(v float32) MenuitemEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c MenuitemEl) H(v float32) MenuitemEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c MenuitemEl) Grow(v float32) MenuitemEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c MenuitemEl) Alignself(v FlexAlign) MenuitemEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c MenuitemEl) Ml(v float32) MenuitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c MenuitemEl) Mt(v float32) MenuitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c MenuitemEl) Mr(v float32) MenuitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c MenuitemEl) Mb(v float32) MenuitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c MenuitemEl) Tip(v string) MenuitemEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c MenuitemEl) Lang(v string) MenuitemEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c MenuitemEl) Icon(v string) MenuitemEl {
	c.el.setStr(cXTK_PROP_ICON, v)
	return c
}
func (c MenuitemEl) Enabled(v bool) MenuitemEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c MenuitemEl) Selected(v bool) MenuitemEl {
	c.el.setBool(cXTK_PROP_SELECTED, v)
	return c
}
func (c MenuitemEl) Expanded(v bool) MenuitemEl {
	c.el.setBool(cXTK_PROP_EXPANDED, v)
	return c
}
func (c MenuitemEl) Tabstop(v bool) MenuitemEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c MenuitemEl) Tabindex(v int) MenuitemEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c MenuitemEl) Tabnav(v TabNav) MenuitemEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c MenuitemEl) M(v float32) MenuitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c MenuitemEl) Mx(v float32) MenuitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c MenuitemEl) My(v float32) MenuitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c MenuitemEl) Margin(l, t, r, b float32) MenuitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c MenuitemEl) A11y(a A11y) MenuitemEl {
	c.el.a11y(a)
	return c
}
func (c MenuitemEl) OnInvoke(msg Msg) MenuitemEl {
	c.el.onValue(cXTK_EVENT_INVOKE, msg)
	return c
}
func (c MenuitemEl) OnKeydown(f func(KeyEvent) Msg) MenuitemEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c MenuitemEl) OnKeyup(f func(KeyEvent) Msg) MenuitemEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type NavEl struct{ el El }

func (c NavEl) asEl() El { return c.el }

func Nav() NavEl {
	c := NavEl{el: newEl(cXTK_CTRL_NAV)}
	return c
}
func (c NavEl) Key(key any) NavEl {
	c.el.key(hashAny(key))
	return c
}
func (c NavEl) Focus(token any) NavEl {
	c.el.focus(hashAny(token))
	return c
}
func (c NavEl) Child(kids ...Child) NavEl {
	c.el.attach(kids...)
	return c
}
func (c NavEl) Children(kids ...Child) NavEl {
	c.el.attach(kids...)
	return c
}
func (c NavEl) Extend(kids []Child) NavEl {
	c.el.attach(kids...)
	return c
}
func (c NavEl) ContextMenu(items ...Child) NavEl {
	c.el.ContextMenu(items...)
	return c
}
func (c NavEl) W(v float32) NavEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c NavEl) H(v float32) NavEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c NavEl) Grow(v float32) NavEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c NavEl) Alignself(v FlexAlign) NavEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c NavEl) Ml(v float32) NavEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c NavEl) Mt(v float32) NavEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c NavEl) Mr(v float32) NavEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c NavEl) Mb(v float32) NavEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c NavEl) Tip(v string) NavEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c NavEl) Lang(v string) NavEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c NavEl) Enabled(v bool) NavEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c NavEl) Sel(v int) NavEl {
	c.el.setI32(cXTK_PROP_SELECTED_INDEX, int32(v))
	return c
}
func (c NavEl) Display(v NavPaneMode) NavEl {
	c.el.setEnum(cXTK_PROP_DISPLAY_MODE, uint32(v))
	return c
}
func (c NavEl) SettingsVisible(v bool) NavEl {
	c.el.setBool(cXTK_PROP_SETTINGS_VISIBLE, v)
	return c
}
func (c NavEl) PaneTitle(v string) NavEl {
	c.el.setStr(cXTK_PROP_PANE_TITLE, v)
	return c
}
func (c NavEl) AlwaysShowHeader(v bool) NavEl {
	c.el.setBool(cXTK_PROP_ALWAYS_SHOW_HEADER, v)
	return c
}
func (c NavEl) BackButton(v NavBackButton) NavEl {
	c.el.setEnum(cXTK_PROP_NAV_BACK_BUTTON, uint32(v))
	return c
}
func (c NavEl) BackEnabled(v bool) NavEl {
	c.el.setBool(cXTK_PROP_NAV_BACK_ENABLED, v)
	return c
}
func (c NavEl) Tabstop(v bool) NavEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c NavEl) Tabindex(v int) NavEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c NavEl) Tabnav(v TabNav) NavEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c NavEl) M(v float32) NavEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c NavEl) Mx(v float32) NavEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c NavEl) My(v float32) NavEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c NavEl) Margin(l, t, r, b float32) NavEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c NavEl) A11y(a A11y) NavEl {
	c.el.a11y(a)
	return c
}
func (c NavEl) OnSelect(f func(int) Msg) NavEl {
	c.el.onI32(cXTK_EVENT_SELECT, f)
	return c
}
func (c NavEl) OnInvoke(msg Msg) NavEl {
	c.el.onValue(cXTK_EVENT_INVOKE, msg)
	return c
}
func (c NavEl) OnBackrequested(msg Msg) NavEl {
	c.el.onValue(cXTK_EVENT_BACK_REQUESTED, msg)
	return c
}
func (c NavEl) OnKeydown(f func(KeyEvent) Msg) NavEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c NavEl) OnKeyup(f func(KeyEvent) Msg) NavEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}
func (c NavEl) Items(items []NavItem) NavEl {
	c.el.setModelNavItems(items)
	return c
}
func (c NavEl) WindowTitlebar(v NavTitleBar) NavEl {
	c.el.setModelNavTitlebar(v)
	return c
}
func (c NavEl) AppTitle(v string) NavEl {
	c.el.setModelNavTitle(v)
	return c
}

type NavitemEl struct{ el El }

func (c NavitemEl) asEl() El { return c.el }

func Navitem(text string) NavitemEl {
	c := NavitemEl{el: newEl(cXTK_CTRL_NAVITEM)}
	c.el.setStr(cXTK_PROP_TEXT, text)
	return c
}
func (c NavitemEl) Key(key any) NavitemEl {
	c.el.key(hashAny(key))
	return c
}
func (c NavitemEl) Focus(token any) NavitemEl {
	c.el.focus(hashAny(token))
	return c
}
func (c NavitemEl) Child(kids ...Child) NavitemEl {
	c.el.attach(kids...)
	return c
}
func (c NavitemEl) Children(kids ...Child) NavitemEl {
	c.el.attach(kids...)
	return c
}
func (c NavitemEl) Extend(kids []Child) NavitemEl {
	c.el.attach(kids...)
	return c
}
func (c NavitemEl) ContextMenu(items ...Child) NavitemEl {
	c.el.ContextMenu(items...)
	return c
}
func (c NavitemEl) W(v float32) NavitemEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c NavitemEl) H(v float32) NavitemEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c NavitemEl) Grow(v float32) NavitemEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c NavitemEl) Alignself(v FlexAlign) NavitemEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c NavitemEl) Ml(v float32) NavitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c NavitemEl) Mt(v float32) NavitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c NavitemEl) Mr(v float32) NavitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c NavitemEl) Mb(v float32) NavitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c NavitemEl) Tip(v string) NavitemEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c NavitemEl) Lang(v string) NavitemEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c NavitemEl) Icon(v string) NavitemEl {
	c.el.setStr(cXTK_PROP_ICON, v)
	return c
}
func (c NavitemEl) Enabled(v bool) NavitemEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c NavitemEl) Selected(v bool) NavitemEl {
	c.el.setBool(cXTK_PROP_SELECTED, v)
	return c
}
func (c NavitemEl) Expanded(v bool) NavitemEl {
	c.el.setBool(cXTK_PROP_EXPANDED, v)
	return c
}
func (c NavitemEl) Tabstop(v bool) NavitemEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c NavitemEl) Tabindex(v int) NavitemEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c NavitemEl) Tabnav(v TabNav) NavitemEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c NavitemEl) M(v float32) NavitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c NavitemEl) Mx(v float32) NavitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c NavitemEl) My(v float32) NavitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c NavitemEl) Margin(l, t, r, b float32) NavitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c NavitemEl) A11y(a A11y) NavitemEl {
	c.el.a11y(a)
	return c
}
func (c NavitemEl) OnInvoke(msg Msg) NavitemEl {
	c.el.onValue(cXTK_EVENT_INVOKE, msg)
	return c
}
func (c NavitemEl) OnKeydown(f func(KeyEvent) Msg) NavitemEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c NavitemEl) OnKeyup(f func(KeyEvent) Msg) NavitemEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type TabsEl struct{ el El }

func (c TabsEl) asEl() El { return c.el }

func Tabs() TabsEl {
	c := TabsEl{el: newEl(cXTK_CTRL_TABS)}
	return c
}
func (c TabsEl) Key(key any) TabsEl {
	c.el.key(hashAny(key))
	return c
}
func (c TabsEl) Focus(token any) TabsEl {
	c.el.focus(hashAny(token))
	return c
}
func (c TabsEl) Child(kids ...Child) TabsEl {
	c.el.attach(kids...)
	return c
}
func (c TabsEl) Children(kids ...Child) TabsEl {
	c.el.attach(kids...)
	return c
}
func (c TabsEl) Extend(kids []Child) TabsEl {
	c.el.attach(kids...)
	return c
}
func (c TabsEl) ContextMenu(items ...Child) TabsEl {
	c.el.ContextMenu(items...)
	return c
}
func (c TabsEl) W(v float32) TabsEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c TabsEl) H(v float32) TabsEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c TabsEl) Grow(v float32) TabsEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c TabsEl) Alignself(v FlexAlign) TabsEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c TabsEl) Ml(v float32) TabsEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c TabsEl) Mt(v float32) TabsEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c TabsEl) Mr(v float32) TabsEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c TabsEl) Mb(v float32) TabsEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TabsEl) Tip(v string) TabsEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c TabsEl) Lang(v string) TabsEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c TabsEl) Enabled(v bool) TabsEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c TabsEl) Sel(v int) TabsEl {
	c.el.setI32(cXTK_PROP_SELECTED_INDEX, int32(v))
	return c
}
func (c TabsEl) Nitem(v int) TabsEl {
	c.el.setI32(cXTK_PROP_ITEM_COUNT, int32(v))
	return c
}
func (c TabsEl) Tabstop(v bool) TabsEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c TabsEl) Tabindex(v int) TabsEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c TabsEl) Tabnav(v TabNav) TabsEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c TabsEl) Addvisible(v bool) TabsEl {
	c.el.setBool(cXTK_PROP_ADD_VISIBLE, v)
	return c
}
func (c TabsEl) M(v float32) TabsEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TabsEl) Mx(v float32) TabsEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c TabsEl) My(v float32) TabsEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TabsEl) Margin(l, t, r, b float32) TabsEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c TabsEl) A11y(a A11y) TabsEl {
	c.el.a11y(a)
	return c
}
func (c TabsEl) OnSelect(f func(int) Msg) TabsEl {
	c.el.onI32(cXTK_EVENT_SELECT, f)
	return c
}
func (c TabsEl) OnClose(f func(int) Msg) TabsEl {
	c.el.onI32(cXTK_EVENT_CLOSE, f)
	return c
}
func (c TabsEl) OnInvoke(msg Msg) TabsEl {
	c.el.onValue(cXTK_EVENT_INVOKE, msg)
	return c
}
func (c TabsEl) OnMove(f func(int, int) Msg) TabsEl {
	c.el.onMove(cXTK_EVENT_MOVE, f)
	return c
}
func (c TabsEl) OnKeydown(f func(KeyEvent) Msg) TabsEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c TabsEl) OnKeyup(f func(KeyEvent) Msg) TabsEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}
func (c TabsEl) Items(items []TabItem) TabsEl {
	c.el.setModelTabs(items)
	return c
}

type TabitemEl struct{ el El }

func (c TabitemEl) asEl() El { return c.el }

func Tabitem(text string) TabitemEl {
	c := TabitemEl{el: newEl(cXTK_CTRL_TABITEM)}
	c.el.setStr(cXTK_PROP_TEXT, text)
	return c
}
func (c TabitemEl) Key(key any) TabitemEl {
	c.el.key(hashAny(key))
	return c
}
func (c TabitemEl) Focus(token any) TabitemEl {
	c.el.focus(hashAny(token))
	return c
}
func (c TabitemEl) Child(kids ...Child) TabitemEl {
	c.el.attach(kids...)
	return c
}
func (c TabitemEl) Children(kids ...Child) TabitemEl {
	c.el.attach(kids...)
	return c
}
func (c TabitemEl) Extend(kids []Child) TabitemEl {
	c.el.attach(kids...)
	return c
}
func (c TabitemEl) ContextMenu(items ...Child) TabitemEl {
	c.el.ContextMenu(items...)
	return c
}
func (c TabitemEl) W(v float32) TabitemEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c TabitemEl) H(v float32) TabitemEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c TabitemEl) Grow(v float32) TabitemEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c TabitemEl) Alignself(v FlexAlign) TabitemEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c TabitemEl) Ml(v float32) TabitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c TabitemEl) Mt(v float32) TabitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c TabitemEl) Mr(v float32) TabitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c TabitemEl) Mb(v float32) TabitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TabitemEl) Tip(v string) TabitemEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c TabitemEl) Lang(v string) TabitemEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c TabitemEl) Icon(v string) TabitemEl {
	c.el.setStr(cXTK_PROP_ICON, v)
	return c
}
func (c TabitemEl) Enabled(v bool) TabitemEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c TabitemEl) Selected(v bool) TabitemEl {
	c.el.setBool(cXTK_PROP_SELECTED, v)
	return c
}
func (c TabitemEl) Expanded(v bool) TabitemEl {
	c.el.setBool(cXTK_PROP_EXPANDED, v)
	return c
}
func (c TabitemEl) Tabstop(v bool) TabitemEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c TabitemEl) Tabindex(v int) TabitemEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c TabitemEl) Tabnav(v TabNav) TabitemEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c TabitemEl) M(v float32) TabitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TabitemEl) Mx(v float32) TabitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c TabitemEl) My(v float32) TabitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TabitemEl) Margin(l, t, r, b float32) TabitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c TabitemEl) A11y(a A11y) TabitemEl {
	c.el.a11y(a)
	return c
}
func (c TabitemEl) OnInvoke(msg Msg) TabitemEl {
	c.el.onValue(cXTK_EVENT_INVOKE, msg)
	return c
}
func (c TabitemEl) OnKeydown(f func(KeyEvent) Msg) TabitemEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c TabitemEl) OnKeyup(f func(KeyEvent) Msg) TabitemEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type ListitemEl struct{ el El }

func (c ListitemEl) asEl() El { return c.el }

func Listitem() ListitemEl {
	c := ListitemEl{el: newEl(cXTK_CTRL_LISTITEM)}
	return c
}
func (c ListitemEl) Key(key any) ListitemEl {
	c.el.key(hashAny(key))
	return c
}
func (c ListitemEl) Focus(token any) ListitemEl {
	c.el.focus(hashAny(token))
	return c
}
func (c ListitemEl) Child(kids ...Child) ListitemEl {
	c.el.attach(kids...)
	return c
}
func (c ListitemEl) Children(kids ...Child) ListitemEl {
	c.el.attach(kids...)
	return c
}
func (c ListitemEl) Extend(kids []Child) ListitemEl {
	c.el.attach(kids...)
	return c
}
func (c ListitemEl) ContextMenu(items ...Child) ListitemEl {
	c.el.ContextMenu(items...)
	return c
}
func (c ListitemEl) W(v float32) ListitemEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c ListitemEl) H(v float32) ListitemEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c ListitemEl) Grow(v float32) ListitemEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c ListitemEl) Alignself(v FlexAlign) ListitemEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c ListitemEl) Ml(v float32) ListitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c ListitemEl) Mt(v float32) ListitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c ListitemEl) Mr(v float32) ListitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ListitemEl) Mb(v float32) ListitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ListitemEl) Text(v string) ListitemEl {
	c.el.setStr(cXTK_PROP_TEXT, v)
	return c
}
func (c ListitemEl) Tip(v string) ListitemEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c ListitemEl) Lang(v string) ListitemEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c ListitemEl) Icon(v string) ListitemEl {
	c.el.setStr(cXTK_PROP_ICON, v)
	return c
}
func (c ListitemEl) Enabled(v bool) ListitemEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c ListitemEl) Selected(v bool) ListitemEl {
	c.el.setBool(cXTK_PROP_SELECTED, v)
	return c
}
func (c ListitemEl) Expanded(v bool) ListitemEl {
	c.el.setBool(cXTK_PROP_EXPANDED, v)
	return c
}
func (c ListitemEl) Tabstop(v bool) ListitemEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c ListitemEl) Tabindex(v int) ListitemEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c ListitemEl) Tabnav(v TabNav) ListitemEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c ListitemEl) M(v float32) ListitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ListitemEl) Mx(v float32) ListitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ListitemEl) My(v float32) ListitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ListitemEl) Margin(l, t, r, b float32) ListitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c ListitemEl) A11y(a A11y) ListitemEl {
	c.el.a11y(a)
	return c
}
func (c ListitemEl) OnInvoke(msg Msg) ListitemEl {
	c.el.onValue(cXTK_EVENT_INVOKE, msg)
	return c
}
func (c ListitemEl) OnKeydown(f func(KeyEvent) Msg) ListitemEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c ListitemEl) OnKeyup(f func(KeyEvent) Msg) ListitemEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type ListboxEl struct{ el El }

func (c ListboxEl) asEl() El { return c.el }

func Listbox() ListboxEl {
	c := ListboxEl{el: newEl(cXTK_CTRL_LISTBOX)}
	return c
}
func (c ListboxEl) Key(key any) ListboxEl {
	c.el.key(hashAny(key))
	return c
}
func (c ListboxEl) Focus(token any) ListboxEl {
	c.el.focus(hashAny(token))
	return c
}
func (c ListboxEl) Child(kids ...Child) ListboxEl {
	c.el.attach(kids...)
	return c
}
func (c ListboxEl) Children(kids ...Child) ListboxEl {
	c.el.attach(kids...)
	return c
}
func (c ListboxEl) Extend(kids []Child) ListboxEl {
	c.el.attach(kids...)
	return c
}
func (c ListboxEl) ContextMenu(items ...Child) ListboxEl {
	c.el.ContextMenu(items...)
	return c
}
func (c ListboxEl) W(v float32) ListboxEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c ListboxEl) H(v float32) ListboxEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c ListboxEl) Grow(v float32) ListboxEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c ListboxEl) Alignself(v FlexAlign) ListboxEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c ListboxEl) Ml(v float32) ListboxEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c ListboxEl) Mt(v float32) ListboxEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c ListboxEl) Mr(v float32) ListboxEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ListboxEl) Mb(v float32) ListboxEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ListboxEl) Tip(v string) ListboxEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c ListboxEl) Lang(v string) ListboxEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c ListboxEl) Enabled(v bool) ListboxEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c ListboxEl) Sel(v int) ListboxEl {
	c.el.setI32(cXTK_PROP_SELECTED_INDEX, int32(v))
	return c
}
func (c ListboxEl) Nitem(v int) ListboxEl {
	c.el.setI32(cXTK_PROP_ITEM_COUNT, int32(v))
	return c
}
func (c ListboxEl) Itemh(v float32) ListboxEl {
	c.el.setF32(cXTK_PROP_ITEM_HEIGHT, v)
	return c
}
func (c ListboxEl) Itemw(v float32) ListboxEl {
	c.el.setF32(cXTK_PROP_ITEM_WIDTH, v)
	return c
}
func (c ListboxEl) Ncol(v int) ListboxEl {
	c.el.setI32(cXTK_PROP_COLUMN_COUNT, int32(v))
	return c
}
func (c ListboxEl) Mode(v ListSelMode) ListboxEl {
	c.el.setEnum(cXTK_PROP_SELECTION_MODE, uint32(v))
	return c
}
func (c ListboxEl) First(v int) ListboxEl {
	c.el.setI32(cXTK_PROP_REALIZED_FIRST, int32(v))
	return c
}
func (c ListboxEl) Rectsel(v bool) ListboxEl {
	c.el.setBool(cXTK_PROP_RECTANGLE_SELECTION, v)
	return c
}
func (c ListboxEl) Contentw(v float32) ListboxEl {
	c.el.setF32(cXTK_PROP_CONTENT_WIDTH, v)
	return c
}
func (c ListboxEl) X(v float32) ListboxEl {
	c.el.setF32(cXTK_PROP_SCROLL_X, v)
	return c
}
func (c ListboxEl) Y(v float32) ListboxEl {
	c.el.setF32(cXTK_PROP_SCROLL_Y, v)
	return c
}
func (c ListboxEl) Tabstop(v bool) ListboxEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c ListboxEl) Tabindex(v int) ListboxEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c ListboxEl) Tabnav(v TabNav) ListboxEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c ListboxEl) Selranges(v []SelRange) ListboxEl {
	c.el.setSelRanges(cXTK_PROP_SELECTED_RANGES, v)
	return c
}
func (c ListboxEl) M(v float32) ListboxEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ListboxEl) Mx(v float32) ListboxEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ListboxEl) My(v float32) ListboxEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ListboxEl) Margin(l, t, r, b float32) ListboxEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c ListboxEl) A11y(a A11y) ListboxEl {
	c.el.a11y(a)
	return c
}
func (c ListboxEl) OnSelect(f func(int) Msg) ListboxEl {
	c.el.onI32(cXTK_EVENT_SELECT, f)
	return c
}
func (c ListboxEl) OnSelectranges(f func([]SelRange, int) Msg) ListboxEl {
	c.el.onRanges(cXTK_EVENT_SELECT_RANGES, f)
	return c
}
func (c ListboxEl) OnInvoke(f func(int) Msg) ListboxEl {
	c.el.onI32(cXTK_EVENT_INVOKE, f)
	return c
}
func (c ListboxEl) OnScroll(f func(ScrollPos) Msg) ListboxEl {
	c.el.onScroll(cXTK_EVENT_SCROLL, f)
	return c
}
func (c ListboxEl) OnKeydown(f func(KeyEvent) Msg) ListboxEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c ListboxEl) OnKeyup(f func(KeyEvent) Msg) ListboxEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}
func (c ListboxEl) Items(count int, item func(int) Child) ListboxEl {
	c.el.items(count, item)
	return c
}
func (c ListboxEl) Groups(counts []int, header func(int) Child) ListboxEl {
	c.el.groups(counts, header)
	return c
}
func (c ListboxEl) Names(names []string) ListboxEl {
	c.el.setModelStrings(names)
	return c
}

type GridviewEl struct{ el El }

func (c GridviewEl) asEl() El { return c.el }

func Gridview() GridviewEl {
	c := GridviewEl{el: newEl(cXTK_CTRL_GRIDVIEW)}
	return c
}
func (c GridviewEl) Key(key any) GridviewEl {
	c.el.key(hashAny(key))
	return c
}
func (c GridviewEl) Focus(token any) GridviewEl {
	c.el.focus(hashAny(token))
	return c
}
func (c GridviewEl) Child(kids ...Child) GridviewEl {
	c.el.attach(kids...)
	return c
}
func (c GridviewEl) Children(kids ...Child) GridviewEl {
	c.el.attach(kids...)
	return c
}
func (c GridviewEl) Extend(kids []Child) GridviewEl {
	c.el.attach(kids...)
	return c
}
func (c GridviewEl) ContextMenu(items ...Child) GridviewEl {
	c.el.ContextMenu(items...)
	return c
}
func (c GridviewEl) W(v float32) GridviewEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c GridviewEl) H(v float32) GridviewEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c GridviewEl) Grow(v float32) GridviewEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c GridviewEl) Alignself(v FlexAlign) GridviewEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c GridviewEl) Ml(v float32) GridviewEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c GridviewEl) Mt(v float32) GridviewEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c GridviewEl) Mr(v float32) GridviewEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c GridviewEl) Mb(v float32) GridviewEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c GridviewEl) Tip(v string) GridviewEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c GridviewEl) Lang(v string) GridviewEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c GridviewEl) Enabled(v bool) GridviewEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c GridviewEl) Sel(v int) GridviewEl {
	c.el.setI32(cXTK_PROP_SELECTED_INDEX, int32(v))
	return c
}
func (c GridviewEl) Nitem(v int) GridviewEl {
	c.el.setI32(cXTK_PROP_ITEM_COUNT, int32(v))
	return c
}
func (c GridviewEl) Itemh(v float32) GridviewEl {
	c.el.setF32(cXTK_PROP_ITEM_HEIGHT, v)
	return c
}
func (c GridviewEl) Itemw(v float32) GridviewEl {
	c.el.setF32(cXTK_PROP_ITEM_WIDTH, v)
	return c
}
func (c GridviewEl) Ncol(v int) GridviewEl {
	c.el.setI32(cXTK_PROP_COLUMN_COUNT, int32(v))
	return c
}
func (c GridviewEl) Mode(v ListSelMode) GridviewEl {
	c.el.setEnum(cXTK_PROP_SELECTION_MODE, uint32(v))
	return c
}
func (c GridviewEl) First(v int) GridviewEl {
	c.el.setI32(cXTK_PROP_REALIZED_FIRST, int32(v))
	return c
}
func (c GridviewEl) Rectsel(v bool) GridviewEl {
	c.el.setBool(cXTK_PROP_RECTANGLE_SELECTION, v)
	return c
}
func (c GridviewEl) Contentw(v float32) GridviewEl {
	c.el.setF32(cXTK_PROP_CONTENT_WIDTH, v)
	return c
}
func (c GridviewEl) X(v float32) GridviewEl {
	c.el.setF32(cXTK_PROP_SCROLL_X, v)
	return c
}
func (c GridviewEl) Y(v float32) GridviewEl {
	c.el.setF32(cXTK_PROP_SCROLL_Y, v)
	return c
}
func (c GridviewEl) Tabstop(v bool) GridviewEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c GridviewEl) Tabindex(v int) GridviewEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c GridviewEl) Tabnav(v TabNav) GridviewEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c GridviewEl) Selranges(v []SelRange) GridviewEl {
	c.el.setSelRanges(cXTK_PROP_SELECTED_RANGES, v)
	return c
}
func (c GridviewEl) M(v float32) GridviewEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c GridviewEl) Mx(v float32) GridviewEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c GridviewEl) My(v float32) GridviewEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c GridviewEl) Margin(l, t, r, b float32) GridviewEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c GridviewEl) A11y(a A11y) GridviewEl {
	c.el.a11y(a)
	return c
}
func (c GridviewEl) OnSelect(f func(int) Msg) GridviewEl {
	c.el.onI32(cXTK_EVENT_SELECT, f)
	return c
}
func (c GridviewEl) OnSelectranges(f func([]SelRange, int) Msg) GridviewEl {
	c.el.onRanges(cXTK_EVENT_SELECT_RANGES, f)
	return c
}
func (c GridviewEl) OnInvoke(f func(int) Msg) GridviewEl {
	c.el.onI32(cXTK_EVENT_INVOKE, f)
	return c
}
func (c GridviewEl) OnScroll(f func(ScrollPos) Msg) GridviewEl {
	c.el.onScroll(cXTK_EVENT_SCROLL, f)
	return c
}
func (c GridviewEl) OnKeydown(f func(KeyEvent) Msg) GridviewEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c GridviewEl) OnKeyup(f func(KeyEvent) Msg) GridviewEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}
func (c GridviewEl) Items(count int, item func(int) Child) GridviewEl {
	c.el.items(count, item)
	return c
}
func (c GridviewEl) Groups(counts []int, header func(int) Child) GridviewEl {
	c.el.groups(counts, header)
	return c
}
func (c GridviewEl) Names(names []string) GridviewEl {
	c.el.setModelStrings(names)
	return c
}

type RepeaterEl struct{ el El }

func (c RepeaterEl) asEl() El { return c.el }

func Repeater() RepeaterEl {
	c := RepeaterEl{el: newEl(cXTK_CTRL_REPEATER)}
	return c
}
func (c RepeaterEl) Key(key any) RepeaterEl {
	c.el.key(hashAny(key))
	return c
}
func (c RepeaterEl) Focus(token any) RepeaterEl {
	c.el.focus(hashAny(token))
	return c
}
func (c RepeaterEl) Child(kids ...Child) RepeaterEl {
	c.el.attach(kids...)
	return c
}
func (c RepeaterEl) Children(kids ...Child) RepeaterEl {
	c.el.attach(kids...)
	return c
}
func (c RepeaterEl) Extend(kids []Child) RepeaterEl {
	c.el.attach(kids...)
	return c
}
func (c RepeaterEl) ContextMenu(items ...Child) RepeaterEl {
	c.el.ContextMenu(items...)
	return c
}
func (c RepeaterEl) W(v float32) RepeaterEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c RepeaterEl) H(v float32) RepeaterEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c RepeaterEl) Grow(v float32) RepeaterEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c RepeaterEl) Alignself(v FlexAlign) RepeaterEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c RepeaterEl) Ml(v float32) RepeaterEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c RepeaterEl) Mt(v float32) RepeaterEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c RepeaterEl) Mr(v float32) RepeaterEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c RepeaterEl) Mb(v float32) RepeaterEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c RepeaterEl) Tip(v string) RepeaterEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c RepeaterEl) Lang(v string) RepeaterEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c RepeaterEl) Enabled(v bool) RepeaterEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c RepeaterEl) Sel(v int) RepeaterEl {
	c.el.setI32(cXTK_PROP_SELECTED_INDEX, int32(v))
	return c
}
func (c RepeaterEl) Nitem(v int) RepeaterEl {
	c.el.setI32(cXTK_PROP_ITEM_COUNT, int32(v))
	return c
}
func (c RepeaterEl) Itemh(v float32) RepeaterEl {
	c.el.setF32(cXTK_PROP_ITEM_HEIGHT, v)
	return c
}
func (c RepeaterEl) Itemw(v float32) RepeaterEl {
	c.el.setF32(cXTK_PROP_ITEM_WIDTH, v)
	return c
}
func (c RepeaterEl) Ncol(v int) RepeaterEl {
	c.el.setI32(cXTK_PROP_COLUMN_COUNT, int32(v))
	return c
}
func (c RepeaterEl) Mode(v ListSelMode) RepeaterEl {
	c.el.setEnum(cXTK_PROP_SELECTION_MODE, uint32(v))
	return c
}
func (c RepeaterEl) First(v int) RepeaterEl {
	c.el.setI32(cXTK_PROP_REALIZED_FIRST, int32(v))
	return c
}
func (c RepeaterEl) Rectsel(v bool) RepeaterEl {
	c.el.setBool(cXTK_PROP_RECTANGLE_SELECTION, v)
	return c
}
func (c RepeaterEl) Contentw(v float32) RepeaterEl {
	c.el.setF32(cXTK_PROP_CONTENT_WIDTH, v)
	return c
}
func (c RepeaterEl) X(v float32) RepeaterEl {
	c.el.setF32(cXTK_PROP_SCROLL_X, v)
	return c
}
func (c RepeaterEl) Y(v float32) RepeaterEl {
	c.el.setF32(cXTK_PROP_SCROLL_Y, v)
	return c
}
func (c RepeaterEl) Tabstop(v bool) RepeaterEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c RepeaterEl) Tabindex(v int) RepeaterEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c RepeaterEl) Tabnav(v TabNav) RepeaterEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c RepeaterEl) M(v float32) RepeaterEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c RepeaterEl) Mx(v float32) RepeaterEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c RepeaterEl) My(v float32) RepeaterEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c RepeaterEl) Margin(l, t, r, b float32) RepeaterEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c RepeaterEl) A11y(a A11y) RepeaterEl {
	c.el.a11y(a)
	return c
}
func (c RepeaterEl) OnScroll(f func(ScrollPos) Msg) RepeaterEl {
	c.el.onScroll(cXTK_EVENT_SCROLL, f)
	return c
}
func (c RepeaterEl) OnKeydown(f func(KeyEvent) Msg) RepeaterEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c RepeaterEl) OnKeyup(f func(KeyEvent) Msg) RepeaterEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}
func (c RepeaterEl) Items(count int, item func(int) Child) RepeaterEl {
	c.el.items(count, item)
	return c
}
func (c RepeaterEl) Groups(counts []int, header func(int) Child) RepeaterEl {
	c.el.groups(counts, header)
	return c
}

type ItemsviewEl struct{ el El }

func (c ItemsviewEl) asEl() El { return c.el }

func Itemsview() ItemsviewEl {
	c := ItemsviewEl{el: newEl(cXTK_CTRL_ITEMSVIEW)}
	return c
}
func (c ItemsviewEl) Key(key any) ItemsviewEl {
	c.el.key(hashAny(key))
	return c
}
func (c ItemsviewEl) Focus(token any) ItemsviewEl {
	c.el.focus(hashAny(token))
	return c
}
func (c ItemsviewEl) Child(kids ...Child) ItemsviewEl {
	c.el.attach(kids...)
	return c
}
func (c ItemsviewEl) Children(kids ...Child) ItemsviewEl {
	c.el.attach(kids...)
	return c
}
func (c ItemsviewEl) Extend(kids []Child) ItemsviewEl {
	c.el.attach(kids...)
	return c
}
func (c ItemsviewEl) ContextMenu(items ...Child) ItemsviewEl {
	c.el.ContextMenu(items...)
	return c
}
func (c ItemsviewEl) W(v float32) ItemsviewEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c ItemsviewEl) H(v float32) ItemsviewEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c ItemsviewEl) Grow(v float32) ItemsviewEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c ItemsviewEl) Alignself(v FlexAlign) ItemsviewEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c ItemsviewEl) Ml(v float32) ItemsviewEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c ItemsviewEl) Mt(v float32) ItemsviewEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c ItemsviewEl) Mr(v float32) ItemsviewEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ItemsviewEl) Mb(v float32) ItemsviewEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ItemsviewEl) Tip(v string) ItemsviewEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c ItemsviewEl) Lang(v string) ItemsviewEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c ItemsviewEl) Enabled(v bool) ItemsviewEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c ItemsviewEl) Sel(v int) ItemsviewEl {
	c.el.setI32(cXTK_PROP_SELECTED_INDEX, int32(v))
	return c
}
func (c ItemsviewEl) Nitem(v int) ItemsviewEl {
	c.el.setI32(cXTK_PROP_ITEM_COUNT, int32(v))
	return c
}
func (c ItemsviewEl) Itemh(v float32) ItemsviewEl {
	c.el.setF32(cXTK_PROP_ITEM_HEIGHT, v)
	return c
}
func (c ItemsviewEl) Itemw(v float32) ItemsviewEl {
	c.el.setF32(cXTK_PROP_ITEM_WIDTH, v)
	return c
}
func (c ItemsviewEl) Ncol(v int) ItemsviewEl {
	c.el.setI32(cXTK_PROP_COLUMN_COUNT, int32(v))
	return c
}
func (c ItemsviewEl) Mode(v ListSelMode) ItemsviewEl {
	c.el.setEnum(cXTK_PROP_SELECTION_MODE, uint32(v))
	return c
}
func (c ItemsviewEl) Invoked(v bool) ItemsviewEl {
	c.el.setBool(cXTK_PROP_ITEM_INVOKED_ENABLED, v)
	return c
}
func (c ItemsviewEl) First(v int) ItemsviewEl {
	c.el.setI32(cXTK_PROP_REALIZED_FIRST, int32(v))
	return c
}
func (c ItemsviewEl) Gap(v float32) ItemsviewEl {
	c.el.setF32(cXTK_PROP_GAP, v)
	return c
}
func (c ItemsviewEl) Contentw(v float32) ItemsviewEl {
	c.el.setF32(cXTK_PROP_CONTENT_WIDTH, v)
	return c
}
func (c ItemsviewEl) X(v float32) ItemsviewEl {
	c.el.setF32(cXTK_PROP_SCROLL_X, v)
	return c
}
func (c ItemsviewEl) Y(v float32) ItemsviewEl {
	c.el.setF32(cXTK_PROP_SCROLL_Y, v)
	return c
}
func (c ItemsviewEl) Tabstop(v bool) ItemsviewEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c ItemsviewEl) Tabindex(v int) ItemsviewEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c ItemsviewEl) Tabnav(v TabNav) ItemsviewEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c ItemsviewEl) Selranges(v []SelRange) ItemsviewEl {
	c.el.setSelRanges(cXTK_PROP_SELECTED_RANGES, v)
	return c
}
func (c ItemsviewEl) M(v float32) ItemsviewEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ItemsviewEl) Mx(v float32) ItemsviewEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ItemsviewEl) My(v float32) ItemsviewEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ItemsviewEl) Margin(l, t, r, b float32) ItemsviewEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c ItemsviewEl) A11y(a A11y) ItemsviewEl {
	c.el.a11y(a)
	return c
}
func (c ItemsviewEl) OnSelect(f func(int) Msg) ItemsviewEl {
	c.el.onI32(cXTK_EVENT_SELECT, f)
	return c
}
func (c ItemsviewEl) OnSelectranges(f func([]SelRange, int) Msg) ItemsviewEl {
	c.el.onRanges(cXTK_EVENT_SELECT_RANGES, f)
	return c
}
func (c ItemsviewEl) OnInvoke(f func(int) Msg) ItemsviewEl {
	c.el.onI32(cXTK_EVENT_INVOKE, f)
	return c
}
func (c ItemsviewEl) OnScroll(f func(ScrollPos) Msg) ItemsviewEl {
	c.el.onScroll(cXTK_EVENT_SCROLL, f)
	return c
}
func (c ItemsviewEl) OnKeydown(f func(KeyEvent) Msg) ItemsviewEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c ItemsviewEl) OnKeyup(f func(KeyEvent) Msg) ItemsviewEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}
func (c ItemsviewEl) Items(count int, item func(int) Child) ItemsviewEl {
	c.el.items(count, item)
	return c
}
func (c ItemsviewEl) Groups(counts []int, header func(int) Child) ItemsviewEl {
	c.el.groups(counts, header)
	return c
}

type FlipEl struct{ el El }

func (c FlipEl) asEl() El { return c.el }

func Flip() FlipEl {
	c := FlipEl{el: newEl(cXTK_CTRL_FLIP)}
	return c
}
func (c FlipEl) Key(key any) FlipEl {
	c.el.key(hashAny(key))
	return c
}
func (c FlipEl) Focus(token any) FlipEl {
	c.el.focus(hashAny(token))
	return c
}
func (c FlipEl) Child(kids ...Child) FlipEl {
	c.el.attach(kids...)
	return c
}
func (c FlipEl) Children(kids ...Child) FlipEl {
	c.el.attach(kids...)
	return c
}
func (c FlipEl) Extend(kids []Child) FlipEl {
	c.el.attach(kids...)
	return c
}
func (c FlipEl) ContextMenu(items ...Child) FlipEl {
	c.el.ContextMenu(items...)
	return c
}
func (c FlipEl) W(v float32) FlipEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c FlipEl) H(v float32) FlipEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c FlipEl) Grow(v float32) FlipEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c FlipEl) Alignself(v FlexAlign) FlipEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c FlipEl) Ml(v float32) FlipEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c FlipEl) Mt(v float32) FlipEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c FlipEl) Mr(v float32) FlipEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c FlipEl) Mb(v float32) FlipEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c FlipEl) Tip(v string) FlipEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c FlipEl) Lang(v string) FlipEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c FlipEl) Sel(v int) FlipEl {
	c.el.setI32(cXTK_PROP_SELECTED_INDEX, int32(v))
	return c
}
func (c FlipEl) Dir(v StackDirection) FlipEl {
	c.el.setEnum(cXTK_PROP_ORIENTATION, uint32(v))
	return c
}
func (c FlipEl) Tabstop(v bool) FlipEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c FlipEl) Tabindex(v int) FlipEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c FlipEl) Tabnav(v TabNav) FlipEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c FlipEl) M(v float32) FlipEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c FlipEl) Mx(v float32) FlipEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c FlipEl) My(v float32) FlipEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c FlipEl) Margin(l, t, r, b float32) FlipEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c FlipEl) A11y(a A11y) FlipEl {
	c.el.a11y(a)
	return c
}
func (c FlipEl) OnSelect(f func(int) Msg) FlipEl {
	c.el.onI32(cXTK_EVENT_SELECT, f)
	return c
}
func (c FlipEl) OnInvoke(msg Msg) FlipEl {
	c.el.onValue(cXTK_EVENT_INVOKE, msg)
	return c
}
func (c FlipEl) OnKeydown(f func(KeyEvent) Msg) FlipEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c FlipEl) OnKeyup(f func(KeyEvent) Msg) FlipEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type PipsEl struct{ el El }

func (c PipsEl) asEl() El { return c.el }

func Pips() PipsEl {
	c := PipsEl{el: newEl(cXTK_CTRL_PIPS)}
	return c
}
func (c PipsEl) Key(key any) PipsEl {
	c.el.key(hashAny(key))
	return c
}
func (c PipsEl) Focus(token any) PipsEl {
	c.el.focus(hashAny(token))
	return c
}
func (c PipsEl) Child(kids ...Child) PipsEl {
	c.el.attach(kids...)
	return c
}
func (c PipsEl) Children(kids ...Child) PipsEl {
	c.el.attach(kids...)
	return c
}
func (c PipsEl) Extend(kids []Child) PipsEl {
	c.el.attach(kids...)
	return c
}
func (c PipsEl) ContextMenu(items ...Child) PipsEl {
	c.el.ContextMenu(items...)
	return c
}
func (c PipsEl) W(v float32) PipsEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c PipsEl) H(v float32) PipsEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c PipsEl) Grow(v float32) PipsEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c PipsEl) Alignself(v FlexAlign) PipsEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c PipsEl) Ml(v float32) PipsEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c PipsEl) Mt(v float32) PipsEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c PipsEl) Mr(v float32) PipsEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c PipsEl) Mb(v float32) PipsEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c PipsEl) Tip(v string) PipsEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c PipsEl) Lang(v string) PipsEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c PipsEl) Sel(v int) PipsEl {
	c.el.setI32(cXTK_PROP_SELECTED_INDEX, int32(v))
	return c
}
func (c PipsEl) Nitem(v int) PipsEl {
	c.el.setI32(cXTK_PROP_ITEM_COUNT, int32(v))
	return c
}
func (c PipsEl) Dir(v StackDirection) PipsEl {
	c.el.setEnum(cXTK_PROP_ORIENTATION, uint32(v))
	return c
}
func (c PipsEl) Maxvisible(v int) PipsEl {
	c.el.setI32(cXTK_PROP_MAX_VISIBLE, int32(v))
	return c
}
func (c PipsEl) Nav(v PipsNavVis) PipsEl {
	c.el.setEnum(cXTK_PROP_NAV_VISIBILITY, uint32(v))
	return c
}
func (c PipsEl) Tabstop(v bool) PipsEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c PipsEl) Tabindex(v int) PipsEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c PipsEl) Tabnav(v TabNav) PipsEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c PipsEl) M(v float32) PipsEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c PipsEl) Mx(v float32) PipsEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c PipsEl) My(v float32) PipsEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c PipsEl) Margin(l, t, r, b float32) PipsEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c PipsEl) A11y(a A11y) PipsEl {
	c.el.a11y(a)
	return c
}
func (c PipsEl) OnSelect(f func(int) Msg) PipsEl {
	c.el.onI32(cXTK_EVENT_SELECT, f)
	return c
}
func (c PipsEl) OnInvoke(msg Msg) PipsEl {
	c.el.onValue(cXTK_EVENT_INVOKE, msg)
	return c
}
func (c PipsEl) OnKeydown(f func(KeyEvent) Msg) PipsEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c PipsEl) OnKeyup(f func(KeyEvent) Msg) PipsEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type SuggestEl struct{ el El }

func (c SuggestEl) asEl() El { return c.el }

func Suggest(text string) SuggestEl {
	c := SuggestEl{el: newEl(cXTK_CTRL_SUGGEST)}
	c.el.setStr(cXTK_PROP_PLACEHOLDER, text)
	return c
}
func (c SuggestEl) Key(key any) SuggestEl {
	c.el.key(hashAny(key))
	return c
}
func (c SuggestEl) Focus(token any) SuggestEl {
	c.el.focus(hashAny(token))
	return c
}
func (c SuggestEl) Child(kids ...Child) SuggestEl {
	c.el.attach(kids...)
	return c
}
func (c SuggestEl) Children(kids ...Child) SuggestEl {
	c.el.attach(kids...)
	return c
}
func (c SuggestEl) Extend(kids []Child) SuggestEl {
	c.el.attach(kids...)
	return c
}
func (c SuggestEl) ContextMenu(items ...Child) SuggestEl {
	c.el.ContextMenu(items...)
	return c
}
func (c SuggestEl) W(v float32) SuggestEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c SuggestEl) H(v float32) SuggestEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c SuggestEl) Grow(v float32) SuggestEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c SuggestEl) Alignself(v FlexAlign) SuggestEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c SuggestEl) Ml(v float32) SuggestEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c SuggestEl) Mt(v float32) SuggestEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c SuggestEl) Mr(v float32) SuggestEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c SuggestEl) Mb(v float32) SuggestEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c SuggestEl) Text(v string) SuggestEl {
	c.el.setStr(cXTK_PROP_TEXT, v)
	return c
}
func (c SuggestEl) Tip(v string) SuggestEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c SuggestEl) Lang(v string) SuggestEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c SuggestEl) Enabled(v bool) SuggestEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c SuggestEl) Icon(v string) SuggestEl {
	c.el.setStr(cXTK_PROP_ICON, v)
	return c
}
func (c SuggestEl) Tabstop(v bool) SuggestEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c SuggestEl) Tabindex(v int) SuggestEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c SuggestEl) Tabnav(v TabNav) SuggestEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c SuggestEl) M(v float32) SuggestEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c SuggestEl) Mx(v float32) SuggestEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c SuggestEl) My(v float32) SuggestEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c SuggestEl) Margin(l, t, r, b float32) SuggestEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c SuggestEl) A11y(a A11y) SuggestEl {
	c.el.a11y(a)
	return c
}
func (c SuggestEl) OnChange(f func(string) Msg) SuggestEl {
	c.el.onStr(cXTK_EVENT_CHANGE_STRING, f)
	return c
}
func (c SuggestEl) OnQuery(f func(string, int) Msg) SuggestEl {
	c.el.onQuery(cXTK_EVENT_QUERY, f)
	return c
}
func (c SuggestEl) OnSelect(f func(int) Msg) SuggestEl {
	c.el.onI32(cXTK_EVENT_SELECT, f)
	return c
}
func (c SuggestEl) OnKeydown(f func(KeyEvent) Msg) SuggestEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c SuggestEl) OnKeyup(f func(KeyEvent) Msg) SuggestEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}
func (c SuggestEl) Items(items []string) SuggestEl {
	c.el.setModelStrings(items)
	return c
}

type TogglesplitEl struct{ el El }

func (c TogglesplitEl) asEl() El { return c.el }

func Togglesplit(text string) TogglesplitEl {
	c := TogglesplitEl{el: newEl(cXTK_CTRL_TOGGLESPLIT)}
	c.el.setStr(cXTK_PROP_TEXT, text)
	return c
}
func (c TogglesplitEl) Key(key any) TogglesplitEl {
	c.el.key(hashAny(key))
	return c
}
func (c TogglesplitEl) Focus(token any) TogglesplitEl {
	c.el.focus(hashAny(token))
	return c
}
func (c TogglesplitEl) Child(kids ...Child) TogglesplitEl {
	c.el.attach(kids...)
	return c
}
func (c TogglesplitEl) Children(kids ...Child) TogglesplitEl {
	c.el.attach(kids...)
	return c
}
func (c TogglesplitEl) Extend(kids []Child) TogglesplitEl {
	c.el.attach(kids...)
	return c
}
func (c TogglesplitEl) ContextMenu(items ...Child) TogglesplitEl {
	c.el.ContextMenu(items...)
	return c
}
func (c TogglesplitEl) W(v float32) TogglesplitEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c TogglesplitEl) H(v float32) TogglesplitEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c TogglesplitEl) Grow(v float32) TogglesplitEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c TogglesplitEl) Alignself(v FlexAlign) TogglesplitEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c TogglesplitEl) Ml(v float32) TogglesplitEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c TogglesplitEl) Mt(v float32) TogglesplitEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c TogglesplitEl) Mr(v float32) TogglesplitEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c TogglesplitEl) Mb(v float32) TogglesplitEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TogglesplitEl) Tip(v string) TogglesplitEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c TogglesplitEl) Lang(v string) TogglesplitEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c TogglesplitEl) Enabled(v bool) TogglesplitEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c TogglesplitEl) Checked(v bool) TogglesplitEl {
	c.el.setBool(cXTK_PROP_CHECKED, v)
	return c
}
func (c TogglesplitEl) Tabstop(v bool) TogglesplitEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c TogglesplitEl) Tabindex(v int) TogglesplitEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c TogglesplitEl) Tabnav(v TabNav) TogglesplitEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c TogglesplitEl) Icon(v string) TogglesplitEl {
	c.el.setStr(cXTK_PROP_ICON, v)
	return c
}
func (c TogglesplitEl) M(v float32) TogglesplitEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TogglesplitEl) Mx(v float32) TogglesplitEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c TogglesplitEl) My(v float32) TogglesplitEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TogglesplitEl) Margin(l, t, r, b float32) TogglesplitEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c TogglesplitEl) A11y(a A11y) TogglesplitEl {
	c.el.a11y(a)
	return c
}
func (c TogglesplitEl) OnInvoke(msg Msg) TogglesplitEl {
	c.el.onValue(cXTK_EVENT_INVOKE, msg)
	return c
}
func (c TogglesplitEl) OnChange(f func(bool) Msg) TogglesplitEl {
	c.el.onBool(cXTK_EVENT_CHANGE_BOOL, f)
	return c
}
func (c TogglesplitEl) OnKeydown(f func(KeyEvent) Msg) TogglesplitEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c TogglesplitEl) OnKeyup(f func(KeyEvent) Msg) TogglesplitEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}
func (c TogglesplitEl) Menu(items ...Child) TogglesplitEl {
	fly := newEl(cXTK_CTRL_MENUFLY)
	for _, item := range items {
		if item != nil {
			fly.kid(item.asEl().id)
		}
	}
	c.el.kid(fly.id)
	return c
}

type RadiogroupEl struct{ el El }

func (c RadiogroupEl) asEl() El { return c.el }

func Radiogroup() RadiogroupEl {
	c := RadiogroupEl{el: newEl(cXTK_CTRL_RADIOGROUP)}
	return c
}
func (c RadiogroupEl) Key(key any) RadiogroupEl {
	c.el.key(hashAny(key))
	return c
}
func (c RadiogroupEl) Focus(token any) RadiogroupEl {
	c.el.focus(hashAny(token))
	return c
}
func (c RadiogroupEl) Child(kids ...Child) RadiogroupEl {
	c.el.attach(kids...)
	return c
}
func (c RadiogroupEl) Children(kids ...Child) RadiogroupEl {
	c.el.attach(kids...)
	return c
}
func (c RadiogroupEl) Extend(kids []Child) RadiogroupEl {
	c.el.attach(kids...)
	return c
}
func (c RadiogroupEl) ContextMenu(items ...Child) RadiogroupEl {
	c.el.ContextMenu(items...)
	return c
}
func (c RadiogroupEl) W(v float32) RadiogroupEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c RadiogroupEl) H(v float32) RadiogroupEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c RadiogroupEl) Grow(v float32) RadiogroupEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c RadiogroupEl) Alignself(v FlexAlign) RadiogroupEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c RadiogroupEl) Ml(v float32) RadiogroupEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c RadiogroupEl) Mt(v float32) RadiogroupEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c RadiogroupEl) Mr(v float32) RadiogroupEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c RadiogroupEl) Mb(v float32) RadiogroupEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c RadiogroupEl) Tip(v string) RadiogroupEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c RadiogroupEl) Lang(v string) RadiogroupEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c RadiogroupEl) Enabled(v bool) RadiogroupEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c RadiogroupEl) Sel(v int) RadiogroupEl {
	c.el.setI32(cXTK_PROP_SELECTED_INDEX, int32(v))
	return c
}
func (c RadiogroupEl) Nitem(v int) RadiogroupEl {
	c.el.setI32(cXTK_PROP_ITEM_COUNT, int32(v))
	return c
}
func (c RadiogroupEl) Ncol(v int) RadiogroupEl {
	c.el.setI32(cXTK_PROP_COLUMN_COUNT, int32(v))
	return c
}
func (c RadiogroupEl) Tabstop(v bool) RadiogroupEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c RadiogroupEl) Tabindex(v int) RadiogroupEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c RadiogroupEl) Tabnav(v TabNav) RadiogroupEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c RadiogroupEl) M(v float32) RadiogroupEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c RadiogroupEl) Mx(v float32) RadiogroupEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c RadiogroupEl) My(v float32) RadiogroupEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c RadiogroupEl) Margin(l, t, r, b float32) RadiogroupEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c RadiogroupEl) A11y(a A11y) RadiogroupEl {
	c.el.a11y(a)
	return c
}
func (c RadiogroupEl) OnSelect(f func(int) Msg) RadiogroupEl {
	c.el.onI32(cXTK_EVENT_SELECT, f)
	return c
}
func (c RadiogroupEl) OnInvoke(msg Msg) RadiogroupEl {
	c.el.onValue(cXTK_EVENT_INVOKE, msg)
	return c
}
func (c RadiogroupEl) OnKeydown(f func(KeyEvent) Msg) RadiogroupEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c RadiogroupEl) OnKeyup(f func(KeyEvent) Msg) RadiogroupEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}
func (c RadiogroupEl) Header(text string) RadiogroupEl {
	t := newEl(cXTK_CTRL_TEXT)
	t.setStr(cXTK_PROP_TEXT, text)
	c.el.kid(t.id)
	return c
}
func (c RadiogroupEl) Items(items []string) RadiogroupEl {
	for _, label := range items {
		r := newEl(cXTK_CTRL_RADIO)
		r.setStr(cXTK_PROP_TEXT, label)
		c.el.kid(r.id)
	}
	return c
}

type RatingEl struct{ el El }

func (c RatingEl) asEl() El { return c.el }

func Rating() RatingEl {
	c := RatingEl{el: newEl(cXTK_CTRL_RATING)}
	return c
}
func (c RatingEl) Key(key any) RatingEl {
	c.el.key(hashAny(key))
	return c
}
func (c RatingEl) Focus(token any) RatingEl {
	c.el.focus(hashAny(token))
	return c
}
func (c RatingEl) Child(kids ...Child) RatingEl {
	c.el.attach(kids...)
	return c
}
func (c RatingEl) Children(kids ...Child) RatingEl {
	c.el.attach(kids...)
	return c
}
func (c RatingEl) Extend(kids []Child) RatingEl {
	c.el.attach(kids...)
	return c
}
func (c RatingEl) ContextMenu(items ...Child) RatingEl {
	c.el.ContextMenu(items...)
	return c
}
func (c RatingEl) W(v float32) RatingEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c RatingEl) H(v float32) RatingEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c RatingEl) Grow(v float32) RatingEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c RatingEl) Shrink(v float32) RatingEl {
	c.el.setF32(cXTK_PROP_SHRINK, v)
	return c
}
func (c RatingEl) Alignself(v FlexAlign) RatingEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c RatingEl) Ml(v float32) RatingEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c RatingEl) Mt(v float32) RatingEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c RatingEl) Mr(v float32) RatingEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c RatingEl) Mb(v float32) RatingEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c RatingEl) Tip(v string) RatingEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c RatingEl) Lang(v string) RatingEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c RatingEl) Value(v float64) RatingEl {
	c.el.setF64(cXTK_PROP_VALUE_F64, v)
	return c
}
func (c RatingEl) Max(v float64) RatingEl {
	c.el.setF64(cXTK_PROP_MAX_F64, v)
	return c
}
func (c RatingEl) Text(v string) RatingEl {
	c.el.setStr(cXTK_PROP_TEXT, v)
	return c
}
func (c RatingEl) Placeholder(v float64) RatingEl {
	c.el.setF64(cXTK_PROP_PLACEHOLDER_F64, v)
	return c
}
func (c RatingEl) Initial(v int) RatingEl {
	c.el.setI32(cXTK_PROP_INITIAL_VALUE, int32(v))
	return c
}
func (c RatingEl) Clear(v bool) RatingEl {
	c.el.setBool(cXTK_PROP_CLEAR_ENABLED, v)
	return c
}
func (c RatingEl) Readonly(v bool) RatingEl {
	c.el.setBool(cXTK_PROP_READ_ONLY, v)
	return c
}
func (c RatingEl) Tabstop(v bool) RatingEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c RatingEl) Tabindex(v int) RatingEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c RatingEl) Tabnav(v TabNav) RatingEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c RatingEl) Enabled(v bool) RatingEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c RatingEl) M(v float32) RatingEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c RatingEl) Mx(v float32) RatingEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c RatingEl) My(v float32) RatingEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c RatingEl) Margin(l, t, r, b float32) RatingEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c RatingEl) A11y(a A11y) RatingEl {
	c.el.a11y(a)
	return c
}
func (c RatingEl) OnRating(f func(float64, int) Msg) RatingEl {
	c.el.onRating(cXTK_EVENT_RATING_CHANGED, f)
	return c
}
func (c RatingEl) OnKeydown(f func(KeyEvent) Msg) RatingEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c RatingEl) OnKeyup(f func(KeyEvent) Msg) RatingEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type SelectorEl struct{ el El }

func (c SelectorEl) asEl() El { return c.el }

func Selector() SelectorEl {
	c := SelectorEl{el: newEl(cXTK_CTRL_SELECTOR)}
	return c
}
func (c SelectorEl) Key(key any) SelectorEl {
	c.el.key(hashAny(key))
	return c
}
func (c SelectorEl) Focus(token any) SelectorEl {
	c.el.focus(hashAny(token))
	return c
}
func (c SelectorEl) Child(kids ...Child) SelectorEl {
	c.el.attach(kids...)
	return c
}
func (c SelectorEl) Children(kids ...Child) SelectorEl {
	c.el.attach(kids...)
	return c
}
func (c SelectorEl) Extend(kids []Child) SelectorEl {
	c.el.attach(kids...)
	return c
}
func (c SelectorEl) ContextMenu(items ...Child) SelectorEl {
	c.el.ContextMenu(items...)
	return c
}
func (c SelectorEl) W(v float32) SelectorEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c SelectorEl) H(v float32) SelectorEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c SelectorEl) Grow(v float32) SelectorEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c SelectorEl) Alignself(v FlexAlign) SelectorEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c SelectorEl) Ml(v float32) SelectorEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c SelectorEl) Mt(v float32) SelectorEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c SelectorEl) Mr(v float32) SelectorEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c SelectorEl) Mb(v float32) SelectorEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c SelectorEl) Tip(v string) SelectorEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c SelectorEl) Lang(v string) SelectorEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c SelectorEl) Enabled(v bool) SelectorEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c SelectorEl) Sel(v int) SelectorEl {
	c.el.setI32(cXTK_PROP_SELECTED_INDEX, int32(v))
	return c
}
func (c SelectorEl) Nitem(v int) SelectorEl {
	c.el.setI32(cXTK_PROP_ITEM_COUNT, int32(v))
	return c
}
func (c SelectorEl) Tabstop(v bool) SelectorEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c SelectorEl) Tabindex(v int) SelectorEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c SelectorEl) Tabnav(v TabNav) SelectorEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c SelectorEl) M(v float32) SelectorEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c SelectorEl) Mx(v float32) SelectorEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c SelectorEl) My(v float32) SelectorEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c SelectorEl) Margin(l, t, r, b float32) SelectorEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c SelectorEl) A11y(a A11y) SelectorEl {
	c.el.a11y(a)
	return c
}
func (c SelectorEl) OnSelect(f func(int) Msg) SelectorEl {
	c.el.onI32(cXTK_EVENT_SELECT, f)
	return c
}
func (c SelectorEl) OnInvoke(msg Msg) SelectorEl {
	c.el.onValue(cXTK_EVENT_INVOKE, msg)
	return c
}
func (c SelectorEl) OnKeydown(f func(KeyEvent) Msg) SelectorEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c SelectorEl) OnKeyup(f func(KeyEvent) Msg) SelectorEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}
func (c SelectorEl) Items(items []SelectorItem) SelectorEl {
	c.el.setModelSelector(items)
	return c
}

type SelectoritemEl struct{ el El }

func (c SelectoritemEl) asEl() El { return c.el }

func Selectoritem(text string) SelectoritemEl {
	c := SelectoritemEl{el: newEl(cXTK_CTRL_SELECTORITEM)}
	c.el.setStr(cXTK_PROP_TEXT, text)
	return c
}
func (c SelectoritemEl) Key(key any) SelectoritemEl {
	c.el.key(hashAny(key))
	return c
}
func (c SelectoritemEl) Focus(token any) SelectoritemEl {
	c.el.focus(hashAny(token))
	return c
}
func (c SelectoritemEl) Child(kids ...Child) SelectoritemEl {
	c.el.attach(kids...)
	return c
}
func (c SelectoritemEl) Children(kids ...Child) SelectoritemEl {
	c.el.attach(kids...)
	return c
}
func (c SelectoritemEl) Extend(kids []Child) SelectoritemEl {
	c.el.attach(kids...)
	return c
}
func (c SelectoritemEl) ContextMenu(items ...Child) SelectoritemEl {
	c.el.ContextMenu(items...)
	return c
}
func (c SelectoritemEl) W(v float32) SelectoritemEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c SelectoritemEl) H(v float32) SelectoritemEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c SelectoritemEl) Grow(v float32) SelectoritemEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c SelectoritemEl) Alignself(v FlexAlign) SelectoritemEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c SelectoritemEl) Ml(v float32) SelectoritemEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c SelectoritemEl) Mt(v float32) SelectoritemEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c SelectoritemEl) Mr(v float32) SelectoritemEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c SelectoritemEl) Mb(v float32) SelectoritemEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c SelectoritemEl) Tip(v string) SelectoritemEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c SelectoritemEl) Lang(v string) SelectoritemEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c SelectoritemEl) Icon(v string) SelectoritemEl {
	c.el.setStr(cXTK_PROP_ICON, v)
	return c
}
func (c SelectoritemEl) Enabled(v bool) SelectoritemEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c SelectoritemEl) Selected(v bool) SelectoritemEl {
	c.el.setBool(cXTK_PROP_SELECTED, v)
	return c
}
func (c SelectoritemEl) Expanded(v bool) SelectoritemEl {
	c.el.setBool(cXTK_PROP_EXPANDED, v)
	return c
}
func (c SelectoritemEl) Tabstop(v bool) SelectoritemEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c SelectoritemEl) Tabindex(v int) SelectoritemEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c SelectoritemEl) Tabnav(v TabNav) SelectoritemEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c SelectoritemEl) M(v float32) SelectoritemEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c SelectoritemEl) Mx(v float32) SelectoritemEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c SelectoritemEl) My(v float32) SelectoritemEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c SelectoritemEl) Margin(l, t, r, b float32) SelectoritemEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c SelectoritemEl) A11y(a A11y) SelectoritemEl {
	c.el.a11y(a)
	return c
}
func (c SelectoritemEl) OnInvoke(msg Msg) SelectoritemEl {
	c.el.onValue(cXTK_EVENT_INVOKE, msg)
	return c
}
func (c SelectoritemEl) OnKeydown(f func(KeyEvent) Msg) SelectoritemEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c SelectoritemEl) OnKeyup(f func(KeyEvent) Msg) SelectoritemEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type BreadcrumbEl struct{ el El }

func (c BreadcrumbEl) asEl() El { return c.el }

func Breadcrumb() BreadcrumbEl {
	c := BreadcrumbEl{el: newEl(cXTK_CTRL_BREADCRUMB)}
	return c
}
func (c BreadcrumbEl) Key(key any) BreadcrumbEl {
	c.el.key(hashAny(key))
	return c
}
func (c BreadcrumbEl) Focus(token any) BreadcrumbEl {
	c.el.focus(hashAny(token))
	return c
}
func (c BreadcrumbEl) Child(kids ...Child) BreadcrumbEl {
	c.el.attach(kids...)
	return c
}
func (c BreadcrumbEl) Children(kids ...Child) BreadcrumbEl {
	c.el.attach(kids...)
	return c
}
func (c BreadcrumbEl) Extend(kids []Child) BreadcrumbEl {
	c.el.attach(kids...)
	return c
}
func (c BreadcrumbEl) ContextMenu(items ...Child) BreadcrumbEl {
	c.el.ContextMenu(items...)
	return c
}
func (c BreadcrumbEl) W(v float32) BreadcrumbEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c BreadcrumbEl) H(v float32) BreadcrumbEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c BreadcrumbEl) Grow(v float32) BreadcrumbEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c BreadcrumbEl) Alignself(v FlexAlign) BreadcrumbEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c BreadcrumbEl) Ml(v float32) BreadcrumbEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c BreadcrumbEl) Mt(v float32) BreadcrumbEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c BreadcrumbEl) Mr(v float32) BreadcrumbEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c BreadcrumbEl) Mb(v float32) BreadcrumbEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c BreadcrumbEl) Tip(v string) BreadcrumbEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c BreadcrumbEl) Lang(v string) BreadcrumbEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c BreadcrumbEl) Enabled(v bool) BreadcrumbEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c BreadcrumbEl) Sel(v int) BreadcrumbEl {
	c.el.setI32(cXTK_PROP_SELECTED_INDEX, int32(v))
	return c
}
func (c BreadcrumbEl) Nitem(v int) BreadcrumbEl {
	c.el.setI32(cXTK_PROP_ITEM_COUNT, int32(v))
	return c
}
func (c BreadcrumbEl) Tabstop(v bool) BreadcrumbEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c BreadcrumbEl) Tabindex(v int) BreadcrumbEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c BreadcrumbEl) Tabnav(v TabNav) BreadcrumbEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c BreadcrumbEl) M(v float32) BreadcrumbEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c BreadcrumbEl) Mx(v float32) BreadcrumbEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c BreadcrumbEl) My(v float32) BreadcrumbEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c BreadcrumbEl) Margin(l, t, r, b float32) BreadcrumbEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c BreadcrumbEl) A11y(a A11y) BreadcrumbEl {
	c.el.a11y(a)
	return c
}
func (c BreadcrumbEl) OnClick(f func(int) Msg) BreadcrumbEl {
	c.el.onI32(cXTK_EVENT_SELECT, f)
	return c
}
func (c BreadcrumbEl) OnInvoke(msg Msg) BreadcrumbEl {
	c.el.onValue(cXTK_EVENT_INVOKE, msg)
	return c
}
func (c BreadcrumbEl) OnKeydown(f func(KeyEvent) Msg) BreadcrumbEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c BreadcrumbEl) OnKeyup(f func(KeyEvent) Msg) BreadcrumbEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}
func (c BreadcrumbEl) Items(items []string) BreadcrumbEl {
	c.el.setModelStrings(items)
	return c
}

type CrumbEl struct{ el El }

func (c CrumbEl) asEl() El { return c.el }

func Crumb(text string) CrumbEl {
	c := CrumbEl{el: newEl(cXTK_CTRL_CRUMB)}
	c.el.setStr(cXTK_PROP_TEXT, text)
	return c
}
func (c CrumbEl) Key(key any) CrumbEl {
	c.el.key(hashAny(key))
	return c
}
func (c CrumbEl) Focus(token any) CrumbEl {
	c.el.focus(hashAny(token))
	return c
}
func (c CrumbEl) Child(kids ...Child) CrumbEl {
	c.el.attach(kids...)
	return c
}
func (c CrumbEl) Children(kids ...Child) CrumbEl {
	c.el.attach(kids...)
	return c
}
func (c CrumbEl) Extend(kids []Child) CrumbEl {
	c.el.attach(kids...)
	return c
}
func (c CrumbEl) ContextMenu(items ...Child) CrumbEl {
	c.el.ContextMenu(items...)
	return c
}
func (c CrumbEl) W(v float32) CrumbEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c CrumbEl) H(v float32) CrumbEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c CrumbEl) Grow(v float32) CrumbEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c CrumbEl) Alignself(v FlexAlign) CrumbEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c CrumbEl) Ml(v float32) CrumbEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c CrumbEl) Mt(v float32) CrumbEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c CrumbEl) Mr(v float32) CrumbEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c CrumbEl) Mb(v float32) CrumbEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c CrumbEl) Tip(v string) CrumbEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c CrumbEl) Lang(v string) CrumbEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c CrumbEl) Icon(v string) CrumbEl {
	c.el.setStr(cXTK_PROP_ICON, v)
	return c
}
func (c CrumbEl) Enabled(v bool) CrumbEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c CrumbEl) Selected(v bool) CrumbEl {
	c.el.setBool(cXTK_PROP_SELECTED, v)
	return c
}
func (c CrumbEl) Expanded(v bool) CrumbEl {
	c.el.setBool(cXTK_PROP_EXPANDED, v)
	return c
}
func (c CrumbEl) Tabstop(v bool) CrumbEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c CrumbEl) Tabindex(v int) CrumbEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c CrumbEl) Tabnav(v TabNav) CrumbEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c CrumbEl) M(v float32) CrumbEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c CrumbEl) Mx(v float32) CrumbEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c CrumbEl) My(v float32) CrumbEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c CrumbEl) Margin(l, t, r, b float32) CrumbEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c CrumbEl) A11y(a A11y) CrumbEl {
	c.el.a11y(a)
	return c
}
func (c CrumbEl) OnInvoke(msg Msg) CrumbEl {
	c.el.onValue(cXTK_EVENT_INVOKE, msg)
	return c
}
func (c CrumbEl) OnKeydown(f func(KeyEvent) Msg) CrumbEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c CrumbEl) OnKeyup(f func(KeyEvent) Msg) CrumbEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type TeachtipEl struct{ el El }

func (c TeachtipEl) asEl() El { return c.el }

func Teachtip(text string) TeachtipEl {
	c := TeachtipEl{el: newEl(cXTK_CTRL_TEACHTIP)}
	c.el.setStr(cXTK_PROP_TEXT, text)
	return c
}
func (c TeachtipEl) Key(key any) TeachtipEl {
	c.el.key(hashAny(key))
	return c
}
func (c TeachtipEl) Focus(token any) TeachtipEl {
	c.el.focus(hashAny(token))
	return c
}
func (c TeachtipEl) Child(kids ...Child) TeachtipEl {
	c.el.attach(kids...)
	return c
}
func (c TeachtipEl) Children(kids ...Child) TeachtipEl {
	c.el.attach(kids...)
	return c
}
func (c TeachtipEl) Extend(kids []Child) TeachtipEl {
	c.el.attach(kids...)
	return c
}
func (c TeachtipEl) ContextMenu(items ...Child) TeachtipEl {
	c.el.ContextMenu(items...)
	return c
}
func (c TeachtipEl) W(v float32) TeachtipEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c TeachtipEl) H(v float32) TeachtipEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c TeachtipEl) Grow(v float32) TeachtipEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c TeachtipEl) Shrink(v float32) TeachtipEl {
	c.el.setF32(cXTK_PROP_SHRINK, v)
	return c
}
func (c TeachtipEl) Alignself(v FlexAlign) TeachtipEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c TeachtipEl) Ml(v float32) TeachtipEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c TeachtipEl) Mt(v float32) TeachtipEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c TeachtipEl) Mr(v float32) TeachtipEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c TeachtipEl) Mb(v float32) TeachtipEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TeachtipEl) Tip(v string) TeachtipEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c TeachtipEl) Lang(v string) TeachtipEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c TeachtipEl) Subtitle(v string) TeachtipEl {
	c.el.setStr(cXTK_PROP_SUBTITLE, v)
	return c
}
func (c TeachtipEl) Icon(v string) TeachtipEl {
	c.el.setStr(cXTK_PROP_ICON, v)
	return c
}
func (c TeachtipEl) Action(v string) TeachtipEl {
	c.el.setStr(cXTK_PROP_ACTION_TEXT, v)
	return c
}
func (c TeachtipEl) Actionaccent(v bool) TeachtipEl {
	c.el.setBool(cXTK_PROP_ACTION_ACCENT, v)
	return c
}
func (c TeachtipEl) Close(v string) TeachtipEl {
	c.el.setStr(cXTK_PROP_CLOSE_TEXT, v)
	return c
}
func (c TeachtipEl) Placement(v TeachingTipPlacement) TeachtipEl {
	c.el.setEnum(cXTK_PROP_PLACEMENT, uint32(v))
	return c
}
func (c TeachtipEl) Untargeted(v bool) TeachtipEl {
	c.el.setBool(cXTK_PROP_UNTARGETED, v)
	return c
}
func (c TeachtipEl) Lightdismiss(v bool) TeachtipEl {
	c.el.setBool(cXTK_PROP_LIGHT_DISMISS, v)
	return c
}
func (c TeachtipEl) Tail(v TeachingTipTail) TeachtipEl {
	c.el.setEnum(cXTK_PROP_TAIL_VISIBILITY, uint32(v))
	return c
}
func (c TeachtipEl) Placementmargin(v float32) TeachtipEl {
	c.el.setF32(cXTK_PROP_PLACEMENT_MARGIN, v)
	return c
}
func (c TeachtipEl) Open(v bool) TeachtipEl {
	c.el.setBool(cXTK_PROP_OPEN, v)
	return c
}
func (c TeachtipEl) Tabstop(v bool) TeachtipEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c TeachtipEl) Tabindex(v int) TeachtipEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c TeachtipEl) Tabnav(v TabNav) TeachtipEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c TeachtipEl) M(v float32) TeachtipEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TeachtipEl) Mx(v float32) TeachtipEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c TeachtipEl) My(v float32) TeachtipEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TeachtipEl) Margin(l, t, r, b float32) TeachtipEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c TeachtipEl) A11y(a A11y) TeachtipEl {
	c.el.a11y(a)
	return c
}
func (c TeachtipEl) OnClose(f func(int) Msg) TeachtipEl {
	c.el.onI32(cXTK_EVENT_CLOSE, f)
	return c
}
func (c TeachtipEl) OnInvoke(msg Msg) TeachtipEl {
	c.el.onValue(cXTK_EVENT_INVOKE, msg)
	return c
}
func (c TeachtipEl) OnKeydown(f func(KeyEvent) Msg) TeachtipEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c TeachtipEl) OnKeyup(f func(KeyEvent) Msg) TeachtipEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type TreeEl struct{ el El }

func (c TreeEl) asEl() El { return c.el }

func Tree() TreeEl {
	c := TreeEl{el: newEl(cXTK_CTRL_TREE)}
	return c
}
func (c TreeEl) Key(key any) TreeEl {
	c.el.key(hashAny(key))
	return c
}
func (c TreeEl) Focus(token any) TreeEl {
	c.el.focus(hashAny(token))
	return c
}
func (c TreeEl) Child(kids ...Child) TreeEl {
	c.el.attach(kids...)
	return c
}
func (c TreeEl) Children(kids ...Child) TreeEl {
	c.el.attach(kids...)
	return c
}
func (c TreeEl) Extend(kids []Child) TreeEl {
	c.el.attach(kids...)
	return c
}
func (c TreeEl) ContextMenu(items ...Child) TreeEl {
	c.el.ContextMenu(items...)
	return c
}
func (c TreeEl) W(v float32) TreeEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c TreeEl) H(v float32) TreeEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c TreeEl) Grow(v float32) TreeEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c TreeEl) Alignself(v FlexAlign) TreeEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c TreeEl) Ml(v float32) TreeEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c TreeEl) Mt(v float32) TreeEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c TreeEl) Mr(v float32) TreeEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c TreeEl) Mb(v float32) TreeEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TreeEl) Tip(v string) TreeEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c TreeEl) Lang(v string) TreeEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c TreeEl) Enabled(v bool) TreeEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c TreeEl) Sel(v int) TreeEl {
	c.el.setI32(cXTK_PROP_SELECTED_INDEX, int32(v))
	return c
}
func (c TreeEl) Nitem(v int) TreeEl {
	c.el.setI32(cXTK_PROP_ITEM_COUNT, int32(v))
	return c
}
func (c TreeEl) Itemh(v float32) TreeEl {
	c.el.setF32(cXTK_PROP_ITEM_HEIGHT, v)
	return c
}
func (c TreeEl) First(v int) TreeEl {
	c.el.setI32(cXTK_PROP_REALIZED_FIRST, int32(v))
	return c
}
func (c TreeEl) Contentw(v float32) TreeEl {
	c.el.setF32(cXTK_PROP_CONTENT_WIDTH, v)
	return c
}
func (c TreeEl) X(v float32) TreeEl {
	c.el.setF32(cXTK_PROP_SCROLL_X, v)
	return c
}
func (c TreeEl) Y(v float32) TreeEl {
	c.el.setF32(cXTK_PROP_SCROLL_Y, v)
	return c
}
func (c TreeEl) Tabstop(v bool) TreeEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c TreeEl) Tabindex(v int) TreeEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c TreeEl) Tabnav(v TabNav) TreeEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c TreeEl) Mode(v TreeSelMode) TreeEl {
	c.el.setEnum(cXTK_PROP_SELECTION_MODE, uint32(v))
	return c
}
func (c TreeEl) Cells(v int) TreeEl {
	c.el.setI32(cXTK_PROP_COLUMN_COUNT, int32(v))
	return c
}
func (c TreeEl) M(v float32) TreeEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TreeEl) Mx(v float32) TreeEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c TreeEl) My(v float32) TreeEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TreeEl) Margin(l, t, r, b float32) TreeEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c TreeEl) A11y(a A11y) TreeEl {
	c.el.a11y(a)
	return c
}
func (c TreeEl) OnInvoke(f func(int) Msg) TreeEl {
	c.el.onI32(cXTK_EVENT_INVOKE, f)
	return c
}
func (c TreeEl) OnExpand(f func(int, bool) Msg) TreeEl {
	c.el.onIndexBool(cXTK_EVENT_TREE_EXPAND, f)
	return c
}
func (c TreeEl) OnSelect(f func(int, bool) Msg) TreeEl {
	c.el.onIndexBool(cXTK_EVENT_TREE_SELECT, f)
	return c
}
func (c TreeEl) OnScroll(f func(ScrollPos) Msg) TreeEl {
	c.el.onScroll(cXTK_EVENT_SCROLL, f)
	return c
}
func (c TreeEl) OnKeydown(f func(KeyEvent) Msg) TreeEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c TreeEl) OnKeyup(f func(KeyEvent) Msg) TreeEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}
func (c TreeEl) Item(item func(int) Child) TreeEl {
	c.el.items(0, item)
	return c
}
func (c TreeEl) Items(items []TreeNode) TreeEl {
	c.el.setModelTree(items)
	return c
}

type TreeitemEl struct{ el El }

func (c TreeitemEl) asEl() El { return c.el }

func Treeitem(text string) TreeitemEl {
	c := TreeitemEl{el: newEl(cXTK_CTRL_TREEITEM)}
	c.el.setStr(cXTK_PROP_TEXT, text)
	return c
}
func (c TreeitemEl) Key(key any) TreeitemEl {
	c.el.key(hashAny(key))
	return c
}
func (c TreeitemEl) Focus(token any) TreeitemEl {
	c.el.focus(hashAny(token))
	return c
}
func (c TreeitemEl) Child(kids ...Child) TreeitemEl {
	c.el.attach(kids...)
	return c
}
func (c TreeitemEl) Children(kids ...Child) TreeitemEl {
	c.el.attach(kids...)
	return c
}
func (c TreeitemEl) Extend(kids []Child) TreeitemEl {
	c.el.attach(kids...)
	return c
}
func (c TreeitemEl) ContextMenu(items ...Child) TreeitemEl {
	c.el.ContextMenu(items...)
	return c
}
func (c TreeitemEl) W(v float32) TreeitemEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c TreeitemEl) H(v float32) TreeitemEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c TreeitemEl) Grow(v float32) TreeitemEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c TreeitemEl) Alignself(v FlexAlign) TreeitemEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c TreeitemEl) Ml(v float32) TreeitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c TreeitemEl) Mt(v float32) TreeitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c TreeitemEl) Mr(v float32) TreeitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c TreeitemEl) Mb(v float32) TreeitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TreeitemEl) Tip(v string) TreeitemEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c TreeitemEl) Lang(v string) TreeitemEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c TreeitemEl) Icon(v string) TreeitemEl {
	c.el.setStr(cXTK_PROP_ICON, v)
	return c
}
func (c TreeitemEl) Enabled(v bool) TreeitemEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c TreeitemEl) Selected(v bool) TreeitemEl {
	c.el.setBool(cXTK_PROP_SELECTED, v)
	return c
}
func (c TreeitemEl) Expanded(v bool) TreeitemEl {
	c.el.setBool(cXTK_PROP_EXPANDED, v)
	return c
}
func (c TreeitemEl) Tabstop(v bool) TreeitemEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c TreeitemEl) Tabindex(v int) TreeitemEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c TreeitemEl) Tabnav(v TabNav) TreeitemEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c TreeitemEl) M(v float32) TreeitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TreeitemEl) Mx(v float32) TreeitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c TreeitemEl) My(v float32) TreeitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TreeitemEl) Margin(l, t, r, b float32) TreeitemEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c TreeitemEl) A11y(a A11y) TreeitemEl {
	c.el.a11y(a)
	return c
}
func (c TreeitemEl) OnSelect(f func(int) Msg) TreeitemEl {
	c.el.onI32(cXTK_EVENT_SELECT, f)
	return c
}
func (c TreeitemEl) OnInvoke(msg Msg) TreeitemEl {
	c.el.onValue(cXTK_EVENT_INVOKE, msg)
	return c
}
func (c TreeitemEl) OnKeydown(f func(KeyEvent) Msg) TreeitemEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c TreeitemEl) OnKeyup(f func(KeyEvent) Msg) TreeitemEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type RefreshEl struct{ el El }

func (c RefreshEl) asEl() El { return c.el }

func Refresh() RefreshEl {
	c := RefreshEl{el: newEl(cXTK_CTRL_REFRESH)}
	return c
}
func (c RefreshEl) Key(key any) RefreshEl {
	c.el.key(hashAny(key))
	return c
}
func (c RefreshEl) Focus(token any) RefreshEl {
	c.el.focus(hashAny(token))
	return c
}
func (c RefreshEl) Child(kids ...Child) RefreshEl {
	c.el.attach(kids...)
	return c
}
func (c RefreshEl) Children(kids ...Child) RefreshEl {
	c.el.attach(kids...)
	return c
}
func (c RefreshEl) Extend(kids []Child) RefreshEl {
	c.el.attach(kids...)
	return c
}
func (c RefreshEl) ContextMenu(items ...Child) RefreshEl {
	c.el.ContextMenu(items...)
	return c
}
func (c RefreshEl) W(v float32) RefreshEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c RefreshEl) H(v float32) RefreshEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c RefreshEl) Grow(v float32) RefreshEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c RefreshEl) Alignself(v FlexAlign) RefreshEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c RefreshEl) Ml(v float32) RefreshEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c RefreshEl) Mt(v float32) RefreshEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c RefreshEl) Mr(v float32) RefreshEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c RefreshEl) Mb(v float32) RefreshEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c RefreshEl) Tip(v string) RefreshEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c RefreshEl) Lang(v string) RefreshEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c RefreshEl) Direction(v PullDirection) RefreshEl {
	c.el.setEnum(cXTK_PROP_PULL_DIRECTION, uint32(v))
	return c
}
func (c RefreshEl) Visualizer(v float32) RefreshEl {
	c.el.setF32(cXTK_PROP_VISUALIZER_SIZE, v)
	return c
}
func (c RefreshEl) Threshold(v float32) RefreshEl {
	c.el.setF32(cXTK_PROP_THRESHOLD_RATIO, v)
	return c
}
func (c RefreshEl) Refreshing(v bool) RefreshEl {
	c.el.setBool(cXTK_PROP_REFRESHING, v)
	return c
}
func (c RefreshEl) Tabstop(v bool) RefreshEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c RefreshEl) Tabindex(v int) RefreshEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c RefreshEl) Tabnav(v TabNav) RefreshEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c RefreshEl) M(v float32) RefreshEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c RefreshEl) Mx(v float32) RefreshEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c RefreshEl) My(v float32) RefreshEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c RefreshEl) Margin(l, t, r, b float32) RefreshEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c RefreshEl) A11y(a A11y) RefreshEl {
	c.el.a11y(a)
	return c
}
func (c RefreshEl) OnRefresh(f func(int) Msg) RefreshEl {
	c.el.onI32(cXTK_EVENT_REFRESH, f)
	return c
}
func (c RefreshEl) OnKeydown(f func(KeyEvent) Msg) RefreshEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c RefreshEl) OnKeyup(f func(KeyEvent) Msg) RefreshEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type AvatarEl struct{ el El }

func (c AvatarEl) asEl() El { return c.el }

func Avatar() AvatarEl {
	c := AvatarEl{el: newEl(cXTK_CTRL_AVATAR)}
	return c
}
func (c AvatarEl) Key(key any) AvatarEl {
	c.el.key(hashAny(key))
	return c
}
func (c AvatarEl) Focus(token any) AvatarEl {
	c.el.focus(hashAny(token))
	return c
}
func (c AvatarEl) Child(kids ...Child) AvatarEl {
	c.el.attach(kids...)
	return c
}
func (c AvatarEl) Children(kids ...Child) AvatarEl {
	c.el.attach(kids...)
	return c
}
func (c AvatarEl) Extend(kids []Child) AvatarEl {
	c.el.attach(kids...)
	return c
}
func (c AvatarEl) ContextMenu(items ...Child) AvatarEl {
	c.el.ContextMenu(items...)
	return c
}
func (c AvatarEl) W(v float32) AvatarEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c AvatarEl) H(v float32) AvatarEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c AvatarEl) Grow(v float32) AvatarEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c AvatarEl) Shrink(v float32) AvatarEl {
	c.el.setF32(cXTK_PROP_SHRINK, v)
	return c
}
func (c AvatarEl) Alignself(v FlexAlign) AvatarEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c AvatarEl) Ml(v float32) AvatarEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c AvatarEl) Mt(v float32) AvatarEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c AvatarEl) Mr(v float32) AvatarEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c AvatarEl) Mb(v float32) AvatarEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c AvatarEl) Tip(v string) AvatarEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c AvatarEl) Lang(v string) AvatarEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c AvatarEl) Text(v string) AvatarEl {
	c.el.setStr(cXTK_PROP_TEXT, v)
	return c
}
func (c AvatarEl) Initials(v string) AvatarEl {
	c.el.setStr(cXTK_PROP_INITIALS, v)
	return c
}
func (c AvatarEl) Src(v uint64) AvatarEl {
	c.el.setResource(cXTK_PROP_IMAGE_SOURCE, v)
	return c
}
func (c AvatarEl) Badgeglyph(v string) AvatarEl {
	c.el.setStr(cXTK_PROP_BADGE_GLYPH, v)
	return c
}
func (c AvatarEl) Badgevalue(v int) AvatarEl {
	c.el.setI32(cXTK_PROP_BADGE_VALUE, int32(v))
	return c
}
func (c AvatarEl) Badgeimage(v uint64) AvatarEl {
	c.el.setResource(cXTK_PROP_BADGE_IMAGE_SOURCE, v)
	return c
}
func (c AvatarEl) Badgetext(v string) AvatarEl {
	c.el.setStr(cXTK_PROP_BADGE_TEXT, v)
	return c
}
func (c AvatarEl) Group(v bool) AvatarEl {
	c.el.setBool(cXTK_PROP_IS_GROUP, v)
	return c
}
func (c AvatarEl) Tabstop(v bool) AvatarEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c AvatarEl) Tabindex(v int) AvatarEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c AvatarEl) Tabnav(v TabNav) AvatarEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c AvatarEl) Fit(v ImageStretch) AvatarEl {
	c.el.setEnum(cXTK_PROP_IMAGE_STRETCH, uint32(v))
	return c
}
func (c AvatarEl) M(v float32) AvatarEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c AvatarEl) Mx(v float32) AvatarEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c AvatarEl) My(v float32) AvatarEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c AvatarEl) Margin(l, t, r, b float32) AvatarEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c AvatarEl) A11y(a A11y) AvatarEl {
	c.el.a11y(a)
	return c
}
func (c AvatarEl) OnKeydown(f func(KeyEvent) Msg) AvatarEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c AvatarEl) OnKeyup(f func(KeyEvent) Msg) AvatarEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type PagerEl struct{ el El }

func (c PagerEl) asEl() El { return c.el }

func Pager() PagerEl {
	c := PagerEl{el: newEl(cXTK_CTRL_PAGER)}
	return c
}
func (c PagerEl) Key(key any) PagerEl {
	c.el.key(hashAny(key))
	return c
}
func (c PagerEl) Focus(token any) PagerEl {
	c.el.focus(hashAny(token))
	return c
}
func (c PagerEl) Child(kids ...Child) PagerEl {
	c.el.attach(kids...)
	return c
}
func (c PagerEl) Children(kids ...Child) PagerEl {
	c.el.attach(kids...)
	return c
}
func (c PagerEl) Extend(kids []Child) PagerEl {
	c.el.attach(kids...)
	return c
}
func (c PagerEl) ContextMenu(items ...Child) PagerEl {
	c.el.ContextMenu(items...)
	return c
}
func (c PagerEl) W(v float32) PagerEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c PagerEl) H(v float32) PagerEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c PagerEl) Grow(v float32) PagerEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c PagerEl) Shrink(v float32) PagerEl {
	c.el.setF32(cXTK_PROP_SHRINK, v)
	return c
}
func (c PagerEl) Alignself(v FlexAlign) PagerEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c PagerEl) Ml(v float32) PagerEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c PagerEl) Mt(v float32) PagerEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c PagerEl) Mr(v float32) PagerEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c PagerEl) Mb(v float32) PagerEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c PagerEl) Tip(v string) PagerEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c PagerEl) Lang(v string) PagerEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c PagerEl) Sel(v int) PagerEl {
	c.el.setI32(cXTK_PROP_SELECTED_INDEX, int32(v))
	return c
}
func (c PagerEl) Nitem(v int) PagerEl {
	c.el.setI32(cXTK_PROP_ITEM_COUNT, int32(v))
	return c
}
func (c PagerEl) Display(v PagerDisplayMode) PagerEl {
	c.el.setEnum(cXTK_PROP_DISPLAY_MODE, uint32(v))
	return c
}
func (c PagerEl) First(v PagerButtonVis) PagerEl {
	c.el.setEnum(cXTK_PROP_FIRST_BUTTON, uint32(v))
	return c
}
func (c PagerEl) Prev(v PagerButtonVis) PagerEl {
	c.el.setEnum(cXTK_PROP_PREVIOUS_BUTTON, uint32(v))
	return c
}
func (c PagerEl) Next(v PagerButtonVis) PagerEl {
	c.el.setEnum(cXTK_PROP_NEXT_BUTTON, uint32(v))
	return c
}
func (c PagerEl) Last(v PagerButtonVis) PagerEl {
	c.el.setEnum(cXTK_PROP_LAST_BUTTON, uint32(v))
	return c
}
func (c PagerEl) Prefix(v string) PagerEl {
	c.el.setStr(cXTK_PROP_PREFIX, v)
	return c
}
func (c PagerEl) Suffix(v string) PagerEl {
	c.el.setStr(cXTK_PROP_SUFFIX, v)
	return c
}
func (c PagerEl) Hideends(v bool) PagerEl {
	c.el.setBool(cXTK_PROP_HIDE_ENDS, v)
	return c
}
func (c PagerEl) Tabstop(v bool) PagerEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c PagerEl) Tabindex(v int) PagerEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c PagerEl) Tabnav(v TabNav) PagerEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c PagerEl) M(v float32) PagerEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c PagerEl) Mx(v float32) PagerEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c PagerEl) My(v float32) PagerEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c PagerEl) Margin(l, t, r, b float32) PagerEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c PagerEl) A11y(a A11y) PagerEl {
	c.el.a11y(a)
	return c
}
func (c PagerEl) OnSelect(f func(int) Msg) PagerEl {
	c.el.onI32(cXTK_EVENT_SELECT, f)
	return c
}
func (c PagerEl) OnInvoke(msg Msg) PagerEl {
	c.el.onValue(cXTK_EVENT_INVOKE, msg)
	return c
}
func (c PagerEl) OnKeydown(f func(KeyEvent) Msg) PagerEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c PagerEl) OnKeyup(f func(KeyEvent) Msg) PagerEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type SplitviewEl struct{ el El }

func (c SplitviewEl) asEl() El { return c.el }

func Splitview() SplitviewEl {
	c := SplitviewEl{el: newEl(cXTK_CTRL_SPLITVIEW)}
	return c
}
func (c SplitviewEl) Key(key any) SplitviewEl {
	c.el.key(hashAny(key))
	return c
}
func (c SplitviewEl) Focus(token any) SplitviewEl {
	c.el.focus(hashAny(token))
	return c
}
func (c SplitviewEl) Child(kids ...Child) SplitviewEl {
	c.el.attach(kids...)
	return c
}
func (c SplitviewEl) Children(kids ...Child) SplitviewEl {
	c.el.attach(kids...)
	return c
}
func (c SplitviewEl) Extend(kids []Child) SplitviewEl {
	c.el.attach(kids...)
	return c
}
func (c SplitviewEl) ContextMenu(items ...Child) SplitviewEl {
	c.el.ContextMenu(items...)
	return c
}
func (c SplitviewEl) W(v float32) SplitviewEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c SplitviewEl) H(v float32) SplitviewEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c SplitviewEl) Grow(v float32) SplitviewEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c SplitviewEl) Shrink(v float32) SplitviewEl {
	c.el.setF32(cXTK_PROP_SHRINK, v)
	return c
}
func (c SplitviewEl) Alignself(v FlexAlign) SplitviewEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c SplitviewEl) Ml(v float32) SplitviewEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c SplitviewEl) Mt(v float32) SplitviewEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c SplitviewEl) Mr(v float32) SplitviewEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c SplitviewEl) Mb(v float32) SplitviewEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c SplitviewEl) Tip(v string) SplitviewEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c SplitviewEl) Lang(v string) SplitviewEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c SplitviewEl) Dir(v StackDirection) SplitviewEl {
	c.el.setEnum(cXTK_PROP_ORIENTATION, uint32(v))
	return c
}
func (c SplitviewEl) Gap(v float32) SplitviewEl {
	c.el.setF32(cXTK_PROP_GAP, v)
	return c
}
func (c SplitviewEl) Pl(v float32) SplitviewEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, v)
	return c
}
func (c SplitviewEl) Pt(v float32) SplitviewEl {
	c.el.setF32(cXTK_PROP_PADDING_TOP, v)
	return c
}
func (c SplitviewEl) Pr(v float32) SplitviewEl {
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, v)
	return c
}
func (c SplitviewEl) Pb(v float32) SplitviewEl {
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, v)
	return c
}
func (c SplitviewEl) Fill(v bool) SplitviewEl {
	c.el.setBool(cXTK_PROP_FILL, v)
	return c
}
func (c SplitviewEl) Open(v bool) SplitviewEl {
	c.el.setBool(cXTK_PROP_OPEN, v)
	return c
}
func (c SplitviewEl) Display(v SplitViewDisplayMode) SplitviewEl {
	c.el.setEnum(cXTK_PROP_DISPLAY_MODE, uint32(v))
	return c
}
func (c SplitviewEl) Placement(v SplitViewPanePlacement) SplitviewEl {
	c.el.setEnum(cXTK_PROP_PANE_PLACEMENT, uint32(v))
	return c
}
func (c SplitviewEl) Openlen(v float32) SplitviewEl {
	c.el.setF32(cXTK_PROP_OPEN_PANE_LENGTH, v)
	return c
}
func (c SplitviewEl) Compactlen(v float32) SplitviewEl {
	c.el.setF32(cXTK_PROP_COMPACT_PANE_LENGTH, v)
	return c
}
func (c SplitviewEl) Tabstop(v bool) SplitviewEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c SplitviewEl) Tabindex(v int) SplitviewEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c SplitviewEl) Tabnav(v TabNav) SplitviewEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c SplitviewEl) P(v float32) SplitviewEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, v)
	c.el.setF32(cXTK_PROP_PADDING_TOP, v)
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, v)
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, v)
	return c
}
func (c SplitviewEl) Px(v float32) SplitviewEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, v)
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, v)
	return c
}
func (c SplitviewEl) Py(v float32) SplitviewEl {
	c.el.setF32(cXTK_PROP_PADDING_TOP, v)
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, v)
	return c
}
func (c SplitviewEl) M(v float32) SplitviewEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c SplitviewEl) Mx(v float32) SplitviewEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c SplitviewEl) My(v float32) SplitviewEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c SplitviewEl) Padding(l, t, r, b float32) SplitviewEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, l)
	c.el.setF32(cXTK_PROP_PADDING_TOP, t)
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, r)
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, b)
	return c
}
func (c SplitviewEl) Margin(l, t, r, b float32) SplitviewEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c SplitviewEl) A11y(a A11y) SplitviewEl {
	c.el.a11y(a)
	return c
}
func (c SplitviewEl) OnOpen(f func(bool) Msg) SplitviewEl {
	c.el.onBool(cXTK_EVENT_OPEN, f)
	return c
}
func (c SplitviewEl) OnKeydown(f func(KeyEvent) Msg) SplitviewEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c SplitviewEl) OnKeyup(f func(KeyEvent) Msg) SplitviewEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type SplitpaneEl struct{ el El }

func (c SplitpaneEl) asEl() El { return c.el }

func Splitpane() SplitpaneEl {
	c := SplitpaneEl{el: newEl(cXTK_CTRL_SPLITPANE)}
	return c
}
func (c SplitpaneEl) Key(key any) SplitpaneEl {
	c.el.key(hashAny(key))
	return c
}
func (c SplitpaneEl) Focus(token any) SplitpaneEl {
	c.el.focus(hashAny(token))
	return c
}
func (c SplitpaneEl) Child(kids ...Child) SplitpaneEl {
	c.el.attach(kids...)
	return c
}
func (c SplitpaneEl) Children(kids ...Child) SplitpaneEl {
	c.el.attach(kids...)
	return c
}
func (c SplitpaneEl) Extend(kids []Child) SplitpaneEl {
	c.el.attach(kids...)
	return c
}
func (c SplitpaneEl) ContextMenu(items ...Child) SplitpaneEl {
	c.el.ContextMenu(items...)
	return c
}
func (c SplitpaneEl) W(v float32) SplitpaneEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c SplitpaneEl) H(v float32) SplitpaneEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c SplitpaneEl) Grow(v float32) SplitpaneEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c SplitpaneEl) Shrink(v float32) SplitpaneEl {
	c.el.setF32(cXTK_PROP_SHRINK, v)
	return c
}
func (c SplitpaneEl) Alignself(v FlexAlign) SplitpaneEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c SplitpaneEl) Ml(v float32) SplitpaneEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c SplitpaneEl) Mt(v float32) SplitpaneEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c SplitpaneEl) Mr(v float32) SplitpaneEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c SplitpaneEl) Mb(v float32) SplitpaneEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c SplitpaneEl) Tip(v string) SplitpaneEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c SplitpaneEl) Lang(v string) SplitpaneEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c SplitpaneEl) Dir(v StackDirection) SplitpaneEl {
	c.el.setEnum(cXTK_PROP_ORIENTATION, uint32(v))
	return c
}
func (c SplitpaneEl) Items(v FlexAlign) SplitpaneEl {
	c.el.setEnum(cXTK_PROP_ALIGN_ITEMS, uint32(v))
	return c
}
func (c SplitpaneEl) Justify(v FlexJustify) SplitpaneEl {
	c.el.setEnum(cXTK_PROP_JUSTIFY_CONTENT, uint32(v))
	return c
}
func (c SplitpaneEl) Gap(v float32) SplitpaneEl {
	c.el.setF32(cXTK_PROP_GAP, v)
	return c
}
func (c SplitpaneEl) Pl(v float32) SplitpaneEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, v)
	return c
}
func (c SplitpaneEl) Pt(v float32) SplitpaneEl {
	c.el.setF32(cXTK_PROP_PADDING_TOP, v)
	return c
}
func (c SplitpaneEl) Pr(v float32) SplitpaneEl {
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, v)
	return c
}
func (c SplitpaneEl) Pb(v float32) SplitpaneEl {
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, v)
	return c
}
func (c SplitpaneEl) Fill(v bool) SplitpaneEl {
	c.el.setBool(cXTK_PROP_FILL, v)
	return c
}
func (c SplitpaneEl) Fitw(v bool) SplitpaneEl {
	c.el.setBool(cXTK_PROP_FIT_WIDTH, v)
	return c
}
func (c SplitpaneEl) Fith(v bool) SplitpaneEl {
	c.el.setBool(cXTK_PROP_FIT_HEIGHT, v)
	return c
}
func (c SplitpaneEl) Wrap(v FlexWrap) SplitpaneEl {
	c.el.setEnum(cXTK_PROP_WRAP, uint32(v))
	return c
}
func (c SplitpaneEl) Drop(v DropOperation) SplitpaneEl {
	c.el.setEnum(cXTK_PROP_DROP_OPERATION, uint32(v))
	return c
}
func (c SplitpaneEl) Dragtext(v string) SplitpaneEl {
	c.el.setStr(cXTK_PROP_DRAG_TEXT, v)
	return c
}
func (c SplitpaneEl) Dragfiles(v string) SplitpaneEl {
	c.el.setStr(cXTK_PROP_DRAG_FILES, v)
	return c
}
func (c SplitpaneEl) Flow(v Direction) SplitpaneEl {
	c.el.setEnum(cXTK_PROP_FLOW_DIRECTION, uint32(v))
	return c
}
func (c SplitpaneEl) Tabstop(v bool) SplitpaneEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c SplitpaneEl) Tabindex(v int) SplitpaneEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c SplitpaneEl) Tabnav(v TabNav) SplitpaneEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c SplitpaneEl) P(v float32) SplitpaneEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, v)
	c.el.setF32(cXTK_PROP_PADDING_TOP, v)
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, v)
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, v)
	return c
}
func (c SplitpaneEl) Px(v float32) SplitpaneEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, v)
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, v)
	return c
}
func (c SplitpaneEl) Py(v float32) SplitpaneEl {
	c.el.setF32(cXTK_PROP_PADDING_TOP, v)
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, v)
	return c
}
func (c SplitpaneEl) M(v float32) SplitpaneEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c SplitpaneEl) Mx(v float32) SplitpaneEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c SplitpaneEl) My(v float32) SplitpaneEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c SplitpaneEl) Padding(l, t, r, b float32) SplitpaneEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, l)
	c.el.setF32(cXTK_PROP_PADDING_TOP, t)
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, r)
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, b)
	return c
}
func (c SplitpaneEl) Margin(l, t, r, b float32) SplitpaneEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c SplitpaneEl) A11y(a A11y) SplitpaneEl {
	c.el.a11y(a)
	return c
}
func (c SplitpaneEl) OnDraghover(f func(bool) Msg) SplitpaneEl {
	c.el.onBool(cXTK_EVENT_DRAG_HOVER, f)
	return c
}
func (c SplitpaneEl) OnDropfiles(f func(string) Msg) SplitpaneEl {
	c.el.onStr(cXTK_EVENT_DROP_FILES, f)
	return c
}
func (c SplitpaneEl) OnDroptext(f func(string) Msg) SplitpaneEl {
	c.el.onStr(cXTK_EVENT_DROP_TEXT, f)
	return c
}
func (c SplitpaneEl) OnDragcompleted(f func(int) Msg) SplitpaneEl {
	c.el.onI32(cXTK_EVENT_DRAG_COMPLETED, f)
	return c
}
func (c SplitpaneEl) OnKeydown(f func(KeyEvent) Msg) SplitpaneEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c SplitpaneEl) OnKeyup(f func(KeyEvent) Msg) SplitpaneEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type SplitbodyEl struct{ el El }

func (c SplitbodyEl) asEl() El { return c.el }

func Splitbody() SplitbodyEl {
	c := SplitbodyEl{el: newEl(cXTK_CTRL_SPLITBODY)}
	return c
}
func (c SplitbodyEl) Key(key any) SplitbodyEl {
	c.el.key(hashAny(key))
	return c
}
func (c SplitbodyEl) Focus(token any) SplitbodyEl {
	c.el.focus(hashAny(token))
	return c
}
func (c SplitbodyEl) Child(kids ...Child) SplitbodyEl {
	c.el.attach(kids...)
	return c
}
func (c SplitbodyEl) Children(kids ...Child) SplitbodyEl {
	c.el.attach(kids...)
	return c
}
func (c SplitbodyEl) Extend(kids []Child) SplitbodyEl {
	c.el.attach(kids...)
	return c
}
func (c SplitbodyEl) ContextMenu(items ...Child) SplitbodyEl {
	c.el.ContextMenu(items...)
	return c
}
func (c SplitbodyEl) W(v float32) SplitbodyEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c SplitbodyEl) H(v float32) SplitbodyEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c SplitbodyEl) Grow(v float32) SplitbodyEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c SplitbodyEl) Shrink(v float32) SplitbodyEl {
	c.el.setF32(cXTK_PROP_SHRINK, v)
	return c
}
func (c SplitbodyEl) Alignself(v FlexAlign) SplitbodyEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c SplitbodyEl) Ml(v float32) SplitbodyEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c SplitbodyEl) Mt(v float32) SplitbodyEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c SplitbodyEl) Mr(v float32) SplitbodyEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c SplitbodyEl) Mb(v float32) SplitbodyEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c SplitbodyEl) Tip(v string) SplitbodyEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c SplitbodyEl) Lang(v string) SplitbodyEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c SplitbodyEl) Dir(v StackDirection) SplitbodyEl {
	c.el.setEnum(cXTK_PROP_ORIENTATION, uint32(v))
	return c
}
func (c SplitbodyEl) Items(v FlexAlign) SplitbodyEl {
	c.el.setEnum(cXTK_PROP_ALIGN_ITEMS, uint32(v))
	return c
}
func (c SplitbodyEl) Justify(v FlexJustify) SplitbodyEl {
	c.el.setEnum(cXTK_PROP_JUSTIFY_CONTENT, uint32(v))
	return c
}
func (c SplitbodyEl) Gap(v float32) SplitbodyEl {
	c.el.setF32(cXTK_PROP_GAP, v)
	return c
}
func (c SplitbodyEl) Pl(v float32) SplitbodyEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, v)
	return c
}
func (c SplitbodyEl) Pt(v float32) SplitbodyEl {
	c.el.setF32(cXTK_PROP_PADDING_TOP, v)
	return c
}
func (c SplitbodyEl) Pr(v float32) SplitbodyEl {
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, v)
	return c
}
func (c SplitbodyEl) Pb(v float32) SplitbodyEl {
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, v)
	return c
}
func (c SplitbodyEl) Fill(v bool) SplitbodyEl {
	c.el.setBool(cXTK_PROP_FILL, v)
	return c
}
func (c SplitbodyEl) Fitw(v bool) SplitbodyEl {
	c.el.setBool(cXTK_PROP_FIT_WIDTH, v)
	return c
}
func (c SplitbodyEl) Fith(v bool) SplitbodyEl {
	c.el.setBool(cXTK_PROP_FIT_HEIGHT, v)
	return c
}
func (c SplitbodyEl) Wrap(v FlexWrap) SplitbodyEl {
	c.el.setEnum(cXTK_PROP_WRAP, uint32(v))
	return c
}
func (c SplitbodyEl) Drop(v DropOperation) SplitbodyEl {
	c.el.setEnum(cXTK_PROP_DROP_OPERATION, uint32(v))
	return c
}
func (c SplitbodyEl) Dragtext(v string) SplitbodyEl {
	c.el.setStr(cXTK_PROP_DRAG_TEXT, v)
	return c
}
func (c SplitbodyEl) Dragfiles(v string) SplitbodyEl {
	c.el.setStr(cXTK_PROP_DRAG_FILES, v)
	return c
}
func (c SplitbodyEl) Flow(v Direction) SplitbodyEl {
	c.el.setEnum(cXTK_PROP_FLOW_DIRECTION, uint32(v))
	return c
}
func (c SplitbodyEl) Tabstop(v bool) SplitbodyEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c SplitbodyEl) Tabindex(v int) SplitbodyEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c SplitbodyEl) Tabnav(v TabNav) SplitbodyEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c SplitbodyEl) P(v float32) SplitbodyEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, v)
	c.el.setF32(cXTK_PROP_PADDING_TOP, v)
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, v)
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, v)
	return c
}
func (c SplitbodyEl) Px(v float32) SplitbodyEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, v)
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, v)
	return c
}
func (c SplitbodyEl) Py(v float32) SplitbodyEl {
	c.el.setF32(cXTK_PROP_PADDING_TOP, v)
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, v)
	return c
}
func (c SplitbodyEl) M(v float32) SplitbodyEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c SplitbodyEl) Mx(v float32) SplitbodyEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c SplitbodyEl) My(v float32) SplitbodyEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c SplitbodyEl) Padding(l, t, r, b float32) SplitbodyEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, l)
	c.el.setF32(cXTK_PROP_PADDING_TOP, t)
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, r)
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, b)
	return c
}
func (c SplitbodyEl) Margin(l, t, r, b float32) SplitbodyEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c SplitbodyEl) A11y(a A11y) SplitbodyEl {
	c.el.a11y(a)
	return c
}
func (c SplitbodyEl) OnDraghover(f func(bool) Msg) SplitbodyEl {
	c.el.onBool(cXTK_EVENT_DRAG_HOVER, f)
	return c
}
func (c SplitbodyEl) OnDropfiles(f func(string) Msg) SplitbodyEl {
	c.el.onStr(cXTK_EVENT_DROP_FILES, f)
	return c
}
func (c SplitbodyEl) OnDroptext(f func(string) Msg) SplitbodyEl {
	c.el.onStr(cXTK_EVENT_DROP_TEXT, f)
	return c
}
func (c SplitbodyEl) OnDragcompleted(f func(int) Msg) SplitbodyEl {
	c.el.onI32(cXTK_EVENT_DRAG_COMPLETED, f)
	return c
}
func (c SplitbodyEl) OnKeydown(f func(KeyEvent) Msg) SplitbodyEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c SplitbodyEl) OnKeyup(f func(KeyEvent) Msg) SplitbodyEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type TitlebarEl struct{ el El }

func (c TitlebarEl) asEl() El { return c.el }

func Titlebar(text string) TitlebarEl {
	c := TitlebarEl{el: newEl(cXTK_CTRL_TITLEBAR)}
	c.el.setStr(cXTK_PROP_TEXT, text)
	return c
}
func (c TitlebarEl) Key(key any) TitlebarEl {
	c.el.key(hashAny(key))
	return c
}
func (c TitlebarEl) Focus(token any) TitlebarEl {
	c.el.focus(hashAny(token))
	return c
}
func (c TitlebarEl) Child(kids ...Child) TitlebarEl {
	c.el.attach(kids...)
	return c
}
func (c TitlebarEl) Children(kids ...Child) TitlebarEl {
	c.el.attach(kids...)
	return c
}
func (c TitlebarEl) Extend(kids []Child) TitlebarEl {
	c.el.attach(kids...)
	return c
}
func (c TitlebarEl) ContextMenu(items ...Child) TitlebarEl {
	c.el.ContextMenu(items...)
	return c
}
func (c TitlebarEl) W(v float32) TitlebarEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c TitlebarEl) H(v float32) TitlebarEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c TitlebarEl) Grow(v float32) TitlebarEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c TitlebarEl) Shrink(v float32) TitlebarEl {
	c.el.setF32(cXTK_PROP_SHRINK, v)
	return c
}
func (c TitlebarEl) Alignself(v FlexAlign) TitlebarEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c TitlebarEl) Ml(v float32) TitlebarEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c TitlebarEl) Mt(v float32) TitlebarEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c TitlebarEl) Mr(v float32) TitlebarEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c TitlebarEl) Mb(v float32) TitlebarEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TitlebarEl) Tip(v string) TitlebarEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c TitlebarEl) Lang(v string) TitlebarEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c TitlebarEl) Subtitle(v string) TitlebarEl {
	c.el.setStr(cXTK_PROP_SUBTITLE, v)
	return c
}
func (c TitlebarEl) Icon(v string) TitlebarEl {
	c.el.setStr(cXTK_PROP_ICON, v)
	return c
}
func (c TitlebarEl) Iconimage(v uint64) TitlebarEl {
	c.el.setResource(cXTK_PROP_IMAGE_SOURCE, v)
	return c
}
func (c TitlebarEl) Showback(v bool) TitlebarEl {
	c.el.setBool(cXTK_PROP_SHOW_BACK, v)
	return c
}
func (c TitlebarEl) Backdisabled(v bool) TitlebarEl {
	c.el.setBool(cXTK_PROP_BACK_DISABLED, v)
	return c
}
func (c TitlebarEl) Showtoggle(v bool) TitlebarEl {
	c.el.setBool(cXTK_PROP_SHOW_PANE_TOGGLE, v)
	return c
}
func (c TitlebarEl) Integrate(v bool) TitlebarEl {
	c.el.setBool(cXTK_PROP_INTEGRATE_WINDOW, v)
	return c
}
func (c TitlebarEl) Tabstop(v bool) TitlebarEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c TitlebarEl) Tabindex(v int) TitlebarEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c TitlebarEl) Tabnav(v TabNav) TitlebarEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c TitlebarEl) Enabled(v bool) TitlebarEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c TitlebarEl) M(v float32) TitlebarEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TitlebarEl) Mx(v float32) TitlebarEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c TitlebarEl) My(v float32) TitlebarEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TitlebarEl) Margin(l, t, r, b float32) TitlebarEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c TitlebarEl) A11y(a A11y) TitlebarEl {
	c.el.a11y(a)
	return c
}
func (c TitlebarEl) OnInvoke(msg Msg) TitlebarEl {
	c.el.onValue(cXTK_EVENT_INVOKE, msg)
	return c
}
func (c TitlebarEl) OnToggle(f func(bool) Msg) TitlebarEl {
	c.el.onBool(cXTK_EVENT_TOGGLE, f)
	return c
}
func (c TitlebarEl) OnKeydown(f func(KeyEvent) Msg) TitlebarEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c TitlebarEl) OnKeyup(f func(KeyEvent) Msg) TitlebarEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type ScrollbarEl struct{ el El }

func (c ScrollbarEl) asEl() El { return c.el }

func Scrollbar() ScrollbarEl {
	c := ScrollbarEl{el: newEl(cXTK_CTRL_SCROLLBAR)}
	return c
}
func (c ScrollbarEl) Key(key any) ScrollbarEl {
	c.el.key(hashAny(key))
	return c
}
func (c ScrollbarEl) Focus(token any) ScrollbarEl {
	c.el.focus(hashAny(token))
	return c
}
func (c ScrollbarEl) Child(kids ...Child) ScrollbarEl {
	c.el.attach(kids...)
	return c
}
func (c ScrollbarEl) Children(kids ...Child) ScrollbarEl {
	c.el.attach(kids...)
	return c
}
func (c ScrollbarEl) Extend(kids []Child) ScrollbarEl {
	c.el.attach(kids...)
	return c
}
func (c ScrollbarEl) ContextMenu(items ...Child) ScrollbarEl {
	c.el.ContextMenu(items...)
	return c
}
func (c ScrollbarEl) W(v float32) ScrollbarEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c ScrollbarEl) H(v float32) ScrollbarEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c ScrollbarEl) Grow(v float32) ScrollbarEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c ScrollbarEl) Alignself(v FlexAlign) ScrollbarEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c ScrollbarEl) Ml(v float32) ScrollbarEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c ScrollbarEl) Mt(v float32) ScrollbarEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c ScrollbarEl) Mr(v float32) ScrollbarEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ScrollbarEl) Mb(v float32) ScrollbarEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ScrollbarEl) Tip(v string) ScrollbarEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c ScrollbarEl) Lang(v string) ScrollbarEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c ScrollbarEl) Enabled(v bool) ScrollbarEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c ScrollbarEl) Dir(v StackDirection) ScrollbarEl {
	c.el.setEnum(cXTK_PROP_ORIENTATION, uint32(v))
	return c
}
func (c ScrollbarEl) Min(v float64) ScrollbarEl {
	c.el.setF64(cXTK_PROP_MIN_F64, v)
	return c
}
func (c ScrollbarEl) Max(v float64) ScrollbarEl {
	c.el.setF64(cXTK_PROP_MAX_F64, v)
	return c
}
func (c ScrollbarEl) Value(v float64) ScrollbarEl {
	c.el.setF64(cXTK_PROP_VALUE_F64, v)
	return c
}
func (c ScrollbarEl) Viewport(v float64) ScrollbarEl {
	c.el.setF64(cXTK_PROP_VIEWPORT_SIZE, v)
	return c
}
func (c ScrollbarEl) Smallchange(v float32) ScrollbarEl {
	c.el.setF32(cXTK_PROP_SMALL_CHANGE, v)
	return c
}
func (c ScrollbarEl) Largechange(v float32) ScrollbarEl {
	c.el.setF32(cXTK_PROP_LARGE_CHANGE, v)
	return c
}
func (c ScrollbarEl) Indicator(v ScrollBarIndicator) ScrollbarEl {
	c.el.setEnum(cXTK_PROP_INDICATOR_MODE, uint32(v))
	return c
}
func (c ScrollbarEl) Tabstop(v bool) ScrollbarEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c ScrollbarEl) Tabindex(v int) ScrollbarEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c ScrollbarEl) Tabnav(v TabNav) ScrollbarEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c ScrollbarEl) M(v float32) ScrollbarEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ScrollbarEl) Mx(v float32) ScrollbarEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ScrollbarEl) My(v float32) ScrollbarEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ScrollbarEl) Margin(l, t, r, b float32) ScrollbarEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c ScrollbarEl) A11y(a A11y) ScrollbarEl {
	c.el.a11y(a)
	return c
}
func (c ScrollbarEl) OnChange(f func(float64) Msg) ScrollbarEl {
	c.el.onF64(cXTK_EVENT_CHANGE_F64, f)
	return c
}
func (c ScrollbarEl) OnKeydown(f func(KeyEvent) Msg) ScrollbarEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c ScrollbarEl) OnKeyup(f func(KeyEvent) Msg) ScrollbarEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type LoopingEl struct{ el El }

func (c LoopingEl) asEl() El { return c.el }

func Looping() LoopingEl {
	c := LoopingEl{el: newEl(cXTK_CTRL_LOOPING)}
	return c
}
func (c LoopingEl) Key(key any) LoopingEl {
	c.el.key(hashAny(key))
	return c
}
func (c LoopingEl) Focus(token any) LoopingEl {
	c.el.focus(hashAny(token))
	return c
}
func (c LoopingEl) Child(kids ...Child) LoopingEl {
	c.el.attach(kids...)
	return c
}
func (c LoopingEl) Children(kids ...Child) LoopingEl {
	c.el.attach(kids...)
	return c
}
func (c LoopingEl) Extend(kids []Child) LoopingEl {
	c.el.attach(kids...)
	return c
}
func (c LoopingEl) ContextMenu(items ...Child) LoopingEl {
	c.el.ContextMenu(items...)
	return c
}
func (c LoopingEl) W(v float32) LoopingEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c LoopingEl) H(v float32) LoopingEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c LoopingEl) Grow(v float32) LoopingEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c LoopingEl) Alignself(v FlexAlign) LoopingEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c LoopingEl) Ml(v float32) LoopingEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c LoopingEl) Mt(v float32) LoopingEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c LoopingEl) Mr(v float32) LoopingEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c LoopingEl) Mb(v float32) LoopingEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c LoopingEl) Tip(v string) LoopingEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c LoopingEl) Lang(v string) LoopingEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c LoopingEl) Enabled(v bool) LoopingEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c LoopingEl) Nitem(v int) LoopingEl {
	c.el.setI32(cXTK_PROP_ITEM_COUNT, int32(v))
	return c
}
func (c LoopingEl) Sel(v int) LoopingEl {
	c.el.setI32(cXTK_PROP_SELECTED_INDEX, int32(v))
	return c
}
func (c LoopingEl) Itemh(v float32) LoopingEl {
	c.el.setF32(cXTK_PROP_ITEM_HEIGHT, v)
	return c
}
func (c LoopingEl) Itemw(v float32) LoopingEl {
	c.el.setF32(cXTK_PROP_ITEM_WIDTH, v)
	return c
}
func (c LoopingEl) Wrap(v bool) LoopingEl {
	c.el.setBool(cXTK_PROP_SHOULD_LOOP, v)
	return c
}
func (c LoopingEl) Tabstop(v bool) LoopingEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c LoopingEl) Tabindex(v int) LoopingEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c LoopingEl) Tabnav(v TabNav) LoopingEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c LoopingEl) M(v float32) LoopingEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c LoopingEl) Mx(v float32) LoopingEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c LoopingEl) My(v float32) LoopingEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c LoopingEl) Margin(l, t, r, b float32) LoopingEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c LoopingEl) A11y(a A11y) LoopingEl {
	c.el.a11y(a)
	return c
}
func (c LoopingEl) OnSelect(f func(int) Msg) LoopingEl {
	c.el.onI32(cXTK_EVENT_SELECT, f)
	return c
}
func (c LoopingEl) OnInvoke(msg Msg) LoopingEl {
	c.el.onValue(cXTK_EVENT_INVOKE, msg)
	return c
}
func (c LoopingEl) OnKeydown(f func(KeyEvent) Msg) LoopingEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c LoopingEl) OnKeyup(f func(KeyEvent) Msg) LoopingEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}
func (c LoopingEl) Items(items []string) LoopingEl {
	c.el.setModelStrings(items)
	return c
}

type DatepickerEl struct{ el El }

func (c DatepickerEl) asEl() El { return c.el }

func Datepicker() DatepickerEl {
	c := DatepickerEl{el: newEl(cXTK_CTRL_DATEPICKER)}
	return c
}
func (c DatepickerEl) Key(key any) DatepickerEl {
	c.el.key(hashAny(key))
	return c
}
func (c DatepickerEl) Focus(token any) DatepickerEl {
	c.el.focus(hashAny(token))
	return c
}
func (c DatepickerEl) Child(kids ...Child) DatepickerEl {
	c.el.attach(kids...)
	return c
}
func (c DatepickerEl) Children(kids ...Child) DatepickerEl {
	c.el.attach(kids...)
	return c
}
func (c DatepickerEl) Extend(kids []Child) DatepickerEl {
	c.el.attach(kids...)
	return c
}
func (c DatepickerEl) ContextMenu(items ...Child) DatepickerEl {
	c.el.ContextMenu(items...)
	return c
}
func (c DatepickerEl) W(v float32) DatepickerEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c DatepickerEl) H(v float32) DatepickerEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c DatepickerEl) Grow(v float32) DatepickerEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c DatepickerEl) Alignself(v FlexAlign) DatepickerEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c DatepickerEl) Ml(v float32) DatepickerEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c DatepickerEl) Mt(v float32) DatepickerEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c DatepickerEl) Mr(v float32) DatepickerEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c DatepickerEl) Mb(v float32) DatepickerEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c DatepickerEl) Tip(v string) DatepickerEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c DatepickerEl) Lang(v string) DatepickerEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c DatepickerEl) Enabled(v bool) DatepickerEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c DatepickerEl) Header(v string) DatepickerEl {
	c.el.setStr(cXTK_PROP_HEADER, v)
	return c
}
func (c DatepickerEl) Date(v int) DatepickerEl {
	c.el.setI32(cXTK_PROP_DATE, int32(v))
	return c
}
func (c DatepickerEl) Minyear(v int) DatepickerEl {
	c.el.setI32(cXTK_PROP_MIN_YEAR, int32(v))
	return c
}
func (c DatepickerEl) Maxyear(v int) DatepickerEl {
	c.el.setI32(cXTK_PROP_MAX_YEAR, int32(v))
	return c
}
func (c DatepickerEl) Tabstop(v bool) DatepickerEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c DatepickerEl) Tabindex(v int) DatepickerEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c DatepickerEl) Tabnav(v TabNav) DatepickerEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c DatepickerEl) M(v float32) DatepickerEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c DatepickerEl) Mx(v float32) DatepickerEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c DatepickerEl) My(v float32) DatepickerEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c DatepickerEl) Margin(l, t, r, b float32) DatepickerEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c DatepickerEl) A11y(a A11y) DatepickerEl {
	c.el.a11y(a)
	return c
}
func (c DatepickerEl) OnValue(f func(int) Msg) DatepickerEl {
	c.el.onI32(cXTK_EVENT_VALUE_CHANGED, f)
	return c
}
func (c DatepickerEl) OnKeydown(f func(KeyEvent) Msg) DatepickerEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c DatepickerEl) OnKeyup(f func(KeyEvent) Msg) DatepickerEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type TimepickerEl struct{ el El }

func (c TimepickerEl) asEl() El { return c.el }

func Timepicker() TimepickerEl {
	c := TimepickerEl{el: newEl(cXTK_CTRL_TIMEPICKER)}
	return c
}
func (c TimepickerEl) Key(key any) TimepickerEl {
	c.el.key(hashAny(key))
	return c
}
func (c TimepickerEl) Focus(token any) TimepickerEl {
	c.el.focus(hashAny(token))
	return c
}
func (c TimepickerEl) Child(kids ...Child) TimepickerEl {
	c.el.attach(kids...)
	return c
}
func (c TimepickerEl) Children(kids ...Child) TimepickerEl {
	c.el.attach(kids...)
	return c
}
func (c TimepickerEl) Extend(kids []Child) TimepickerEl {
	c.el.attach(kids...)
	return c
}
func (c TimepickerEl) ContextMenu(items ...Child) TimepickerEl {
	c.el.ContextMenu(items...)
	return c
}
func (c TimepickerEl) W(v float32) TimepickerEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c TimepickerEl) H(v float32) TimepickerEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c TimepickerEl) Grow(v float32) TimepickerEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c TimepickerEl) Alignself(v FlexAlign) TimepickerEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c TimepickerEl) Ml(v float32) TimepickerEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c TimepickerEl) Mt(v float32) TimepickerEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c TimepickerEl) Mr(v float32) TimepickerEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c TimepickerEl) Mb(v float32) TimepickerEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TimepickerEl) Tip(v string) TimepickerEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c TimepickerEl) Lang(v string) TimepickerEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c TimepickerEl) Enabled(v bool) TimepickerEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c TimepickerEl) Header(v string) TimepickerEl {
	c.el.setStr(cXTK_PROP_HEADER, v)
	return c
}
func (c TimepickerEl) Time(v int) TimepickerEl {
	c.el.setI32(cXTK_PROP_TIME, int32(v))
	return c
}
func (c TimepickerEl) Clock(v Clock) TimepickerEl {
	c.el.setEnum(cXTK_PROP_CLOCK, uint32(v))
	return c
}
func (c TimepickerEl) Step(v int) TimepickerEl {
	c.el.setI32(cXTK_PROP_MINUTE_INCREMENT, int32(v))
	return c
}
func (c TimepickerEl) Tabstop(v bool) TimepickerEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c TimepickerEl) Tabindex(v int) TimepickerEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c TimepickerEl) Tabnav(v TabNav) TimepickerEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c TimepickerEl) M(v float32) TimepickerEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TimepickerEl) Mx(v float32) TimepickerEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c TimepickerEl) My(v float32) TimepickerEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c TimepickerEl) Margin(l, t, r, b float32) TimepickerEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c TimepickerEl) A11y(a A11y) TimepickerEl {
	c.el.a11y(a)
	return c
}
func (c TimepickerEl) OnValue(f func(int) Msg) TimepickerEl {
	c.el.onI32(cXTK_EVENT_VALUE_CHANGED, f)
	return c
}
func (c TimepickerEl) OnKeydown(f func(KeyEvent) Msg) TimepickerEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c TimepickerEl) OnKeyup(f func(KeyEvent) Msg) TimepickerEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type CalendarEl struct{ el El }

func (c CalendarEl) asEl() El { return c.el }

func Calendar() CalendarEl {
	c := CalendarEl{el: newEl(cXTK_CTRL_CALENDAR)}
	return c
}
func (c CalendarEl) Key(key any) CalendarEl {
	c.el.key(hashAny(key))
	return c
}
func (c CalendarEl) Focus(token any) CalendarEl {
	c.el.focus(hashAny(token))
	return c
}
func (c CalendarEl) Child(kids ...Child) CalendarEl {
	c.el.attach(kids...)
	return c
}
func (c CalendarEl) Children(kids ...Child) CalendarEl {
	c.el.attach(kids...)
	return c
}
func (c CalendarEl) Extend(kids []Child) CalendarEl {
	c.el.attach(kids...)
	return c
}
func (c CalendarEl) ContextMenu(items ...Child) CalendarEl {
	c.el.ContextMenu(items...)
	return c
}
func (c CalendarEl) W(v float32) CalendarEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c CalendarEl) H(v float32) CalendarEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c CalendarEl) Grow(v float32) CalendarEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c CalendarEl) Alignself(v FlexAlign) CalendarEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c CalendarEl) Ml(v float32) CalendarEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c CalendarEl) Mt(v float32) CalendarEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c CalendarEl) Mr(v float32) CalendarEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c CalendarEl) Mb(v float32) CalendarEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c CalendarEl) Tip(v string) CalendarEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c CalendarEl) Lang(v string) CalendarEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c CalendarEl) Enabled(v bool) CalendarEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c CalendarEl) Date(v int) CalendarEl {
	c.el.setI32(cXTK_PROP_DATE, int32(v))
	return c
}
func (c CalendarEl) Mode(v CalendarMode) CalendarEl {
	c.el.setEnum(cXTK_PROP_SELECTION_MODE, uint32(v))
	return c
}
func (c CalendarEl) Mindate(v int) CalendarEl {
	c.el.setI32(cXTK_PROP_MIN_DATE, int32(v))
	return c
}
func (c CalendarEl) Maxdate(v int) CalendarEl {
	c.el.setI32(cXTK_PROP_MAX_DATE, int32(v))
	return c
}
func (c CalendarEl) Firstday(v int) CalendarEl {
	c.el.setI32(cXTK_PROP_FIRST_DAY, int32(v))
	return c
}
func (c CalendarEl) Tabstop(v bool) CalendarEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c CalendarEl) Tabindex(v int) CalendarEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c CalendarEl) Tabnav(v TabNav) CalendarEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c CalendarEl) M(v float32) CalendarEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c CalendarEl) Mx(v float32) CalendarEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c CalendarEl) My(v float32) CalendarEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c CalendarEl) Margin(l, t, r, b float32) CalendarEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c CalendarEl) A11y(a A11y) CalendarEl {
	c.el.a11y(a)
	return c
}
func (c CalendarEl) OnDate(f func(int, bool) Msg) CalendarEl {
	c.el.onIndexBool(cXTK_EVENT_DATE_SELECT, f)
	return c
}
func (c CalendarEl) OnKeydown(f func(KeyEvent) Msg) CalendarEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c CalendarEl) OnKeyup(f func(KeyEvent) Msg) CalendarEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type ColorpickerEl struct{ el El }

func (c ColorpickerEl) asEl() El { return c.el }

func Colorpicker() ColorpickerEl {
	c := ColorpickerEl{el: newEl(cXTK_CTRL_COLORPICKER)}
	return c
}
func (c ColorpickerEl) Key(key any) ColorpickerEl {
	c.el.key(hashAny(key))
	return c
}
func (c ColorpickerEl) Focus(token any) ColorpickerEl {
	c.el.focus(hashAny(token))
	return c
}
func (c ColorpickerEl) Child(kids ...Child) ColorpickerEl {
	c.el.attach(kids...)
	return c
}
func (c ColorpickerEl) Children(kids ...Child) ColorpickerEl {
	c.el.attach(kids...)
	return c
}
func (c ColorpickerEl) Extend(kids []Child) ColorpickerEl {
	c.el.attach(kids...)
	return c
}
func (c ColorpickerEl) ContextMenu(items ...Child) ColorpickerEl {
	c.el.ContextMenu(items...)
	return c
}
func (c ColorpickerEl) W(v float32) ColorpickerEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c ColorpickerEl) H(v float32) ColorpickerEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c ColorpickerEl) Grow(v float32) ColorpickerEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c ColorpickerEl) Alignself(v FlexAlign) ColorpickerEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c ColorpickerEl) Ml(v float32) ColorpickerEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c ColorpickerEl) Mt(v float32) ColorpickerEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c ColorpickerEl) Mr(v float32) ColorpickerEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ColorpickerEl) Mb(v float32) ColorpickerEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ColorpickerEl) Tip(v string) ColorpickerEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c ColorpickerEl) Lang(v string) ColorpickerEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c ColorpickerEl) Enabled(v bool) ColorpickerEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c ColorpickerEl) Color(v uint32) ColorpickerEl {
	c.el.setColor(cXTK_PROP_COLOR, v)
	return c
}
func (c ColorpickerEl) Alpha(v bool) ColorpickerEl {
	c.el.setBool(cXTK_PROP_ALPHA_ENABLED, v)
	return c
}
func (c ColorpickerEl) Morebutton(v bool) ColorpickerEl {
	c.el.setBool(cXTK_PROP_MORE_BUTTON_VISIBLE, v)
	return c
}
func (c ColorpickerEl) Spectrum(v Spectrum) ColorpickerEl {
	c.el.setEnum(cXTK_PROP_SPECTRUM, uint32(v))
	return c
}
func (c ColorpickerEl) Tabstop(v bool) ColorpickerEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c ColorpickerEl) Tabindex(v int) ColorpickerEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c ColorpickerEl) Tabnav(v TabNav) ColorpickerEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c ColorpickerEl) M(v float32) ColorpickerEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ColorpickerEl) Mx(v float32) ColorpickerEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ColorpickerEl) My(v float32) ColorpickerEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ColorpickerEl) Margin(l, t, r, b float32) ColorpickerEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c ColorpickerEl) A11y(a A11y) ColorpickerEl {
	c.el.a11y(a)
	return c
}
func (c ColorpickerEl) OnValue(f func(int) Msg) ColorpickerEl {
	c.el.onI32(cXTK_EVENT_VALUE_CHANGED, f)
	return c
}
func (c ColorpickerEl) OnKeydown(f func(KeyEvent) Msg) ColorpickerEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c ColorpickerEl) OnKeyup(f func(KeyEvent) Msg) ColorpickerEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type ColheaderEl struct{ el El }

func (c ColheaderEl) asEl() El { return c.el }

func Colheader() ColheaderEl {
	c := ColheaderEl{el: newEl(cXTK_CTRL_COLHEADER)}
	return c
}
func (c ColheaderEl) Key(key any) ColheaderEl {
	c.el.key(hashAny(key))
	return c
}
func (c ColheaderEl) Focus(token any) ColheaderEl {
	c.el.focus(hashAny(token))
	return c
}
func (c ColheaderEl) Child(kids ...Child) ColheaderEl {
	c.el.attach(kids...)
	return c
}
func (c ColheaderEl) Children(kids ...Child) ColheaderEl {
	c.el.attach(kids...)
	return c
}
func (c ColheaderEl) Extend(kids []Child) ColheaderEl {
	c.el.attach(kids...)
	return c
}
func (c ColheaderEl) ContextMenu(items ...Child) ColheaderEl {
	c.el.ContextMenu(items...)
	return c
}
func (c ColheaderEl) W(v float32) ColheaderEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c ColheaderEl) H(v float32) ColheaderEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c ColheaderEl) Grow(v float32) ColheaderEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c ColheaderEl) Shrink(v float32) ColheaderEl {
	c.el.setF32(cXTK_PROP_SHRINK, v)
	return c
}
func (c ColheaderEl) Alignself(v FlexAlign) ColheaderEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c ColheaderEl) Ml(v float32) ColheaderEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c ColheaderEl) Mt(v float32) ColheaderEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c ColheaderEl) Mr(v float32) ColheaderEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ColheaderEl) Mb(v float32) ColheaderEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ColheaderEl) Tip(v string) ColheaderEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c ColheaderEl) Lang(v string) ColheaderEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c ColheaderEl) X(v float32) ColheaderEl {
	c.el.setF32(cXTK_PROP_SCROLL_X, v)
	return c
}
func (c ColheaderEl) Tabstop(v bool) ColheaderEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c ColheaderEl) Tabindex(v int) ColheaderEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c ColheaderEl) Tabnav(v TabNav) ColheaderEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c ColheaderEl) M(v float32) ColheaderEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ColheaderEl) Mx(v float32) ColheaderEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c ColheaderEl) My(v float32) ColheaderEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c ColheaderEl) Margin(l, t, r, b float32) ColheaderEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c ColheaderEl) A11y(a A11y) ColheaderEl {
	c.el.a11y(a)
	return c
}
func (c ColheaderEl) OnScroll(f func(ScrollPos) Msg) ColheaderEl {
	c.el.onScroll(cXTK_EVENT_SCROLL, f)
	return c
}
func (c ColheaderEl) OnKeydown(f func(KeyEvent) Msg) ColheaderEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c ColheaderEl) OnKeyup(f func(KeyEvent) Msg) ColheaderEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type ColitemEl struct{ el El }

func (c ColitemEl) asEl() El { return c.el }

func Colitem(text string) ColitemEl {
	c := ColitemEl{el: newEl(cXTK_CTRL_COLITEM)}
	c.el.setStr(cXTK_PROP_TEXT, text)
	return c
}
func (c ColitemEl) Key(key any) ColitemEl {
	c.el.key(hashAny(key))
	return c
}
func (c ColitemEl) Focus(token any) ColitemEl {
	c.el.focus(hashAny(token))
	return c
}
func (c ColitemEl) Child(kids ...Child) ColitemEl {
	c.el.attach(kids...)
	return c
}
func (c ColitemEl) Children(kids ...Child) ColitemEl {
	c.el.attach(kids...)
	return c
}
func (c ColitemEl) Extend(kids []Child) ColitemEl {
	c.el.attach(kids...)
	return c
}
func (c ColitemEl) ContextMenu(items ...Child) ColitemEl {
	c.el.ContextMenu(items...)
	return c
}
func (c ColitemEl) W(v float32) ColitemEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c ColitemEl) Minw(v float32) ColitemEl {
	c.el.setF32(cXTK_PROP_MIN_WIDTH, v)
	return c
}
func (c ColitemEl) Maxw(v float32) ColitemEl {
	c.el.setF32(cXTK_PROP_MAX_WIDTH, v)
	return c
}
func (c ColitemEl) Tip(v string) ColitemEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c ColitemEl) Lang(v string) ColitemEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c ColitemEl) Textalign(v TextAlign) ColitemEl {
	c.el.setEnum(cXTK_PROP_TEXT_ALIGN, uint32(v))
	return c
}
func (c ColitemEl) Pl(v float32) ColitemEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, v)
	return c
}
func (c ColitemEl) Pt(v float32) ColitemEl {
	c.el.setF32(cXTK_PROP_PADDING_TOP, v)
	return c
}
func (c ColitemEl) Pr(v float32) ColitemEl {
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, v)
	return c
}
func (c ColitemEl) Pb(v float32) ColitemEl {
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, v)
	return c
}
func (c ColitemEl) Enabled(v bool) ColitemEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c ColitemEl) Resizable(v bool) ColitemEl {
	c.el.setBool(cXTK_PROP_RESIZABLE, v)
	return c
}
func (c ColitemEl) Sort(v SortDirection) ColitemEl {
	c.el.setEnum(cXTK_PROP_SORT_DIRECTION, uint32(v))
	return c
}
func (c ColitemEl) Tabstop(v bool) ColitemEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c ColitemEl) Tabindex(v int) ColitemEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c ColitemEl) Tabnav(v TabNav) ColitemEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c ColitemEl) P(v float32) ColitemEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, v)
	c.el.setF32(cXTK_PROP_PADDING_TOP, v)
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, v)
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, v)
	return c
}
func (c ColitemEl) Px(v float32) ColitemEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, v)
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, v)
	return c
}
func (c ColitemEl) Py(v float32) ColitemEl {
	c.el.setF32(cXTK_PROP_PADDING_TOP, v)
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, v)
	return c
}
func (c ColitemEl) Padding(l, t, r, b float32) ColitemEl {
	c.el.setF32(cXTK_PROP_PADDING_LEFT, l)
	c.el.setF32(cXTK_PROP_PADDING_TOP, t)
	c.el.setF32(cXTK_PROP_PADDING_RIGHT, r)
	c.el.setF32(cXTK_PROP_PADDING_BOTTOM, b)
	return c
}
func (c ColitemEl) A11y(a A11y) ColitemEl {
	c.el.a11y(a)
	return c
}
func (c ColitemEl) OnInvoke(msg Msg) ColitemEl {
	c.el.onValue(cXTK_EVENT_INVOKE, msg)
	return c
}
func (c ColitemEl) OnResize(f func(float32) Msg) ColitemEl {
	c.el.onF32(cXTK_EVENT_RESIZE, f)
	return c
}
func (c ColitemEl) OnFit(msg Msg) ColitemEl {
	c.el.onValue(cXTK_EVENT_FIT, msg)
	return c
}
func (c ColitemEl) OnReorder(f func(int) Msg) ColitemEl {
	c.el.onI32(cXTK_EVENT_REORDER, f)
	return c
}
func (c ColitemEl) OnKeydown(f func(KeyEvent) Msg) ColitemEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c ColitemEl) OnKeyup(f func(KeyEvent) Msg) ColitemEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type CommandbarEl struct{ el El }

func (c CommandbarEl) asEl() El { return c.el }

func Commandbar() CommandbarEl {
	c := CommandbarEl{el: newEl(cXTK_CTRL_COMMANDBAR)}
	return c
}
func (c CommandbarEl) Key(key any) CommandbarEl {
	c.el.key(hashAny(key))
	return c
}
func (c CommandbarEl) Focus(token any) CommandbarEl {
	c.el.focus(hashAny(token))
	return c
}
func (c CommandbarEl) Child(kids ...Child) CommandbarEl {
	c.el.attach(kids...)
	return c
}
func (c CommandbarEl) Children(kids ...Child) CommandbarEl {
	c.el.attach(kids...)
	return c
}
func (c CommandbarEl) Extend(kids []Child) CommandbarEl {
	c.el.attach(kids...)
	return c
}
func (c CommandbarEl) ContextMenu(items ...Child) CommandbarEl {
	c.el.ContextMenu(items...)
	return c
}
func (c CommandbarEl) W(v float32) CommandbarEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c CommandbarEl) H(v float32) CommandbarEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c CommandbarEl) Grow(v float32) CommandbarEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c CommandbarEl) Alignself(v FlexAlign) CommandbarEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c CommandbarEl) Ml(v float32) CommandbarEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c CommandbarEl) Mt(v float32) CommandbarEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c CommandbarEl) Mr(v float32) CommandbarEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c CommandbarEl) Mb(v float32) CommandbarEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c CommandbarEl) Tip(v string) CommandbarEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c CommandbarEl) Lang(v string) CommandbarEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c CommandbarEl) Enabled(v bool) CommandbarEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c CommandbarEl) Open(v bool) CommandbarEl {
	c.el.setBool(cXTK_PROP_OPEN, v)
	return c
}
func (c CommandbarEl) Sticky(v bool) CommandbarEl {
	c.el.setBool(cXTK_PROP_IS_STICKY, v)
	return c
}
func (c CommandbarEl) Mode(v AppBarMode) CommandbarEl {
	c.el.setEnum(cXTK_PROP_CLOSED_DISPLAY_MODE, uint32(v))
	return c
}
func (c CommandbarEl) Labels(v LabelPosition) CommandbarEl {
	c.el.setEnum(cXTK_PROP_DEFAULT_LABEL_POSITION, uint32(v))
	return c
}
func (c CommandbarEl) More(v OverflowButton) CommandbarEl {
	c.el.setEnum(cXTK_PROP_OVERFLOW_BUTTON_VISIBILITY, uint32(v))
	return c
}
func (c CommandbarEl) Dynamic(v bool) CommandbarEl {
	c.el.setBool(cXTK_PROP_DYNAMIC_OVERFLOW, v)
	return c
}
func (c CommandbarEl) Flat(v bool) CommandbarEl {
	c.el.setBool(cXTK_PROP_FLAT, v)
	return c
}
func (c CommandbarEl) Tabstop(v bool) CommandbarEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c CommandbarEl) Tabindex(v int) CommandbarEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c CommandbarEl) Tabnav(v TabNav) CommandbarEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c CommandbarEl) M(v float32) CommandbarEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c CommandbarEl) Mx(v float32) CommandbarEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c CommandbarEl) My(v float32) CommandbarEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c CommandbarEl) Margin(l, t, r, b float32) CommandbarEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c CommandbarEl) A11y(a A11y) CommandbarEl {
	c.el.a11y(a)
	return c
}
func (c CommandbarEl) OnOpen(f func(bool) Msg) CommandbarEl {
	c.el.onBool(cXTK_EVENT_OPEN, f)
	return c
}
func (c CommandbarEl) OnKeydown(f func(KeyEvent) Msg) CommandbarEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c CommandbarEl) OnKeyup(f func(KeyEvent) Msg) CommandbarEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type AppbarbuttonEl struct{ el El }

func (c AppbarbuttonEl) asEl() El { return c.el }

func Appbarbutton(text string) AppbarbuttonEl {
	c := AppbarbuttonEl{el: newEl(cXTK_CTRL_APPBARBUTTON)}
	c.el.setStr(cXTK_PROP_TEXT, text)
	return c
}
func (c AppbarbuttonEl) Key(key any) AppbarbuttonEl {
	c.el.key(hashAny(key))
	return c
}
func (c AppbarbuttonEl) Focus(token any) AppbarbuttonEl {
	c.el.focus(hashAny(token))
	return c
}
func (c AppbarbuttonEl) Child(kids ...Child) AppbarbuttonEl {
	c.el.attach(kids...)
	return c
}
func (c AppbarbuttonEl) Children(kids ...Child) AppbarbuttonEl {
	c.el.attach(kids...)
	return c
}
func (c AppbarbuttonEl) Extend(kids []Child) AppbarbuttonEl {
	c.el.attach(kids...)
	return c
}
func (c AppbarbuttonEl) ContextMenu(items ...Child) AppbarbuttonEl {
	c.el.ContextMenu(items...)
	return c
}
func (c AppbarbuttonEl) W(v float32) AppbarbuttonEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c AppbarbuttonEl) H(v float32) AppbarbuttonEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c AppbarbuttonEl) Grow(v float32) AppbarbuttonEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c AppbarbuttonEl) Alignself(v FlexAlign) AppbarbuttonEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c AppbarbuttonEl) Ml(v float32) AppbarbuttonEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c AppbarbuttonEl) Mt(v float32) AppbarbuttonEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c AppbarbuttonEl) Mr(v float32) AppbarbuttonEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c AppbarbuttonEl) Mb(v float32) AppbarbuttonEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c AppbarbuttonEl) Tip(v string) AppbarbuttonEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c AppbarbuttonEl) Lang(v string) AppbarbuttonEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c AppbarbuttonEl) Icon(v string) AppbarbuttonEl {
	c.el.setStr(cXTK_PROP_ICON, v)
	return c
}
func (c AppbarbuttonEl) Enabled(v bool) AppbarbuttonEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c AppbarbuttonEl) Labelpos(v ElementLabel) AppbarbuttonEl {
	c.el.setEnum(cXTK_PROP_LABEL_POSITION, uint32(v))
	return c
}
func (c AppbarbuttonEl) Accel(v string) AppbarbuttonEl {
	c.el.setStr(cXTK_PROP_ACCELERATOR_TEXT, v)
	return c
}
func (c AppbarbuttonEl) Secondary(v bool) AppbarbuttonEl {
	c.el.setBool(cXTK_PROP_SECONDARY, v)
	return c
}
func (c AppbarbuttonEl) Order(v int) AppbarbuttonEl {
	c.el.setI32(cXTK_PROP_DYNAMIC_OVERFLOW_ORDER, int32(v))
	return c
}
func (c AppbarbuttonEl) Tabstop(v bool) AppbarbuttonEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c AppbarbuttonEl) Tabindex(v int) AppbarbuttonEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c AppbarbuttonEl) Tabnav(v TabNav) AppbarbuttonEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c AppbarbuttonEl) M(v float32) AppbarbuttonEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c AppbarbuttonEl) Mx(v float32) AppbarbuttonEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c AppbarbuttonEl) My(v float32) AppbarbuttonEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c AppbarbuttonEl) Margin(l, t, r, b float32) AppbarbuttonEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c AppbarbuttonEl) A11y(a A11y) AppbarbuttonEl {
	c.el.a11y(a)
	return c
}
func (c AppbarbuttonEl) OnInvoke(msg Msg) AppbarbuttonEl {
	c.el.onValue(cXTK_EVENT_INVOKE, msg)
	return c
}
func (c AppbarbuttonEl) OnKeydown(f func(KeyEvent) Msg) AppbarbuttonEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c AppbarbuttonEl) OnKeyup(f func(KeyEvent) Msg) AppbarbuttonEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type AppbartoggleEl struct{ el El }

func (c AppbartoggleEl) asEl() El { return c.el }

func Appbartoggle(text string) AppbartoggleEl {
	c := AppbartoggleEl{el: newEl(cXTK_CTRL_APPBARTOGGLE)}
	c.el.setStr(cXTK_PROP_TEXT, text)
	return c
}
func (c AppbartoggleEl) Key(key any) AppbartoggleEl {
	c.el.key(hashAny(key))
	return c
}
func (c AppbartoggleEl) Focus(token any) AppbartoggleEl {
	c.el.focus(hashAny(token))
	return c
}
func (c AppbartoggleEl) Child(kids ...Child) AppbartoggleEl {
	c.el.attach(kids...)
	return c
}
func (c AppbartoggleEl) Children(kids ...Child) AppbartoggleEl {
	c.el.attach(kids...)
	return c
}
func (c AppbartoggleEl) Extend(kids []Child) AppbartoggleEl {
	c.el.attach(kids...)
	return c
}
func (c AppbartoggleEl) ContextMenu(items ...Child) AppbartoggleEl {
	c.el.ContextMenu(items...)
	return c
}
func (c AppbartoggleEl) W(v float32) AppbartoggleEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c AppbartoggleEl) H(v float32) AppbartoggleEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c AppbartoggleEl) Grow(v float32) AppbartoggleEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c AppbartoggleEl) Alignself(v FlexAlign) AppbartoggleEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c AppbartoggleEl) Ml(v float32) AppbartoggleEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c AppbartoggleEl) Mt(v float32) AppbartoggleEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c AppbartoggleEl) Mr(v float32) AppbartoggleEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c AppbartoggleEl) Mb(v float32) AppbartoggleEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c AppbartoggleEl) Tip(v string) AppbartoggleEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c AppbartoggleEl) Lang(v string) AppbartoggleEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c AppbartoggleEl) Icon(v string) AppbartoggleEl {
	c.el.setStr(cXTK_PROP_ICON, v)
	return c
}
func (c AppbartoggleEl) Enabled(v bool) AppbartoggleEl {
	c.el.setBool(cXTK_PROP_ENABLED, v)
	return c
}
func (c AppbartoggleEl) Labelpos(v ElementLabel) AppbartoggleEl {
	c.el.setEnum(cXTK_PROP_LABEL_POSITION, uint32(v))
	return c
}
func (c AppbartoggleEl) Accel(v string) AppbartoggleEl {
	c.el.setStr(cXTK_PROP_ACCELERATOR_TEXT, v)
	return c
}
func (c AppbartoggleEl) Checked(v bool) AppbartoggleEl {
	c.el.setBool(cXTK_PROP_CHECKED, v)
	return c
}
func (c AppbartoggleEl) Secondary(v bool) AppbartoggleEl {
	c.el.setBool(cXTK_PROP_SECONDARY, v)
	return c
}
func (c AppbartoggleEl) Order(v int) AppbartoggleEl {
	c.el.setI32(cXTK_PROP_DYNAMIC_OVERFLOW_ORDER, int32(v))
	return c
}
func (c AppbartoggleEl) Tabstop(v bool) AppbartoggleEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c AppbartoggleEl) Tabindex(v int) AppbartoggleEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c AppbartoggleEl) Tabnav(v TabNav) AppbartoggleEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c AppbartoggleEl) M(v float32) AppbartoggleEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c AppbartoggleEl) Mx(v float32) AppbartoggleEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c AppbartoggleEl) My(v float32) AppbartoggleEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c AppbartoggleEl) Margin(l, t, r, b float32) AppbartoggleEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c AppbartoggleEl) A11y(a A11y) AppbartoggleEl {
	c.el.a11y(a)
	return c
}
func (c AppbartoggleEl) OnChange(f func(bool) Msg) AppbartoggleEl {
	c.el.onBool(cXTK_EVENT_CHANGE_BOOL, f)
	return c
}
func (c AppbartoggleEl) OnKeydown(f func(KeyEvent) Msg) AppbartoggleEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c AppbartoggleEl) OnKeyup(f func(KeyEvent) Msg) AppbartoggleEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type AppbarsepEl struct{ el El }

func (c AppbarsepEl) asEl() El { return c.el }

func Appbarsep() AppbarsepEl {
	c := AppbarsepEl{el: newEl(cXTK_CTRL_APPBARSEP)}
	return c
}
func (c AppbarsepEl) Key(key any) AppbarsepEl {
	c.el.key(hashAny(key))
	return c
}
func (c AppbarsepEl) Focus(token any) AppbarsepEl {
	c.el.focus(hashAny(token))
	return c
}
func (c AppbarsepEl) Child(kids ...Child) AppbarsepEl {
	c.el.attach(kids...)
	return c
}
func (c AppbarsepEl) Children(kids ...Child) AppbarsepEl {
	c.el.attach(kids...)
	return c
}
func (c AppbarsepEl) Extend(kids []Child) AppbarsepEl {
	c.el.attach(kids...)
	return c
}
func (c AppbarsepEl) ContextMenu(items ...Child) AppbarsepEl {
	c.el.ContextMenu(items...)
	return c
}
func (c AppbarsepEl) W(v float32) AppbarsepEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c AppbarsepEl) H(v float32) AppbarsepEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c AppbarsepEl) Grow(v float32) AppbarsepEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c AppbarsepEl) Alignself(v FlexAlign) AppbarsepEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c AppbarsepEl) Ml(v float32) AppbarsepEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c AppbarsepEl) Mt(v float32) AppbarsepEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c AppbarsepEl) Mr(v float32) AppbarsepEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c AppbarsepEl) Mb(v float32) AppbarsepEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c AppbarsepEl) Tip(v string) AppbarsepEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c AppbarsepEl) Lang(v string) AppbarsepEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c AppbarsepEl) Secondary(v bool) AppbarsepEl {
	c.el.setBool(cXTK_PROP_SECONDARY, v)
	return c
}
func (c AppbarsepEl) Order(v int) AppbarsepEl {
	c.el.setI32(cXTK_PROP_DYNAMIC_OVERFLOW_ORDER, int32(v))
	return c
}
func (c AppbarsepEl) Tabstop(v bool) AppbarsepEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c AppbarsepEl) Tabindex(v int) AppbarsepEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c AppbarsepEl) Tabnav(v TabNav) AppbarsepEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c AppbarsepEl) M(v float32) AppbarsepEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c AppbarsepEl) Mx(v float32) AppbarsepEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c AppbarsepEl) My(v float32) AppbarsepEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c AppbarsepEl) Margin(l, t, r, b float32) AppbarsepEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c AppbarsepEl) A11y(a A11y) AppbarsepEl {
	c.el.a11y(a)
	return c
}
func (c AppbarsepEl) OnKeydown(f func(KeyEvent) Msg) AppbarsepEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c AppbarsepEl) OnKeyup(f func(KeyEvent) Msg) AppbarsepEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type GroupheaderEl struct{ el El }

func (c GroupheaderEl) asEl() El { return c.el }

func Groupheader() GroupheaderEl {
	c := GroupheaderEl{el: newEl(cXTK_CTRL_GROUPHEADER)}
	return c
}
func (c GroupheaderEl) Key(key any) GroupheaderEl {
	c.el.key(hashAny(key))
	return c
}
func (c GroupheaderEl) Focus(token any) GroupheaderEl {
	c.el.focus(hashAny(token))
	return c
}
func (c GroupheaderEl) Child(kids ...Child) GroupheaderEl {
	c.el.attach(kids...)
	return c
}
func (c GroupheaderEl) Children(kids ...Child) GroupheaderEl {
	c.el.attach(kids...)
	return c
}
func (c GroupheaderEl) Extend(kids []Child) GroupheaderEl {
	c.el.attach(kids...)
	return c
}
func (c GroupheaderEl) ContextMenu(items ...Child) GroupheaderEl {
	c.el.ContextMenu(items...)
	return c
}
func (c GroupheaderEl) W(v float32) GroupheaderEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c GroupheaderEl) H(v float32) GroupheaderEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c GroupheaderEl) Grow(v float32) GroupheaderEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c GroupheaderEl) Shrink(v float32) GroupheaderEl {
	c.el.setF32(cXTK_PROP_SHRINK, v)
	return c
}
func (c GroupheaderEl) Alignself(v FlexAlign) GroupheaderEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c GroupheaderEl) Ml(v float32) GroupheaderEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c GroupheaderEl) Mt(v float32) GroupheaderEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c GroupheaderEl) Mr(v float32) GroupheaderEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c GroupheaderEl) Mb(v float32) GroupheaderEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c GroupheaderEl) Tip(v string) GroupheaderEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c GroupheaderEl) Lang(v string) GroupheaderEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c GroupheaderEl) Tabstop(v bool) GroupheaderEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c GroupheaderEl) Tabindex(v int) GroupheaderEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c GroupheaderEl) Tabnav(v TabNav) GroupheaderEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c GroupheaderEl) M(v float32) GroupheaderEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c GroupheaderEl) Mx(v float32) GroupheaderEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c GroupheaderEl) My(v float32) GroupheaderEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c GroupheaderEl) Margin(l, t, r, b float32) GroupheaderEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c GroupheaderEl) A11y(a A11y) GroupheaderEl {
	c.el.a11y(a)
	return c
}
func (c GroupheaderEl) OnKeydown(f func(KeyEvent) Msg) GroupheaderEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c GroupheaderEl) OnKeyup(f func(KeyEvent) Msg) GroupheaderEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type NavslotEl struct{ el El }

func (c NavslotEl) asEl() El { return c.el }

func Navslot() NavslotEl {
	c := NavslotEl{el: newEl(cXTK_CTRL_NAVSLOT)}
	return c
}
func (c NavslotEl) Key(key any) NavslotEl {
	c.el.key(hashAny(key))
	return c
}
func (c NavslotEl) Focus(token any) NavslotEl {
	c.el.focus(hashAny(token))
	return c
}
func (c NavslotEl) Child(kids ...Child) NavslotEl {
	c.el.attach(kids...)
	return c
}
func (c NavslotEl) Children(kids ...Child) NavslotEl {
	c.el.attach(kids...)
	return c
}
func (c NavslotEl) Extend(kids []Child) NavslotEl {
	c.el.attach(kids...)
	return c
}
func (c NavslotEl) ContextMenu(items ...Child) NavslotEl {
	c.el.ContextMenu(items...)
	return c
}
func (c NavslotEl) W(v float32) NavslotEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c NavslotEl) H(v float32) NavslotEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c NavslotEl) Grow(v float32) NavslotEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c NavslotEl) Shrink(v float32) NavslotEl {
	c.el.setF32(cXTK_PROP_SHRINK, v)
	return c
}
func (c NavslotEl) Alignself(v FlexAlign) NavslotEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c NavslotEl) Slot(v NavSlot) NavslotEl {
	c.el.setEnum(cXTK_PROP_NAV_SLOT, uint32(v))
	return c
}
func (c NavslotEl) Tabstop(v bool) NavslotEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c NavslotEl) Tabindex(v int) NavslotEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c NavslotEl) Tabnav(v TabNav) NavslotEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c NavslotEl) Titleslot(v TitleBarSlot) NavslotEl {
	c.el.setEnum(cXTK_PROP_NAV_SLOT, uint32(v))
	return c
}
func (c NavslotEl) OnKeydown(f func(KeyEvent) Msg) NavslotEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c NavslotEl) OnKeyup(f func(KeyEvent) Msg) NavslotEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type FrameEl struct{ el El }

func (c FrameEl) asEl() El { return c.el }

func Frame() FrameEl {
	c := FrameEl{el: newEl(cXTK_CTRL_FRAME)}
	return c
}
func (c FrameEl) Key(key any) FrameEl {
	c.el.key(hashAny(key))
	return c
}
func (c FrameEl) Focus(token any) FrameEl {
	c.el.focus(hashAny(token))
	return c
}
func (c FrameEl) Child(kids ...Child) FrameEl {
	c.el.attach(kids...)
	return c
}
func (c FrameEl) Children(kids ...Child) FrameEl {
	c.el.attach(kids...)
	return c
}
func (c FrameEl) Extend(kids []Child) FrameEl {
	c.el.attach(kids...)
	return c
}
func (c FrameEl) ContextMenu(items ...Child) FrameEl {
	c.el.ContextMenu(items...)
	return c
}
func (c FrameEl) W(v float32) FrameEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c FrameEl) H(v float32) FrameEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c FrameEl) Grow(v float32) FrameEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c FrameEl) Shrink(v float32) FrameEl {
	c.el.setF32(cXTK_PROP_SHRINK, v)
	return c
}
func (c FrameEl) Alignself(v FlexAlign) FrameEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c FrameEl) Transition(v NavTransitionKind) FrameEl {
	c.el.setEnum(cXTK_PROP_FRAME_TRANSITION, uint32(v))
	return c
}
func (c FrameEl) IsBack(v bool) FrameEl {
	c.el.setBool(cXTK_PROP_FRAME_BACK, v)
	return c
}
func (c FrameEl) PageKey(v int) FrameEl {
	c.el.setI32(cXTK_PROP_FRAME_PAGE_KEY, int32(v))
	return c
}
func (c FrameEl) Tabstop(v bool) FrameEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c FrameEl) Tabindex(v int) FrameEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c FrameEl) Tabnav(v TabNav) FrameEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c FrameEl) OnKeydown(f func(KeyEvent) Msg) FrameEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c FrameEl) OnKeyup(f func(KeyEvent) Msg) FrameEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type FonticonEl struct{ el El }

func (c FonticonEl) asEl() El { return c.el }

func Fonticon(text string) FonticonEl {
	c := FonticonEl{el: newEl(cXTK_CTRL_FONTICON)}
	c.el.setStr(cXTK_PROP_ICON, text)
	return c
}
func (c FonticonEl) Key(key any) FonticonEl {
	c.el.key(hashAny(key))
	return c
}
func (c FonticonEl) Focus(token any) FonticonEl {
	c.el.focus(hashAny(token))
	return c
}
func (c FonticonEl) Child(kids ...Child) FonticonEl {
	c.el.attach(kids...)
	return c
}
func (c FonticonEl) Children(kids ...Child) FonticonEl {
	c.el.attach(kids...)
	return c
}
func (c FonticonEl) Extend(kids []Child) FonticonEl {
	c.el.attach(kids...)
	return c
}
func (c FonticonEl) ContextMenu(items ...Child) FonticonEl {
	c.el.ContextMenu(items...)
	return c
}
func (c FonticonEl) W(v float32) FonticonEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c FonticonEl) H(v float32) FonticonEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c FonticonEl) Grow(v float32) FonticonEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c FonticonEl) Alignself(v FlexAlign) FonticonEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c FonticonEl) Ml(v float32) FonticonEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c FonticonEl) Mt(v float32) FonticonEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c FonticonEl) Mr(v float32) FonticonEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c FonticonEl) Mb(v float32) FonticonEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c FonticonEl) Tip(v string) FonticonEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c FonticonEl) Lang(v string) FonticonEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c FonticonEl) Fontfamily(v string) FonticonEl {
	c.el.setStr(cXTK_PROP_FONT_FAMILY, v)
	return c
}
func (c FonticonEl) Fontsize(v float32) FonticonEl {
	c.el.setF32(cXTK_PROP_FONT_SIZE, v)
	return c
}
func (c FonticonEl) Fontweight(v FontWeight) FonticonEl {
	c.el.setEnum(cXTK_PROP_FONT_WEIGHT, uint32(v))
	return c
}
func (c FonticonEl) Fg(v uint32) FonticonEl {
	c.el.setColor(cXTK_PROP_FOREGROUND, v)
	return c
}
func (c FonticonEl) Mirrorrtl(v bool) FonticonEl {
	c.el.setBool(cXTK_PROP_MIRROR_RTL, v)
	return c
}
func (c FonticonEl) Tabstop(v bool) FonticonEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c FonticonEl) Tabindex(v int) FonticonEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c FonticonEl) Tabnav(v TabNav) FonticonEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c FonticonEl) M(v float32) FonticonEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c FonticonEl) Mx(v float32) FonticonEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c FonticonEl) My(v float32) FonticonEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c FonticonEl) Margin(l, t, r, b float32) FonticonEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c FonticonEl) A11y(a A11y) FonticonEl {
	c.el.a11y(a)
	return c
}
func (c FonticonEl) OnKeydown(f func(KeyEvent) Msg) FonticonEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c FonticonEl) OnKeyup(f func(KeyEvent) Msg) FonticonEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type RectangleEl struct{ el El }

func (c RectangleEl) asEl() El { return c.el }

func Rectangle() RectangleEl {
	c := RectangleEl{el: newEl(cXTK_CTRL_RECTANGLE)}
	c.el.setEnum(cXTK_PROP_SHAPE_STRETCH, cXTK_STRETCH_FILL)
	return c
}
func (c RectangleEl) Key(key any) RectangleEl {
	c.el.key(hashAny(key))
	return c
}
func (c RectangleEl) Focus(token any) RectangleEl {
	c.el.focus(hashAny(token))
	return c
}
func (c RectangleEl) Child(kids ...Child) RectangleEl {
	c.el.attach(kids...)
	return c
}
func (c RectangleEl) Children(kids ...Child) RectangleEl {
	c.el.attach(kids...)
	return c
}
func (c RectangleEl) Extend(kids []Child) RectangleEl {
	c.el.attach(kids...)
	return c
}
func (c RectangleEl) ContextMenu(items ...Child) RectangleEl {
	c.el.ContextMenu(items...)
	return c
}
func (c RectangleEl) W(v float32) RectangleEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c RectangleEl) H(v float32) RectangleEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c RectangleEl) Grow(v float32) RectangleEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c RectangleEl) Alignself(v FlexAlign) RectangleEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c RectangleEl) Ml(v float32) RectangleEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c RectangleEl) Mt(v float32) RectangleEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c RectangleEl) Mr(v float32) RectangleEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c RectangleEl) Mb(v float32) RectangleEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c RectangleEl) Tip(v string) RectangleEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c RectangleEl) Lang(v string) RectangleEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c RectangleEl) Fill(v uint32) RectangleEl {
	c.el.setColor(cXTK_PROP_SHAPE_FILL, v)
	return c
}
func (c RectangleEl) Stroke(v uint32) RectangleEl {
	c.el.setColor(cXTK_PROP_SHAPE_STROKE, v)
	return c
}
func (c RectangleEl) Strokewidth(v float32) RectangleEl {
	c.el.setF32(cXTK_PROP_STROKE_WIDTH, v)
	return c
}
func (c RectangleEl) Stretch(v Stretch) RectangleEl {
	c.el.setEnum(cXTK_PROP_SHAPE_STRETCH, uint32(v))
	return c
}
func (c RectangleEl) Startcap(v LineCap) RectangleEl {
	c.el.setEnum(cXTK_PROP_STROKE_START_CAP, uint32(v))
	return c
}
func (c RectangleEl) Endcap(v LineCap) RectangleEl {
	c.el.setEnum(cXTK_PROP_STROKE_END_CAP, uint32(v))
	return c
}
func (c RectangleEl) Dashcap(v LineCap) RectangleEl {
	c.el.setEnum(cXTK_PROP_STROKE_DASH_CAP, uint32(v))
	return c
}
func (c RectangleEl) Linejoin(v LineJoin) RectangleEl {
	c.el.setEnum(cXTK_PROP_STROKE_JOIN, uint32(v))
	return c
}
func (c RectangleEl) Miterlimit(v float32) RectangleEl {
	c.el.setF32(cXTK_PROP_STROKE_MITER_LIMIT, v)
	return c
}
func (c RectangleEl) Dashoffset(v float32) RectangleEl {
	c.el.setF32(cXTK_PROP_STROKE_DASH_OFFSET, v)
	return c
}
func (c RectangleEl) Rx(v float32) RectangleEl {
	c.el.setF32(cXTK_PROP_RADIUS_X, v)
	return c
}
func (c RectangleEl) Ry(v float32) RectangleEl {
	c.el.setF32(cXTK_PROP_RADIUS_Y, v)
	return c
}
func (c RectangleEl) Tabstop(v bool) RectangleEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c RectangleEl) Tabindex(v int) RectangleEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c RectangleEl) Tabnav(v TabNav) RectangleEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c RectangleEl) Fillgrad(v LinearGrad) RectangleEl {
	c.el.setGrad(cXTK_PROP_SHAPE_FILL_GRAD, v)
	return c
}
func (c RectangleEl) Strokegrad(v LinearGrad) RectangleEl {
	c.el.setGrad(cXTK_PROP_SHAPE_STROKE_GRAD, v)
	return c
}
func (c RectangleEl) Dasharray(v []float32) RectangleEl {
	c.el.setF32s(cXTK_PROP_STROKE_DASH_ARRAY, v)
	return c
}
func (c RectangleEl) M(v float32) RectangleEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c RectangleEl) Mx(v float32) RectangleEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c RectangleEl) My(v float32) RectangleEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c RectangleEl) Margin(l, t, r, b float32) RectangleEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c RectangleEl) A11y(a A11y) RectangleEl {
	c.el.a11y(a)
	return c
}
func (c RectangleEl) OnKeydown(f func(KeyEvent) Msg) RectangleEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c RectangleEl) OnKeyup(f func(KeyEvent) Msg) RectangleEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type EllipseEl struct{ el El }

func (c EllipseEl) asEl() El { return c.el }

func Ellipse() EllipseEl {
	c := EllipseEl{el: newEl(cXTK_CTRL_ELLIPSE)}
	c.el.setEnum(cXTK_PROP_SHAPE_STRETCH, cXTK_STRETCH_FILL)
	return c
}
func (c EllipseEl) Key(key any) EllipseEl {
	c.el.key(hashAny(key))
	return c
}
func (c EllipseEl) Focus(token any) EllipseEl {
	c.el.focus(hashAny(token))
	return c
}
func (c EllipseEl) Child(kids ...Child) EllipseEl {
	c.el.attach(kids...)
	return c
}
func (c EllipseEl) Children(kids ...Child) EllipseEl {
	c.el.attach(kids...)
	return c
}
func (c EllipseEl) Extend(kids []Child) EllipseEl {
	c.el.attach(kids...)
	return c
}
func (c EllipseEl) ContextMenu(items ...Child) EllipseEl {
	c.el.ContextMenu(items...)
	return c
}
func (c EllipseEl) W(v float32) EllipseEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c EllipseEl) H(v float32) EllipseEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c EllipseEl) Grow(v float32) EllipseEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c EllipseEl) Alignself(v FlexAlign) EllipseEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c EllipseEl) Ml(v float32) EllipseEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c EllipseEl) Mt(v float32) EllipseEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c EllipseEl) Mr(v float32) EllipseEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c EllipseEl) Mb(v float32) EllipseEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c EllipseEl) Tip(v string) EllipseEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c EllipseEl) Lang(v string) EllipseEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c EllipseEl) Fill(v uint32) EllipseEl {
	c.el.setColor(cXTK_PROP_SHAPE_FILL, v)
	return c
}
func (c EllipseEl) Stroke(v uint32) EllipseEl {
	c.el.setColor(cXTK_PROP_SHAPE_STROKE, v)
	return c
}
func (c EllipseEl) Strokewidth(v float32) EllipseEl {
	c.el.setF32(cXTK_PROP_STROKE_WIDTH, v)
	return c
}
func (c EllipseEl) Stretch(v Stretch) EllipseEl {
	c.el.setEnum(cXTK_PROP_SHAPE_STRETCH, uint32(v))
	return c
}
func (c EllipseEl) Startcap(v LineCap) EllipseEl {
	c.el.setEnum(cXTK_PROP_STROKE_START_CAP, uint32(v))
	return c
}
func (c EllipseEl) Endcap(v LineCap) EllipseEl {
	c.el.setEnum(cXTK_PROP_STROKE_END_CAP, uint32(v))
	return c
}
func (c EllipseEl) Dashcap(v LineCap) EllipseEl {
	c.el.setEnum(cXTK_PROP_STROKE_DASH_CAP, uint32(v))
	return c
}
func (c EllipseEl) Linejoin(v LineJoin) EllipseEl {
	c.el.setEnum(cXTK_PROP_STROKE_JOIN, uint32(v))
	return c
}
func (c EllipseEl) Miterlimit(v float32) EllipseEl {
	c.el.setF32(cXTK_PROP_STROKE_MITER_LIMIT, v)
	return c
}
func (c EllipseEl) Dashoffset(v float32) EllipseEl {
	c.el.setF32(cXTK_PROP_STROKE_DASH_OFFSET, v)
	return c
}
func (c EllipseEl) Tabstop(v bool) EllipseEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c EllipseEl) Tabindex(v int) EllipseEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c EllipseEl) Tabnav(v TabNav) EllipseEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c EllipseEl) Fillgrad(v LinearGrad) EllipseEl {
	c.el.setGrad(cXTK_PROP_SHAPE_FILL_GRAD, v)
	return c
}
func (c EllipseEl) Strokegrad(v LinearGrad) EllipseEl {
	c.el.setGrad(cXTK_PROP_SHAPE_STROKE_GRAD, v)
	return c
}
func (c EllipseEl) Dasharray(v []float32) EllipseEl {
	c.el.setF32s(cXTK_PROP_STROKE_DASH_ARRAY, v)
	return c
}
func (c EllipseEl) M(v float32) EllipseEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c EllipseEl) Mx(v float32) EllipseEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c EllipseEl) My(v float32) EllipseEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c EllipseEl) Margin(l, t, r, b float32) EllipseEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c EllipseEl) A11y(a A11y) EllipseEl {
	c.el.a11y(a)
	return c
}
func (c EllipseEl) OnKeydown(f func(KeyEvent) Msg) EllipseEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c EllipseEl) OnKeyup(f func(KeyEvent) Msg) EllipseEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type LineEl struct{ el El }

func (c LineEl) asEl() El { return c.el }

func Line() LineEl {
	c := LineEl{el: newEl(cXTK_CTRL_LINE)}
	return c
}
func (c LineEl) Key(key any) LineEl {
	c.el.key(hashAny(key))
	return c
}
func (c LineEl) Focus(token any) LineEl {
	c.el.focus(hashAny(token))
	return c
}
func (c LineEl) Child(kids ...Child) LineEl {
	c.el.attach(kids...)
	return c
}
func (c LineEl) Children(kids ...Child) LineEl {
	c.el.attach(kids...)
	return c
}
func (c LineEl) Extend(kids []Child) LineEl {
	c.el.attach(kids...)
	return c
}
func (c LineEl) ContextMenu(items ...Child) LineEl {
	c.el.ContextMenu(items...)
	return c
}
func (c LineEl) W(v float32) LineEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c LineEl) H(v float32) LineEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c LineEl) Grow(v float32) LineEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c LineEl) Alignself(v FlexAlign) LineEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c LineEl) Ml(v float32) LineEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c LineEl) Mt(v float32) LineEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c LineEl) Mr(v float32) LineEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c LineEl) Mb(v float32) LineEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c LineEl) Tip(v string) LineEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c LineEl) Lang(v string) LineEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c LineEl) Fill(v uint32) LineEl {
	c.el.setColor(cXTK_PROP_SHAPE_FILL, v)
	return c
}
func (c LineEl) Stroke(v uint32) LineEl {
	c.el.setColor(cXTK_PROP_SHAPE_STROKE, v)
	return c
}
func (c LineEl) Strokewidth(v float32) LineEl {
	c.el.setF32(cXTK_PROP_STROKE_WIDTH, v)
	return c
}
func (c LineEl) Stretch(v Stretch) LineEl {
	c.el.setEnum(cXTK_PROP_SHAPE_STRETCH, uint32(v))
	return c
}
func (c LineEl) Startcap(v LineCap) LineEl {
	c.el.setEnum(cXTK_PROP_STROKE_START_CAP, uint32(v))
	return c
}
func (c LineEl) Endcap(v LineCap) LineEl {
	c.el.setEnum(cXTK_PROP_STROKE_END_CAP, uint32(v))
	return c
}
func (c LineEl) Dashcap(v LineCap) LineEl {
	c.el.setEnum(cXTK_PROP_STROKE_DASH_CAP, uint32(v))
	return c
}
func (c LineEl) Linejoin(v LineJoin) LineEl {
	c.el.setEnum(cXTK_PROP_STROKE_JOIN, uint32(v))
	return c
}
func (c LineEl) Miterlimit(v float32) LineEl {
	c.el.setF32(cXTK_PROP_STROKE_MITER_LIMIT, v)
	return c
}
func (c LineEl) Dashoffset(v float32) LineEl {
	c.el.setF32(cXTK_PROP_STROKE_DASH_OFFSET, v)
	return c
}
func (c LineEl) X1(v float32) LineEl {
	c.el.setF32(cXTK_PROP_LINE_X1, v)
	return c
}
func (c LineEl) Y1(v float32) LineEl {
	c.el.setF32(cXTK_PROP_LINE_Y1, v)
	return c
}
func (c LineEl) X2(v float32) LineEl {
	c.el.setF32(cXTK_PROP_LINE_X2, v)
	return c
}
func (c LineEl) Y2(v float32) LineEl {
	c.el.setF32(cXTK_PROP_LINE_Y2, v)
	return c
}
func (c LineEl) Tabstop(v bool) LineEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c LineEl) Tabindex(v int) LineEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c LineEl) Tabnav(v TabNav) LineEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c LineEl) Fillgrad(v LinearGrad) LineEl {
	c.el.setGrad(cXTK_PROP_SHAPE_FILL_GRAD, v)
	return c
}
func (c LineEl) Strokegrad(v LinearGrad) LineEl {
	c.el.setGrad(cXTK_PROP_SHAPE_STROKE_GRAD, v)
	return c
}
func (c LineEl) Dasharray(v []float32) LineEl {
	c.el.setF32s(cXTK_PROP_STROKE_DASH_ARRAY, v)
	return c
}
func (c LineEl) M(v float32) LineEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c LineEl) Mx(v float32) LineEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c LineEl) My(v float32) LineEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c LineEl) Margin(l, t, r, b float32) LineEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c LineEl) A11y(a A11y) LineEl {
	c.el.a11y(a)
	return c
}
func (c LineEl) OnKeydown(f func(KeyEvent) Msg) LineEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c LineEl) OnKeyup(f func(KeyEvent) Msg) LineEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type PolylineEl struct{ el El }

func (c PolylineEl) asEl() El { return c.el }

func Polyline() PolylineEl {
	c := PolylineEl{el: newEl(cXTK_CTRL_POLYLINE)}
	return c
}
func (c PolylineEl) Key(key any) PolylineEl {
	c.el.key(hashAny(key))
	return c
}
func (c PolylineEl) Focus(token any) PolylineEl {
	c.el.focus(hashAny(token))
	return c
}
func (c PolylineEl) Child(kids ...Child) PolylineEl {
	c.el.attach(kids...)
	return c
}
func (c PolylineEl) Children(kids ...Child) PolylineEl {
	c.el.attach(kids...)
	return c
}
func (c PolylineEl) Extend(kids []Child) PolylineEl {
	c.el.attach(kids...)
	return c
}
func (c PolylineEl) ContextMenu(items ...Child) PolylineEl {
	c.el.ContextMenu(items...)
	return c
}
func (c PolylineEl) W(v float32) PolylineEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c PolylineEl) H(v float32) PolylineEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c PolylineEl) Grow(v float32) PolylineEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c PolylineEl) Alignself(v FlexAlign) PolylineEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c PolylineEl) Ml(v float32) PolylineEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c PolylineEl) Mt(v float32) PolylineEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c PolylineEl) Mr(v float32) PolylineEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c PolylineEl) Mb(v float32) PolylineEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c PolylineEl) Tip(v string) PolylineEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c PolylineEl) Lang(v string) PolylineEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c PolylineEl) Fill(v uint32) PolylineEl {
	c.el.setColor(cXTK_PROP_SHAPE_FILL, v)
	return c
}
func (c PolylineEl) Stroke(v uint32) PolylineEl {
	c.el.setColor(cXTK_PROP_SHAPE_STROKE, v)
	return c
}
func (c PolylineEl) Strokewidth(v float32) PolylineEl {
	c.el.setF32(cXTK_PROP_STROKE_WIDTH, v)
	return c
}
func (c PolylineEl) Stretch(v Stretch) PolylineEl {
	c.el.setEnum(cXTK_PROP_SHAPE_STRETCH, uint32(v))
	return c
}
func (c PolylineEl) Startcap(v LineCap) PolylineEl {
	c.el.setEnum(cXTK_PROP_STROKE_START_CAP, uint32(v))
	return c
}
func (c PolylineEl) Endcap(v LineCap) PolylineEl {
	c.el.setEnum(cXTK_PROP_STROKE_END_CAP, uint32(v))
	return c
}
func (c PolylineEl) Dashcap(v LineCap) PolylineEl {
	c.el.setEnum(cXTK_PROP_STROKE_DASH_CAP, uint32(v))
	return c
}
func (c PolylineEl) Linejoin(v LineJoin) PolylineEl {
	c.el.setEnum(cXTK_PROP_STROKE_JOIN, uint32(v))
	return c
}
func (c PolylineEl) Miterlimit(v float32) PolylineEl {
	c.el.setF32(cXTK_PROP_STROKE_MITER_LIMIT, v)
	return c
}
func (c PolylineEl) Dashoffset(v float32) PolylineEl {
	c.el.setF32(cXTK_PROP_STROKE_DASH_OFFSET, v)
	return c
}
func (c PolylineEl) Fillrule(v FillRule) PolylineEl {
	c.el.setEnum(cXTK_PROP_FILL_RULE, uint32(v))
	return c
}
func (c PolylineEl) Tabstop(v bool) PolylineEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c PolylineEl) Tabindex(v int) PolylineEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c PolylineEl) Tabnav(v TabNav) PolylineEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c PolylineEl) Fillgrad(v LinearGrad) PolylineEl {
	c.el.setGrad(cXTK_PROP_SHAPE_FILL_GRAD, v)
	return c
}
func (c PolylineEl) Strokegrad(v LinearGrad) PolylineEl {
	c.el.setGrad(cXTK_PROP_SHAPE_STROKE_GRAD, v)
	return c
}
func (c PolylineEl) Dasharray(v []float32) PolylineEl {
	c.el.setF32s(cXTK_PROP_STROKE_DASH_ARRAY, v)
	return c
}
func (c PolylineEl) Points(v []Point) PolylineEl {
	c.el.setPoints(cXTK_PROP_SHAPE_POINTS, v)
	return c
}
func (c PolylineEl) M(v float32) PolylineEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c PolylineEl) Mx(v float32) PolylineEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c PolylineEl) My(v float32) PolylineEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c PolylineEl) Margin(l, t, r, b float32) PolylineEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c PolylineEl) A11y(a A11y) PolylineEl {
	c.el.a11y(a)
	return c
}
func (c PolylineEl) OnKeydown(f func(KeyEvent) Msg) PolylineEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c PolylineEl) OnKeyup(f func(KeyEvent) Msg) PolylineEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type PolygonEl struct{ el El }

func (c PolygonEl) asEl() El { return c.el }

func Polygon() PolygonEl {
	c := PolygonEl{el: newEl(cXTK_CTRL_POLYGON)}
	return c
}
func (c PolygonEl) Key(key any) PolygonEl {
	c.el.key(hashAny(key))
	return c
}
func (c PolygonEl) Focus(token any) PolygonEl {
	c.el.focus(hashAny(token))
	return c
}
func (c PolygonEl) Child(kids ...Child) PolygonEl {
	c.el.attach(kids...)
	return c
}
func (c PolygonEl) Children(kids ...Child) PolygonEl {
	c.el.attach(kids...)
	return c
}
func (c PolygonEl) Extend(kids []Child) PolygonEl {
	c.el.attach(kids...)
	return c
}
func (c PolygonEl) ContextMenu(items ...Child) PolygonEl {
	c.el.ContextMenu(items...)
	return c
}
func (c PolygonEl) W(v float32) PolygonEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c PolygonEl) H(v float32) PolygonEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c PolygonEl) Grow(v float32) PolygonEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c PolygonEl) Alignself(v FlexAlign) PolygonEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c PolygonEl) Ml(v float32) PolygonEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c PolygonEl) Mt(v float32) PolygonEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c PolygonEl) Mr(v float32) PolygonEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c PolygonEl) Mb(v float32) PolygonEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c PolygonEl) Tip(v string) PolygonEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c PolygonEl) Lang(v string) PolygonEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c PolygonEl) Fill(v uint32) PolygonEl {
	c.el.setColor(cXTK_PROP_SHAPE_FILL, v)
	return c
}
func (c PolygonEl) Stroke(v uint32) PolygonEl {
	c.el.setColor(cXTK_PROP_SHAPE_STROKE, v)
	return c
}
func (c PolygonEl) Strokewidth(v float32) PolygonEl {
	c.el.setF32(cXTK_PROP_STROKE_WIDTH, v)
	return c
}
func (c PolygonEl) Stretch(v Stretch) PolygonEl {
	c.el.setEnum(cXTK_PROP_SHAPE_STRETCH, uint32(v))
	return c
}
func (c PolygonEl) Startcap(v LineCap) PolygonEl {
	c.el.setEnum(cXTK_PROP_STROKE_START_CAP, uint32(v))
	return c
}
func (c PolygonEl) Endcap(v LineCap) PolygonEl {
	c.el.setEnum(cXTK_PROP_STROKE_END_CAP, uint32(v))
	return c
}
func (c PolygonEl) Dashcap(v LineCap) PolygonEl {
	c.el.setEnum(cXTK_PROP_STROKE_DASH_CAP, uint32(v))
	return c
}
func (c PolygonEl) Linejoin(v LineJoin) PolygonEl {
	c.el.setEnum(cXTK_PROP_STROKE_JOIN, uint32(v))
	return c
}
func (c PolygonEl) Miterlimit(v float32) PolygonEl {
	c.el.setF32(cXTK_PROP_STROKE_MITER_LIMIT, v)
	return c
}
func (c PolygonEl) Dashoffset(v float32) PolygonEl {
	c.el.setF32(cXTK_PROP_STROKE_DASH_OFFSET, v)
	return c
}
func (c PolygonEl) Fillrule(v FillRule) PolygonEl {
	c.el.setEnum(cXTK_PROP_FILL_RULE, uint32(v))
	return c
}
func (c PolygonEl) Tabstop(v bool) PolygonEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c PolygonEl) Tabindex(v int) PolygonEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c PolygonEl) Tabnav(v TabNav) PolygonEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c PolygonEl) Fillgrad(v LinearGrad) PolygonEl {
	c.el.setGrad(cXTK_PROP_SHAPE_FILL_GRAD, v)
	return c
}
func (c PolygonEl) Strokegrad(v LinearGrad) PolygonEl {
	c.el.setGrad(cXTK_PROP_SHAPE_STROKE_GRAD, v)
	return c
}
func (c PolygonEl) Dasharray(v []float32) PolygonEl {
	c.el.setF32s(cXTK_PROP_STROKE_DASH_ARRAY, v)
	return c
}
func (c PolygonEl) Points(v []Point) PolygonEl {
	c.el.setPoints(cXTK_PROP_SHAPE_POINTS, v)
	return c
}
func (c PolygonEl) M(v float32) PolygonEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c PolygonEl) Mx(v float32) PolygonEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c PolygonEl) My(v float32) PolygonEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c PolygonEl) Margin(l, t, r, b float32) PolygonEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c PolygonEl) A11y(a A11y) PolygonEl {
	c.el.a11y(a)
	return c
}
func (c PolygonEl) OnKeydown(f func(KeyEvent) Msg) PolygonEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c PolygonEl) OnKeyup(f func(KeyEvent) Msg) PolygonEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

type PathEl struct{ el El }

func (c PathEl) asEl() El { return c.el }

func Path(text string) PathEl {
	c := PathEl{el: newEl(cXTK_CTRL_PATH)}
	c.el.setStr(cXTK_PROP_PATH_DATA, text)
	return c
}
func (c PathEl) Key(key any) PathEl {
	c.el.key(hashAny(key))
	return c
}
func (c PathEl) Focus(token any) PathEl {
	c.el.focus(hashAny(token))
	return c
}
func (c PathEl) Child(kids ...Child) PathEl {
	c.el.attach(kids...)
	return c
}
func (c PathEl) Children(kids ...Child) PathEl {
	c.el.attach(kids...)
	return c
}
func (c PathEl) Extend(kids []Child) PathEl {
	c.el.attach(kids...)
	return c
}
func (c PathEl) ContextMenu(items ...Child) PathEl {
	c.el.ContextMenu(items...)
	return c
}
func (c PathEl) W(v float32) PathEl {
	c.el.setF32(cXTK_PROP_WIDTH, v)
	return c
}
func (c PathEl) H(v float32) PathEl {
	c.el.setF32(cXTK_PROP_HEIGHT, v)
	return c
}
func (c PathEl) Grow(v float32) PathEl {
	c.el.setF32(cXTK_PROP_GROW, v)
	return c
}
func (c PathEl) Alignself(v FlexAlign) PathEl {
	c.el.setEnum(cXTK_PROP_ALIGN_SELF, uint32(v))
	return c
}
func (c PathEl) Ml(v float32) PathEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	return c
}
func (c PathEl) Mt(v float32) PathEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	return c
}
func (c PathEl) Mr(v float32) PathEl {
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c PathEl) Mb(v float32) PathEl {
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c PathEl) Tip(v string) PathEl {
	c.el.setStr(cXTK_PROP_TOOLTIP, v)
	return c
}
func (c PathEl) Lang(v string) PathEl {
	c.el.setStr(cXTK_PROP_LANG, v)
	return c
}
func (c PathEl) Fill(v uint32) PathEl {
	c.el.setColor(cXTK_PROP_SHAPE_FILL, v)
	return c
}
func (c PathEl) Stroke(v uint32) PathEl {
	c.el.setColor(cXTK_PROP_SHAPE_STROKE, v)
	return c
}
func (c PathEl) Strokewidth(v float32) PathEl {
	c.el.setF32(cXTK_PROP_STROKE_WIDTH, v)
	return c
}
func (c PathEl) Stretch(v Stretch) PathEl {
	c.el.setEnum(cXTK_PROP_SHAPE_STRETCH, uint32(v))
	return c
}
func (c PathEl) Startcap(v LineCap) PathEl {
	c.el.setEnum(cXTK_PROP_STROKE_START_CAP, uint32(v))
	return c
}
func (c PathEl) Endcap(v LineCap) PathEl {
	c.el.setEnum(cXTK_PROP_STROKE_END_CAP, uint32(v))
	return c
}
func (c PathEl) Dashcap(v LineCap) PathEl {
	c.el.setEnum(cXTK_PROP_STROKE_DASH_CAP, uint32(v))
	return c
}
func (c PathEl) Linejoin(v LineJoin) PathEl {
	c.el.setEnum(cXTK_PROP_STROKE_JOIN, uint32(v))
	return c
}
func (c PathEl) Miterlimit(v float32) PathEl {
	c.el.setF32(cXTK_PROP_STROKE_MITER_LIMIT, v)
	return c
}
func (c PathEl) Dashoffset(v float32) PathEl {
	c.el.setF32(cXTK_PROP_STROKE_DASH_OFFSET, v)
	return c
}
func (c PathEl) Tabstop(v bool) PathEl {
	c.el.setBool(cXTK_PROP_TAB_STOP, v)
	return c
}
func (c PathEl) Tabindex(v int) PathEl {
	c.el.setI32(cXTK_PROP_TAB_INDEX, int32(v))
	return c
}
func (c PathEl) Tabnav(v TabNav) PathEl {
	c.el.setEnum(cXTK_PROP_TAB_NAV, uint32(v))
	return c
}
func (c PathEl) Fillgrad(v LinearGrad) PathEl {
	c.el.setGrad(cXTK_PROP_SHAPE_FILL_GRAD, v)
	return c
}
func (c PathEl) Strokegrad(v LinearGrad) PathEl {
	c.el.setGrad(cXTK_PROP_SHAPE_STROKE_GRAD, v)
	return c
}
func (c PathEl) Dasharray(v []float32) PathEl {
	c.el.setF32s(cXTK_PROP_STROKE_DASH_ARRAY, v)
	return c
}
func (c PathEl) M(v float32) PathEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c PathEl) Mx(v float32) PathEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, v)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, v)
	return c
}
func (c PathEl) My(v float32) PathEl {
	c.el.setF32(cXTK_PROP_MARGIN_TOP, v)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, v)
	return c
}
func (c PathEl) Margin(l, t, r, b float32) PathEl {
	c.el.setF32(cXTK_PROP_MARGIN_LEFT, l)
	c.el.setF32(cXTK_PROP_MARGIN_TOP, t)
	c.el.setF32(cXTK_PROP_MARGIN_RIGHT, r)
	c.el.setF32(cXTK_PROP_MARGIN_BOTTOM, b)
	return c
}
func (c PathEl) A11y(a A11y) PathEl {
	c.el.a11y(a)
	return c
}
func (c PathEl) OnKeydown(f func(KeyEvent) Msg) PathEl {
	c.el.onKey(cXTK_EVENT_KEY_DOWN, f)
	return c
}
func (c PathEl) OnKeyup(f func(KeyEvent) Msg) PathEl {
	c.el.onKey(cXTK_EVENT_KEY_UP, f)
	return c
}

func Row() ContainerEl {
	c := ContainerEl{el: newEl(cXTK_CTRL_CONTAINER)}
	c.el.setEnum(cXTK_PROP_ORIENTATION, cXTK_STACK_ROW)
	c.el.setBool(cXTK_PROP_FILL, false)
	return c
}

func Column() ContainerEl {
	c := ContainerEl{el: newEl(cXTK_CTRL_CONTAINER)}
	c.el.setEnum(cXTK_PROP_ORIENTATION, cXTK_STACK_COLUMN)
	c.el.setBool(cXTK_PROP_FILL, false)
	return c
}

func Iconbutton() ButtonEl {
	c := ButtonEl{el: newEl(cXTK_CTRL_BUTTON)}
	return c
}

func Icontoggle() ToggleEl {
	c := ToggleEl{el: newEl(cXTK_CTRL_TOGGLE)}
	return c
}

func Iconappbarbutton() AppbarbuttonEl {
	c := AppbarbuttonEl{el: newEl(cXTK_CTRL_APPBARBUTTON)}
	return c
}

func Iconappbartoggle() AppbartoggleEl {
	c := AppbartoggleEl{el: newEl(cXTK_CTRL_APPBARTOGGLE)}
	return c
}

func Menusep() MenuitemEl {
	return MenuitemEl{el: newEl(cXTK_CTRL_MENUITEM)}
}
