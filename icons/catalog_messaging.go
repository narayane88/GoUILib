package icons

// Dedicated WhatsApp, Real-Time Messaging, Multi-Domain Webhooks & RBAC Symbols (added in v4.3.0).
const (
	ReadReceipt        Name = "read-receipt"
	UnreadDot          Name = "unread-dot"
	BroadcastChannel   Name = "broadcast-channel"
	CommunityGroup     Name = "community-group"
	QRScan             Name = "qr-scan"
	PhonePair          Name = "phone-pair"
	InteractiveButtons Name = "interactive-buttons"
	CatalogBag         Name = "catalog-bag"
	DisappearingTimer  Name = "disappearing-timer"
	StickerSmile       Name = "sticker-smile"
	LivePulse          Name = "live-pulse"
	WebhookRouter      Name = "webhook-router"
	DomainGlobe        Name = "domain-globe"
	ReplayClock        Name = "replay-clock"
	RoleShield         Name = "role-shield"
	PermissionMatrix   Name = "permission-matrix"
)

func registerCatalogMessaging() {
	list := []Meta{
		{
			Name:     ReadReceipt,
			Category: CatCommunication,
			Tags:     "whatsapp read receipt blue ticks double check seen mark read",
			Body:     `<path d="M1.5 12.5 5.5 16.5 14 7.5"/><path d="M7.5 16.5 11.5 16.5 22.5 5.5"/><path d="M11 16.5 20.5 6.5"/>`,
		},
		{
			Name:     UnreadDot,
			Category: CatCommunication,
			Tags:     "unread message notification chat dot badge inbox",
			Body:     `<path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h9"/><circle cx="19" cy="5" r="3"/>`,
		},
		{
			Name:     BroadcastChannel,
			Category: CatCommunication,
			Tags:     "whatsapp channel newsletter broadcast megaphone announcement",
			Body:     `<path d="M3 11v2a1 1 0 0 0 1 1h2l5 4V6L6 10H4a1 1 0 0 0-1 1z"/><path d="M15.5 8.5a5 5 0 0 1 0 7"/><path d="M18.5 5.5a9 9 0 0 1 0 13"/>`,
		},
		{
			Name:     CommunityGroup,
			Category: CatCommunication,
			Tags:     "whatsapp community group members subgroup participants",
			Body:     `<circle cx="9" cy="7" r="3"/><path d="M3 20v-2a4 4 0 0 1 4-4h4a4 4 0 0 1 4 4v2"/><circle cx="17.5" cy="8.5" r="2.5"/><path d="M17.5 14a3.5 3.5 0 0 1 3.5 3.5V20"/>`,
		},
		{
			Name:     QRScan,
			Category: CatControls,
			Tags:     "qr scan link device whatsapp pairing camera frame",
			Body:     `<path d="M3 7V5a2 2 0 0 1 2-2h2"/><path d="M17 3h2a2 2 0 0 1 2 2v2"/><path d="M21 17v2a2 2 0 0 1-2 2h-2"/><path d="M7 21H5a2 2 0 0 1-2-2v-2"/><rect x="7" y="7" width="4" height="4"/><rect x="13" y="7" width="4" height="4"/><rect x="7" y="13" width="4" height="4"/><path d="M14 14h3v3h-3z"/>`,
		},
		{
			Name:     PhonePair,
			Category: CatCommunication,
			Tags:     "phone pairing code link device mobile otp whatsapp",
			Body:     `<rect x="5" y="2" width="14" height="20" rx="2"/><path d="M9 7h6"/><path d="M9 11h6"/><path d="M11 16h2"/><circle cx="12" cy="18.5" r="0.7"/>`,
		},
		{
			Name:     InteractiveButtons,
			Category: CatCommunication,
			Tags:     "interactive buttons quick reply cta flow carousel list whatsapp",
			Body:     `<rect x="3" y="3" width="18" height="10" rx="2"/><path d="M7 8h10"/><rect x="3" y="16" width="8" height="5" rx="1.5"/><rect x="13" y="16" width="8" height="5" rx="1.5"/>`,
		},
		{
			Name:     CatalogBag,
			Category: CatBusiness,
			Tags:     "whatsapp business catalog product collection store shop cart",
			Body:     `<path d="M6 7h12l1.5 13h-15L6 7z"/><path d="M9 7V5a3 3 0 0 1 6 0v2"/><path d="M9.5 12.5h5"/><path d="M12 10v5"/>`,
		},
		{
			Name:     DisappearingTimer,
			Category: CatCommunication,
			Tags:     "disappearing messages ephemeral timer privacy expire clock",
			Body:     `<path d="M12 3a9 9 0 1 1-7.8 4.5"/><path d="M12 7v5l3 2"/><path d="M3 4v4h4"/>`,
		},
		{
			Name:     StickerSmile,
			Category: CatMedia,
			Tags:     "sticker webp emoji animated whatsapp reaction",
			Body:     `<path d="M15.5 3H6a3 3 0 0 0-3 3v12a3 3 0 0 0 3 3h12a3 3 0 0 0 3-3V8.5L15.5 3z"/><path d="M15 3v6h6"/><circle cx="9.5" cy="11.5" r="1"/><circle cx="14.5" cy="11.5" r="1"/><path d="M9.5 15.5a3.5 3.5 0 0 0 5 0"/>`,
		},
		{
			Name:     LivePulse,
			Category: CatTechAI,
			Tags:     "live realtime sse websocket stream telemetry pulse heartbeat",
			Body:     `<path d="M2 12h4l2.5-6 4 12 3-8 2 2H22"/>`,
		},
		{
			Name:     WebhookRouter,
			Category: CatTechAI,
			Tags:     "webhook multi domain router fanout event hub hypermesh",
			Body:     `<circle cx="5" cy="12" r="2.5"/><circle cx="19" cy="5" r="2.5"/><circle cx="19" cy="12" r="2.5"/><circle cx="19" cy="19" r="2.5"/><path d="M7.5 12h9"/><path d="M7.2 10.6 16.8 6.2"/><path d="M7.2 13.4 16.8 17.8"/>`,
		},
		{
			Name:     DomainGlobe,
			Category: CatTechAI,
			Tags:     "domain external server webhook url integration cloud endpoint",
			Body:     `<circle cx="12" cy="12" r="9"/><path d="M3.6 9h16.8"/><path d="M3.6 15h16.8"/><path d="M12 3a14 14 0 0 1 0 18"/><path d="M12 3a14 14 0 0 0 0 18"/>`,
		},
		{
			Name:     ReplayClock,
			Category: CatTechAI,
			Tags:     "replay retry dead letter queue dlq webhook history time travel",
			Body:     `<path d="M3 12a9 9 0 1 0 2.6-6.4L3 8"/><path d="M3 3v5h5"/><polygon points="10.5 9 16 12 10.5 15 10.5 9"/>`,
		},
		{
			Name:     RoleShield,
			Category: CatBusiness,
			Tags:     "rbac role shield access control security owner admin staff",
			Body:     `<path d="M12 2 4 5v6c0 5.2 3.4 9.6 8 11 4.6-1.4 8-5.8 8-11V5l-8-3z"/><circle cx="12" cy="10" r="2.5"/><path d="M8.5 16.5a4 4 0 0 1 7 0"/>`,
		},
		{
			Name:     PermissionMatrix,
			Category: CatBusiness,
			Tags:     "rbac permission matrix grid access control checkboxes scope",
			Body:     `<rect x="3" y="3" width="18" height="18" rx="2"/><path d="M3 9h18"/><path d="M3 15h18"/><path d="M9 3v18"/><path d="M15 3v18"/><path d="M11 11.8l1 1 2-2"/>`,
		},
	}
	for _, m := range list {
		Register(m)
	}
}
