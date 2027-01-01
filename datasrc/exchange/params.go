package exchange

import (
	"fmt"
	"reflect"
	"strings"
	"time"

	acct "github.com/plusev-terminal/go-plugin-common/v2/datasrc/exchange/account"
	tt "github.com/plusev-terminal/go-plugin-common/v2/trading"
	"github.com/plusev-terminal/go-plugin-common/v2/utils"
)

// GetAccountParams contains optional parameters for the getAccount command.
//
// These params are intentionally permissive; when omitted, plugins should return
// their default set of account+scopes.
type GetAccountParams struct {
	Scopes []acct.ScopeType `json:"scopes,omitempty" mapstructure:"scopes"`
}

func (p GetAccountParams) Validate() error { return nil }

// GetBalancesParams contains optional parameters for the getBalances command.
type GetBalancesParams struct {
	Scopes []acct.ScopeType `json:"scopes,omitempty" mapstructure:"scopes"`
}

func (p GetBalancesParams) Validate() error { return nil }

// GetPositionsParams contains optional parameters for the getPositions command.
type GetPositionsParams struct {
	Scopes []acct.ScopeType `json:"scopes,omitempty" mapstructure:"scopes"`
}

func (p GetPositionsParams) Validate() error { return nil }

// GetOrdersParams contains optional parameters for the getOrders command.
//
// When OpenOnly is true, plugins should return only open orders
// (unfilled or partially filled, depending on exchange semantics).
type GetOrdersParams struct {
	OpenOnly bool `json:"openOnly" mapstructure:"openOnly"`
}

func (p GetOrdersParams) Validate() error { return nil }

// CreateOrdersParams contains parameters for the createOrders command.
// Orders supports batch creation; plugins may combine into native bracket/oco orders.
type CreateOrdersParams struct {
	Orders               []CreateOrderParams `json:"orders" mapstructure:"orders" validate:"required,min=1"`
	CancelGroupOnFailure bool                `json:"cancelGroupOnFailure,omitempty" mapstructure:"cancelGroupOnFailure"`
}

// CancelOrdersParams contains parameters for the cancelOrders command.
// If IDs is empty, plugins should cancel all pending orders (and algo orders where supported).
type CancelOrdersParams struct {
	Market tt.Market `json:"market,omitempty" mapstructure:"market"`
	IDs    []string  `json:"ids,omitempty" mapstructure:"ids"`
}

func (p CancelOrdersParams) Validate() error {
	hasMarket := strings.TrimSpace(p.Market.Symbol) != ""

	if len(p.IDs) > 0 && !hasMarket {
		return fmt.Errorf("market.symbol is required")
	}

	// A market decides the venue endpoint (spot vs derivatives) — and for
	// cancel-all, WHICH book is cleared — so its type must be explicit.
	if hasMarket && !p.Market.AssetType.Valid() {
		return fmt.Errorf("market.assetType is required and must be one of %s (got %q)", assetTypeList(), p.Market.AssetType)
	}

	return nil
}

func (p CreateOrdersParams) Validate() error {
	if len(p.Orders) == 0 {
		return fmt.Errorf("orders is required")
	}
	for i, order := range p.Orders {
		if order.Market.Symbol == "" {
			return fmt.Errorf("orders[%d].market.symbol is required", i)
		}
		if !order.Market.AssetType.Valid() {
			return fmt.Errorf("orders[%d].market.assetType is required and must be one of %s (got %q)", i, assetTypeList(), order.Market.AssetType)
		}
		if order.Side == "" || order.Side == acct.OrderSideUnknown {
			return fmt.Errorf("orders[%d].side is required", i)
		}
		if order.Type == "" || order.Type == acct.OrderTypeUnknown {
			return fmt.Errorf("orders[%d].type is required", i)
		}
		if !order.ClosePosition && order.Quantity == "" && order.QuoteQuantity == "" {
			return fmt.Errorf("orders[%d].quantity or orders[%d].quoteQuantity is required", i, i)
		}

		requiresPrice := false
		requiresStop := false
		requiresTakeProfit := false
		requiresTrailing := false

		switch order.Type {
		case acct.OrderTypeLimit:
			requiresPrice = true
		case acct.OrderTypeStopLimit:
			requiresPrice = true
			requiresStop = true
		case acct.OrderTypeTakeProfitLimit:
			requiresPrice = true
			requiresTakeProfit = true
		case acct.OrderTypeStop, acct.OrderTypeStopMarket:
			requiresStop = true
		case acct.OrderTypeTakeProfit, acct.OrderTypeTakeProfitMarket:
			requiresTakeProfit = true
		case acct.OrderTypeTrailingStop:
			requiresTrailing = true
		}

		if requiresPrice && order.Price == "" {
			return fmt.Errorf("orders[%d].price is required for type %s", i, order.Type)
		}
		if requiresStop && order.TriggerPrice == "" && order.StopPrice == "" {
			return fmt.Errorf("orders[%d].triggerPrice or orders[%d].stopPrice is required for type %s", i, i, order.Type)
		}
		if requiresTakeProfit && order.TriggerPrice == "" && order.TakeProfitPrice == "" {
			return fmt.Errorf("orders[%d].triggerPrice or orders[%d].takeProfitPrice is required for type %s", i, i, order.Type)
		}
		if requiresTrailing && order.TrailingAmount == "" && order.TrailingPercent == "" {
			return fmt.Errorf("orders[%d].trailingAmount or orders[%d].trailingPercent is required for type %s", i, i, order.Type)
		}
		if order.TrailingAmount != "" && order.TrailingPercent != "" {
			return fmt.Errorf("orders[%d] sets both trailingAmount and trailingPercent; set exactly one", i)
		}
		if order.TimeInForce == acct.TimeInForceGTD && order.ExpireTime == "" {
			return fmt.Errorf("orders[%d].expireTime is required for timeInForce gtd", i)
		}
		if order.ExpireTime != "" && order.TimeInForce != acct.TimeInForceGTD {
			return fmt.Errorf("orders[%d].expireTime requires timeInForce gtd", i)
		}
		if order.TriggerSource != "" && !order.TriggerSource.Valid() {
			return fmt.Errorf("orders[%d].triggerSource %q is unknown (want last, mark or index)", i, order.TriggerSource)
		}
	}
	return nil
}

// CreateOrderParams represents one normalized order request.
// All numeric values are strings to preserve precision.
//
// Routing: Market identifies the instrument, and its AssetType (required —
// see CreateOrdersParams.Validate) decides which venue endpoint serves the
// order. There is deliberately no second instrument taxonomy (the v1 Scope
// field is gone). Account and margin mode — spot cash vs margin wallet,
// cross vs isolated — are the venue/account default; the contract has no
// field for them yet. Like every optional feature, such a field will be
// capability-gated (see OrderCapabilities): plugins that do not declare it
// never receive it.
type CreateOrderParams struct {
	Market tt.Market `json:"market,omitempty" mapstructure:"market"`

	Side acct.OrderSide `json:"side" mapstructure:"side" validate:"required"`
	Type acct.OrderType `json:"type" mapstructure:"type" validate:"required"`

	Quantity      string `json:"quantity,omitempty" mapstructure:"quantity"`
	QuoteQuantity string `json:"quoteQuantity,omitempty" mapstructure:"quoteQuantity"`
	Price         string `json:"price,omitempty" mapstructure:"price"`

	// TriggerPrice is the activation price of a conditional order (stop loss,
	// take profit, trailing activation). Which normalized type consumes it is
	// defined by Type; StopPrice/TakeProfitPrice remain as type-specific
	// aliases for callers that build orders field-by-field — when several are
	// set, plugins resolve TriggerPrice > the alias matching Type.
	TriggerPrice    string `json:"triggerPrice,omitempty" mapstructure:"triggerPrice"`
	StopPrice       string `json:"stopPrice,omitempty" mapstructure:"stopPrice"`
	TakeProfitPrice string `json:"takeProfitPrice,omitempty" mapstructure:"takeProfitPrice"`

	// Trailing stop distance. Exactly one unit per venue: TrailingAmount is
	// an absolute price distance; TrailingPercent is a percentage of the
	// reference price (e.g. Binance callbackRate 1.5 = 1.5%). ActivationPrice
	// optionally gates when trailing starts.
	TrailingAmount  string `json:"trailingAmount,omitempty" mapstructure:"trailingAmount"`
	TrailingPercent string `json:"trailingPercent,omitempty" mapstructure:"trailingPercent"`
	ActivationPrice string `json:"activationPrice,omitempty" mapstructure:"activationPrice"`

	TimeInForce   acct.TimeInForce `json:"timeInForce,omitempty" mapstructure:"timeInForce"`
	ReduceOnly    bool             `json:"reduceOnly,omitempty" mapstructure:"reduceOnly"`
	PostOnly      bool             `json:"postOnly,omitempty" mapstructure:"postOnly"`
	ClosePosition bool             `json:"closePosition,omitempty" mapstructure:"closePosition"`

	// TriggerSource selects the price a conditional order triggers against:
	// last traded price, mark price or index price (Binance workingType,
	// Bybit triggerBy — same concept). Empty means the venue default
	// (OrderCapabilities.DefaultTriggerSource), which differs per venue.
	TriggerSource acct.TriggerSource `json:"triggerSource,omitempty" mapstructure:"triggerSource"`

	// ExpireTime is the good-until instant for TimeInForceGTD, in Unix
	// milliseconds. Required with GTD and rejected without it.
	ExpireTime string `json:"expireTime,omitempty" mapstructure:"expireTime"`

	ClientOrderID string `json:"clientOrderId,omitempty" mapstructure:"clientOrderId"`
	GroupID       string `json:"groupId,omitempty" mapstructure:"groupId"`
	PositionSide  string `json:"positionSide,omitempty" mapstructure:"positionSide"`

	Extra map[string]any `json:"extra,omitempty" mapstructure:"extra"`
}

func normalizeScopesAny(v any) []acct.ScopeType {
	arr, ok := v.([]any)
	if !ok {
		return nil
	}

	res := make([]acct.ScopeType, 0, len(arr))
	for _, it := range arr {
		s, ok := it.(string)
		if !ok {
			continue
		}
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		res = append(res, acct.ScopeType(s))
	}

	return res
}

// GetAccountParamsFromMap extracts GetAccountParams from a validated map.
func GetAccountParamsFromMap(data map[string]any) GetAccountParams {
	return GetAccountParams{Scopes: normalizeScopesAny(data["scopes"])}
}

// GetBalancesParamsFromMap extracts GetBalancesParams from a validated map.
func GetBalancesParamsFromMap(data map[string]any) GetBalancesParams {
	return GetBalancesParams{Scopes: normalizeScopesAny(data["scopes"])}
}

// GetPositionsParamsFromMap extracts GetPositionsParams from a validated map.
func GetPositionsParamsFromMap(data map[string]any) GetPositionsParams {
	return GetPositionsParams{Scopes: normalizeScopesAny(data["scopes"])}
}

// GetOrdersParamsFromMap extracts GetOrdersParams from a validated map.
func GetOrdersParamsFromMap(data map[string]any) GetOrdersParams {
	openOnly := false
	if v, ok := data["openOnly"].(bool); ok {
		openOnly = v
	}
	return GetOrdersParams{OpenOnly: openOnly}
}

// CreateOrdersParamsFromMap extracts CreateOrdersParams from a validated map.
func CreateOrdersParamsFromMap(data map[string]any) CreateOrdersParams {
	params := CreateOrdersParams{}

	if v, ok := data["cancelGroupOnFailure"].(bool); ok {
		params.CancelGroupOnFailure = v
	}

	if rawOrders, ok := data["orders"].([]any); ok {
		orders := make([]CreateOrderParams, 0, len(rawOrders))

		for _, raw := range rawOrders {
			orderMap, ok := raw.(map[string]any)
			if !ok {
				continue
			}

			var order CreateOrderParams
			if err := utils.MapToStruct(orderMap, &order); err != nil {
				continue
			}

			orders = append(orders, order)
		}

		params.Orders = orders
	}

	return params
}

// createOrderKeys is the set of wire keys CreateOrderParams defines.
var createOrderKeys = func() map[string]bool {
	keys := map[string]bool{}
	t := reflect.TypeOf(CreateOrderParams{})

	for i := 0; i < t.NumField(); i++ {
		name := strings.Split(t.Field(i).Tag.Get("mapstructure"), ",")[0]

		if name == "" {
			name = t.Field(i).Name
		}

		keys[name] = true
	}

	return keys
}()

// ParseCreateOrdersParams is the strict counterpart of
// CreateOrdersParamsFromMap: it REJECTS orders that do not parse and keys the
// contract does not define, where the lenient variant skips them. A
// misspelled or retired field (v1's trailingDelta or scope, a flat symbol)
// must fail loudly instead of vanishing — and a malformed stop-loss leg must
// never silently drop out of a bracket while its entry is placed. Market
// objects may carry extra keys (pickers decorate them); only order-level and
// batch-level keys are checked. The host runs this before dispatch.
func ParseCreateOrdersParams(data map[string]any) (CreateOrdersParams, error) {
	params := CreateOrdersParams{}

	for key := range data {
		if key != "orders" && key != "cancelGroupOnFailure" {
			return params, fmt.Errorf("unknown createOrders parameter %q", key)
		}
	}

	if v, ok := data["cancelGroupOnFailure"]; ok {
		b, isBool := v.(bool)

		if !isBool {
			return params, fmt.Errorf("cancelGroupOnFailure must be a boolean")
		}

		params.CancelGroupOnFailure = b
	}

	var rawOrders []map[string]any

	switch v := data["orders"].(type) {
	case []any:
		for i, raw := range v {
			orderMap, ok := raw.(map[string]any)

			if !ok {
				return params, fmt.Errorf("orders[%d] must be an object", i)
			}

			rawOrders = append(rawOrders, orderMap)
		}
	case []map[string]any:
		rawOrders = v
	default:
		return params, fmt.Errorf("orders must be a list")
	}

	for i, orderMap := range rawOrders {
		for key := range orderMap {
			if !createOrderKeys[key] {
				return params, fmt.Errorf("orders[%d]: unknown field %q", i, key)
			}
		}

		var order CreateOrderParams

		if err := utils.MapToStruct(orderMap, &order); err != nil {
			return params, fmt.Errorf("orders[%d]: %w", i, err)
		}

		params.Orders = append(params.Orders, order)
	}

	return params, nil
}

// assetTypeList renders the contract's asset type vocabulary for errors.
func assetTypeList() string {
	types := tt.AssetTypes()
	parts := make([]string, 0, len(types))

	for _, t := range types {
		parts = append(parts, string(t))
	}

	return strings.Join(parts, ", ")
}

// validateOptionalAssetType rejects asset types outside the vocabulary; the
// empty value (unspecified) is left to the venue's ResolveAssetType.
func validateOptionalAssetType(field string, a tt.AssetType) error {
	if a != "" && !a.Valid() {
		return fmt.Errorf("%s %q is unknown (want one of %s)", field, a, assetTypeList())
	}

	return nil
}

// CancelOrdersParamsFromMap extracts CancelOrdersParams from a validated map.
func CancelOrdersParamsFromMap(data map[string]any) CancelOrdersParams {
	params := CancelOrdersParams{}
	params.IDs = utils.NormalizeStringsAny(data["ids"])
	if v, ok := data["market"].(map[string]any); ok {
		_ = utils.MapToStruct(v, &params.Market)
	}
	return params
}

// ModifyOrdersParams contains parameters for the modifyOrders command.
//
// modifyOrders is an OPTIONAL command: plugins whose exchange has no native
// order amend simply never register it, and hosts fall back to
// cancel-and-replace. Only the fields provided on each order are changed.
type ModifyOrdersParams struct {
	Market tt.Market           `json:"market,omitempty" mapstructure:"market"`
	Orders []ModifyOrderParams `json:"orders" mapstructure:"orders" validate:"required,min=1"`
}

// ModifyOrderParams represents one order modification request.
// All numeric values are strings to preserve precision.
type ModifyOrderParams struct {
	OrderID string `json:"orderId" mapstructure:"orderId" validate:"required"`

	// New limit price (limit and stop-limit orders).
	Price string `json:"price,omitempty" mapstructure:"price"`

	// New trigger price (stop and take-profit orders).
	TriggerPrice string `json:"triggerPrice,omitempty" mapstructure:"triggerPrice"`

	// New quantity (base currency). Omitted = unchanged.
	Quantity string `json:"quantity,omitempty" mapstructure:"quantity"`
}

func (p ModifyOrdersParams) Validate() error {
	if strings.TrimSpace(p.Market.Symbol) == "" {
		return fmt.Errorf("market.symbol is required")
	}
	if !p.Market.AssetType.Valid() {
		return fmt.Errorf("market.assetType is required and must be one of %s (got %q)", assetTypeList(), p.Market.AssetType)
	}
	if len(p.Orders) == 0 {
		return fmt.Errorf("orders is required")
	}

	for i, order := range p.Orders {
		if strings.TrimSpace(order.OrderID) == "" {
			return fmt.Errorf("orders[%d].orderId is required", i)
		}

		if order.Price == "" && order.TriggerPrice == "" && order.Quantity == "" {
			return fmt.Errorf("orders[%d] must modify at least one of price, triggerPrice or quantity", i)
		}
	}

	return nil
}

// ModifyOrdersParamsFromMap extracts ModifyOrdersParams from a validated map.
func ModifyOrdersParamsFromMap(data map[string]any) ModifyOrdersParams {
	params := ModifyOrdersParams{}

	if v, ok := data["market"].(map[string]any); ok {
		_ = utils.MapToStruct(v, &params.Market)
	}

	if rawOrders, ok := data["orders"].([]any); ok {
		orders := make([]ModifyOrderParams, 0, len(rawOrders))

		for _, raw := range rawOrders {
			orderMap, ok := raw.(map[string]any)
			if !ok {
				continue
			}

			var order ModifyOrderParams
			if err := utils.MapToStruct(orderMap, &order); err != nil {
				continue
			}

			orders = append(orders, order)
		}

		params.Orders = orders
	}

	return params
}

// GetMarketParams contains parameters for the getMarket command.
//
// CEX sources typically identify a market by Symbol (+ optional AssetType).
// DEX sources use Address (e.g. pool/contract address) since symbols are ambiguous across pools.
// At least one of Symbol or Address must be provided.
type GetMarketParams struct {
	Symbol    string       `json:"symbol,omitempty" mapstructure:"symbol"`
	AssetType tt.AssetType `json:"assetType,omitempty" mapstructure:"assetType"`
	Address   string       `json:"address,omitempty" mapstructure:"address"`
}

func (p GetMarketParams) Validate() error {
	if p.Symbol == "" && p.Address == "" {
		return fmt.Errorf("symbol or address is required")
	}
	return validateOptionalAssetType("assetType", p.AssetType)
}

// GetMarketParamsFromMap extracts GetMarketParams from a validated map.
func GetMarketParamsFromMap(data map[string]any) GetMarketParams {
	return GetMarketParams{
		Symbol:    utils.GetValue[string]("symbol", data),
		AssetType: tt.AssetType(utils.GetValue[string]("assetType", data)),
		Address:   utils.GetValue[string]("address", data),
	}
}

// OHLCVStreamParams contains parameters for the ohlcvStream command
type OHLCVStreamParams struct {
	// Market is required. It provides full context (assetType, base/quote, etc).
	Market    tt.Market `json:"market" mapstructure:"market" validate:"required"`
	Timeframe string    `json:"timeframe" mapstructure:"timeframe" validate:"required"`
}

func (p OHLCVStreamParams) Validate() error {
	if p.Timeframe == "" {
		return fmt.Errorf("timeframe is required")
	}
	if p.Market.Symbol == "" {
		return fmt.Errorf("market.symbol is required")
	}
	return validateOptionalAssetType("market.assetType", p.Market.AssetType)
}

// GetOHLCVParams contains parameters for the getOHLCV (historical data) command
type GetOHLCVParams struct {
	Market          tt.Market  `json:"market" mapstructure:"market" validate:"required"`
	Timeframe       string     `json:"timeframe" mapstructure:"timeframe" validate:"required"`
	StartTime       *time.Time `json:"startTime,omitempty" mapstructure:"startTime"`
	EndTime         *time.Time `json:"endTime,omitempty" mapstructure:"endTime"`
	Limit           int        `json:"limit,omitempty" mapstructure:"limit"`
	Sort            string     `json:"sort,omitempty" mapstructure:"sort"`
	CacheForSeconds int        `json:"cacheFor,omitempty" mapstructure:"cacheFor"` // in seconds
}

func (p GetOHLCVParams) Validate() error {
	if p.Timeframe == "" {
		return fmt.Errorf("timeframe is required")
	}

	if p.Market.Symbol == "" {
		return fmt.Errorf("market.symbol is required")
	}
	return validateOptionalAssetType("market.assetType", p.Market.AssetType)
}

// OHLCVStreamParamsFromMap extracts OHLCVStreamParams from validated map
func OHLCVStreamParamsFromMap(data map[string]any) OHLCVStreamParams {
	params := OHLCVStreamParams{Timeframe: utils.GetValue[string]("timeframe", data)}
	if v, ok := data["market"].(map[string]any); ok {
		_ = utils.MapToStruct(v, &params.Market)
	}
	return params
}

// GetOHLCVParamsFromMap extracts GetOHLCVParams from validated map
func GetOHLCVParamsFromMap(data map[string]any) GetOHLCVParams {
	params := GetOHLCVParams{
		Timeframe:       utils.GetValue[string]("timeframe", data),
		StartTime:       utils.ExtractTime("startTime", data),
		EndTime:         utils.ExtractTime("endTime", data),
		Limit:           utils.ExtractInt("limit", data),
		Sort:            utils.GetValue[string]("sort", data),
		CacheForSeconds: utils.ExtractInt("cacheFor", data),
	}
	if v, ok := data["market"].(map[string]any); ok {
		_ = utils.MapToStruct(v, &params.Market)
	}
	return params
}

// ---------------------------------------------------------------------------
// Tax / History params
// ---------------------------------------------------------------------------

// GetTradeHistoryParams contains parameters for the getTradeHistory command.
// Plugins paginate through exchange trade history and return []trading.TradeRecord.
type GetTradeHistoryParams struct {
	Market    tt.Market  `json:"market,omitempty" mapstructure:"market"` // Optional symbol filter
	StartTime *time.Time `json:"startTime,omitempty" mapstructure:"startTime"`
	EndTime   *time.Time `json:"endTime,omitempty" mapstructure:"endTime"`
	Limit     int        `json:"limit,omitempty" mapstructure:"limit"`   // 0 = exchange default
	Cursor    string     `json:"cursor,omitempty" mapstructure:"cursor"` // Opaque pagination cursor
	Sort      string     `json:"sort,omitempty" mapstructure:"sort"`     // "asc" or "desc"
}

func (p GetTradeHistoryParams) Validate() error { return nil }

// GetTradeHistoryParamsFromMap extracts GetTradeHistoryParams from a validated map.
func GetTradeHistoryParamsFromMap(data map[string]any) GetTradeHistoryParams {
	params := GetTradeHistoryParams{
		StartTime: utils.ExtractTime("startTime", data),
		EndTime:   utils.ExtractTime("endTime", data),
		Limit:     utils.ExtractInt("limit", data),
		Cursor:    utils.GetValue[string]("cursor", data),
		Sort:      utils.GetValue[string]("sort", data),
	}
	if v, ok := data["market"].(map[string]any); ok {
		_ = utils.MapToStruct(v, &params.Market)
	}
	return params
}

// GetRecentFillsParams contains parameters for the getRecentFills command.
type GetRecentFillsParams struct {
	Since *time.Time `json:"since,omitempty" mapstructure:"since"` // nil = the venue's default window
	Limit int        `json:"limit,omitempty" mapstructure:"limit"` // the newest Limit fills; 0 = the plugin's default
}

func (p GetRecentFillsParams) Validate() error { return nil }

// GetRecentFillsParamsFromMap extracts GetRecentFillsParams from a validated map.
func GetRecentFillsParamsFromMap(data map[string]any) GetRecentFillsParams {
	return GetRecentFillsParams{
		Since: utils.ExtractTime("since", data),
		Limit: utils.ExtractInt("limit", data),
	}
}

// GetOrderHistoryParams contains parameters for the getOrderHistory command.
// Used when an exchange doesn't expose a dedicated trade/fill endpoint — the plugin
// returns order records that the host normalises into TradeRecords.
type GetOrderHistoryParams struct {
	Market    tt.Market  `json:"market,omitempty" mapstructure:"market"`
	StartTime *time.Time `json:"startTime,omitempty" mapstructure:"startTime"`
	EndTime   *time.Time `json:"endTime,omitempty" mapstructure:"endTime"`
	Limit     int        `json:"limit,omitempty" mapstructure:"limit"`
	Cursor    string     `json:"cursor,omitempty" mapstructure:"cursor"`
	Sort      string     `json:"sort,omitempty" mapstructure:"sort"`
}

func (p GetOrderHistoryParams) Validate() error { return nil }

// GetOrderHistoryParamsFromMap extracts GetOrderHistoryParams from a validated map.
func GetOrderHistoryParamsFromMap(data map[string]any) GetOrderHistoryParams {
	params := GetOrderHistoryParams{
		StartTime: utils.ExtractTime("startTime", data),
		EndTime:   utils.ExtractTime("endTime", data),
		Limit:     utils.ExtractInt("limit", data),
		Cursor:    utils.GetValue[string]("cursor", data),
		Sort:      utils.GetValue[string]("sort", data),
	}
	if v, ok := data["market"].(map[string]any); ok {
		_ = utils.MapToStruct(v, &params.Market)
	}
	return params
}

// GetTransferHistoryParams contains parameters for the getTransferHistory command.
// Plugins paginate through exchange deposit/withdrawal history and return []trading.TransferRecord.
type GetTransferHistoryParams struct {
	Asset     string     `json:"asset,omitempty" mapstructure:"asset"`   // Optional asset filter
	Action    string     `json:"action,omitempty" mapstructure:"action"` // "deposit", "withdrawal", or "" for both
	StartTime *time.Time `json:"startTime,omitempty" mapstructure:"startTime"`
	EndTime   *time.Time `json:"endTime,omitempty" mapstructure:"endTime"`
	Limit     int        `json:"limit,omitempty" mapstructure:"limit"`
	Cursor    string     `json:"cursor,omitempty" mapstructure:"cursor"`
	Sort      string     `json:"sort,omitempty" mapstructure:"sort"`
}

func (p GetTransferHistoryParams) Validate() error { return nil }

// GetTransferHistoryParamsFromMap extracts GetTransferHistoryParams from a validated map.
func GetTransferHistoryParamsFromMap(data map[string]any) GetTransferHistoryParams {
	params := GetTransferHistoryParams{
		Asset:     utils.GetValue[string]("asset", data),
		Action:    utils.GetValue[string]("action", data),
		StartTime: utils.ExtractTime("startTime", data),
		EndTime:   utils.ExtractTime("endTime", data),
		Limit:     utils.ExtractInt("limit", data),
		Cursor:    utils.GetValue[string]("cursor", data),
		Sort:      utils.GetValue[string]("sort", data),
	}
	return params
}
