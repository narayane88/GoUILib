package icons

// Type-safe constants: Categories 1–5.
const (
	// Navigation & Arrows
	ArrowUp          Name = "arrow-up"
	ArrowDown        Name = "arrow-down"
	ArrowLeft        Name = "arrow-left"
	ArrowRight       Name = "arrow-right"
	ArrowUpRight     Name = "arrow-up-right"
	ArrowDownLeft    Name = "arrow-down-left"
	ArrowLeftRight   Name = "arrow-left-right"
	ArrowUpDown      Name = "arrow-up-down"
	ChevronUp        Name = "chevron-up"
	ChevronDown      Name = "chevron-down"
	ChevronLeft      Name = "chevron-left"
	ChevronRight     Name = "chevron-right"
	ChevronsLeft     Name = "chevrons-left"
	ChevronsRight    Name = "chevrons-right"
	ChevronsUpDown   Name = "chevrons-up-down"
	CornerDownRight  Name = "corner-down-right"
	CornerUpLeft     Name = "corner-up-left"
	ExternalLink     Name = "external-link"
	Home             Name = "home"
	Menu             Name = "menu"
	MoreHorizontal   Name = "more-horizontal"
	MoreVertical     Name = "more-vertical"
	Compass          Name = "compass"
	Maximize         Name = "maximize"
	Minimize         Name = "minimize"
	Move             Name = "move"

	// Actions & CRUD
	Plus        Name = "plus"
	Minus       Name = "minus"
	Edit        Name = "edit"
	PenLine     Name = "pen-line"
	Trash       Name = "trash"
	Save        Name = "save"
	Copy        Name = "copy"
	Clipboard   Name = "clipboard"
	ClipboardOK Name = "clipboard-check"
	Scissors    Name = "scissors"
	Undo        Name = "undo"
	Redo        Name = "redo"
	Refresh     Name = "refresh"
	Sync        Name = "sync"
	Filter      Name = "filter"
	SortAsc     Name = "sort-asc"
	SortDesc    Name = "sort-desc"
	SearchIcon  Name = "search"
	ZoomIn      Name = "zoom-in"
	ZoomOut     Name = "zoom-out"
	Pin         Name = "pin"
	Bookmark    Name = "bookmark"
	Power       Name = "power"
	Wand        Name = "wand"

	// Status, Alerts & Feedback
	Check         Name = "check"
	CheckDouble   Name = "check-double"
	CheckCircle   Name = "check-circle"
	X             Name = "x"
	XCircle       Name = "x-circle"
	Info          Name = "info"
	AlertTriangle Name = "alert-triangle"
	AlertCircle   Name = "alert-circle"
	HelpCircle    Name = "help-circle"
	Shield        Name = "shield"
	ShieldCheck   Name = "shield-check"
	Star          Name = "star"
	Heart         Name = "heart"
	ThumbsUp      Name = "thumbs-up"
	ThumbsDown    Name = "thumbs-down"
	Loader        Name = "loader"
	Bell          Name = "bell"
	BellOff       Name = "bell-off"
	Sparkles      Name = "sparkles"
	Flame         Name = "flame"

	// Files, Folders & Transfer
	File         Name = "file"
	FileText     Name = "file-text"
	FileCode     Name = "file-code"
	FilePlus     Name = "file-plus"
	FileCheck    Name = "file-check"
	FileSpreadsheet Name = "file-spreadsheet"
	Folder       Name = "folder"
	FolderOpen   Name = "folder-open"
	FolderPlus   Name = "folder-plus"
	Upload       Name = "upload"
	Download     Name = "download"
	Cloud        Name = "cloud"
	CloudUpload  Name = "cloud-upload"
	CloudDownload Name = "cloud-download"
	Image        Name = "image"
	Paperclip    Name = "paperclip"
	Archive      Name = "archive"
	Database     Name = "database"
	HardDrive    Name = "hard-drive"
	Package      Name = "package"

	// Users, Auth & Communication
	User         Name = "user"
	Users        Name = "users"
	UserPlus     Name = "user-plus"
	UserCheck    Name = "user-check"
	UserX        Name = "user-x"
	Lock         Name = "lock"
	Unlock       Name = "unlock"
	Key          Name = "key"
	Eye          Name = "eye"
	EyeOff       Name = "eye-off"
	LogIn        Name = "log-in"
	LogOut       Name = "log-out"
	Mail         Name = "mail"
	Inbox        Name = "inbox"
	Send         Name = "send"
	Message      Name = "message"
	MessageCircle Name = "message-circle"
	Phone        Name = "phone"
	Share        Name = "share"
	Globe        Name = "globe"
	Languages    Name = "languages"
)

func registerCatalogA() {
	list := []Meta{
		// Navigation & Arrows (26)
		{ArrowUp, CatNavigation, "direction north", `<path d="m5 12 7-7 7 7"/><path d="M12 19V5"/>`, false},
		{ArrowDown, CatNavigation, "direction south", `<path d="M12 5v14"/><path d="m19 12-7 7-7-7"/>`, false},
		{ArrowLeft, CatNavigation, "direction west back", `<path d="m12 19-7-7 7-7"/><path d="M19 12H5"/>`, false},
		{ArrowRight, CatNavigation, "direction east next", `<path d="M5 12h14"/><path d="m12 5 7 7-7 7"/>`, false},
		{ArrowUpRight, CatNavigation, "open link diagonal", `<path d="M7 7h10v10"/><path d="M7 17 17 7"/>`, false},
		{ArrowDownLeft, CatNavigation, "diagonal", `<path d="M17 7 7 17"/><path d="M17 17H7V7"/>`, false},
		{ArrowLeftRight, CatNavigation, "swap transfer", `<path d="M8 3 4 7l4 4"/><path d="M4 7h16"/><path d="m16 21 4-4-4-4"/><path d="M20 17H4"/>`, false},
		{ArrowUpDown, CatNavigation, "sort reorder", `<path d="m21 16-4 4-4-4"/><path d="M17 20V4"/><path d="m3 8 4-4 4 4"/><path d="M7 4v16"/>`, false},
		{ChevronUp, CatNavigation, "collapse up", `<path d="m18 15-6-6-6 6"/>`, false},
		{ChevronDown, CatNavigation, "expand dropdown", `<path d="m6 9 6 6 6-6"/>`, false},
		{ChevronLeft, CatNavigation, "prev back", `<path d="m15 18-6-6 6-6"/>`, false},
		{ChevronRight, CatNavigation, "next forward", `<path d="m9 18 6-6-6-6"/>`, false},
		{ChevronsLeft, CatNavigation, "first start", `<path d="m11 17-5-5 5-5"/><path d="m18 17-5-5 5-5"/>`, false},
		{ChevronsRight, CatNavigation, "last end", `<path d="m6 17 5-5-5-5"/><path d="m13 17 5-5-5-5"/>`, false},
		{ChevronsUpDown, CatNavigation, "select combo", `<path d="m7 15 5 5 5-5"/><path d="m7 9 5-5 5 5"/>`, false},
		{CornerDownRight, CatNavigation, "reply indent", `<polyline points="15 10 20 15 15 20"/><path d="M4 4v7a4 4 0 0 0 4 4h12"/>`, false},
		{CornerUpLeft, CatNavigation, "return back", `<polyline points="9 14 4 9 9 4"/><path d="M20 20v-7a4 4 0 0 0-4-4H4"/>`, false},
		{ExternalLink, CatNavigation, "new tab open", `<path d="M15 3h6v6"/><path d="M10 14 21 3"/><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/>`, false},
		{Home, CatNavigation, "house main", `<path d="M15 21v-8a1 1 0 0 0-1-1h-4a1 1 0 0 0-1 1v8"/><path d="M3 10a2 2 0 0 1 .709-1.528l7-5.999a2 2 0 0 1 2.582 0l7 5.999A2 2 0 0 1 21 10v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/>`, false},
		{Menu, CatNavigation, "hamburger nav drawer", `<line x1="4" x2="20" y1="6" y2="6"/><line x1="4" x2="20" y1="12" y2="12"/><line x1="4" x2="20" y1="18" y2="18"/>`, false},
		{MoreHorizontal, CatNavigation, "ellipsis options", `<circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/><circle cx="5" cy="12" r="1"/>`, false},
		{MoreVertical, CatNavigation, "kebab dots options", `<circle cx="12" cy="12" r="1"/><circle cx="12" cy="5" r="1"/><circle cx="12" cy="19" r="1"/>`, false},
		{Compass, CatNavigation, "explore discover", `<circle cx="12" cy="12" r="10"/><polygon points="16.24 7.76 14.12 14.12 7.76 16.24 9.88 9.88 16.24 7.76"/>`, false},
		{Maximize, CatNavigation, "fullscreen expand", `<path d="M8 3H5a2 2 0 0 0-2 2v3"/><path d="M21 8V5a2 2 0 0 0-2-2h-3"/><path d="M3 16v3a2 2 0 0 0 2 2h3"/><path d="M16 21h3a2 2 0 0 0 2-2v-3"/>`, false},
		{Minimize, CatNavigation, "shrink collapse", `<path d="M8 3v3a2 2 0 0 1-2 2H3"/><path d="M21 8h-3a2 2 0 0 1-2-2V3"/><path d="M3 16h3a2 2 0 0 1 2 2v3"/><path d="M16 21v-3a2 2 0 0 1 2-2h3"/>`, false},
		{Move, CatNavigation, "drag reorder", `<polyline points="5 9 2 12 5 15"/><polyline points="9 5 12 2 15 5"/><polyline points="15 19 12 22 9 19"/><polyline points="19 9 22 12 19 15"/><line x1="2" x2="22" y1="12" y2="12"/><line x1="12" x2="12" y1="2" y2="22"/>`, false},

		// Actions & CRUD (24)
		{Plus, CatActions, "add new create", `<path d="M5 12h14"/><path d="M12 5v14"/>`, false},
		{Minus, CatActions, "remove subtract", `<path d="M5 12h14"/>`, false},
		{Edit, CatActions, "pencil modify", `<path d="M12 20h9"/><path d="M16.5 3.5a2.121 2.121 0 1 1 3 3L7 19l-4 1 1-4Z"/>`, false},
		{PenLine, CatActions, "write compose", `<path d="M12 20h9"/><path d="M16.376 3.622a1 1 0 0 1 3.002 3.002L7.368 18.635a2 2 0 0 1-.855.506l-2.872.838a.5.5 0 0 1-.62-.62l.838-2.872a2 2 0 0 1 .506-.854z"/>`, false},
		{Trash, CatActions, "delete remove bin", `<path d="M3 6h18"/><path d="M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6"/><path d="M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2"/><line x1="10" x2="10" y1="11" y2="17"/><line x1="14" x2="14" y1="11" y2="17"/>`, false},
		{Save, CatActions, "floppy store", `<path d="M19 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11l5 5v11a2 2 0 0 1-2 2z"/><polyline points="17 21 17 13 7 13 7 21"/><polyline points="7 3 7 8 15 8"/>`, false},
		{Copy, CatActions, "duplicate clone", `<rect width="14" height="14" x="8" y="8" rx="2" ry="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/>`, false},
		{Clipboard, CatActions, "paste board", `<rect width="8" height="4" x="8" y="2" rx="1" ry="1"/><path d="M16 4h2a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2h2"/>`, false},
		{ClipboardOK, CatActions, "copied done", `<rect width="8" height="4" x="8" y="2" rx="1" ry="1"/><path d="M16 4h2a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2h2"/><path d="m9 14 2 2 4-4"/>`, false},
		{Scissors, CatActions, "cut trim", `<circle cx="6" cy="6" r="3"/><circle cx="6" cy="18" r="3"/><line x1="20" x2="8.12" y1="4" y2="15.88"/><line x1="14.47" x2="20" y1="14.48" y2="20"/><line x1="8.12" x2="12" y1="8.12" y2="12"/>`, false},
		{Undo, CatActions, "revert back", `<path d="M3 7v6h6"/><path d="M21 17a9 9 0 0 0-9-9 9 9 0 0 0-6 2.3L3 13"/>`, false},
		{Redo, CatActions, "repeat forward", `<path d="M21 7v6h-6"/><path d="M3 17a9 9 0 0 1 9-9 9 9 0 0 1 6 2.3l3 2.7"/>`, false},
		{Refresh, CatActions, "reload rotate", `<path d="M21 12a9 9 0 1 1-9-9c2.52 0 4.93 1 6.74 2.74L21 8"/><path d="M21 3v5h-5"/>`, false},
		{Sync, CatActions, "update loop", `<path d="M3 12a9 9 0 0 1 9-9 9.75 9.75 0 0 1 6.74 2.74L21 8"/><path d="M21 3v5h-5"/><path d="M21 12a9 9 0 0 1-9 9 9.75 9.75 0 0 1-6.74-2.74L3 16"/><path d="M8 16H3v5"/>`, false},
		{Filter, CatActions, "funnel refine", `<polygon points="22 3 2 3 10 12.46 10 19 14 21 14 12.46 22 3"/>`, false},
		{SortAsc, CatActions, "order ascending", `<path d="m3 8 4-4 4 4"/><path d="M7 4v16"/><path d="M11 12h4"/><path d="M11 16h7"/><path d="M11 20h10"/>`, false},
		{SortDesc, CatActions, "order descending", `<path d="m3 16 4 4 4-4"/><path d="M7 20V4"/><path d="M11 4h10"/><path d="M11 8h7"/><path d="M11 12h4"/>`, false},
		{SearchIcon, CatActions, "find magnify glass", `<circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/>`, false},
		{ZoomIn, CatActions, "magnify enlarge", `<circle cx="11" cy="11" r="8"/><line x1="21" x2="16.65" y1="21" y2="16.65"/><line x1="11" x2="11" y1="8" y2="14"/><line x1="8" x2="14" y1="11" y2="11"/>`, false},
		{ZoomOut, CatActions, "shrink reduce", `<circle cx="11" cy="11" r="8"/><line x1="21" x2="16.65" y1="21" y2="16.65"/><line x1="8" x2="14" y1="11" y2="11"/>`, false},
		{Pin, CatActions, "attach stick", `<line x1="12" x2="12" y1="17" y2="22"/><path d="M5 17h14v-1.76a2 2 0 0 0-1.11-1.79l-1.78-.9A2 2 0 0 1 15 10.76V6h1a2 2 0 0 0 0-4H8a2 2 0 0 0 0 4h1v4.76a2 2 0 0 1-1.11 1.79l-1.78.9A2 2 0 0 0 5 15.24Z"/>`, false},
		{Bookmark, CatActions, "save later favorite", `<path d="m19 21-7-4-7 4V5a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2v16z"/>`, false},
		{Power, CatActions, "shutdown switch", `<path d="M12 2v10"/><path d="M18.4 6.6a9 9 0 1 1-12.77.04"/>`, false},
		{Wand, CatActions, "magic auto generate", `<path d="m21.64 3.64-1.28-1.28a1.21 1.21 0 0 0-1.72 0L2.36 18.64a1.21 1.21 0 0 0 0 1.72l1.28 1.28a1.2 1.2 0 0 0 1.72 0L21.64 5.36a1.2 1.2 0 0 0 0-1.72Z"/><path d="m14 7 3 3"/><path d="M5 6v4"/><path d="M19 14v4"/><path d="M10 2v2"/><path d="M7 8H3"/>`, false},

		// Status, Alerts & Feedback (20)
		{Check, CatStatus, "done ok tick", `<path d="M20 6 9 17l-5-5"/>`, false},
		{CheckDouble, CatStatus, "read seen verified", `<path d="M18 6 7 17l-5-5"/><path d="m22 10-7.5 7.5L13 16"/>`, false},
		{CheckCircle, CatStatus, "success ok verified", `<circle cx="12" cy="12" r="10"/><path d="m9 12 2 2 4-4"/>`, false},
		{X, CatStatus, "close cancel dismiss", `<path d="M18 6 6 18"/><path d="m6 6 12 12"/>`, false},
		{XCircle, CatStatus, "error fail close", `<circle cx="12" cy="12" r="10"/><path d="m15 9-6 6"/><path d="m9 9 6 6"/>`, false},
		{Info, CatStatus, "details about help", `<circle cx="12" cy="12" r="10"/><path d="M12 16v-4"/><path d="M12 8h.01"/>`, false},
		{AlertTriangle, CatStatus, "warning caution", `<path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3Z"/><path d="M12 9v4"/><path d="M12 17h.01"/>`, false},
		{AlertCircle, CatStatus, "danger exclamation", `<circle cx="12" cy="12" r="10"/><line x1="12" x2="12" y1="8" y2="12"/><line x1="12" x2="12.01" y1="16" y2="16"/>`, false},
		{HelpCircle, CatStatus, "question faq support", `<circle cx="12" cy="12" r="10"/><path d="M9.09 9a3 3 0 0 1 5.83 1c0 2-3 3-3 3"/><path d="M12 17h.01"/>`, false},
		{Shield, CatStatus, "security protect", `<path d="M20 13c0 5-3.5 7.5-7.66 8.95a1 1 0 0 1-.67-.01C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.24-2.72a1.17 1.17 0 0 1 1.52 0C14.51 3.81 17 5 19 5a1 1 0 0 1 1 1z"/>`, false},
		{ShieldCheck, CatStatus, "secure verified safe", `<path d="M20 13c0 5-3.5 7.5-7.66 8.95a1 1 0 0 1-.67-.01C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.24-2.72a1.17 1.17 0 0 1 1.52 0C14.51 3.81 17 5 19 5a1 1 0 0 1 1 1z"/><path d="m9 12 2 2 4-4"/>`, false},
		{Star, CatStatus, "rating favorite", `<polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/>`, false},
		{Heart, CatStatus, "like love favorite", `<path d="M19 14c1.49-1.46 3-3.21 3-5.5A5.5 5.5 0 0 0 16.5 3c-1.76 0-3 .5-4.5 2-1.5-1.5-2.74-2-4.5-2A5.5 5.5 0 0 0 2 8.5c0 2.3 1.5 4.05 3 5.5l7 7Z"/>`, false},
		{ThumbsUp, CatStatus, "approve like", `<path d="M7 10v12"/><path d="M15 5.88 14 10h5.83a2 2 0 0 1 1.92 2.56l-2.33 8A2 2 0 0 1 17.5 22H4a2 2 0 0 1-2-2v-8a2 2 0 0 1 2-2h2.76a2 2 0 0 0 1.79-1.11L12 2a3.13 3.13 0 0 1 3 3.88Z"/>`, false},
		{ThumbsDown, CatStatus, "dislike reject", `<path d="M17 14V2"/><path d="M9 18.12 10 14H4.17a2 2 0 0 1-1.92-2.56l2.33-8A2 2 0 0 1 6.5 2H20a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2h-2.76a2 2 0 0 0-1.79 1.11L12 22a3.13 3.13 0 0 1-3-3.88Z"/>`, false},
		{Loader, CatStatus, "spinner loading progress", `<path d="M21 12a9 9 0 1 1-6.219-8.56"/>`, false},
		{Bell, CatStatus, "notification alert", `<path d="M6 8a6 6 0 0 1 12 0c0 7 3 9 3 9H3s3-2 3-9"/><path d="M10.3 21a1.94 1.94 0 0 0 3.4 0"/>`, false},
		{BellOff, CatStatus, "mute notification", `<path d="M8.7 3A6 6 0 0 1 18 8a21.3 21.3 0 0 0 .6 5"/><path d="M17 17H3s3-2 3-9a4.67 4.67 0 0 1 .3-1.7"/><path d="M10.3 21a1.94 1.94 0 0 0 3.4 0"/><path d="m2 2 20 20"/>`, false},
		{Sparkles, CatStatus, "ai new shine", `<path d="M9.937 15.5A2 2 0 0 0 8.5 14.063l-6.135-1.582a.5.5 0 0 1 0-.962L8.5 9.936A2 2 0 0 0 9.937 8.5l1.582-6.135a.5.5 0 0 1 .963 0L14.063 8.5A2 2 0 0 0 15.5 9.937l6.135 1.581a.5.5 0 0 1 0 .964L15.5 14.063a2 2 0 0 0-1.437 1.437l-1.582 6.135a.5.5 0 0 1-.963 0z"/>`, false},
		{Flame, CatStatus, "hot trending fire", `<path d="M8.5 14.5A2.5 2.5 0 0 0 11 12c0-1.38-.5-2-1-3-1.072-2.143-.224-4.054 2-6 .5 2.5 2 4.9 4 6.5 2 1.6 3 3.5 3 5.5a7 7 0 1 1-14 0c0-1.153.433-2.294 1-3a2.5 2.5 0 0 0 2.5 2.5z"/>`, false},

		// Files, Folders & Transfer (20)
		{File, CatFiles, "document page", `<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/>`, false},
		{FileText, CatFiles, "document text pdf", `<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/><path d="M10 9H8"/><path d="M16 13H8"/><path d="M16 17H8"/>`, false},
		{FileCode, CatFiles, "source script", `<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/><path d="m10 13-2 2 2 2"/><path d="m14 17 2-2-2-2"/>`, false},
		{FilePlus, CatFiles, "new document", `<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/><path d="M9 15h6"/><path d="M12 18v-6"/>`, false},
		{FileCheck, CatFiles, "verified document", `<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/><path d="m9 15 2 2 4-4"/>`, false},
		{FileSpreadsheet, CatFiles, "excel csv table", `<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/><path d="M8 13h2"/><path d="M14 13h2"/><path d="M8 17h2"/><path d="M14 17h2"/>`, false},
		{Folder, CatFiles, "directory", `<path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"/>`, false},
		{FolderOpen, CatFiles, "directory open", `<path d="m6 14 1.5-2.9A2 2 0 0 1 9.24 10H20a2 2 0 0 1 1.94 2.5l-1.54 6a2 2 0 0 1-1.95 1.5H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h3.9a2 2 0 0 1 1.69.9l.81 1.2a2 2 0 0 0 1.67.9H18a2 2 0 0 1 2 2v2"/>`, false},
		{FolderPlus, CatFiles, "new directory", `<path d="M12 10v6"/><path d="M9 13h6"/><path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"/>`, false},
		{Upload, CatFiles, "export send", `<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="17 8 12 3 7 8"/><line x1="12" x2="12" y1="3" y2="15"/>`, false},
		{Download, CatFiles, "import save", `<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="7 10 12 15 17 10"/><line x1="12" x2="12" y1="15" y2="3"/>`, false},
		{Cloud, CatFiles, "storage weather", `<path d="M17.5 19H9a7 7 0 1 1 6.71-9h1.79a4.5 4.5 0 1 1 0 9Z"/>`, false},
		{CloudUpload, CatFiles, "backup sync", `<path d="M12 13v8"/><path d="M4 14.899A7 7 0 1 1 15.71 8h1.79a4.5 4.5 0 0 1 2.5 8.242"/><path d="m8 17 4-4 4 4"/>`, false},
		{CloudDownload, CatFiles, "fetch sync", `<path d="M12 13v8l-4-4"/><path d="m12 21 4-4"/><path d="M4.393 15.269A7 7 0 1 1 15.71 8h1.79a4.5 4.5 0 0 1 2.436 8.284"/>`, false},
		{Image, CatFiles, "photo picture", `<rect width="18" height="18" x="3" y="3" rx="2" ry="2"/><circle cx="9" cy="9" r="2"/><path d="m21 15-3.086-3.086a2 2 0 0 0-2.828 0L6 21"/>`, false},
		{Paperclip, CatFiles, "attach file", `<path d="m21.44 11.05-9.19 9.19a6 6 0 0 1-8.49-8.49l8.57-8.57A4 4 0 1 1 18 8.84l-8.59 8.57a2 2 0 0 1-2.83-2.83l8.49-8.48"/>`, false},
		{Archive, CatFiles, "box zip", `<rect width="20" height="5" x="2" y="3" rx="1"/><path d="M4 8v11a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8"/><path d="M10 12h4"/>`, false},
		{Database, CatFiles, "sql storage", `<ellipse cx="12" cy="5" rx="9" ry="3"/><path d="M3 5V19A9 3 0 0 0 21 19V5"/><path d="M3 12A9 3 0 0 0 21 12"/>`, false},
		{HardDrive, CatFiles, "disk storage", `<line x1="22" x2="2" y1="12" y2="12"/><path d="M5.45 5.11 2 12v6a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-6l-3.45-6.89A2 2 0 0 0 16.76 4H7.24a2 2 0 0 0-1.79 1.11z"/><line x1="6" x2="6.01" y1="16" y2="16"/><line x1="10" x2="10.01" y1="16" y2="16"/>`, false},
		{Package, CatFiles, "box module", `<path d="m7.5 4.27 9 5.15"/><path d="M21 8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16Z"/><path d="m3.3 7 8.7 5 8.7-5"/><path d="M12 22V12"/>`, false},

		// Users, Auth & Communication (21)
		{User, CatCommunication, "account profile person", `<path d="M19 21v-2a4 4 0 0 0-4-4H9a4 4 0 0 0-4 4v2"/><circle cx="12" cy="7" r="4"/>`, false},
		{Users, CatCommunication, "team group people", `<path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M22 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/>`, false},
		{UserPlus, CatCommunication, "invite add member", `<path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><line x1="19" x2="19" y1="8" y2="14"/><line x1="22" x2="16" y1="11" y2="11"/>`, false},
		{UserCheck, CatCommunication, "verified member", `<path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><polyline points="16 11 18 13 22 9"/>`, false},
		{UserX, CatCommunication, "remove member", `<path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><line x1="17" x2="22" y1="8" y2="13"/><line x1="22" x2="17" y1="8" y2="13"/>`, false},
		{Lock, CatCommunication, "security password", `<rect width="18" height="11" x="3" y="11" rx="2" ry="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/>`, false},
		{Unlock, CatCommunication, "open access", `<rect width="18" height="11" x="3" y="11" rx="2" ry="2"/><path d="M7 11V7a5 5 0 0 1 9.9-1"/>`, false},
		{Key, CatCommunication, "token secret auth", `<path d="m21 2-2 2m-7.61 7.61a5.5 5.5 0 1 1-7.778 7.778 5.5 5.5 0 0 1 7.777-7.777zm0 0L15.5 7.5m0 0 3 3L22 7l-3-3m-3.5 3.5L19 4"/>`, false},
		{Eye, CatCommunication, "show view preview", `<path d="M2.062 12.348a1 1 0 0 1 0-.696 10.75 10.75 0 0 1 19.876 0 1 1 0 0 1 0 .696 10.75 10.75 0 0 1-19.876 0"/><circle cx="12" cy="12" r="3"/>`, false},
		{EyeOff, CatCommunication, "hide password", `<path d="M10.733 5.076a10.744 10.744 0 0 1 11.205 6.575 1 1 0 0 1 0 .696 10.747 10.747 0 0 1-1.444 2.49"/><path d="M14.084 14.158a3 3 0 0 1-4.242-4.242"/><path d="M17.479 17.499a10.75 10.75 0 0 1-15.417-5.151 1 1 0 0 1 0-.696 10.75 10.75 0 0 1 4.446-5.143"/><path d="m2 2 20 20"/>`, false},
		{LogIn, CatCommunication, "sign in enter", `<path d="M15 3h4a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2h-4"/><polyline points="10 17 15 12 10 7"/><line x1="15" x2="3" y1="12" y2="12"/>`, false},
		{LogOut, CatCommunication, "sign out exit", `<path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"/><polyline points="16 17 21 12 16 7"/><line x1="21" x2="9" y1="12" y2="12"/>`, false},
		{Mail, CatCommunication, "email envelope", `<rect width="20" height="16" x="2" y="4" rx="2"/><path d="m22 7-8.97 5.7a1.94 1.94 0 0 1-2.06 0L2 7"/>`, false},
		{Inbox, CatCommunication, "messages tray", `<polyline points="22 12 16 12 14 15 10 15 8 12 2 12"/><path d="M5.45 5.11 2 12v6a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-6l-3.45-6.89A2 2 0 0 0 16.76 4H7.24a2 2 0 0 0-1.79 1.11z"/>`, false},
		{Send, CatCommunication, "paper plane submit", `<path d="M14.536 21.686a.5.5 0 0 0 .937-.024l6.5-19a.496.496 0 0 0-.635-.635l-19 6.5a.5.5 0 0 0-.024.937l7.93 3.18a2 2 0 0 1 1.112 1.11z"/><path d="m21.854 2.147-10.94 10.939"/>`, false},
		{Message, CatCommunication, "chat comment", `<path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z"/>`, false},
		{MessageCircle, CatCommunication, "bubble chat", `<path d="M7.9 20A9 9 0 1 0 4 16.1L2 22Z"/>`, false},
		{Phone, CatCommunication, "call contact", `<path d="M22 16.92v3a2 2 0 0 1-2.18 2 19.79 19.79 0 0 1-8.63-3.07 19.5 19.5 0 0 1-6-6 19.79 19.79 0 0 1-3.07-8.67A2 2 0 0 1 4.11 2h3a2 2 0 0 1 2 1.72 12.84 12.84 0 0 0 .7 2.81 2 2 0 0 1-.45 2.11L8.09 9.91a16 16 0 0 0 6 6l1.27-1.27a2 2 0 0 1 2.11-.45 12.84 12.84 0 0 0 2.81.7A2 2 0 0 1 22 16.92z"/>`, false},
		{Share, CatCommunication, "social nodes", `<circle cx="18" cy="5" r="3"/><circle cx="6" cy="12" r="3"/><circle cx="18" cy="19" r="3"/><line x1="8.59" x2="15.42" y1="13.51" y2="17.49"/><line x1="15.41" x2="8.59" y1="6.51" y2="10.49"/>`, false},
		{Globe, CatCommunication, "web world internet", `<circle cx="12" cy="12" r="10"/><path d="M12 2a14.5 14.5 0 0 0 0 20 14.5 14.5 0 0 0 0-20"/><path d="M2 12h20"/>`, false},
		{Languages, CatCommunication, "translate i18n marathi hindi", `<path d="m5 8 6 6"/><path d="m4 14 6-6 2-3"/><path d="M2 5h12"/><path d="M7 2h1"/><path d="m22 22-5-10-5 10"/><path d="M14 18h6"/>`, false},
	}
	for _, m := range list {
		Register(m)
	}
}
