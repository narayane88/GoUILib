package icons

// Dedicated Accounting, Indian GST, Inventory & ERP Symbols (added in v4.1.0).
const (
	LedgerBook    Name = "ledger-book"
	TaxDocument   Name = "tax-document"
	EWayTruck     Name = "eway-truck"
	AuditTrail    Name = "audit-trail"
	BillSplit     Name = "bill-split"
	ChequeBook    Name = "cheque-book"
	BatchExpiry   Name = "batch-expiry"
	ForexExchange Name = "forex-exchange"
	FiscalSplit   Name = "fiscal-split"
	MakerChecker  Name = "maker-checker"
	CashFlow      Name = "cash-flow"
	InvoiceCard   Name = "invoice-card"
)

func registerCatalogAccounting() {
	list := []Meta{
		{
			Name:     LedgerBook,
			Category: CatFinance,
			Tags:     "ledger account book double entry journal debit credit",
			Body:     `<path d="M4 4.5A2.5 2.5 0 0 1 6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15Z"/><path d="M12 2v20"/><path d="M7.5 7h2"/><path d="M7.5 11h2"/><path d="M14.5 7h3"/><path d="M14.5 11h3"/><path d="M14.5 15h3"/>`,
		},
		{
			Name:     TaxDocument,
			Category: CatBusiness,
			Tags:     "gst gstr tax return tds statutory percent compliance",
			Body:     `<path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/><line x1="9" y1="17" x2="15" y2="11"/><circle cx="9.5" cy="11.5" r="1"/><circle cx="14.5" cy="16.5" r="1"/>`,
		},
		{
			Name:     EWayTruck,
			Category: CatBusiness,
			Tags:     "eway bill dispatch delivery challan transport logistics gst",
			Body:     `<path d="M1 3h13v11H1z"/><path d="M14 8h4l3 3v3h-7V8z"/><circle cx="5.5" cy="16.5" r="2.5"/><circle cx="16.5" cy="16.5" r="2.5"/><path d="M4 7h6"/><path d="M4 10h4"/>`,
		},
		{
			Name:     AuditTrail,
			Category: CatBusiness,
			Tags:     "audit trail mca edit log revision history compliance immutable",
			Body:     `<path d="M3 12a9 9 0 1 0 3-6.7L3 8"/><path d="M3 3v5h5"/><path d="M12 7v5l3 2"/><path d="M17 17l1.5 1.5L22 15"/>`,
		},
		{
			Name:     BillSplit,
			Category: CatFinance,
			Tags:     "bill by bill outstanding aging settlement payable receivable",
			Body:     `<path d="M4 2v20l2-1 2 1 2-1 2 1 2-1 2 1 2-1 2 1V2l-2 1-2-1-2 1-2-1-2 1-2-1-2 1Z"/><path d="M8 7h8"/><path d="M8 11h5"/><path d="M8 15h3"/><path d="M15 15l2 2 3-3"/>`,
		},
		{
			Name:     ChequeBook,
			Category: CatFinance,
			Tags:     "brs bank reconciliation cheque pdc instrument utr neft",
			Body:     `<rect x="2" y="5" width="20" height="14" rx="2"/><line x1="2" y1="9" x2="22" y2="9"/><line x1="6" y1="13" x2="12" y2="13"/><line x1="6" y1="16" x2="9" y2="16"/><path d="M15 15.5l1.5 1.5L20 13.5"/>`,
		},
		{
			Name:     BatchExpiry,
			Category: CatBusiness,
			Tags:     "batch lot expiry fefo fifo inventory pharma stock",
			Body:     `<path d="M21 8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l2-1.14"/><path d="m3.3 7 8.7 5 8.7-5"/><path d="M12 22V12"/><circle cx="18" cy="18" r="4"/><path d="M18 16v2l1 1"/>`,
		},
		{
			Name:     ForexExchange,
			Category: CatFinance,
			Tags:     "forex multi currency exchange usd eur gbp lut export",
			Body:     `<path d="M17 2l4 4-4 4"/><path d="M3 11V9a4 4 0 0 1 4-4h14"/><path d="M7 22l-4-4 4-4"/><path d="M21 13v2a4 4 0 0 1-4 4H3"/><circle cx="12" cy="12" r="2.2"/>`,
		},
		{
			Name:     FiscalSplit,
			Category: CatBusiness,
			Tags:     "financial year split backup archive rollover close books",
			Body:     `<path d="M12 3v18"/><path d="M3 7h6v10H3z"/><path d="M15 7h6v10h-6z"/><path d="M9 12h6"/><path d="M13 10l2 2-2 2"/>`,
		},
		{
			Name:     MakerChecker,
			Category: CatBusiness,
			Tags:     "maker checker approval four eyes rbac workflow review",
			Body:     `<path d="M16 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="8.5" cy="7" r="4"/><path d="M17 11l2 2 4-4"/>`,
		},
		{
			Name:     CashFlow,
			Category: CatFinance,
			Tags:     "cash flow as3 liquidity treasury forecast ratio",
			Body:     `<path d="M3 12a9 9 0 0 1 15.5-6.3L21 8"/><path d="M21 3v5h-5"/><path d="M21 12a9 9 0 0 1-15.5 6.3L3 16"/><path d="M3 21v-5h5"/><path d="M10 9.5h4"/><path d="M10 12h4"/><path d="M11 9.5c1.5 0 2 .8 2 1.8S12.5 13 11 13l2.5 2.5"/>`,
		},
		{
			Name:     InvoiceCard,
			Category: CatFinance,
			Tags:     "invoice gst bill tax sales purchase a4 a5 print",
			Body:     `<rect x="3" y="2" width="18" height="20" rx="2"/><line x1="7" y1="6" x2="13" y2="6"/><line x1="16" y1="6" x2="17" y2="6"/><line x1="7" y1="10" x2="17" y2="10"/><line x1="7" y1="14" x2="13" y2="14"/><line x1="15" y1="14" x2="17" y2="14"/><line x1="7" y1="18" x2="17" y2="18"/>`,
		},
	}
	for _, m := range list {
		Register(m)
	}
}
