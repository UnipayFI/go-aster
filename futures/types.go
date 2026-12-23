package futures

// OrderSide -- BUY or SELL.
type OrderSide string

const (
	SideBuy  OrderSide = "BUY"
	SideSell OrderSide = "SELL"
)

// PositionSide is BOTH for one-way mode, LONG/SHORT for hedge mode.
type PositionSide string

const (
	PositionSideBoth  PositionSide = "BOTH"
	PositionSideLong  PositionSide = "LONG"
	PositionSideShort PositionSide = "SHORT"
)

// OrderType covers all V3 futures order types (TRAILING_STOP_MARKET extra
// over spot).
type OrderType string

const (
	OrderTypeLimit              OrderType = "LIMIT"
	OrderTypeMarket             OrderType = "MARKET"
	OrderTypeStop               OrderType = "STOP"
	OrderTypeStopMarket         OrderType = "STOP_MARKET"
	OrderTypeTakeProfit         OrderType = "TAKE_PROFIT"
	OrderTypeTakeProfitMarket   OrderType = "TAKE_PROFIT_MARKET"
	OrderTypeTrailingStopMarket OrderType = "TRAILING_STOP_MARKET"
)

// OrderStatus mirrors the matching engine.
type OrderStatus string

const (
	OrderStatusNew             OrderStatus = "NEW"
	OrderStatusPartiallyFilled OrderStatus = "PARTIALLY_FILLED"
	OrderStatusFilled          OrderStatus = "FILLED"
	OrderStatusCanceled        OrderStatus = "CANCELED"
	OrderStatusRejected        OrderStatus = "REJECTED"
	OrderStatusExpired         OrderStatus = "EXPIRED"
)

// TimeInForce values accepted by the futures API.
type TimeInForce string

const (
	TimeInForceGTC    TimeInForce = "GTC"
	TimeInForceIOC    TimeInForce = "IOC"
	TimeInForceFOK    TimeInForce = "FOK" // not supported: exchangeInfo and the docs no longer list it
	TimeInForceGTX    TimeInForce = "GTX"
	TimeInForceHidden TimeInForce = "HIDDEN"
)

// WorkingType determines what price triggers stop/take-profit orders.
type WorkingType string

const (
	WorkingTypeMarkPrice     WorkingType = "MARK_PRICE"
	WorkingTypeContractPrice WorkingType = "CONTRACT_PRICE"
)

// MarginType -- ISOLATED or CROSSED.
type MarginType string

const (
	MarginTypeIsolated MarginType = "ISOLATED"
	MarginTypeCrossed  MarginType = "CROSSED"
)

// MarginModeRestriction indicates which margin modes a futures symbol supports
// in /fapi/v3/exchangeInfo.
type MarginModeRestriction string

const (
	// MarginModeRestrictionNormal allows both CROSSED and ISOLATED margin.
	MarginModeRestrictionNormal MarginModeRestriction = "NORMAL"
	// MarginModeRestrictionIsolatedOnly allows ISOLATED margin only; isolated
	// position margin can be added or reduced manually.
	MarginModeRestrictionIsolatedOnly MarginModeRestriction = "ISOLATED_ONLY"
	// MarginModeRestrictionStrictIsolated allows ISOLATED margin only; isolated
	// position margin cannot be added or reduced manually.
	MarginModeRestrictionStrictIsolated MarginModeRestriction = "STRICT_ISOLATED"
)

// ResponseType controls how detailed POST /order response is.
type ResponseType string

const (
	ResponseTypeAck    ResponseType = "ACK"
	ResponseTypeResult ResponseType = "RESULT"
)

// PositionMarginType discriminates between adding (1) and removing (2) margin
// on isolated positions in ModifyIsolatedPositionMargin.
type PositionMarginType int

const (
	PositionMarginAdd    PositionMarginType = 1
	PositionMarginReduce PositionMarginType = 2
)

// AutoCloseType filters force-orders by reason.
type AutoCloseType string

const (
	AutoCloseLiquidation AutoCloseType = "LIQUIDATION"
	AutoCloseADL         AutoCloseType = "ADL"
)

// IncomeType filters /fapi/v3/income and /fapi/v3/incomePage.
type IncomeType string

const (
	IncomeTransfer                IncomeType = "TRANSFER"
	IncomeWithdraw                IncomeType = "WITHDRAW"
	IncomeDeposit                 IncomeType = "DEPOSIT"
	IncomeWelcomeBonus            IncomeType = "WELCOME_BONUS"
	IncomeRealizedPNL             IncomeType = "REALIZED_PNL"
	IncomeFundingFee              IncomeType = "FUNDING_FEE"
	IncomeCommission              IncomeType = "COMMISSION"
	IncomeInsuranceClear          IncomeType = "INSURANCE_CLEAR"
	IncomeMarketMerchantReturnRwd IncomeType = "MARKET_MERCHANT_RETURN_REWARD"
	IncomeReferralKickback        IncomeType = "REFERRAL_KICKBACK"
	IncomeCommissionRebate        IncomeType = "COMMISSION_REBATE"
	IncomeMarketMakerRebate       IncomeType = "MARKET_MAKER_REBATE"
	IncomeAPIRebate               IncomeType = "API_REBATE"
	IncomeContestReward           IncomeType = "CONTEST_REWARD"
	IncomeCrossCollateralTransfer IncomeType = "CROSS_COLLATERAL_TRANSFER"
	IncomeInternalTransfer        IncomeType = "INTERNAL_TRANSFER"
	IncomeAutoExchange            IncomeType = "AUTO_EXCHANGE"
)

// TransferKindType controls direction of a futures<->spot transfer.
type TransferKindType string

const (
	TransferFutureToSpot TransferKindType = "FUTURE_SPOT"
	TransferSpotToFuture TransferKindType = "SPOT_FUTURE"
)

// STPMode is the account- or order-level Self-Trade Prevention mode.
type STPMode string

const (
	STPExpireTaker STPMode = "EXPIRE_TAKER"
	STPExpireMaker STPMode = "EXPIRE_MAKER"
	STPExpireBoth  STPMode = "EXPIRE_BOTH"
)

// PegPriceType selects the BBO reference for a BBO-pegged order. The engine
// resolves the actual price from the order book BBO: at placement for a LIMIT
// order, and at trigger for a STOP / TAKE_PROFIT order. A plain order only
// accepts PegCounterparty1 and PegQueue1; strategy order legs accept every
// level.
type PegPriceType string

const (
	PegCounterparty1  PegPriceType = "COUNTERPARTY_1"
	PegCounterparty3  PegPriceType = "COUNTERPARTY_3"
	PegCounterparty5  PegPriceType = "COUNTERPARTY_5"
	PegCounterparty10 PegPriceType = "COUNTERPARTY_10"
	PegCounterparty20 PegPriceType = "COUNTERPARTY_20"
	PegQueue1         PegPriceType = "QUEUE_1"
	PegQueue3         PegPriceType = "QUEUE_3"
	PegQueue5         PegPriceType = "QUEUE_5"
	PegQueue10        PegPriceType = "QUEUE_10"
	PegQueue20        PegPriceType = "QUEUE_20"
)

// QuantityUnit chooses whether a chase order's quantity is denominated in the
// base or quote asset.
type QuantityUnit string

const (
	QuantityUnitBase  QuantityUnit = "BASE"
	QuantityUnitQuote QuantityUnit = "QUOTE"
)

// OffsetType is the unit of a chase order's (max)chaseOffset.
type OffsetType string

const (
	OffsetAbsolute   OffsetType = "ABSOLUTE"
	OffsetPercentage OffsetType = "PERCENTAGE"
)

// StrategyType discriminates the conditional-order strategies accepted by the
// strategy-order endpoints.
type StrategyType string

const (
	StrategyOTO   StrategyType = "OTO"
	StrategyOCO   StrategyType = "OCO"
	StrategyOTOCO StrategyType = "OTOCO"
	StrategyChase StrategyType = "CHASE" // reported for chase orders (POST /fapi/v3/chase)
)

// SecurityType tags a strategy sub-order's product.
type SecurityType string

const (
	SecurityUSDTFutures SecurityType = "USDT_FUTURES"
	SecurityCoinFutures SecurityType = "COIN_FUTURES"
	SecurityOptions     SecurityType = "OPTIONS"
)

// StrategyDrivenOn is the sub-order event that activates a strategy trigger.
type StrategyDrivenOn string

const (
	DrivenOnNew                     StrategyDrivenOn = "NEW"
	DrivenOnPartiallyFilledOrFilled StrategyDrivenOn = "PARTIALLY_FILLED_OR_FILLED"
	DrivenOnFilled                  StrategyDrivenOn = "FILLED"
	DrivenOnCanceled                StrategyDrivenOn = "CANCELED"
	DrivenOnReplaced                StrategyDrivenOn = "REPLACED"
	DrivenOnStopped                 StrategyDrivenOn = "STOPPED"
	DrivenOnRejected                StrategyDrivenOn = "REJECTED"
	DrivenOnExpired                 StrategyDrivenOn = "EXPIRED"
)

// StrategyTrigger is the action a strategy trigger performs when activated.
type StrategyTrigger string

const (
	StrategyTriggerPlaceOrder  StrategyTrigger = "PLACE_ORDER"
	StrategyTriggerCancelOrder StrategyTrigger = "CANCEL_ORDER"
)

// KlineInterval values accepted by /fapi/v3/klines.
type KlineInterval string

const (
	Interval1m  KlineInterval = "1m"
	Interval3m  KlineInterval = "3m"
	Interval5m  KlineInterval = "5m"
	Interval15m KlineInterval = "15m"
	Interval30m KlineInterval = "30m"
	Interval1h  KlineInterval = "1h"
	Interval2h  KlineInterval = "2h"
	Interval4h  KlineInterval = "4h"
	Interval6h  KlineInterval = "6h"
	Interval8h  KlineInterval = "8h"
	Interval12h KlineInterval = "12h"
	Interval1d  KlineInterval = "1d"
	Interval3d  KlineInterval = "3d"
	Interval1w  KlineInterval = "1w"
	Interval1M  KlineInterval = "1M"
)
