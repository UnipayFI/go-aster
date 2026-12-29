package futures

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/UnipayFI/go-aster/v3/client"
	"github.com/UnipayFI/go-aster/v3/common"
)

// liveSymbol is BTCUSDT from a live /fapi/v3/exchangeInfo (filters dropped).
// The docs name the order types "OrderType"; the API sends "orderTypes".
const liveSymbol = `{"symbol":"BTCUSDT","orderTypes":["LIMIT","MARKET","STOP","STOP_MARKET","TAKE_PROFIT",` +
	`"TAKE_PROFIT_MARKET","TRAILING_STOP_MARKET"],"timeInForce":["GTC","IOC","GTX","HIDDEN"],` +
	`"pair":"BTCUSDT","contractType":"PERPETUAL","status":"TRADING","baseAsset":"BTC","quoteAsset":"USDT",` +
	`"marginAsset":"USDT","pricePrecision":1,"quantityPrecision":3,"triggerProtect":"0.0200","liquidationFee":"0.025000",` +
	`"marginModeRestriction":"NORMAL"}`

func TestFuturesSymbolOrderTypes(t *testing.T) {
	var s FuturesSymbol
	if err := common.JSONUnmarshal([]byte(liveSymbol), &s); err != nil {
		t.Fatal(err)
	}
	if len(s.OrderTypes) != 7 || s.OrderTypes[0] != "LIMIT" || s.OrderTypes[6] != "TRAILING_STOP_MARKET" {
		t.Errorf("OrderTypes = %v", s.OrderTypes)
	}
	if len(s.TimeInForce) != 4 {
		t.Errorf("TimeInForce = %v", s.TimeInForce)
	}
	if s.MarginModeRestriction != MarginModeRestrictionNormal {
		t.Errorf("MarginModeRestriction = %q, want %q", s.MarginModeRestriction, MarginModeRestrictionNormal)
	}
}

func TestFuturesSymbolMarginModeRestriction(t *testing.T) {
	cases := []struct {
		raw  string
		want MarginModeRestriction
	}{
		{`{"symbol":"BTCUSDT","marginModeRestriction":"NORMAL"}`, MarginModeRestrictionNormal},
		{`{"symbol":"FOOUSDT","marginModeRestriction":"ISOLATED_ONLY"}`, MarginModeRestrictionIsolatedOnly},
		{`{"symbol":"BARUSDT","marginModeRestriction":"STRICT_ISOLATED"}`, MarginModeRestrictionStrictIsolated},
	}
	for _, tc := range cases {
		var s FuturesSymbol
		if err := common.JSONUnmarshal([]byte(tc.raw), &s); err != nil {
			t.Fatalf("unmarshal %s: %v", tc.raw, err)
		}
		if s.MarginModeRestriction != tc.want {
			t.Errorf("raw %s: got %q, want %q", tc.raw, s.MarginModeRestriction, tc.want)
		}
	}
}

// liveBookTicker is a live /fapi/v3/ticker/bookTicker?symbol=BTCUSDT response.
const liveBookTicker = `{"symbol":"BTCUSDT","bidPrice":"83303.9","bidQty":"4.797","askPrice":"83304.0",` +
	`"askQty":"0.001","time":1790610988500,"lastUpdateId":571363136052}`

func TestBookTickerLastUpdateID(t *testing.T) {
	var b BookTicker
	if err := common.JSONUnmarshal([]byte(liveBookTicker), &b); err != nil {
		t.Fatal(err)
	}
	if b.LastUpdateId != 571363136052 || !b.Time.Equal(time.UnixMilli(1790610988500)) || b.AskPrice.String() != "83304" {
		t.Errorf("decoded %+v", b)
	}
}

// TestGetRemainingOpenableNotionalValue checks the request and decodes a live
// /fapi/v3/remainingOpenableNotionalValue?symbol=BTCUSDT&leverage=10 response.
func TestGetRemainingOpenableNotionalValue(t *testing.T) {
	var gotPath string
	var gotQuery url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotQuery = r.URL.Path, r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"remainingOpenableNotionalValue":"531083199.18960000000"}`))
	}))
	defer srv.Close()

	got, err := NewFuturesClient(client.WithBaseURL(srv.URL)).
		NewGetRemainingOpenableNotionalValueService("BTCUSDT", 10).Do(context.Background())
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	if gotPath != "/fapi/v3/remainingOpenableNotionalValue" {
		t.Errorf("path = %q", gotPath)
	}
	assertCovers(t, gotQuery, map[string]string{"symbol": "BTCUSDT", "leverage": "10"})
	if gotQuery.Has("signature") {
		t.Error("public endpoint was signed")
	}
	if got.RemainingOpenableNotionalValue.String() != "531083199.1896" {
		t.Errorf("RemainingOpenableNotionalValue = %s", got.RemainingOpenableNotionalValue)
	}
}

// liveAssetLogos is the head of a live /fapi/v3/common/asset/all-asset-logo
// response.
const liveAssetLogos = `[{"assetCode":"BTC","logoUrl":"https://static.apollox.com/image/admin_mgs_image_upload/` +
	`20251010/1d7eca3f-2cc2-4d20-b39e-e93e104efc38.png"},{"assetCode":"ETH","logoUrl":"https://static.apollox.com/` +
	`image/admin_mgs_image_upload/20251010/29537d4d-7a9e-4074-baed-60ba2b9a40ce.png"}]`

func TestGetAllAssetLogos(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(liveAssetLogos))
	}))
	defer srv.Close()

	got, err := NewFuturesClient(client.WithBaseURL(srv.URL)).NewGetAllAssetLogosService().Do(context.Background())
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	if gotPath != "/fapi/v3/common/asset/all-asset-logo" {
		t.Errorf("path = %q", gotPath)
	}
	if len(got) != 2 || got[1].AssetCode != "ETH" ||
		got[0].LogoURL != "https://static.apollox.com/image/admin_mgs_image_upload/20251010/1d7eca3f-2cc2-4d20-b39e-e93e104efc38.png" {
		t.Errorf("decoded %+v", got)
	}
}

// liveExchangeInfoHead is a live /fapi/v3/exchangeInfo response with the
// symbols and assets dropped.
const liveExchangeInfoHead = `{"timezone":"UTC","serverTime":1791471905124,"futuresType":"U_MARGINED",` +
	`"rateLimits":[{"rateLimitType":"ORDERS","interval":"SECOND","intervalNum":10,"limit":300}],` +
	`"exchangeFilters":[],"assets":[],"symbols":[]}`

func TestExchangeInfoFuturesType(t *testing.T) {
	var e ExchangeInfoResponse
	if err := common.JSONUnmarshal([]byte(liveExchangeInfoHead), &e); err != nil {
		t.Fatal(err)
	}
	if e.FuturesType != "U_MARGINED" || !e.ServerTime.Equal(time.UnixMilli(1791471905124)) ||
		len(e.RateLimits) != 1 || e.RateLimits[0].Interval != "SECOND" {
		t.Errorf("decoded %+v", e)
	}
}

// livePositionLongShortRatio is a live /fapi/v3/positionLongShortRatio?symbol=BTCUSDT response.
const livePositionLongShortRatio = `[{"symbol":"BTCUSDT","longPct":"0.671","shortPct":"0.329","longShortRatio":"2.043","time":1798560480003}]`

func TestGetPositionLongShortRatio(t *testing.T) {
	var gotPath string
	var gotQuery url.Values
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotQuery = r.URL.Path, r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	c := NewFuturesClient(client.WithBaseURL(srv.URL))

	body = livePositionLongShortRatio
	got, err := c.NewGetPositionLongShortRatioService().SetSymbol("BTCUSDT").Do(context.Background())
	if err != nil {
		t.Fatalf("Do(symbol): %v", err)
	}
	if gotPath != "/fapi/v3/positionLongShortRatio" {
		t.Errorf("path = %q", gotPath)
	}
	assertCovers(t, gotQuery, map[string]string{"symbol": "BTCUSDT"})
	if gotQuery.Has("signature") {
		t.Error("public endpoint was signed")
	}
	if len(got) != 1 || got[0].Symbol != "BTCUSDT" ||
		got[0].LongPct.String() != "0.671" || got[0].ShortPct.String() != "0.329" ||
		got[0].LongShortRatio == nil || got[0].LongShortRatio.String() != "2.043" ||
		!got[0].Time.Equal(time.UnixMilli(1798560480003)) {
		t.Errorf("decoded %+v", got)
	}

	body = `[{"symbol":"BTCUSDT","longPct":"0.671","shortPct":"0.329","longShortRatio":"2.043","time":1798560480003},` +
		`{"symbol":"NEWUSDT","longPct":"0.000","shortPct":"0.000","longShortRatio":null,"time":1798560480003}]`
	got, err = c.NewGetPositionLongShortRatioService().Do(context.Background())
	if err != nil {
		t.Fatalf("Do(all): %v", err)
	}
	if gotQuery.Has("symbol") {
		t.Errorf("unexpected symbol query %q", gotQuery.Get("symbol"))
	}
	if len(got) != 2 || got[1].Symbol != "NEWUSDT" || got[1].LongShortRatio != nil ||
		got[1].LongPct.String() != "0" || got[1].ShortPct.String() != "0" {
		t.Errorf("decoded %+v", got)
	}
}

// liveOpenOrderLongShortRatio is a live /fapi/v3/openOrderLongShortRatio?symbol=BTCUSDT response.
const liveOpenOrderLongShortRatio = `[{"symbol":"BTCUSDT","longPct":"0.496","shortPct":"0.504","longShortRatio":"0.983","time":1798560480003}]`

func TestGetOpenOrderLongShortRatio(t *testing.T) {
	var gotPath string
	var gotQuery url.Values
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotQuery = r.URL.Path, r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	c := NewFuturesClient(client.WithBaseURL(srv.URL))

	body = liveOpenOrderLongShortRatio
	got, err := c.NewGetOpenOrderLongShortRatioService().SetSymbol("BTCUSDT").Do(context.Background())
	if err != nil {
		t.Fatalf("Do(symbol): %v", err)
	}
	if gotPath != "/fapi/v3/openOrderLongShortRatio" {
		t.Errorf("path = %q", gotPath)
	}
	assertCovers(t, gotQuery, map[string]string{"symbol": "BTCUSDT"})
	if gotQuery.Has("signature") {
		t.Error("public endpoint was signed")
	}
	if len(got) != 1 || got[0].Symbol != "BTCUSDT" ||
		got[0].LongPct.String() != "0.496" || got[0].ShortPct.String() != "0.504" ||
		got[0].LongShortRatio == nil || got[0].LongShortRatio.String() != "0.983" ||
		!got[0].Time.Equal(time.UnixMilli(1798560480003)) {
		t.Errorf("decoded %+v", got)
	}

	body = `[{"symbol":"NEWUSDT","longPct":"0.000","shortPct":"0.000","longShortRatio":null,"time":1798560480003}]`
	got, err = c.NewGetOpenOrderLongShortRatioService().Do(context.Background())
	if err != nil {
		t.Fatalf("Do(all): %v", err)
	}
	if gotQuery.Has("symbol") {
		t.Errorf("unexpected symbol query %q", gotQuery.Get("symbol"))
	}
	if len(got) != 1 || got[0].Symbol != "NEWUSDT" || got[0].LongShortRatio != nil ||
		got[0].LongPct.String() != "0" || got[0].ShortPct.String() != "0" {
		t.Errorf("decoded %+v", got)
	}
}
