// Package endpoints defines Yahoo Finance API endpoint constants.
package endpoints

const (
	// Base URLs
	BaseURL   = "https://query2.finance.yahoo.com"
	Query1URL = "https://query1.finance.yahoo.com"
	RootURL   = "https://finance.yahoo.com"

	// Authentication
	CookieURL        = "https://fc.yahoo.com"
	CrumbURL         = Query1URL + "/v1/test/getcrumb"
	SubscriptionsURL = Query1URL + "/ws/obi-integration/v1/subscriptions"

	// CSRF Consent (fallback authentication)
	ConsentURL        = "https://guce.yahoo.com/consent"
	CollectConsentURL = "https://consent.yahoo.com/v2/collectConsent"
	CopyConsentURL    = "https://guce.yahoo.com/copyConsent"
	CrumbCSRFURL      = BaseURL + "/v1/test/getcrumb"

	// Chart / History
	ChartURL = BaseURL + "/v8/finance/chart"

	// Quote Summary (info, financials, etc.)
	QuoteSummaryURL = BaseURL + "/v10/finance/quoteSummary"

	// Quote (real-time quote data)
	QuoteURL = Query1URL + "/v7/finance/quote"

	// Options
	OptionsURL = BaseURL + "/v7/finance/options"

	// Fundamentals / Timeseries
	FundamentalsURL = BaseURL + "/ws/fundamentals-timeseries/v1/finance/timeseries"

	// Search
	SearchURL = BaseURL + "/v1/finance/search"

	// Lookup
	LookupURL = Query1URL + "/v1/finance/lookup"

	// Screener
	ScreenerURL = Query1URL + "/v1/finance/screener"
	// ScreenerPredefinedURL serves Yahoo's saved (predefined) screeners, selected
	// with the scrIds query parameter.
	ScreenerPredefinedURL = ScreenerURL + "/predefined/saved"

	// Market Summary
	MarketSummaryURL = Query1URL + "/v6/finance/quote/marketSummary"

	// Market Time
	MarketTimeURL = Query1URL + "/v6/finance/markettime"

	// Sector/Industry (Domain)
	SectorURL   = Query1URL + "/v1/finance/sectors"
	IndustryURL = Query1URL + "/v1/finance/industries"

	// RatingsURL serves the analyst ratings behind Yahoo's "Top Analysts" table.
	RatingsURL = Query1URL + "/v2/ratings/"

	// Calendars (Earnings, IPO, Economic Events, Splits)
	CalendarURL = Query1URL + "/v1/finance/visualization"

	// News (GraphQL gateway behind finance.yahoo.com/quote/<symbol>/news/;
	// replaces the retired /xhr/ncp endpoint)
	NewsGraphQLURL = "https://nexus-finance-prod.media.yahoo.com/"

	// WebSocket (real-time)
	WebSocketURL = "wss://streamer.finance.yahoo.com/?version=2"
)

// IncomeStatementKeys defines fields for income statement (financials in Yahoo's terminology).
var IncomeStatementKeys = []string{
	"TaxEffectOfUnusualItems", "TaxRateForCalcs", "NormalizedEBITDA", "NormalizedDilutedEPS",
	"NormalizedBasicEPS", "TotalUnusualItems", "TotalUnusualItemsExcludingGoodwill",
	"NetIncomeFromContinuingOperationNetMinorityInterest", "ReconciledDepreciation",
	"ReconciledCostOfRevenue", "EBITDA", "EBIT", "NetInterestIncome", "InterestExpense",
	"InterestIncome", "ContinuingAndDiscontinuedDilutedEPS", "ContinuingAndDiscontinuedBasicEPS",
	"NormalizedIncome", "NetIncomeFromContinuingAndDiscontinuedOperation", "TotalExpenses",
	"RentExpenseSupplemental", "ReportedNormalizedDilutedEPS", "ReportedNormalizedBasicEPS",
	"TotalOperatingIncomeAsReported", "DividendPerShare", "DilutedAverageShares",
	"BasicAverageShares", "DilutedEPS", "DilutedEPSOtherGainsLosses", "TaxLossCarryforwardDilutedEPS",
	"DilutedAccountingChange", "DilutedExtraordinary", "DilutedDiscontinuousOperations",
	"DilutedContinuousOperations", "BasicEPS", "BasicEPSOtherGainsLosses",
	"TaxLossCarryforwardBasicEPS", "BasicAccountingChange", "BasicExtraordinary",
	"BasicDiscontinuousOperations", "BasicContinuousOperations", "DilutedNIAvailtoComStockholders",
	"AverageDilutionEarnings", "NetIncomeCommonStockholders", "OtherunderPreferredStockDividend",
	"PreferredStockDividends", "NetIncome", "MinorityInterests",
	"NetIncomeIncludingNoncontrollingInterests", "NetIncomeFromTaxLossCarryforward",
	"NetIncomeExtraordinary", "NetIncomeDiscontinuousOperations", "NetIncomeContinuousOperations",
	"EarningsFromEquityInterestNetOfTax", "TaxProvision", "PretaxIncome", "OtherIncomeExpense",
	"OtherNonOperatingIncomeExpenses", "SpecialIncomeCharges", "GainOnSaleOfPPE",
	"GainOnSaleOfBusiness", "OtherSpecialCharges", "WriteOff", "ImpairmentOfCapitalAssets",
	"RestructuringAndMergernAcquisition", "SecuritiesAmortization", "EarningsFromEquityInterest",
	"GainOnSaleOfSecurity", "NetNonOperatingInterestIncomeExpense", "TotalOtherFinanceCost",
	"InterestExpenseNonOperating", "InterestIncomeNonOperating", "OperatingIncome",
	"OperatingExpense", "OtherOperatingExpenses", "OtherTaxes", "ProvisionForDoubtfulAccounts",
	"DepreciationAmortizationDepletionIncomeStatement", "DepletionIncomeStatement",
	"DepreciationAndAmortizationInIncomeStatement", "Amortization",
	"AmortizationOfIntangiblesIncomeStatement", "DepreciationIncomeStatement",
	"ResearchAndDevelopment", "SellingGeneralAndAdministration", "SellingAndMarketingExpense",
	"GeneralAndAdministrativeExpense", "OtherGandA", "InsuranceAndClaims", "RentAndLandingFees",
	"SalariesAndWages", "GrossProfit", "CostOfRevenue", "TotalRevenue", "ExciseTaxes",
	"OperatingRevenue", "LossAdjustmentExpense", "NetPolicyholderBenefitsAndClaims",
	"PolicyholderBenefitsGross", "PolicyholderBenefitsCeded", "OccupancyAndEquipment",
	"ProfessionalExpenseAndContractServicesExpense", "OtherNonInterestExpense",
}

// BalanceSheetKeys defines fields for balance sheet.
var BalanceSheetKeys = []string{
	"TreasurySharesNumber", "PreferredSharesNumber", "OrdinarySharesNumber", "ShareIssued", "NetDebt",
	"TotalDebt", "TangibleBookValue", "InvestedCapital", "WorkingCapital", "NetTangibleAssets",
	"CapitalLeaseObligations", "CommonStockEquity", "PreferredStockEquity", "TotalCapitalization",
	"TotalEquityGrossMinorityInterest", "MinorityInterest", "StockholdersEquity",
	"OtherEquityInterest", "GainsLossesNotAffectingRetainedEarnings", "OtherEquityAdjustments",
	"FixedAssetsRevaluationReserve", "ForeignCurrencyTranslationAdjustments",
	"MinimumPensionLiabilities", "UnrealizedGainLoss", "TreasuryStock", "RetainedEarnings",
	"AdditionalPaidInCapital", "CapitalStock", "OtherCapitalStock", "CommonStock", "PreferredStock",
	"TotalPartnershipCapital", "GeneralPartnershipCapital", "LimitedPartnershipCapital",
	"TotalLiabilitiesNetMinorityInterest", "TotalNonCurrentLiabilitiesNetMinorityInterest",
	"OtherNonCurrentLiabilities", "LiabilitiesHeldforSaleNonCurrent", "RestrictedCommonStock",
	"PreferredSecuritiesOutsideStockEquity", "DerivativeProductLiabilities", "EmployeeBenefits",
	"NonCurrentPensionAndOtherPostretirementBenefitPlans", "NonCurrentAccruedExpenses",
	"DuetoRelatedPartiesNonCurrent", "TradeandOtherPayablesNonCurrent",
	"NonCurrentDeferredLiabilities", "NonCurrentDeferredRevenue",
	"NonCurrentDeferredTaxesLiabilities", "LongTermDebtAndCapitalLeaseObligation",
	"LongTermCapitalLeaseObligation", "LongTermDebt", "LongTermProvisions", "CurrentLiabilities",
	"OtherCurrentLiabilities", "CurrentDeferredLiabilities", "CurrentDeferredRevenue",
	"CurrentDeferredTaxesLiabilities", "CurrentDebtAndCapitalLeaseObligation",
	"CurrentCapitalLeaseObligation", "CurrentDebt", "OtherCurrentBorrowings", "LineOfCredit",
	"CommercialPaper", "CurrentNotesPayable", "PensionandOtherPostRetirementBenefitPlansCurrent",
	"CurrentProvisions", "PayablesAndAccruedExpenses", "CurrentAccruedExpenses", "InterestPayable",
	"Payables", "OtherPayable", "DuetoRelatedPartiesCurrent", "DividendsPayable", "TotalTaxPayable",
	"IncomeTaxPayable", "AccountsPayable", "TotalAssets", "TotalNonCurrentAssets",
	"OtherNonCurrentAssets", "DefinedPensionBenefit", "NonCurrentPrepaidAssets",
	"NonCurrentDeferredAssets", "NonCurrentDeferredTaxesAssets", "DuefromRelatedPartiesNonCurrent",
	"NonCurrentNoteReceivables", "NonCurrentAccountsReceivable", "FinancialAssets",
	"InvestmentsAndAdvances", "OtherInvestments", "InvestmentinFinancialAssets",
	"HeldToMaturitySecurities", "AvailableForSaleSecurities",
	"FinancialAssetsDesignatedasFairValueThroughProfitorLossTotal", "TradingSecurities",
	"LongTermEquityInvestment", "InvestmentsinJointVenturesatCost",
	"InvestmentsInOtherVenturesUnderEquityMethod", "InvestmentsinAssociatesatCost",
	"InvestmentsinSubsidiariesatCost", "InvestmentProperties", "GoodwillAndOtherIntangibleAssets",
	"OtherIntangibleAssets", "Goodwill", "NetPPE", "AccumulatedDepreciation", "GrossPPE", "Leases",
	"ConstructionInProgress", "OtherProperties", "MachineryFurnitureEquipment",
	"BuildingsAndImprovements", "LandAndImprovements", "Properties", "CurrentAssets",
	"OtherCurrentAssets", "HedgingAssetsCurrent", "AssetsHeldForSaleCurrent", "CurrentDeferredAssets",
	"CurrentDeferredTaxesAssets", "RestrictedCash", "PrepaidAssets", "Inventory",
	"InventoriesAdjustmentsAllowances", "OtherInventories", "FinishedGoods", "WorkInProcess",
	"RawMaterials", "Receivables", "ReceivablesAdjustmentsAllowances", "OtherReceivables",
	"DuefromRelatedPartiesCurrent", "TaxesReceivable", "AccruedInterestReceivable", "NotesReceivable",
	"LoansReceivable", "AccountsReceivable", "AllowanceForDoubtfulAccountsReceivable",
	"GrossAccountsReceivable", "CashCashEquivalentsAndShortTermInvestments",
	"OtherShortTermInvestments", "CashAndCashEquivalents", "CashEquivalents", "CashFinancial",
	"CashCashEquivalentsAndFederalFundsSold", "FixedMaturityInvestments", "EquityInvestments",
	"NetLoan", "DeferredAssets",
}

// CashFlowKeys defines fields for cash flow statement.
var CashFlowKeys = []string{
	"ForeignSales", "DomesticSales", "AdjustedGeographySegmentData", "FreeCashFlow",
	"RepurchaseOfCapitalStock", "RepaymentOfDebt", "IssuanceOfDebt", "IssuanceOfCapitalStock",
	"CapitalExpenditure", "InterestPaidSupplementalData", "IncomeTaxPaidSupplementalData",
	"EndCashPosition", "OtherCashAdjustmentOutsideChangeinCash", "BeginningCashPosition",
	"EffectOfExchangeRateChanges", "ChangesInCash", "OtherCashAdjustmentInsideChangeinCash",
	"CashFlowFromDiscontinuedOperation", "FinancingCashFlow",
	"CashFromDiscontinuedFinancingActivities", "CashFlowFromContinuingFinancingActivities",
	"NetOtherFinancingCharges", "InterestPaidCFF", "ProceedsFromStockOptionExercised",
	"CashDividendsPaid", "PreferredStockDividendPaid", "CommonStockDividendPaid",
	"NetPreferredStockIssuance", "PreferredStockPayments", "PreferredStockIssuance",
	"NetCommonStockIssuance", "CommonStockPayments", "CommonStockIssuance",
	"NetIssuancePaymentsOfDebt", "NetShortTermDebtIssuance", "ShortTermDebtPayments",
	"ShortTermDebtIssuance", "NetLongTermDebtIssuance", "LongTermDebtPayments",
	"LongTermDebtIssuance", "InvestingCashFlow", "CashFromDiscontinuedInvestingActivities",
	"CashFlowFromContinuingInvestingActivities", "NetOtherInvestingChanges", "InterestReceivedCFI",
	"DividendsReceivedCFI", "NetInvestmentPurchaseAndSale", "SaleOfInvestment",
	"PurchaseOfInvestment", "NetInvestmentPropertiesPurchaseAndSale", "SaleOfInvestmentProperties",
	"PurchaseOfInvestmentProperties", "NetBusinessPurchaseAndSale", "SaleOfBusiness",
	"PurchaseOfBusiness", "NetIntangiblesPurchaseAndSale", "SaleOfIntangibles",
	"PurchaseOfIntangibles", "NetPPEPurchaseAndSale", "SaleOfPPE", "PurchaseOfPPE",
	"CapitalExpenditureReported", "OperatingCashFlow", "CashFromDiscontinuedOperatingActivities",
	"CashFlowFromContinuingOperatingActivities", "TaxesRefundPaid", "InterestReceivedCFO",
	"InterestPaidCFO", "DividendReceivedCFO", "DividendPaidCFO", "ChangeInWorkingCapital",
	"ChangeInOtherWorkingCapital", "ChangeInOtherCurrentLiabilities", "ChangeInOtherCurrentAssets",
	"ChangeInPayablesAndAccruedExpense", "ChangeInAccruedExpense", "ChangeInInterestPayable",
	"ChangeInPayable", "ChangeInDividendPayable", "ChangeInAccountPayable", "ChangeInTaxPayable",
	"ChangeInIncomeTaxPayable", "ChangeInPrepaidAssets", "ChangeInInventory", "ChangeInReceivables",
	"ChangesInAccountReceivables", "OtherNonCashItems", "ExcessTaxBenefitFromStockBasedCompensation",
	"StockBasedCompensation", "UnrealizedGainLossOnInvestmentSecurities",
	"ProvisionandWriteOffofAssets", "AssetImpairmentCharge", "AmortizationOfSecurities",
	"DeferredTax", "DeferredIncomeTax", "DepreciationAmortizationDepletion", "Depletion",
	"DepreciationAndAmortization", "AmortizationCashFlow", "AmortizationOfIntangibles",
	"Depreciation", "OperatingGainsLosses", "PensionAndEmployeeBenefitExpense",
	"EarningsLossesFromEquityInvestments", "GainLossOnInvestmentSecurities",
	"NetForeignCurrencyExchangeGainLoss", "GainLossOnSaleOfPPE", "GainLossOnSaleOfBusiness",
	"NetIncomeFromContinuingOperations", "CashFlowsfromusedinOperatingActivitiesDirect",
	"TaxesRefundPaidDirect", "InterestReceivedDirect", "InterestPaidDirect",
	"DividendsReceivedDirect", "DividendsPaidDirect", "ClassesofCashPayments",
	"OtherCashPaymentsfromOperatingActivities", "PaymentsonBehalfofEmployees",
	"PaymentstoSuppliersforGoodsandServices", "ClassesofCashReceiptsfromOperatingActivities",
	"OtherCashReceiptsfromOperatingActivities", "ReceiptsfromGovernmentGrants",
	"ReceiptsfromCustomers", "OtherInvestingChanges",
}

// QuoteSummaryModules defines available modules for quoteSummary endpoint.
var QuoteSummaryModules = []string{
	"summaryProfile",
	"summaryDetail",
	"assetProfile",
	"fundProfile",
	"price",
	"quoteType",
	"esgScores",
	"incomeStatementHistory",
	"incomeStatementHistoryQuarterly",
	"balanceSheetHistory",
	"balanceSheetHistoryQuarterly",
	"cashFlowStatementHistory",
	"cashFlowStatementHistoryQuarterly",
	"defaultKeyStatistics",
	"financialData",
	"calendarEvents",
	"corporateActions",
	"secFilings",
	"upgradeDowngradeHistory",
	"institutionOwnership",
	"fundOwnership",
	"majorDirectHolders",
	"majorHoldersBreakdown",
	"insiderTransactions",
	"insiderHolders",
	"netSharePurchaseActivity",
	"earnings",
	"earningsHistory",
	"earningsHistoryGaap",
	"earningsHistoryNonGaap",
	"earningsTrend",
	"earningsTrendGaap",
	"earningsTrendNonGaap",
	"industryTrend",
	"indexTrend",
	"sectorTrend",
	"recommendationTrend",
	"futuresChain",
}
