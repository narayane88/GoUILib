package icons

// Type-safe constants: Social & Brands + Everyday Life vector icons.
const (
	// Social & Brand Icons (28)
	WhatsApp  Name = "whatsapp"
	Facebook  Name = "facebook"
	Instagram Name = "instagram"
	YouTube   Name = "youtube"
	TwitterX  Name = "x-twitter"
	LinkedIn  Name = "linkedin"
	GitHub    Name = "github"
	Telegram  Name = "telegram"
	Discord   Name = "discord"
	Reddit    Name = "reddit"
	Pinterest Name = "pinterest"
	Snapchat  Name = "snapchat"
	Spotify   Name = "spotify"
	Slack     Name = "slack"
	TikTok    Name = "tiktok"
	Threads   Name = "threads"
	Twitch    Name = "twitch"
	Google    Name = "google"
	Apple     Name = "apple"
	Android   Name = "android"
	Microsoft Name = "microsoft"
	Chrome    Name = "chrome"
	Amazon    Name = "amazon"
	Figma     Name = "figma"
	Notion    Name = "notion"
	Dribbble  Name = "dribbble"
	ZoomMeet  Name = "zoom"
	GitLab    Name = "gitlab"

	// Everyday Life: Transport & Travel (12)
	Car       Name = "car"
	Bike      Name = "bike"
	Bus       Name = "bus"
	Train     Name = "train"
	Plane     Name = "plane"
	Ship      Name = "ship"
	Truck     Name = "truck"
	Fuel      Name = "fuel"
	Parking   Name = "parking"
	CompassNav Name = "navigation"
	MapIcon   Name = "map"
	Luggage   Name = "luggage"

	// Everyday Life: Health & Medical (8)
	Hospital    Name = "hospital"
	HeartPulse  Name = "heart-pulse"
	Pill        Name = "pill"
	Stethoscope Name = "stethoscope"
	Thermometer Name = "thermometer"
	FirstAid    Name = "first-aid"
	Activity    Name = "activity"
	Syringe     Name = "syringe"

	// Everyday Life: Food, Drink & Shopping (10)
	Coffee         Name = "coffee"
	Utensils       Name = "utensils"
	Pizza          Name = "pizza"
	Cake           Name = "cake"
	Wine           Name = "wine"
	AppleFruit     Name = "apple-fruit"
	ShoppingBasket Name = "shopping-basket"
	Store          Name = "store"
	Gift           Name = "gift"
	Ticket         Name = "ticket"

	// Everyday Life: Home, Appliances & Furniture (10)
	Lamp        Name = "lamp"
	Fan         Name = "fan"
	Tv          Name = "tv"
	Bed         Name = "bed"
	Sofa        Name = "sofa"
	DoorOpen    Name = "door-open"
	Plug        Name = "plug"
	KeyRound    Name = "key-round"
	TrashRecycle Name = "recycle"
	Gamepad     Name = "gamepad"

	// Everyday Life: Work, Education & Buildings (10)
	Book          Name = "book"
	BookOpen      Name = "book-open"
	GraduationCap Name = "graduation-cap"
	School        Name = "school"
	Briefcase     Name = "briefcase"
	Building      Name = "building"
	Factory       Name = "factory"
	Newspaper     Name = "newspaper"
	Megaphone     Name = "megaphone"
	Award         Name = "award"

	// Everyday Life: Tools & Weather / Nature (16)
	Hammer      Name = "hammer"
	Wrench      Name = "wrench"
	Paintbrush  Name = "paintbrush"
	Ruler       Name = "ruler"
	Umbrella    Name = "umbrella"
	CloudRain   Name = "cloud-rain"
	CloudSun    Name = "cloud-sun"
	Snowflake   Name = "snowflake"
	Wind        Name = "wind"
	Sunrise     Name = "sunrise"
	Sunset      Name = "sunset"
	Leaf        Name = "leaf"
	Tree        Name = "tree"
	Flower      Name = "flower"
	Sprout      Name = "sprout"
	Droplet     Name = "droplet"

	// Everyday Life: Time, Security & Identity (10)
	Watch       Name = "watch"
	AlarmClock  Name = "alarm-clock"
	Timer       Name = "timer"
	Hourglass   Name = "hourglass"
	Fingerprint Name = "fingerprint"
	IdCard      Name = "id-card"
	BadgeCheck  Name = "badge-check"
	Handshake   Name = "handshake"
	PawPrint    Name = "paw-print"
	Smile       Name = "smile"
)

func registerCatalogC() {
	list := []Meta{
		// Social & Brand Icons (28)
		{WhatsApp, CatSocial, "chat message call social whatsapp meta", `<path d="M21 11.5a8.38 8.38 0 0 1-.9 3.8 8.5 8.5 0 0 1-7.6 4.7 8.38 8.38 0 0 1-3.8-.9L3 21l1.9-5.7a8.38 8.38 0 0 1-.9-3.8 8.5 8.5 0 0 1 4.7-7.6 8.38 8.38 0 0 1 3.8-.9h.5a8.48 8.48 0 0 1 8 8v.5z"/><path d="M9.5 9.2c.2-.4.5-.4.7-.4h.5c.2 0 .4 0 .5.4l.7 1.6c.1.2 0 .4-.1.5l-.4.5c-.1.1-.2.3-.1.5.4.8 1.2 1.6 2 2 .2.1.4 0 .5-.1l.6-.6c.2-.2.4-.2.6-.1l1.5.7c.3.1.4.3.4.5 0 .4-.3 1.1-.8 1.4-.5.3-1.2.4-2.1.1-1.3-.4-2.7-1.2-3.9-2.4-1.2-1.2-2-2.6-2.4-3.9-.3-.9-.1-1.7.3-2.2z"/>`, false},
		{Facebook, CatSocial, "social meta fb share", `<path d="M18 2h-3a5 5 0 0 0-5 5v3H7v4h3v8h4v-8h3l1-4h-4V7a1 1 0 0 1 1-1h3z"/>`, false},
		{Instagram, CatSocial, "social photo reel meta ig", `<rect width="20" height="20" x="2" y="2" rx="5" ry="5"/><path d="M16 11.37A4 4 0 1 1 12.63 8 4 4 0 0 1 16 11.37z"/><line x1="17.5" x2="17.51" y1="6.5" y2="6.5"/>`, false},
		{YouTube, CatSocial, "video stream social google yt", `<path d="M2.5 17a24.12 24.12 0 0 1 0-10 2 2 0 0 1 1.4-1.4 49.56 49.56 0 0 1 16.2 0A2 2 0 0 1 21.5 7a24.12 24.12 0 0 1 0 10 2 2 0 0 1-1.4 1.4 49.55 49.55 0 0 1-16.2 0A2 2 0 0 1 2.5 17"/><path d="m10 15 5-3-5-3z"/>`, false},
		{TwitterX, CatSocial, "social tweet x twitter", `<path d="M4 4l11.733 16h4.267l-11.733-16z"/><path d="M4 20l6.768-6.768"/><path d="m13.232 10.768 6.768-6.768"/>`, false},
		{LinkedIn, CatSocial, "jobs career social network", `<path d="M16 8a6 6 0 0 1 6 6v7h-4v-7a2 2 0 0 0-2-2 2 2 0 0 0-2 2v7h-4v-7a6 6 0 0 1 6-6z"/><rect width="4" height="12" x="2" y="9"/><circle cx="4" cy="4" r="2"/>`, false},
		{GitHub, CatSocial, "git code repo social dev", `<path d="M15 22v-4a4.8 4.8 0 0 0-1-3.5c3 0 6-2 6-5.5.08-1.25-.27-2.48-1-3.5.28-1.15.28-2.35 0-3.5 0 0-1 0-3 1.5-2.64-.5-5.36-.5-8 0C6 2 5 2 5 2c-.3 1.15-.3 2.35 0 3.5A5.403 5.403 0 0 0 4 9c0 3.5 3 5.5 6 5.5-.39.49-.68 1.05-.85 1.65-.17.6-.22 1.23-.15 1.85v4"/><path d="M9 18c-4.51 2-5-2-7-2"/>`, false},
		{Telegram, CatSocial, "chat channel social paper plane", `<path d="m22 2-7 20-4-9-9-4Z"/><path d="M22 2 11 13"/>`, false},
		{Discord, CatSocial, "gaming chat voice social", `<path d="M8.5 14.5A1.5 1.5 0 1 0 8.5 11.5a1.5 1.5 0 0 0 0 3Z"/><path d="M15.5 14.5A1.5 1.5 0 1 0 15.5 11.5a1.5 1.5 0 0 0 0 3Z"/><path d="M7.5 7.5c1.5-.8 3-1 4.5-1s3 .2 4.5 1"/><path d="M18.5 5.5C20 8 21 11.5 21 16c-1.5 1.5-3.2 2.2-5 2.5l-1-2"/><path d="M5.5 5.5C4 8 3 11.5 3 16c1.5 1.5 3.2 2.2 5 2.5l1-2"/><path d="M7.5 16.5c1.5.7 3 1 4.5 1s3-.3 4.5-1"/>`, false},
		{Reddit, CatSocial, "forum community social", `<circle cx="12" cy="14" r="7"/><circle cx="9.5" cy="13" r="1"/><circle cx="14.5" cy="13" r="1"/><path d="M9.5 16.5c.8.6 1.6.9 2.5.9s1.7-.3 2.5-.9"/><path d="m12 7 1.5-4 4 1"/><circle cx="18.5" cy="4.5" r="1.5"/>`, false},
		{Pinterest, CatSocial, "pin board design social", `<circle cx="12" cy="12" r="10"/><path d="M8 20l4-9"/><path d="M10.7 14c.4 1.2 1.5 2 2.8 2 2.5 0 4.5-2.2 4.5-5s-2.5-5-6-5-6 2.2-6 5c0 1.4.6 2.7 1.6 3.5"/>`, false},
		{Snapchat, CatSocial, "ghost social chat snap", `<path d="M12 3c-3 0-5 2-5 5.2v2.1c-.4.2-1 .3-1.5.2-.5-.1-.9.3-.7.8.2.5.9.9 1.7 1.1-.3 1.4-1.3 2.6-2.8 3.2-.5.2-.4.9.1 1.1.9.3 2 .5 2.6 1.2.4.5.9.8 1.6.7 1-.1 1.6.5 2.4.9.5.3 1.1.4 1.6.4s1.1-.1 1.6-.4c.8-.4 1.4-1 2.4-.9.7.1 1.2-.2 1.6-.7.6-.7 1.7-.9 2.6-1.2.5-.2.6-.9.1-1.1-1.5-.6-2.5-1.8-2.8-3.2.8-.2 1.5-.6 1.7-1.1.2-.5-.2-.9-.7-.8-.5.1-1.1 0-1.5-.2V8.2C17 5 15 3 12 3Z"/>`, false},
		{Spotify, CatSocial, "music audio stream podcast", `<circle cx="12" cy="12" r="10"/><path d="M7.5 9.5c3-.8 6.5-.5 9.2 1"/><path d="M8.3 13c2.5-.6 5.3-.3 7.5.8"/><path d="M9.2 16.2c1.9-.4 4-.2 5.7.6"/>`, false},
		{Slack, CatSocial, "work chat team social", `<rect width="3" height="8" x="13" y="2" rx="1.5"/><path d="M19 8.5V10h1.5A1.5 1.5 0 1 0 19 8.5"/><rect width="3" height="8" x="8" y="14" rx="1.5"/><path d="M5 15.5V14H3.5A1.5 1.5 0 1 0 5 15.5"/><rect width="8" height="3" x="14" y="13" rx="1.5"/><path d="M15.5 19H14v1.5a1.5 1.5 0 1 0 1.5-1.5"/><rect width="8" height="3" x="2" y="8" rx="1.5"/><path d="M8.5 5H10V3.5A1.5 1.5 0 1 0 8.5 5"/>`, false},
		{TikTok, CatSocial, "video reel social short", `<path d="M9 12a4 4 0 1 0 4 4V4a5 5 0 0 0 5 5"/>`, false},
		{Threads, CatSocial, "social meta text post", `<path d="M19 12c0-4.4-3.1-8-7-8-4.4 0-8 3.6-8 8s3.6 8 8 8c2.6 0 4.9-1.2 6.4-3.1"/><path d="M15.2 10.6C14.8 9 13.5 8 11.8 8c-2.1 0-3.5 1.4-3.5 3.6 0 2.1 1.4 3.4 3.3 3.4 1.9 0 3.4-1.2 3.6-3.1.1-.8-.3-1.4-1-1.6"/>`, false},
		{Twitch, CatSocial, "stream live gaming video", `<path d="M21 2H3v16h5v4l4-4h5l4-4V2zm-10 9V7m5 4V7"/>`, false},
		{Google, CatSocial, "search brand web social", `<path d="M12 12h8a8 8 0 1 1-2.3-5.7"/>`, false},
		{Apple, CatSocial, "ios mac brand phone", `<path d="M12 20.9c-1.7 0-2.2-1-4.1-1-1.9 0-2.6 1-4.1 1C2 20.9 1 17.5 1 14.3 1 10.7 3.3 8.8 5.6 8.8c1.5 0 2.6.9 3.4.9.8 0 2.1-.9 3.7-.9 1.6 0 3 .7 3.8 1.9-3.2 1.8-2.7 6.3.5 7.5-.7 1.8-1.7 2.7-3.1 2.7"/><path d="M12.5 3.5c.8-.9 2-1.5 3-1.5.1 1.2-.4 2.5-1.2 3.4-.8.9-2 1.6-3.1 1.5-.1-1.2.5-2.5 1.3-3.4z"/>`, false},
		{Android, CatSocial, "mobile os robot brand", `<path d="M4 16v-4a8 8 0 0 1 16 0v4"/><line x1="8" x2="6" y1="6" y2="3"/><line x1="16" x2="18" y1="6" y2="3"/><circle cx="9" cy="12" r="1"/><circle cx="15" cy="12" r="1"/><line x1="3" x2="21" y1="16" y2="16"/>`, false},
		{Microsoft, CatSocial, "windows brand os office", `<rect width="8" height="8" x="3" y="3"/><rect width="8" height="8" x="13" y="3"/><rect width="8" height="8" x="3" y="13"/><rect width="8" height="8" x="13" y="13"/>`, false},
		{Chrome, CatSocial, "browser web google", `<circle cx="12" cy="12" r="10"/><circle cx="12" cy="12" r="4"/><line x1="21.17" x2="12" y1="8" y2="8"/><line x1="3.95" x2="8.54" y1="6.06" y2="14"/><line x1="10.88" x2="15.46" y1="21.94" y2="14"/>`, false},
		{Amazon, CatSocial, "shopping ecommerce brand", `<path d="M3 16c4 3 12 3 18-1"/><path d="m18 13 3 2-1 3"/><path d="M9 11a3 3 0 1 1 6 0v2"/><path d="M15 9.5c-2.5-.5-6 .5-6 3 0 1.8 2 2.5 3.8 1.5"/>`, false},
		{Figma, CatSocial, "design ui tool brand", `<path d="M5 5.5A3.5 3.5 0 0 1 8.5 2H12v7H8.5A3.5 3.5 0 0 1 5 5.5z"/><path d="M12 2h3.5a3.5 3.5 0 1 1 0 7H12V2z"/><path d="M12 12.5a3.5 3.5 0 1 1 7 0 3.5 3.5 0 1 1-7 0z"/><path d="M5 19.5A3.5 3.5 0 0 1 8.5 16H12v3.5a3.5 3.5 0 1 1-7 0z"/><path d="M5 12.5A3.5 3.5 0 0 1 8.5 9H12v7H8.5A3.5 3.5 0 0 1 5 12.5z"/>`, false},
		{Notion, CatSocial, "notes docs workspace brand", `<rect width="18" height="18" x="3" y="3" rx="2"/><path d="M8 17V7l8 10V7"/>`, false},
		{Dribbble, CatSocial, "design portfolio social", `<circle cx="12" cy="12" r="10"/><path d="M19.13 5.09C15.22 9.14 10 10.44 2.25 10.94"/><path d="M21.75 12.84c-6.62-1.41-12.14 1-16.38 6.32"/><path d="M8.56 2.75c4.37 6 6 9.42 8 17.72"/>`, false},
		{ZoomMeet, CatSocial, "video call meeting work", `<rect width="14" height="12" x="2" y="6" rx="2"/><path d="m22 8-6 4 6 4V8z"/>`, false},
		{GitLab, CatSocial, "git dev repo brand", `<path d="m22 13.29-3.33-10a.42.42 0 0 0-.14-.18.38.38 0 0 0-.22-.11.39.39 0 0 0-.23.07.42.42 0 0 0-.14.18l-2.26 6.67H8.32L6.1 3.26a.42.42 0 0 0-.1-.18.38.38 0 0 0-.26-.08.39.39 0 0 0-.23.07.42.42 0 0 0-.14.18L2 13.29a.74.74 0 0 0 .27.83L12 21l9.69-6.88a.71.71 0 0 0 .31-.83Z"/>`, false},

		// Everyday Life: Transport & Travel (12)
		{Car, CatEveryday, "vehicle auto drive travel", `<path d="M19 17h2c.6 0 1-.4 1-1v-3c0-.9-.7-1.7-1.5-1.9C18.7 10.6 16 10 16 10s-1.3-1.4-2.2-2.3c-.5-.4-1.1-.7-1.8-.7H5c-.6 0-1.1.4-1.4.9l-1.4 2.9A3.7 3.7 0 0 0 2 12v4c0 .6.4 1 1 1h2"/><circle cx="7" cy="17" r="2"/><path d="M9 17h6"/><circle cx="17" cy="17" r="2"/>`, false},
		{Bike, CatEveryday, "bicycle cycle ride transport", `<circle cx="18.5" cy="17.5" r="3.5"/><circle cx="5.5" cy="17.5" r="3.5"/><circle cx="15" cy="5" r="1"/><path d="M12 17.5V14l-3-3 4-3 2 3h2"/>`, false},
		{Bus, CatEveryday, "transit travel public", `<path d="M8 6v6"/><path d="M15 6v6"/><path d="M2 12h19.6"/><path d="M18 18h3s.5-1.7.8-2.8c.1-.4.2-.8.2-1.2 0-.4-.1-.8-.2-1.2l-1.4-5C20.1 6.8 19.1 6 18 6H4a2 2 0 0 0-2 2v10h3"/><circle cx="7" cy="18" r="2"/><path d="M9 18h5"/><circle cx="16" cy="18" r="2"/>`, false},
		{Train, CatEveryday, "rail metro travel india", `<rect width="16" height="16" x="4" y="3" rx="2"/><path d="M4 11h16"/><path d="M12 3v8"/><path d="m8 19-2 3"/><path d="m18 22-2-3"/><path d="M8 15h.01"/><path d="M16 15h.01"/>`, false},
		{Plane, CatEveryday, "flight airport travel", `<path d="M17.8 19.2 16 11l3.5-3.5C21 6 21.5 4 21 3c-1-.5-3 0-4.5 1.5L13 8 4.8 6.2c-.5-.1-.9.1-1.1.5l-.3.5c-.2.5-.1 1 .3 1.3L9 12l-2 3H4l-1 1 3 2 2 3 1-1v-3l3-2 3.5 5.3c.3.4.8.5 1.3.3l.5-.2c.4-.3.6-.7.5-1.2z"/>`, false},
		{Ship, CatEveryday, "boat ferry sea travel", `<path d="M2 21c.6.5 1.2 1 2.5 1 2.5 0 2.5-2 5-2 1.3 0 1.9.5 2.5 1 .6.5 1.2 1 2.5 1 2.5 0 2.5-2 5-2 1.3 0 1.9.5 2.5 1"/><path d="M19.38 20A11.6 11.6 0 0 0 21 14l-9-4-9 4c0 2.9.94 5.34 2.81 7.76"/><path d="M19 13V7a2 2 0 0 0-2-2H7a2 2 0 0 0-2 2v6"/><path d="M12 10v4"/><path d="M12 2v3"/>`, false},
		{Truck, CatEveryday, "delivery shipping logistics", `<path d="M14 18V6a2 2 0 0 0-2-2H4a2 2 0 0 0-2 2v11a1 1 0 0 0 1 1h2"/><path d="M15 18H9"/><path d="M19 18h2a1 1 0 0 0 1-1v-3.65a1 1 0 0 0-.22-.624l-3.48-4.35A1 1 0 0 0 17.52 8H14"/><circle cx="17" cy="18" r="2"/><circle cx="7" cy="18" r="2"/>`, false},
		{Fuel, CatEveryday, "petrol diesel gas pump", `<line x1="3" x2="15" y1="22" y2="22"/><line x1="4" x2="14" y1="9" y2="9"/><path d="M14 22V4a2 2 0 0 0-2-2H6a2 2 0 0 0-2 2v18"/><path d="M14 13h2a2 2 0 0 1 2 2v2a2 2 0 0 0 2 2 2 2 0 0 0 2-2V9.83a2 2 0 0 0-.59-1.42L18 5"/>`, false},
		{Parking, CatEveryday, "car park lot", `<rect width="18" height="18" x="3" y="3" rx="2"/><path d="M9 17V7h4a3 3 0 0 1 0 6H9"/>`, false},
		{CompassNav, CatEveryday, "gps direction arrow", `<polygon points="3 11 22 2 13 21 11 13 3 11"/>`, false},
		{MapIcon, CatEveryday, "route location geography", `<path d="M14.106 5.553a2 2 0 0 0 1.788 0l3.659-1.83A1 1 0 0 1 21 4.619v12.764a1 1 0 0 1-.553.894l-4.553 2.277a2 2 0 0 1-1.788 0l-4.212-2.106a2 2 0 0 0-1.788 0l-3.659 1.83A1 1 0 0 1 3 19.381V6.618a1 1 0 0 1 .553-.894l4.553-2.277a2 2 0 0 1 1.788 0z"/><path d="M15 5.764v15"/><path d="M9 3.236v15"/>`, false},
		{Luggage, CatEveryday, "suitcase bag trip", `<path d="M6 20a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h12a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2"/><path d="M8 18V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v14"/><path d="M10 20h4"/><circle cx="16" cy="20" r="2"/><circle cx="8" cy="20" r="2"/>`, false},

		// Everyday Life: Health & Medical (8)
		{Hospital, CatEveryday, "clinic doctor medical", `<path d="M12 6v4"/><path d="M14 14h-4"/><path d="M14 18h-4"/><path d="M14 8h-4"/><path d="M18 12h2a2 2 0 0 1 2 2v6a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2v-9a2 2 0 0 1 2-2h2"/><path d="M18 22V4a2 2 0 0 0-2-2H8a2 2 0 0 0-2 2v18"/>`, false},
		{HeartPulse, CatEveryday, "health ecg fitness", `<path d="M19 14c1.49-1.46 3-3.21 3-5.5A5.5 5.5 0 0 0 16.5 3c-1.76 0-3 .5-4.5 2-1.5-1.5-2.74-2-4.5-2A5.5 5.5 0 0 0 2 8.5c0 2.3 1.5 4.05 3 5.5l7 7Z"/><path d="M3.22 12H9.5l.5-1 2 4.5 2-7 1.5 3.5h5.27"/>`, false},
		{Pill, CatEveryday, "medicine tablet pharmacy", `<path d="m10.5 20.5 10-10a4.95 4.95 0 1 0-7-7l-10 10a4.95 4.95 0 1 0 7 7Z"/><path d="m8.5 8.5 7 7"/>`, false},
		{Stethoscope, CatEveryday, "doctor medical checkup", `<path d="M11 2v2"/><path d="M5 2v2"/><path d="M5 3H4a2 2 0 0 0-2 2v4a6 6 0 0 0 12 0V5a2 2 0 0 0-2-2h-1"/><path d="M8 15a6 6 0 0 0 12 0v-3"/><circle cx="20" cy="10" r="2"/>`, false},
		{Thermometer, CatEveryday, "fever temp weather", `<path d="M14 4v10.54a4 4 0 1 1-4 0V4a2 2 0 0 1 4 0Z"/>`, false},
		{FirstAid, CatEveryday, "medical kit emergency", `<rect width="20" height="14" x="2" y="7" rx="2" ry="2"/><path d="M16 21V5a2 2 0 0 0-2-2h-4a2 2 0 0 0-2 2v16"/><path d="M12 11v6"/><path d="M9 14h6"/>`, false},
		{Activity, CatEveryday, "pulse fitness chart", `<path d="M22 12h-2.48a2 2 0 0 0-1.93 1.46l-2.35 8.36a.25.25 0 0 1-.48 0L9.24 2.18a.25.25 0 0 0-.48 0l-2.35 8.36A2 2 0 0 1 4.49 12H2"/>`, false},
		{Syringe, CatEveryday, "vaccine injection medical", `<path d="m18 2 4 4"/><path d="m17 7 3-3"/><path d="M19 9 8.7 19.3c-1 1-2.5 1-3.4 0l-.6-.6c-1-1-1-2.5 0-3.4L15 5"/><path d="m9 11 4 4"/><path d="m5 19-3 3"/><path d="m14 4 6 6"/>`, false},

		// Everyday Life: Food, Drink & Shopping (10)
		{Coffee, CatEveryday, "tea chai cafe drink", `<path d="M10 2v2"/><path d="M14 2v2"/><path d="M16 8a1 1 0 0 1 1 1v8a4 4 0 0 1-4 4H7a4 4 0 0 1-4-4V9a1 1 0 0 1 1-1h14a4 4 0 1 1 0 8h-1"/><path d="M6 2v2"/>`, false},
		{Utensils, CatEveryday, "food restaurant dining", `<path d="M3 2v7c0 1.1.9 2 2 2h4a2 2 0 0 0 2-2V2"/><path d="M7 2v20"/><path d="M21 15V2a5 5 0 0 0-5 5v6c0 1.1.9 2 2 2h3Zm0 0v7"/>`, false},
		{Pizza, CatEveryday, "food slice snack", `<path d="M15 11h.01"/><path d="M11 15h.01"/><path d="M16 16h.01"/><path d="m2 16 20 6-6-20A20 20 0 0 0 2 16"/><path d="M5.71 17.11a17.04 17.04 0 0 1 11.4-11.4"/>`, false},
		{Cake, CatEveryday, "birthday party bakery", `<path d="M20 21v-8a2 2 0 0 0-2-2H6a2 2 0 0 0-2 2v8"/><path d="M4 16s.5-1 2-1 2.5 2 4 2 2.5-2 4-2 2.5 2 4 2 2-1 2-1"/><path d="M2 21h20"/><path d="M7 8v3"/><path d="M12 8v3"/><path d="M17 8v3"/><path d="M7 4h.01"/><path d="M12 4h.01"/><path d="M17 4h.01"/>`, false},
		{Wine, CatEveryday, "drink glass bar", `<path d="M8 22h8"/><path d="M7 10h10"/><path d="M12 15v7"/><path d="M12 15a5 5 0 0 0 5-5c0-2-.5-4-2-8H9c-1.5 4-2 6-2 8a5 5 0 0 0 5 5Z"/>`, false},
		{AppleFruit, CatEveryday, "fruit food healthy", `<path d="M12 20.94c1.5 0 2.75 1.06 4 1.06 3 0 6-8 6-12.22A4.91 4.91 0 0 0 17 5c-2.22 0-4 1.44-5 2-1-.56-2.78-2-5-2a4.9 4.9 0 0 0-5 4.78C2 14 5 22 8 22c1.25 0 2.5-1.06 4-1.06Z"/><path d="M10 2c1 .5 2 2 2 5"/>`, false},
		{ShoppingBasket, CatEveryday, "grocery market buy", `<path d="m15 11-1 9"/><path d="m19 11-4-7"/><path d="M2 11h20"/><path d="m3.5 11 1.6 7.4a2 2 0 0 0 2 1.6h9.8a2 2 0 0 0 2-1.6l1.7-7.4"/><path d="M4.5 15.5h15"/><path d="m5 11 4-7"/><path d="m9 11 1 9"/>`, false},
		{Store, CatEveryday, "shop retail market", `<path d="m2 7 4.41-4.41A2 2 0 0 1 7.83 2h8.34a2 2 0 0 1 1.42.59L22 7"/><path d="M4 12v8a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-8"/><path d="M15 22v-4a2 2 0 0 0-2-2h-2a2 2 0 0 0-2 2v4"/><path d="M2 7h20"/>`, false},
		{Gift, CatEveryday, "present reward birthday", `<rect x="3" y="8" width="18" height="4" rx="1"/><path d="M12 8v13"/><path d="M19 12v7a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2v-7"/><path d="M7.5 8a2.5 2.5 0 0 1 0-5A4.8 8 0 0 1 12 8a4.8 8 0 0 1 4.5-5 2.5 2.5 0 0 1 0 5"/>`, false},
		{Ticket, CatEveryday, "movie event pass coupon", `<path d="M2 9a3 3 0 0 1 0 6v2a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-2a3 3 0 0 1 0-6V7a2 2 0 0 0-2-2H4a2 2 0 0 0-2 2Z"/><path d="M13 5v2"/><path d="M13 17v2"/><path d="M13 11v2"/>`, false},

		// Everyday Life: Home, Appliances & Furniture (10)
		{Lamp, CatEveryday, "light bulb home power", `<path d="M8 2h8l4 10H4L8 2Z"/><path d="M12 12v6"/><path d="M8 22v-2c0-1.1.9-2 2-2h4a2 2 0 0 1 2 2v2H8Z"/>`, false},
		{Fan, CatEveryday, "cooling ac home", `<path d="M10.827 16.379a6.082 6.082 0 0 1-8.618-7.002l5.412 1.45a6.082 6.082 0 0 1 7.002-8.618l-1.45 5.412a6.082 6.082 0 0 1 8.618 7.002l-5.412-1.45a6.082 6.082 0 0 1-7.002 8.618l1.45-5.412Z"/><path d="M12 12v.01"/>`, false},
		{Tv, CatEveryday, "television media home", `<rect width="20" height="15" x="2" y="7" rx="2" ry="2"/><polyline points="17 2 12 7 7 2"/>`, false},
		{Bed, CatEveryday, "hotel sleep home room", `<path d="M2 4v16"/><path d="M2 8h18a2 2 0 0 1 2 2v10"/><path d="M2 17h20"/><path d="M6 8v9"/>`, false},
		{Sofa, CatEveryday, "furniture living home", `<path d="M20 9V6a2 2 0 0 0-2-2H6a2 2 0 0 0-2 2v3"/><path d="M2 11v5a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-5a2 2 0 0 0-4 0v2H6v-2a2 2 0 0 0-4 0Z"/><path d="M4 18v2"/><path d="M20 18v2"/>`, false},
		{DoorOpen, CatEveryday, "exit entry room", `<path d="M13 4h3a2 2 0 0 1 2 2v14"/><path d="M2 20h3"/><path d="M13 20h9"/><path d="M10 12v.01"/><path d="M13 4.562v16.157a1 1 0 0 1-1.242.97L5 20V5.562a2 2 0 0 1 1.515-1.94l4-1A2 2 0 0 1 13 4.561Z"/>`, false},
		{Plug, CatEveryday, "electricity socket power", `<path d="M12 22v-5"/><path d="M9 8V2"/><path d="M15 8V2"/><path d="M18 8v5a4 4 0 0 1-4 4h-4a4 4 0 0 1-4-4V8Z"/>`, false},
		{KeyRound, CatEveryday, "home access key", `<path d="M2.586 17.414A2 2 0 0 0 2 18.828V21a1 1 0 0 0 1 1h3a1 1 0 0 0 1-1v-1a1 1 0 0 1 1-1h1a1 1 0 0 0 1-1v-1a1 1 0 0 1 1-1h.172a2 2 0 0 0 1.414-.586l.814-.814a6.5 6.5 0 1 0-4-4z"/><circle cx="16.5" cy="7.5" r=".5" fill="currentColor"/>`, false},
		{TrashRecycle, CatEveryday, "eco environment green", `<path d="M7 19H4.815a1.83 1.83 0 0 1-1.57-.881 1.785 1.785 0 0 1-.004-1.784L7.196 9.5"/><path d="M11 19h8.2a1.8 1.8 0 0 0 1.55-.89 1.78 1.78 0 0 0 0-1.77L18.43 12"/><path d="m14 16-3 3 3 3"/><path d="M8.293 13.596 7.196 9.5 3.1 10.598"/><path d="m9.344 5.811 1.093-1.892A1.83 1.83 0 0 1 11.985 3a1.784 1.784 0 0 1 1.546.888l3.943 6.843"/><path d="m13.378 9.633 4.096 1.098 1.097-4.096"/>`, false},
		{Gamepad, CatEveryday, "game controller play", `<line x1="6" x2="10" y1="11" y2="11"/><line x1="8" x2="8" y1="9" y2="13"/><line x1="15" x2="15.01" y1="12" y2="12"/><line x1="18" x2="18.01" y1="10" y2="10"/><path d="M17.32 5H6.68a4 4 0 0 0-3.978 3.59c-.006.052-.01.101-.017.152C2.604 9.416 2 14.456 2 16a3 3 0 0 0 3 3c1 0 1.5-.5 2-1l1.414-1.414A2 2 0 0 1 9.828 16h4.344a2 2 0 0 1 1.414.586L17 18c.5.5 1 1 2 1a3 3 0 0 0 3-3c0-1.545-.604-6.584-.685-7.258-.007-.05-.011-.1-.017-.151A4 4 0 0 0 17.32 5z"/>`, false},

		// Everyday Life: Work, Education & Buildings (10)
		{Book, CatEveryday, "study library read", `<path d="M4 19.5v-15A2.5 2.5 0 0 1 6.5 2H19a1 1 0 0 1 1 1v18a1 1 0 0 1-1 1H6.5a1 1 0 0 1 0-5H20"/>`, false},
		{BookOpen, CatEveryday, "education reading docs", `<path d="M12 7v14"/><path d="M3 18a1 1 0 0 1-1-1V4a1 1 0 0 1 1-1h5a4 4 0 0 1 4 4 4 4 0 0 1 4-4h5a1 1 0 0 1 1 1v13a1 1 0 0 1-1 1h-6a3 3 0 0 0-3 3 3 3 0 0 0-3-3z"/>`, false},
		{GraduationCap, CatEveryday, "college school degree", `<path d="M21.42 10.922a1 1 0 0 0-.019-1.838L12.83 5.18a2 2 0 0 0-1.66 0L2.6 9.08a1 1 0 0 0 0 1.832l8.57 3.908a2 2 0 0 0 1.66 0z"/><path d="M22 10v6"/><path d="M6 12.5V16a6 3 0 0 0 12 0v-3.5"/>`, false},
		{School, CatEveryday, "education campus building", `<path d="M14 22v-4a2 2 0 1 0-4 0v4"/><path d="m18 10 3.447 1.724a1 1 0 0 1 .553.894V20a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2v-7.382a1 1 0 0 1 .553-.894L6 10"/><path d="M18 5v17"/><path d="m4 6 7.106-3.553a2 2 0 0 1 1.788 0L20 6"/><path d="M6 5v17"/><circle cx="12" cy="9" r="2"/>`, false},
		{Briefcase, CatEveryday, "work office job", `<path d="M16 20V4a2 2 0 0 0-2-2h-4a2 2 0 0 0-2 2v16"/><rect width="20" height="14" x="2" y="6" rx="2"/>`, false},
		{Building, CatEveryday, "office tower company", `<rect width="16" height="20" x="4" y="2" rx="2" ry="2"/><path d="M9 22v-4h6v4"/><path d="M8 6h.01"/><path d="M16 6h.01"/><path d="M12 6h.01"/><path d="M12 10h.01"/><path d="M12 14h.01"/><path d="M16 10h.01"/><path d="M16 14h.01"/><path d="M8 10h.01"/><path d="M8 14h.01"/>`, false},
		{Factory, CatEveryday, "industry plant manufacturing", `<path d="M2 20a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2V8l-7 5V8l-7 5V4a2 2 0 0 0-2-2H4a2 2 0 0 0-2 2Z"/><path d="M17 18h1"/><path d="M12 18h1"/><path d="M7 18h1"/>`, false},
		{Newspaper, CatEveryday, "news press article", `<path d="M4 22h16a2 2 0 0 0 2-2V4a2 2 0 0 0-2-2H8a2 2 0 0 0-2 2v16a2 2 0 0 1-2 2Zm0 0a2 2 0 0 1-2-2v-9c0-1.1.9-2 2-2h2"/><path d="M18 14h-8"/><path d="M15 18h-5"/><path d="M10 6h8v4h-8V6Z"/>`, false},
		{Megaphone, CatEveryday, "announcement marketing", `<path d="m3 11 18-5v12L3 14v-3z"/><path d="M11.6 16.8a3 3 0 1 1-5.8-1.6"/>`, false},
		{Award, CatEveryday, "medal ribbon certificate", `<path d="m15.477 12.89 1.515 8.526a.5.5 0 0 1-.81.47l-3.58-2.687a1 1 0 0 0-1.197 0l-3.586 2.686a.5.5 0 0 1-.81-.469l1.514-8.526"/><circle cx="12" cy="8" r="6"/>`, false},

		// Everyday Life: Tools & Weather / Nature (16)
		{Hammer, CatEveryday, "repair build tool", `<path d="m15 12-8.373 8.373a1 1 0 1 1-3-3L12 9"/><path d="m18 15 4-4"/><path d="m21.5 11.5-1.914-1.914A2 2 0 0 1 19 8.172V7l-2.26-2.26a6 6 0 0 0-4.202-1.756L9 2.96l.92.82A6.18 6.18 0 0 1 12 8.4V10l2 2h1.172a2 2 0 0 1 1.414.586L18.5 14.5"/>`, false},
		{Wrench, CatEveryday, "fix settings repair tool", `<path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/>`, false},
		{Paintbrush, CatEveryday, "art draw color", `<path d="m14.622 17.897-10.68-2.913"/><path d="M18.376 2.622a1 1 0 1 1 3.002 3.002L17.36 9.643a.5.5 0 0 0 0 .707l.944.944a2.41 2.41 0 0 1 0 3.408l-.944.944a.5.5 0 0 1-.707 0L8.354 7.348a.5.5 0 0 1 0-.707l.944-.944a2.41 2.41 0 0 1 3.408 0l.944.944a.5.5 0 0 0 .707 0z"/><path d="M9 8c-1.804 2.71-3.97 3.46-6.583 3.948a.507.507 0 0 0-.302.819l7.32 8.883a1 1 0 0 0 1.185.204C12.735 20.405 16 16.792 16 15"/>`, false},
		{Ruler, CatEveryday, "measure dimension scale", `<path d="M21.3 15.3a2.4 2.4 0 0 1 0 3.4l-2.6 2.6a2.4 2.4 0 0 1-3.4 0L2.7 8.7a2.41 2.41 0 0 1 0-3.4l2.6-2.6a2.41 2.41 0 0 1 3.4 0Z"/><path d="m14.5 12.5 2-2"/><path d="m11.5 9.5 2-2"/><path d="m8.5 6.5 2-2"/><path d="m17.5 15.5 2-2"/>`, false},
		{Umbrella, CatEveryday, "rain monsoon weather", `<path d="M22 12a10.06 10.06 1 0 0-20 0Z"/><path d="M12 12v8a2 2 0 0 0 4 0"/><path d="M12 2v1"/>`, false},
		{CloudRain, CatEveryday, "monsoon weather rain", `<path d="M4 14.899A7 7 0 1 1 15.71 8h1.79a4.5 4.5 0 0 1 2.5 8.242"/><path d="M16 14v6"/><path d="M8 14v6"/><path d="M12 16v6"/>`, false},
		{CloudSun, CatEveryday, "weather partly cloudy", `<path d="M12 2v2"/><path d="m4.93 4.93 1.41 1.41"/><path d="M20 12h2"/><path d="m19.07 4.93-1.41 1.41"/><path d="M15.947 12.65a4 4 0 0 0-5.925-4.128"/><path d="M13 22H7a5 5 0 1 1 4.9-6H13a3 3 0 0 1 0 6Z"/>`, false},
		{Snowflake, CatEveryday, "winter cold weather", `<line x1="2" x2="22" y1="12" y2="12"/><line x1="12" x2="12" y1="2" y2="22"/><path d="m20 16-4-4 4-4"/><path d="m4 8 4 4-4 4"/><path d="m16 4-4 4-4-4"/><path d="m8 20 4-4 4 4"/>`, false},
		{Wind, CatEveryday, "air breeze weather", `<path d="M12.8 19.6A2 2 0 1 0 14 16H2"/><path d="M17.5 8a2.5 2.5 0 1 1 2 4H2"/><path d="M9.8 4.4A2 2 0 1 1 11 8H2"/>`, false},
		{Sunrise, CatEveryday, "morning sun weather", `<path d="M12 2v8"/><path d="m4.93 10.93 1.41 1.41"/><path d="M2 18h2"/><path d="M20 18h2"/><path d="m19.07 10.93-1.41 1.41"/><path d="M22 22H2"/><path d="m8 6 4-4 4 4"/><path d="M16 18a4 4 0 0 0-8 0"/>`, false},
		{Sunset, CatEveryday, "evening dusk weather", `<path d="M12 10V2"/><path d="m4.93 10.93 1.41 1.41"/><path d="M2 18h2"/><path d="M20 18h2"/><path d="m19.07 10.93-1.41 1.41"/><path d="M22 22H2"/><path d="m16 6-4 4-4-4"/><path d="M16 18a4 4 0 0 0-8 0"/>`, false},
		{Leaf, CatEveryday, "nature eco plant", `<path d="M11 20A7 7 0 0 1 9.8 6.1C15.5 5 17 4.48 19 2c1 2 2 4.18 2 8 0 5.5-4.78 10-10 10Z"/><path d="M2 21c0-3 1.85-5.36 5.08-6C9.5 14.52 12 13 13 12"/>`, false},
		{Tree, CatEveryday, "forest nature park", `<path d="M12 22v-7"/><path d="M17 15a5 5 0 0 0-10 0Z"/><path d="M16 10a4 4 0 0 0-8 0Z"/><path d="M15 6a3 3 0 0 0-6 0Z"/>`, false},
		{Flower, CatEveryday, "garden bloom nature", `<circle cx="12" cy="12" r="3"/><path d="M12 16.5A4.5 4.5 0 1 1 7.5 12 4.5 4.5 0 1 1 12 7.5a4.5 4.5 0 1 1 4.5 4.5 4.5 4.5 0 1 1-4.5 4.5"/>`, false},
		{Sprout, CatEveryday, "farm grow agriculture", `<path d="M7 20h10"/><path d="M10 20c5.5-2.5.8-6.4 3-10"/><path d="M9.5 9.4c1.1.8 1.8 2.2 2.3 3.7-2 .4-3.5.4-4.8-.3-1.2-.6-2.3-1.9-3-4.2 2.8-.5 4.4 0 5.5.8z"/><path d="M14.1 6a7 7 0 0 0-1.1 4c1.9-.1 3.3-.6 4.3-1.4 1-1 1.6-2.3 1.7-4.6-2.7.1-4 1-4.9 2z"/>`, false},
		{Droplet, CatEveryday, "water blood rain", `<path d="M12 22a7 7 0 0 0 7-7c0-2-1-3.9-3-5.5s-3.5-4-4-6.5c-.5 2.5-2 4.9-4 6.5C6 11.1 5 13 5 15a7 7 0 0 0 7 7z"/>`, false},

		// Everyday Life: Time, Security & Identity (10)
		{Watch, CatEveryday, "time smartwear wrist", `<circle cx="12" cy="12" r="6"/><polyline points="12 10 12 12 13 13"/><path d="m16.13 7.66-.81-4.05a2 2 0 0 0-2-1.61h-2.68a2 2 0 0 0-2 1.61l-.78 4.05"/><path d="m7.88 16.36.8 4a2 2 0 0 0 2 1.61h2.72a2 2 0 0 0 2-1.61l.81-4.05"/>`, false},
		{AlarmClock, CatEveryday, "wake timer reminder", `<circle cx="12" cy="13" r="8"/><path d="M12 9v4l2 2"/><path d="M5 3 2 6"/><path d="m22 6-3-3"/><path d="M6.38 18.7 4 21"/><path d="M17.64 18.67 20 21"/>`, false},
		{Timer, CatEveryday, "stopwatch countdown", `<line x1="10" x2="14" y1="2" y2="2"/><line x1="12" x2="15" y1="14" y2="11"/><circle cx="12" cy="14" r="8"/>`, false},
		{Hourglass, CatEveryday, "wait pending loading", `<path d="M5 22h14"/><path d="M5 2h14"/><path d="M17 22v-4.172a2 2 0 0 0-.586-1.414L12 12l-4.414 4.414A2 2 0 0 0 7 17.828V22"/><path d="M7 2v4.172a2 2 0 0 0 .586 1.414L12 12l4.414-4.414A2 2 0 0 0 17 6.172V2"/>`, false},
		{Fingerprint, CatEveryday, "biometric auth aadhaar", `<path d="M12 10a2 2 0 0 0-2 2c0 1.02-.1 2.51-.26 4"/><path d="M14 13.12c0 2.38 0 6.38-1 8.88"/><path d="M17.29 21.02c.12-.6.43-2.3.5-3.02"/><path d="M2 12a10 10 0 0 1 18-6"/><path d="M2 16h.01"/><path d="M21.8 16c.2-2 .131-5.354 0-6"/><path d="M5 19.5C5.5 18 6 15 6 12a6 6 0 0 1 .34-2"/><path d="M8.65 22c.21-.66.45-1.32.57-2"/><path d="M9 6.8a6 6 0 0 1 9 5.2v2"/>`, false},
		{IdCard, CatEveryday, "identity kyc aadhaar pan", `<path d="M16 10h2"/><path d="M16 14h2"/><path d="M6.17 15a3 3 0 0 1 5.66 0"/><circle cx="9" cy="11" r="2"/><rect x="2" y="5" width="20" height="14" rx="2"/>`, false},
		{BadgeCheck, CatEveryday, "verified official blue tick", `<path d="M3.85 8.62a4 4 0 0 1 4.78-4.77 4 4 0 0 1 6.74 0 4 4 0 0 1 4.78 4.78 4 4 0 0 1 0 6.74 4 4 0 0 1-4.77 4.78 4 4 0 0 1-6.75 0 4 4 0 0 1-4.78-4.77 4 4 0 0 1 0-6.76Z"/><path d="m9 12 2 2 4-4"/>`, false},
		{Handshake, CatEveryday, "deal partner agreement", `<path d="m11 17 2 2a1 1 0 1 0 3-3"/><path d="m14 14 2.5 2.5a1 1 0 1 0 3-3l-3.88-3.88a3 3 0 0 0-4.24 0l-.88.88a1 1 0 1 1-3-3l2.81-2.81a5.79 5.79 0 0 1 7.06-.87l.47.28a2 2 0 0 0 1.42.25L21 4"/><path d="m21 3 1 11h-2"/><path d="M3 3 2 14l6.5 6.5a1 1 0 1 0 3-3"/><path d="M3 4h8"/>`, false},
		{PawPrint, CatEveryday, "pet animal dog cat", `<circle cx="11" cy="4" r="2"/><circle cx="18" cy="8" r="2"/><circle cx="20" cy="16" r="2"/><path d="M9 10a5 5 0 0 1 5 5v3.5a3.5 3.5 0 0 1-6.84 1.045Q6.52 17.48 4.46 16.84A3.5 3.5 0 0 1 5.5 10Z"/>`, false},
		{Smile, CatEveryday, "happy emoji feedback", `<circle cx="12" cy="12" r="10"/><path d="M8 14s1.5 2 4 2 4-2 4-2"/><line x1="9" x2="9.01" y1="9" y2="9"/><line x1="15" x2="15.01" y1="9" y2="9"/>`, false},
	}
	for _, m := range list {
		Register(m)
	}
}
