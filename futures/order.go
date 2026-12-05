package futures

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/UnipayFI/go-aster/v3/request"
	"github.com/shopspring/decimal"
)

// Order is the response shape for new/modify/cancel/query order endpoints.
// TRAILING_STOP_MARKET-only fields (ActivatePrice, PriceRate) are populated
// only for that order type; other fields are common.
type Order struct {
	OrderId       int64           `json:"orderId"`
	Symbol        string          `json:"symbol"`
	Status        OrderStatus     `json:"status"`
	ClientOrderId string          `json:"clientOrderId"`
	Price         decimal.Decimal `json:"price"`
	AvgPrice      decimal.Decimal `json:"avgPrice"`
	OrigQty       decimal.Decimal `json:"origQty"`
	ExecutedQty   decimal.Decimal `json:"executedQty"`
	CumQty        decimal.Decimal `json:"cumQty"`
	CumQuote      decimal.Decimal `json:"cumQuote"`
	TimeInForce   TimeInForce     `json:"timeInForce"`
	Type          OrderType       `json:"type"`
	OrigType      OrderType       `json:"origType"`
	ReduceOnly    bool            `json:"reduceOnly"`
	ClosePosition bool            `json:"closePosition"`
	Side          OrderSide       `json:"side"`
	PositionSide  PositionSide    `json:"positionSide"`
	StopPrice     decimal.Decimal `json:"stopPrice"`
	WorkingType   WorkingType     `json:"workingType"`
	PriceProtect  bool            `json:"priceProtect"`
	ActivatePrice decimal.Decimal `json:"activatePrice"`
	PriceRate     decimal.Decimal `json:"priceRate"`
	PegPriceType  PegPriceType    `json:"pegPriceType"`          // only set for BBO-pegged orders
	STPMode       STPMode         `json:"stpMode"`               // only set when the order carries one
	Time          *time.Time      `json:"time,format:unixmilli"` // nil in place, modify and cancel responses
	UpdateTime    time.Time       `json:"updateTime,format:unixmilli"`
}

// PlaceOrderService -- POST /fapi/v3/order (TRADE)
type PlaceOrderService struct {
	c      *FuturesClient
	params map[string]string
}

func (c *FuturesClient) NewPlaceOrderService(symbol string, side OrderSide, orderType OrderType) *PlaceOrderService {
	return &PlaceOrderService{c: c, params: map[string]string{
		"symbol": symbol,
		"side":   string(side),
		"type":   string(orderType),
	}}
}

func (s *PlaceOrderService) SetPositionSide(p PositionSide) *PlaceOrderService {
	s.params["positionSide"] = string(p)
	return s
}

// SetTimeInForce sets the time in force. STOP_MARKET, TAKE_PROFIT_MARKET and
// TRAILING_STOP_MARKET orders only accept GTC. As with every parameter, one
// that does not apply to the order type is rejected (PARAM_NOT_REQUIRED)
// rather than ignored.
func (s *PlaceOrderService) SetTimeInForce(tif TimeInForce) *PlaceOrderService {
	s.params["timeInForce"] = string(tif)
	return s
}

func (s *PlaceOrderService) SetQuantity(q decimal.Decimal) *PlaceOrderService {
	s.params["quantity"] = q.String()
	return s
}

func (s *PlaceOrderService) SetReduceOnly(reduceOnly bool) *PlaceOrderService {
	s.params["reduceOnly"] = strconv.FormatBool(reduceOnly)
	return s
}

func (s *PlaceOrderService) SetPrice(p decimal.Decimal) *PlaceOrderService {
	s.params["price"] = p.String()
	return s
}

func (s *PlaceOrderService) SetNewClientOrderId(id string) *PlaceOrderService {
	s.params["newClientOrderId"] = id
	return s
}

func (s *PlaceOrderService) SetStopPrice(p decimal.Decimal) *PlaceOrderService {
	s.params["stopPrice"] = p.String()
	return s
}

func (s *PlaceOrderService) SetClosePosition(close bool) *PlaceOrderService {
	s.params["closePosition"] = strconv.FormatBool(close)
	return s
}

func (s *PlaceOrderService) SetActivationPrice(p decimal.Decimal) *PlaceOrderService {
	s.params["activationPrice"] = p.String()
	return s
}

func (s *PlaceOrderService) SetCallbackRate(r decimal.Decimal) *PlaceOrderService {
	s.params["callbackRate"] = r.String()
	return s
}

func (s *PlaceOrderService) SetWorkingType(w WorkingType) *PlaceOrderService {
	s.params["workingType"] = string(w)
	return s
}

func (s *PlaceOrderService) SetPriceProtect(p bool) *PlaceOrderService {
	if p {
		s.params["priceProtect"] = "TRUE"
	} else {
		s.params["priceProtect"] = "FALSE"
	}
	return s
}

func (s *PlaceOrderService) SetNewOrderRespType(r ResponseType) *PlaceOrderService {
	s.params["newOrderRespType"] = string(r)
	return s
}

// SetPegPriceType makes the order BBO-pegged: the engine resolves its price
// from the order book BBO, at placement for a LIMIT order and at trigger for a
// STOP / TAKE_PROFIT order.
func (s *PlaceOrderService) SetPegPriceType(p PegPriceType) *PlaceOrderService {
	s.params["pegPriceType"] = string(p)
	return s
}

// SetSTPMode overrides the account-level Self-Trade Prevention mode for this
// single order.
func (s *PlaceOrderService) SetSTPMode(m STPMode) *PlaceOrderService {
	s.params["stpMode"] = string(m)
	return s
}

// SetNonceWindow sets (or, when ms <= 0, clears) the optional sequencer
// deadline in milliseconds (1–60000) counted from the request's nonce.
func (s *PlaceOrderService) SetNonceWindow(ms int64) *PlaceOrderService {
	setNonceWindow(s.params, ms)
	return s
}

func (s *PlaceOrderService) Do(ctx context.Context) (*Order, error) {
	req := request.Post(s.c, ctx, "/fapi/v3/order", s.params).WithSignature()
	return request.Do[Order](req)
}

// ModifyOrderService -- PUT /fapi/v3/order (TRADE)
//
// Only LIMIT orders can be modified, and only quantity / price, both of which
// must be set. Either orderId or origClientOrderId must be set; orderId wins
// if both. A successful modification resets the order's time priority, moving
// it to the back of the queue at its price level, even when only the quantity
// changes.
type ModifyOrderService struct {
	c      *FuturesClient
	params map[string]string
}

func (c *FuturesClient) NewModifyOrderService(symbol string) *ModifyOrderService {
	return &ModifyOrderService{c: c, params: map[string]string{"symbol": symbol}}
}

func (s *ModifyOrderService) SetOrderId(id int64) *ModifyOrderService {
	s.params["orderId"] = strconv.FormatInt(id, 10)
	return s
}

func (s *ModifyOrderService) SetOrigClientOrderId(id string) *ModifyOrderService {
	s.params["origClientOrderId"] = id
	return s
}

// SetSide is optional; when set, the server checks it against the order's
// actual side.
func (s *ModifyOrderService) SetSide(side OrderSide) *ModifyOrderService {
	s.params["side"] = string(side)
	return s
}

func (s *ModifyOrderService) SetQuantity(q decimal.Decimal) *ModifyOrderService {
	s.params["quantity"] = q.String()
	return s
}

func (s *ModifyOrderService) SetPrice(p decimal.Decimal) *ModifyOrderService {
	s.params["price"] = p.String()
	return s
}

// SetNonceWindow sets (or, when ms <= 0, clears) the optional sequencer
// deadline in milliseconds (1–60000) counted from the request's nonce.
func (s *ModifyOrderService) SetNonceWindow(ms int64) *ModifyOrderService {
	setNonceWindow(s.params, ms)
	return s
}

func (s *ModifyOrderService) Do(ctx context.Context) (*Order, error) {
	req := request.Put(ctx, s.c, "/fapi/v3/order", s.params).WithSignature()
	return request.Do[Order](req)
}

// PlaceChaseOrderService -- POST /fapi/v3/chase (TRADE)
//
// A Chase order is a BBO-pegged GTX (post-only) limit order. The strategy
// service re-pegs the order to bid1-chaseOffset (BUY) or ask1+chaseOffset
// (SELL) each tick until it fills, is cancelled (via DELETE /fapi/v3/order),
// or the market moves beyond maxChaseOffset from the original BBO. To stop a
// BBO-pegged order from re-resolving you must use this endpoint rather than a
// plain modify. To change quantity, chaseOffset or maxChaseOffset of an active
// chase, use ModifyChaseOrderService (POST /fapi/v3/updateChase).
//
// Note: chaseOffsetType only supports ABSOLUTE for now; PERCENTAGE is rejected
// with UNSUPPORTED_OPERATION. maxChaseOffsetType supports both.
//
// When quantityUnit is QuantityUnitQuote, the quote amount is converted to a
// base quantity at the current mark price and rounded down to the symbol's
// stepSize, then checked against minQty/maxQty and (for entry orders)
// post-rounding minNotional -- rounding down can push a borderline quote amount
// below minNotional. If mark price is unavailable, the order fails with -4125
// (STRATEGY_ORDER_TRIGGER_FAILURE).
type PlaceChaseOrderService struct {
	c      *FuturesClient
	params map[string]string
}

func (c *FuturesClient) NewPlaceChaseOrderService(symbol string, side OrderSide, quantityUnit QuantityUnit, quantity decimal.Decimal) *PlaceChaseOrderService {
	return &PlaceChaseOrderService{c: c, params: map[string]string{
		"symbol":       symbol,
		"side":         string(side),
		"quantityUnit": string(quantityUnit),
		"quantity":     quantity.String(),
	}}
}

func (s *PlaceChaseOrderService) SetPositionSide(p PositionSide) *PlaceChaseOrderService {
	s.params["positionSide"] = string(p)
	return s
}

func (s *PlaceChaseOrderService) SetReduceOnly(reduceOnly bool) *PlaceChaseOrderService {
	s.params["reduceOnly"] = strconv.FormatBool(reduceOnly)
	return s
}

func (s *PlaceChaseOrderService) SetChaseOffset(o decimal.Decimal) *PlaceChaseOrderService {
	s.params["chaseOffset"] = o.String()
	return s
}

func (s *PlaceChaseOrderService) SetChaseOffsetType(t OffsetType) *PlaceChaseOrderService {
	s.params["chaseOffsetType"] = string(t)
	return s
}

func (s *PlaceChaseOrderService) SetMaxChaseOffset(o decimal.Decimal) *PlaceChaseOrderService {
	s.params["maxChaseOffset"] = o.String()
	return s
}

func (s *PlaceChaseOrderService) SetMaxChaseOffsetType(t OffsetType) *PlaceChaseOrderService {
	s.params["maxChaseOffsetType"] = string(t)
	return s
}

func (s *PlaceChaseOrderService) SetTimeInForce(tif TimeInForce) *PlaceChaseOrderService {
	s.params["timeInForce"] = string(tif)
	return s
}

func (s *PlaceChaseOrderService) SetClientStrategyId(id string) *PlaceChaseOrderService {
	s.params["clientStrategyId"] = id
	return s
}

// SetNonceWindow sets (or, when ms <= 0, clears) the optional sequencer
// deadline in milliseconds (1–60000) counted from the request's nonce.
func (s *PlaceChaseOrderService) SetNonceWindow(ms int64) *PlaceChaseOrderService {
	setNonceWindow(s.params, ms)
	return s
}

func (s *PlaceChaseOrderService) Do(ctx context.Context) (*ChaseOrder, error) {
	req := request.Post(s.c, ctx, "/fapi/v3/chase", s.params).WithSignature()
	return request.Do[ChaseOrder](req)
}

// ChaseOrder is the response to a placed chase strategy order. The docs show
// the order parameters echoed back, but the live endpoint answers with the
// strategy result only: strategyId, clientStrategyId, strategyType,
// strategyStatus, updateTime, failureCode and failureReason. The other fields
// stay empty unless Aster starts sending them.
type ChaseOrder struct {
	StrategyId         int64           `json:"strategyId"`
	ClientStrategyId   string          `json:"clientStrategyId"`
	StrategyType       StrategyType    `json:"strategyType"`
	Symbol             string          `json:"symbol"`
	Side               OrderSide       `json:"side"`
	PositionSide       PositionSide    `json:"positionSide"`
	Quantity           decimal.Decimal `json:"quantity"`
	QuantityUnit       QuantityUnit    `json:"quantityUnit"`
	ReduceOnly         bool            `json:"reduceOnly"`
	ChaseOffset        decimal.Decimal `json:"chaseOffset"`
	ChaseOffsetType    OffsetType      `json:"chaseOffsetType"`
	MaxChaseOffset     decimal.Decimal `json:"maxChaseOffset"`
	MaxChaseOffsetType OffsetType      `json:"maxChaseOffsetType"`
	TimeInForce        TimeInForce     `json:"timeInForce"`
	StrategyStatus     string          `json:"strategyStatus"`
	BookTime           *time.Time      `json:"bookTime,format:unixmilli"` // nil when the response omits it
	UpdateTime         time.Time       `json:"updateTime,format:unixmilli"`
	FailureCode        int             `json:"failureCode"`
	FailureReason      string          `json:"failureReason"`
}

// ModifyChaseOrderService -- POST /fapi/v3/updateChase (TRADE)
//
// Modifies an active Chase order in place: its total quantity (with
// quantityUnit), chaseOffset and/or maxChaseOffset (0 removes the boundary).
// The chase keeps its strategyId, side, positionSide, reduceOnly, quantityUnit
// and maxChaseOffsetType (maxChaseOffsetType cannot be modified). Either
// strategyId or clientStrategyId must be set; strategyId wins if both are sent.
//
// A QUOTE chase can also be modified with a BASE quantity: it stays a QUOTE
// chase and its quote amount becomes the new quantity * mark price.
//
// Setting a new maxChaseOffset recalculates the boundary from the BBO at the
// time of the updateChase request, not from the BBO at placement. A
// boundary-only change applies immediately; a quantity or chaseOffset change
// takes effect when the matching engine confirms the amend (if unconfirmed
// within ~2.5s, UpdateStatus is "FAIL" with a result-unknown reason and
// SetQuery(true) can be used to inspect the chase).
//
// With SetQuery(true) the endpoint is read-only and returns the chase's current
// parameters, executed quantity and boundary price; it cannot be combined with
// quantity, chaseOffset or maxChaseOffset.
type ModifyChaseOrderService struct {
	c      *FuturesClient
	params map[string]string
}

func (c *FuturesClient) NewModifyChaseOrderService(symbol string) *ModifyChaseOrderService {
	return &ModifyChaseOrderService{c: c, params: map[string]string{"symbol": symbol}}
}

func (s *ModifyChaseOrderService) SetStrategyId(id int64) *ModifyChaseOrderService {
	s.params["strategyId"] = strconv.FormatInt(id, 10)
	return s
}

func (s *ModifyChaseOrderService) SetClientStrategyId(id string) *ModifyChaseOrderService {
	s.params["clientStrategyId"] = id
	return s
}

// SetQuantity sets the new total quantity (executed part included), in the unit
// given by SetQuantityUnit. Must be greater than the executed quantity.
func (s *ModifyChaseOrderService) SetQuantity(q decimal.Decimal) *ModifyChaseOrderService {
	s.params["quantity"] = q.String()
	return s
}

// SetQuantityUnit sets the unit for quantity (QuantityUnitBase or
// QuantityUnitQuote). Mandatory whenever quantity is sent.
func (s *ModifyChaseOrderService) SetQuantityUnit(u QuantityUnit) *ModifyChaseOrderService {
	s.params["quantityUnit"] = string(u)
	return s
}

// SetChaseOffset sets the new distance from the BBO (>= 0, multiple of
// tickSize; 0 = exact BBO peg).
func (s *ModifyChaseOrderService) SetChaseOffset(o decimal.Decimal) *ModifyChaseOrderService {
	s.params["chaseOffset"] = o.String()
	return s
}

// SetMaxChaseOffset sets the new chase boundary in the chase's current
// maxChaseOffsetType (ABSOLUTE if the chase has no boundary). Pass 0 to remove
// the boundary. Setting a new value recalculates the boundary from the BBO at
// request time rather than placement time.
func (s *ModifyChaseOrderService) SetMaxChaseOffset(o decimal.Decimal) *ModifyChaseOrderService {
	s.params["maxChaseOffset"] = o.String()
	return s
}

// SetQuery toggles read-only query mode. When true, the endpoint changes
// nothing and returns the chase's current parameters; cannot be combined with
// quantity, chaseOffset or maxChaseOffset.
func (s *ModifyChaseOrderService) SetQuery(query bool) *ModifyChaseOrderService {
	s.params["query"] = strconv.FormatBool(query)
	return s
}

// SetNonceWindow sets (or, when ms <= 0, clears) the optional sequencer
// deadline in milliseconds (1–60000) counted from the request's nonce.
func (s *ModifyChaseOrderService) SetNonceWindow(ms int64) *ModifyChaseOrderService {
	setNonceWindow(s.params, ms)
	return s
}

func (s *ModifyChaseOrderService) Do(ctx context.Context) (*ModifyChaseOrderResponse, error) {
	req := request.Post(s.c, ctx, "/fapi/v3/updateChase", s.params).WithSignature()
	return request.Do[ModifyChaseOrderResponse](req)
}

// ModifyChaseOrderResponse is the response to POST /fapi/v3/updateChase.
// On strategy-level rejection the HTTP status is 200 with UpdateStatus "FAIL",
// FailureCode and FailureReason populated, and only the identity and status
// fields returned. MaxChaseOffset, MaxChaseOffsetType and MaxChasePrice are
// absent when the chase has no boundary.
type ModifyChaseOrderResponse struct {
	StrategyId         int64           `json:"strategyId"`
	ClientStrategyId   string          `json:"clientStrategyId"`
	StrategyType       StrategyType    `json:"strategyType"`
	StrategyStatus     string          `json:"strategyStatus"`
	UpdateStatus       string          `json:"updateStatus"`
	UpdateTime         time.Time       `json:"updateTime,format:unixmilli"`
	FailureCode        int             `json:"failureCode"`
	FailureReason      string          `json:"failureReason"`
	Quantity           decimal.Decimal `json:"quantity"`
	ExecutedQty        decimal.Decimal `json:"executedQty"`
	ChaseOffset        decimal.Decimal `json:"chaseOffset"`
	MaxChaseOffset     decimal.Decimal `json:"maxChaseOffset"`
	MaxChaseOffsetType OffsetType      `json:"maxChaseOffsetType"`
	MaxChasePrice      decimal.Decimal `json:"maxChasePrice"`
	CurrentPrice       decimal.Decimal `json:"currentPrice"`
	CurrentQty         decimal.Decimal `json:"currentQty"`
}

// BatchOrderItem mirrors the per-order parameters accepted in batchOrders.
// Empty string fields are omitted from the marshalled JSON.
type BatchOrderItem struct {
	Symbol           string `json:"symbol"`
	Side             string `json:"side"`
	PositionSide     string `json:"positionSide,omitempty"`
	Type             string `json:"type"`
	TimeInForce      string `json:"timeInForce,omitempty"`
	Quantity         string `json:"quantity"`
	ReduceOnly       string `json:"reduceOnly,omitempty"`
	Price            string `json:"price,omitempty"`
	NewClientOrderId string `json:"newClientOrderId,omitempty"`
	StopPrice        string `json:"stopPrice,omitempty"`
	ActivationPrice  string `json:"activationPrice,omitempty"`
	CallbackRate     string `json:"callbackRate,omitempty"`
	WorkingType      string `json:"workingType,omitempty"`
	PriceProtect     string `json:"priceProtect,omitempty"`
	NewOrderRespType string `json:"newOrderRespType,omitempty"`
}

// BatchOrdersService -- POST /fapi/v3/batchOrders (TRADE)
//
// Each list entry returns either an Order or {code,msg} error. Inspect the
// raw responses with json.RawMessage if you need to handle partial failures.
type BatchOrdersService struct {
	c           *FuturesClient
	orders      []BatchOrderItem
	nonceWindow *int64
}

func (c *FuturesClient) NewBatchOrdersService() *BatchOrdersService {
	return &BatchOrdersService{c: c}
}

func (s *BatchOrdersService) SetOrders(orders []BatchOrderItem) *BatchOrdersService {
	s.orders = orders
	return s
}

// SetNonceWindow sets (or, when ms <= 0, clears) the optional sequencer
// deadline in milliseconds (1–60000) counted from the request's nonce.
func (s *BatchOrdersService) SetNonceWindow(ms int64) *BatchOrdersService {
	s.nonceWindow = &ms
	return s
}

func (s *BatchOrdersService) Do(ctx context.Context) ([]json.RawMessage, error) {
	data, err := json.Marshal(s.orders)
	if err != nil {
		return nil, err
	}
	req := request.Post(s.c, ctx, "/fapi/v3/batchOrders", map[string]string{
		"batchOrders": string(data),
	})
	if s.nonceWindow != nil {
		req.WithNonceWindow(*s.nonceWindow)
	}
	resp, err := request.Do[[]json.RawMessage](req.WithSignature())
	if err != nil {
		return nil, err
	}
	return *resp, nil
}

// BatchModifyOrderItem mirrors the per-order parameters accepted in a batch
// modify. Empty string fields are omitted from the marshalled JSON. Either
// OrderId or OrigClientOrderId must be set; Quantity and Price are both
// required even when only one of them changes.
type BatchModifyOrderItem struct {
	Symbol            string `json:"symbol"`
	OrderId           string `json:"orderId,omitempty"`
	OrigClientOrderId string `json:"origClientOrderId,omitempty"`
	Quantity          string `json:"quantity"`
	Price             string `json:"price"`
}

// ModifyMultipleOrdersService -- PUT /fapi/v3/batchOrders (TRADE)
//
// Modifies up to 5 orders in one call (10 for market-maker whitelisted
// accounts). Per-order rules match ModifyOrderService: LIMIT orders only, at
// most 10000 modifications per individual order, and each modified order
// loses its time priority.
//
// Orders are processed concurrently and independently -- there is no atomic
// guarantee, so one entry failing leaves the others untouched -- but the
// response list keeps the request order. Each entry is either an Order or
// {code,msg}; inspect the raw messages to handle partial failures.
type ModifyMultipleOrdersService struct {
	c           *FuturesClient
	orders      []BatchModifyOrderItem
	nonceWindow *int64
}

func (c *FuturesClient) NewModifyMultipleOrdersService() *ModifyMultipleOrdersService {
	return &ModifyMultipleOrdersService{c: c}
}

func (s *ModifyMultipleOrdersService) SetOrders(orders []BatchModifyOrderItem) *ModifyMultipleOrdersService {
	s.orders = orders
	return s
}

// SetNonceWindow sets (or, when ms <= 0, clears) the optional sequencer
// deadline in milliseconds (1–60000) counted from the request's nonce.
func (s *ModifyMultipleOrdersService) SetNonceWindow(ms int64) *ModifyMultipleOrdersService {
	s.nonceWindow = &ms
	return s
}

func (s *ModifyMultipleOrdersService) Do(ctx context.Context) ([]json.RawMessage, error) {
	data, err := json.Marshal(s.orders)
	if err != nil {
		return nil, err
	}
	req := request.Put(ctx, s.c, "/fapi/v3/batchOrders", map[string]string{
		"batchOrders": string(data),
	})
	if s.nonceWindow != nil {
		req.WithNonceWindow(*s.nonceWindow)
	}
	resp, err := request.Do[[]json.RawMessage](req.WithSignature())
	if err != nil {
		return nil, err
	}
	return *resp, nil
}

// FuturesSpotTransferService -- POST /fapi/v3/asset/wallet/transfer (TRANSFER)
type FuturesSpotTransferService struct {
	c      *FuturesClient
	params map[string]string
}

func (c *FuturesClient) NewFuturesSpotTransferService(asset string, amount decimal.Decimal, kind TransferKindType, clientTranID string) *FuturesSpotTransferService {
	return &FuturesSpotTransferService{c: c, params: map[string]string{
		"amount":       amount.String(),
		"asset":        asset,
		"clientTranId": clientTranID,
		"kindType":     string(kind),
	}}
}

// SetNonceWindow sets (or, when ms <= 0, clears) the optional sequencer
// deadline in milliseconds (1–60000) counted from the request's nonce.
func (s *FuturesSpotTransferService) SetNonceWindow(ms int64) *FuturesSpotTransferService {
	setNonceWindow(s.params, ms)
	return s
}

func (s *FuturesSpotTransferService) Do(ctx context.Context) (*TransferResponse, error) {
	req := request.Post(s.c, ctx, "/fapi/v3/asset/wallet/transfer", s.params).WithSignature()
	return request.Do[TransferResponse](req)
}

type TransferResponse struct {
	TranID int64  `json:"tranId"`
	Status string `json:"status"`
}

// GetOrderService -- GET /fapi/v3/order (USER_DATA)
type GetOrderService struct {
	c      *FuturesClient
	params map[string]string
}

func (c *FuturesClient) NewGetOrderService(symbol string) *GetOrderService {
	return &GetOrderService{c: c, params: map[string]string{"symbol": symbol}}
}

func (s *GetOrderService) SetOrderId(id int64) *GetOrderService {
	s.params["orderId"] = strconv.FormatInt(id, 10)
	return s
}

func (s *GetOrderService) SetOrigClientOrderId(id string) *GetOrderService {
	s.params["origClientOrderId"] = id
	return s
}

func (s *GetOrderService) Do(ctx context.Context) (*Order, error) {
	req := request.Get(ctx, s.c, "/fapi/v3/order", s.params).WithSignature()
	return request.Do[Order](req)
}

// CancelOrderService -- DELETE /fapi/v3/order (TRADE)
type CancelOrderService struct {
	c      *FuturesClient
	params map[string]string
}

func (c *FuturesClient) NewCancelOrderService(symbol string) *CancelOrderService {
	return &CancelOrderService{c: c, params: map[string]string{"symbol": symbol}}
}

func (s *CancelOrderService) SetOrderId(id int64) *CancelOrderService {
	s.params["orderId"] = strconv.FormatInt(id, 10)
	return s
}

func (s *CancelOrderService) SetOrigClientOrderId(id string) *CancelOrderService {
	s.params["origClientOrderId"] = id
	return s
}

// SetNonceWindow sets (or, when ms <= 0, clears) the optional sequencer
// deadline in milliseconds (1–60000) counted from the request's nonce.
func (s *CancelOrderService) SetNonceWindow(ms int64) *CancelOrderService {
	setNonceWindow(s.params, ms)
	return s
}

func (s *CancelOrderService) Do(ctx context.Context) (*Order, error) {
	req := request.Delete(ctx, s.c, "/fapi/v3/order", s.params).WithSignature()
	return request.Do[Order](req)
}

// CancelAllOpenOrdersService -- DELETE /fapi/v3/allOpenOrders (TRADE)
type CancelAllOpenOrdersService struct {
	c           *FuturesClient
	symbol      string
	nonceWindow *int64
}

func (c *FuturesClient) NewCancelAllOpenOrdersService(symbol string) *CancelAllOpenOrdersService {
	return &CancelAllOpenOrdersService{c: c, symbol: symbol}
}

// SetNonceWindow sets (or, when ms <= 0, clears) the optional sequencer
// deadline in milliseconds (1–60000) counted from the request's nonce.
func (s *CancelAllOpenOrdersService) SetNonceWindow(ms int64) *CancelAllOpenOrdersService {
	s.nonceWindow = &ms
	return s
}

func (s *CancelAllOpenOrdersService) Do(ctx context.Context) (*GenericCodeMsg, error) {
	req := request.Delete(ctx, s.c, "/fapi/v3/allOpenOrders", map[string]string{"symbol": s.symbol})
	if s.nonceWindow != nil {
		req.WithNonceWindow(*s.nonceWindow)
	}
	return request.Do[GenericCodeMsg](req.WithSignature())
}

type GenericCodeMsg struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

// CancelMultipleOrdersService -- DELETE /fapi/v3/batchOrders (TRADE)
type CancelMultipleOrdersService struct {
	c      *FuturesClient
	params map[string]string
}

func (c *FuturesClient) NewCancelMultipleOrdersService(symbol string) *CancelMultipleOrdersService {
	return &CancelMultipleOrdersService{c: c, params: map[string]string{"symbol": symbol}}
}

func (s *CancelMultipleOrdersService) SetOrderIdList(ids []int64) *CancelMultipleOrdersService {
	data, _ := json.Marshal(ids)
	s.params["orderIdList"] = string(data)
	return s
}

func (s *CancelMultipleOrdersService) SetOrigClientOrderIdList(ids []string) *CancelMultipleOrdersService {
	data, _ := json.Marshal(ids)
	s.params["origClientOrderIdList"] = string(data)
	return s
}

// SetNonceWindow sets (or, when ms <= 0, clears) the optional sequencer
// deadline in milliseconds (1–60000) counted from the request's nonce.
func (s *CancelMultipleOrdersService) SetNonceWindow(ms int64) *CancelMultipleOrdersService {
	setNonceWindow(s.params, ms)
	return s
}

func (s *CancelMultipleOrdersService) Do(ctx context.Context) ([]json.RawMessage, error) {
	req := request.Delete(ctx, s.c, "/fapi/v3/batchOrders", s.params).WithSignature()
	resp, err := request.Do[[]json.RawMessage](req)
	if err != nil {
		return nil, err
	}
	return *resp, nil
}

// GuardedCancelOrderService -- DELETE /fapi/v3/guardedCancelOrder (TRADE)
//
// Same parameters and response as DELETE /fapi/v3/order, except the signature
// must replay the exact nonce that was submitted when the order was placed
// (POST /fapi/v3/order), not a fresh timestamp. The engine uses that on-chain
// nonce to guard against duplicate or out-of-order cancellations. Either
// orderId or origClientOrderId must be set.
type GuardedCancelOrderService struct {
	c      *FuturesClient
	nonce  int64
	params map[string]string
}

func (c *FuturesClient) NewGuardedCancelOrderService(symbol string, nonce int64) *GuardedCancelOrderService {
	return &GuardedCancelOrderService{c: c, nonce: nonce, params: map[string]string{"symbol": symbol}}
}

func (s *GuardedCancelOrderService) SetOrderId(id int64) *GuardedCancelOrderService {
	s.params["orderId"] = strconv.FormatInt(id, 10)
	return s
}

func (s *GuardedCancelOrderService) SetOrigClientOrderId(id string) *GuardedCancelOrderService {
	s.params["origClientOrderId"] = id
	return s
}

// SetNonceWindow sets (or, when ms <= 0, clears) the optional sequencer
// deadline in milliseconds (1–60000), measured from the original order's nonce
// rather than the time the cancel request is sent.
func (s *GuardedCancelOrderService) SetNonceWindow(ms int64) *GuardedCancelOrderService {
	setNonceWindow(s.params, ms)
	return s
}

func (s *GuardedCancelOrderService) Do(ctx context.Context) (*Order, error) {
	req := request.Delete(ctx, s.c, "/fapi/v3/guardedCancelOrder", s.params).WithSignatureNonce(s.nonce)
	return request.Do[Order](req)
}

// GuardedBatchOrdersService -- DELETE /fapi/v3/guardedBatchOrders (TRADE)
//
// Same parameters and response as DELETE /fapi/v3/batchOrders (cancel up to 10
// orders), except the signature must replay the exact nonce submitted when the
// orders were placed (POST /fapi/v3/batchOrders), not a fresh timestamp.
type GuardedBatchOrdersService struct {
	c      *FuturesClient
	nonce  int64
	params map[string]string
}

func (c *FuturesClient) NewGuardedBatchOrdersService(symbol string, nonce int64) *GuardedBatchOrdersService {
	return &GuardedBatchOrdersService{c: c, nonce: nonce, params: map[string]string{"symbol": symbol}}
}

func (s *GuardedBatchOrdersService) SetOrderIdList(ids []int64) *GuardedBatchOrdersService {
	data, _ := json.Marshal(ids)
	s.params["orderIdList"] = string(data)
	return s
}

func (s *GuardedBatchOrdersService) SetOrigClientOrderIdList(ids []string) *GuardedBatchOrdersService {
	data, _ := json.Marshal(ids)
	s.params["origClientOrderIdList"] = string(data)
	return s
}

// SetNonceWindow sets (or, when ms <= 0, clears) the optional sequencer
// deadline in milliseconds (1–60000), measured from the original batch order's
// nonce rather than the time the cancel request is sent.
func (s *GuardedBatchOrdersService) SetNonceWindow(ms int64) *GuardedBatchOrdersService {
	setNonceWindow(s.params, ms)
	return s
}

func (s *GuardedBatchOrdersService) Do(ctx context.Context) ([]json.RawMessage, error) {
	req := request.Delete(ctx, s.c, "/fapi/v3/guardedBatchOrders", s.params).WithSignatureNonce(s.nonce)
	resp, err := request.Do[[]json.RawMessage](req)
	if err != nil {
		return nil, err
	}
	return *resp, nil
}

// CountdownCancelAllService -- POST /fapi/v3/countdownCancelAll (TRADE)
//
// Heartbeat-style: call repeatedly to keep extending the countdown. A value
// of 0 disables the timer. The system polls roughly every 10ms, so don't
// rely on sub-second precision.
type CountdownCancelAllService struct {
	c             *FuturesClient
	symbol        string
	countdownTime int64
	nonceWindow   *int64
}

func (c *FuturesClient) NewCountdownCancelAllService(symbol string, countdownTimeMs int64) *CountdownCancelAllService {
	return &CountdownCancelAllService{c: c, symbol: symbol, countdownTime: countdownTimeMs}
}

// SetNonceWindow sets (or, when ms <= 0, clears) the optional sequencer
// deadline in milliseconds (1–60000) counted from the request's nonce.
func (s *CountdownCancelAllService) SetNonceWindow(ms int64) *CountdownCancelAllService {
	s.nonceWindow = &ms
	return s
}

func (s *CountdownCancelAllService) Do(ctx context.Context) (*CountdownCancelAllResponse, error) {
	req := request.Post(s.c, ctx, "/fapi/v3/countdownCancelAll", map[string]string{
		"symbol":        s.symbol,
		"countdownTime": strconv.FormatInt(s.countdownTime, 10),
	})
	if s.nonceWindow != nil {
		req.WithNonceWindow(*s.nonceWindow)
	}
	return request.Do[CountdownCancelAllResponse](req.WithSignature())
}

type CountdownCancelAllResponse struct {
	Symbol        string `json:"symbol"`
	CountdownTime string `json:"countdownTime"`
}

// GetOpenOrderService -- GET /fapi/v3/openOrder (USER_DATA)
type GetOpenOrderService struct {
	c      *FuturesClient
	params map[string]string
}

func (c *FuturesClient) NewGetOpenOrderService(symbol string) *GetOpenOrderService {
	return &GetOpenOrderService{c: c, params: map[string]string{"symbol": symbol}}
}

func (s *GetOpenOrderService) SetOrderId(id int64) *GetOpenOrderService {
	s.params["orderId"] = strconv.FormatInt(id, 10)
	return s
}

func (s *GetOpenOrderService) SetOrigClientOrderId(id string) *GetOpenOrderService {
	s.params["origClientOrderId"] = id
	return s
}

func (s *GetOpenOrderService) Do(ctx context.Context) (*Order, error) {
	req := request.Get(ctx, s.c, "/fapi/v3/openOrder", s.params).WithSignature()
	return request.Do[Order](req)
}

// GetOpenOrdersService -- GET /fapi/v3/openOrders (USER_DATA)
type GetOpenOrdersService struct {
	c      *FuturesClient
	params map[string]string
}

func (c *FuturesClient) NewGetOpenOrdersService() *GetOpenOrdersService {
	return &GetOpenOrdersService{c: c, params: map[string]string{}}
}

func (s *GetOpenOrdersService) SetSymbol(symbol string) *GetOpenOrdersService {
	s.params["symbol"] = symbol
	return s
}

func (s *GetOpenOrdersService) Do(ctx context.Context) ([]Order, error) {
	req := request.Get(ctx, s.c, "/fapi/v3/openOrders", s.params).WithSignature()
	resp, err := request.Do[[]Order](req)
	if err != nil {
		return nil, err
	}
	return *resp, nil
}

// GetAllOrdersService -- GET /fapi/v3/allOrders (USER_DATA)
//
// An empty symbol is left out of the request, which returns orders across all
// symbols.
type GetAllOrdersService struct {
	c      *FuturesClient
	params map[string]string
}

func (c *FuturesClient) NewGetAllOrdersService(symbol string) *GetAllOrdersService {
	s := &GetAllOrdersService{c: c, params: map[string]string{}}
	if symbol != "" {
		s.params["symbol"] = symbol
	}
	return s
}

func (s *GetAllOrdersService) SetOrderId(id int64) *GetAllOrdersService {
	s.params["orderId"] = strconv.FormatInt(id, 10)
	return s
}

func (s *GetAllOrdersService) SetStartTime(t time.Time) *GetAllOrdersService {
	s.params["startTime"] = strconv.FormatInt(t.UnixMilli(), 10)
	return s
}

func (s *GetAllOrdersService) SetEndTime(t time.Time) *GetAllOrdersService {
	s.params["endTime"] = strconv.FormatInt(t.UnixMilli(), 10)
	return s
}

func (s *GetAllOrdersService) SetLimit(limit int) *GetAllOrdersService {
	s.params["limit"] = strconv.Itoa(limit)
	return s
}

func (s *GetAllOrdersService) Do(ctx context.Context) ([]Order, error) {
	req := request.Get(ctx, s.c, "/fapi/v3/allOrders", s.params).WithSignature()
	resp, err := request.Do[[]Order](req)
	if err != nil {
		return nil, err
	}
	return *resp, nil
}

func setNonceWindow(params map[string]string, ms int64) {
	if ms <= 0 {
		params["nonceWindow"] = ""
		return
	}
	params["nonceWindow"] = strconv.FormatInt(ms, 10)
}
