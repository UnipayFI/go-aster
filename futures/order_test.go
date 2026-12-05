package futures

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/UnipayFI/go-aster/v3/client"
	"github.com/shopspring/decimal"
)

// Reuses the documented V3 demo credentials (see request/sign_test.go) so the
// tests need no environment configuration.
const (
	testUserAddress  = "0x63DD5aCC6b1aa0f563956C0e534DD30B6dcF7C4e"
	testSignerKeyHex = "0x4fd0a42218f3eae43a6ce26d22544e986139a01e5b34a62db53757ffca81bae1"
)

// newTestClient serves body for every request.
func newTestClient(t *testing.T, body string) *FuturesClient {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return NewFuturesClient(
		client.WithBaseURL(srv.URL),
		client.WithAuth(testUserAddress, testSignerKeyHex),
	)
}

// liveChaseBody is a real POST /fapi/v3/chase response (captured by
// JKorf/Aster.Net, ids redacted): the strategy result, not the echoed order
// parameters the docs show.
const liveChaseBody = `{"strategyId":123,"clientStrategyId":"xyx","strategyType":"CHASE",` +
	`"strategyStatus":"WORKING","updateTime":1779785417130,"failureCode":0,"failureReason":""}`

// docChaseBody is the response sample from the Place Chase Order doc.
const docChaseBody = `{"strategyId":12345,"clientStrategyId":"my_chase_1","symbol":"BTCUSDT",` +
	`"side":"BUY","positionSide":"BOTH","quantity":"0.1","quantityUnit":"BASE","reduceOnly":false,` +
	`"chaseOffset":"0.5","chaseOffsetType":"ABSOLUTE","maxChaseOffset":"10.0",` +
	`"maxChaseOffsetType":"ABSOLUTE","timeInForce":"GTX","strategyStatus":"NEW",` +
	`"bookTime":1747728000000,"updateTime":1747728000000}`

func TestPlaceChaseOrderResponse(t *testing.T) {
	c := newTestClient(t, liveChaseBody)
	got, err := c.NewPlaceChaseOrderService("BTCUSDT", SideBuy, QuantityUnitBase, decimal.NewFromInt(1)).Do(context.Background())
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	if got.StrategyId != 123 || got.StrategyType != StrategyChase || got.StrategyStatus != "WORKING" ||
		got.FailureCode != 0 || got.FailureReason != "" || got.BookTime != nil ||
		!got.UpdateTime.Equal(time.UnixMilli(1779785417130)) {
		t.Errorf("live response decoded as %+v", got)
	}

	c = newTestClient(t, docChaseBody)
	got, err = c.NewPlaceChaseOrderService("BTCUSDT", SideBuy, QuantityUnitBase, decimal.NewFromInt(1)).Do(context.Background())
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	if got.Symbol != "BTCUSDT" || got.ChaseOffset.String() != "0.5" || got.BookTime == nil ||
		!got.BookTime.Equal(time.UnixMilli(1747728000000)) || got.StrategyType != "" {
		t.Errorf("doc response decoded as %+v", got)
	}
}

// docUpdateChaseBody and docUpdateChaseFailBody are the response samples from
// the Modify Chase Order doc.
const docUpdateChaseBody = `{"strategyId":12345,"clientStrategyId":"my_chase_1","strategyType":"CHASE",` +
	`"strategyStatus":"WORKING","updateStatus":"SUCCESS","updateTime":1747728060000,"failureCode":0,` +
	`"quantity":"0.200","executedQty":"0.050","chaseOffset":"0.5","maxChaseOffset":"10.0",` +
	`"maxChaseOffsetType":"ABSOLUTE","maxChasePrice":"67010.5","currentPrice":"67000.5","currentQty":"0.200"}`

const docUpdateChaseNoBoundaryBody = `{"strategyId":12345,"clientStrategyId":"my_chase_1","strategyType":"CHASE",` +
	`"strategyStatus":"WORKING","updateStatus":"SUCCESS","updateTime":1747728060000,"failureCode":0,` +
	`"quantity":"0.200","executedQty":"0.050","chaseOffset":"0.5","currentPrice":"67000.5","currentQty":"0.200"}`

const docUpdateChaseFailBody = `{"strategyId":12345,"clientStrategyId":"my_chase_1","strategyType":"CHASE",` +
	`"strategyStatus":"WORKING","updateStatus":"FAIL","updateTime":1747728060000,"failureCode":-1130,` +
	`"failureReason":"nothing to update"}`

func TestModifyChaseOrderResponse(t *testing.T) {
	got, err := newTestClient(t, docUpdateChaseBody).
		NewModifyChaseOrderService("BTCUSDT").SetStrategyId(12345).
		SetQuantity(decimal.RequireFromString("0.200")).SetQuantityUnit(QuantityUnitBase).
		Do(context.Background())
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	if got.StrategyId != 12345 || got.ClientStrategyId != "my_chase_1" ||
		got.StrategyType != StrategyChase || got.StrategyStatus != "WORKING" ||
		got.UpdateStatus != "SUCCESS" || !got.UpdateTime.Equal(time.UnixMilli(1747728060000)) ||
		got.FailureCode != 0 || got.FailureReason != "" ||
		got.Quantity.String() != "0.2" || got.ExecutedQty.String() != "0.05" ||
		got.ChaseOffset.String() != "0.5" || got.MaxChaseOffset.String() != "10" ||
		got.MaxChaseOffsetType != OffsetAbsolute || got.MaxChasePrice.String() != "67010.5" ||
		got.CurrentPrice.String() != "67000.5" || got.CurrentQty.String() != "0.2" {
		t.Errorf("success response decoded as %+v", got)
	}

	got, err = newTestClient(t, docUpdateChaseNoBoundaryBody).
		NewModifyChaseOrderService("BTCUSDT").SetClientStrategyId("my_chase_1").
		SetQuery(true).Do(context.Background())
	if err != nil {
		t.Fatalf("Do(no boundary): %v", err)
	}
	if got.UpdateStatus != "SUCCESS" || !got.MaxChaseOffset.IsZero() ||
		got.MaxChaseOffsetType != "" || !got.MaxChasePrice.IsZero() ||
		got.CurrentPrice.String() != "67000.5" {
		t.Errorf("no-boundary response decoded as %+v", got)
	}

	got, err = newTestClient(t, docUpdateChaseFailBody).
		NewModifyChaseOrderService("BTCUSDT").SetStrategyId(12345).
		SetChaseOffset(decimal.RequireFromString("0.5")).Do(context.Background())
	if err != nil {
		t.Fatalf("Do(fail): %v", err)
	}
	if got.StrategyId != 12345 || got.UpdateStatus != "FAIL" ||
		got.FailureCode != -1130 || got.FailureReason != "nothing to update" ||
		!got.UpdateTime.Equal(time.UnixMilli(1747728060000)) || !got.Quantity.IsZero() {
		t.Errorf("fail response decoded as %+v", got)
	}
}

// docNewOrderBody is the response sample from the New Order doc.
const docNewOrderBody = `{"clientOrderId":"testOrder","cumQty":"0","cumQuote":"0","executedQty":"0",` +
	`"orderId":22542179,"avgPrice":"0.00000","origQty":"10","price":"0","reduceOnly":false,"side":"BUY",` +
	`"positionSide":"SHORT","status":"NEW","stopPrice":"9300","closePosition":false,"symbol":"BTCUSDT",` +
	`"timeInForce":"GTC","type":"TRAILING_STOP_MARKET","origType":"TRAILING_STOP_MARKET","activatePrice":"9020",` +
	`"priceRate":"0.3","updateTime":1566818724722,"workingType":"CONTRACT_PRICE","priceProtect":false,` +
	`"pegPriceType":"","stpMode":""}`

func TestPlaceOrderResponse(t *testing.T) {
	got, err := newTestClient(t, docNewOrderBody).
		NewPlaceOrderService("BTCUSDT", SideBuy, OrderTypeTrailingStopMarket).Do(context.Background())
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	if got.OrderId != 22542179 || got.PegPriceType != "" || got.STPMode != "" || got.Time != nil ||
		!got.UpdateTime.Equal(time.UnixMilli(1566818724722)) {
		t.Errorf("decoded %+v", got)
	}

	body := strings.Replace(docNewOrderBody, `"pegPriceType":"","stpMode":""`,
		`"pegPriceType":"QUEUE_1","stpMode":"EXPIRE_MAKER"`, 1)
	got, err = newTestClient(t, body).
		NewPlaceOrderService("BTCUSDT", SideBuy, OrderTypeLimit).Do(context.Background())
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	if got.PegPriceType != PegQueue1 || got.STPMode != STPExpireMaker {
		t.Errorf("PegPriceType = %q, STPMode = %q", got.PegPriceType, got.STPMode)
	}
}

// TestRequestParams locks the path and query of request parameters added by
// the 2026-10-08 docs update.
func TestRequestParams(t *testing.T) {
	ctx := context.Background()
	for _, tt := range []struct {
		name   string
		body   string
		do     func(*FuturesClient) error
		path   string
		want   map[string]string
		absent []string
	}{
		{
			name: "modify order side",
			body: docNewOrderBody,
			do: func(c *FuturesClient) error {
				_, err := c.NewModifyOrderService("BTCUSDT").SetOrderId(1).SetSide(SideSell).
					SetQuantity(decimal.NewFromInt(2)).SetPrice(decimal.NewFromInt(3)).Do(ctx)
				return err
			},
			path: "/fapi/v3/order",
			want: map[string]string{"symbol": "BTCUSDT", "orderId": "1", "side": "SELL", "quantity": "2", "price": "3"},
		},
		{
			name: "all orders without symbol",
			body: `[]`,
			do: func(c *FuturesClient) error {
				_, err := c.NewGetAllOrdersService("").SetLimit(5).Do(ctx)
				return err
			},
			path:   "/fapi/v3/allOrders",
			want:   map[string]string{"limit": "5"},
			absent: []string{"symbol"},
		},
		{
			name: "all orders with symbol",
			body: `[]`,
			do: func(c *FuturesClient) error {
				_, err := c.NewGetAllOrdersService("BTCUSDT").Do(ctx)
				return err
			},
			path: "/fapi/v3/allOrders",
			want: map[string]string{"symbol": "BTCUSDT"},
		},
		{
			name: "user trades order id",
			body: `[]`,
			do: func(c *FuturesClient) error {
				_, err := c.NewGetUserTradesService("BTCUSDT").SetOrderId(25851813).Do(ctx)
				return err
			},
			path: "/fapi/v3/userTrades",
			want: map[string]string{"symbol": "BTCUSDT", "orderId": "25851813"},
		},
		{
			name: "position margin client tran id",
			body: `{"amount":100.0,"code":200,"msg":"Successfully modify position margin.","type":1}`,
			do: func(c *FuturesClient) error {
				_, err := c.NewModifyIsolatedPositionMarginService("BTCUSDT", decimal.NewFromInt(100), PositionMarginAdd).
					SetClientTranId("margin-1").Do(ctx)
				return err
			},
			path: "/fapi/v3/positionMargin",
			want: map[string]string{"symbol": "BTCUSDT", "amount": "100", "type": "1", "clientTranId": "margin-1"},
		},
		{
			name: "leverage brackets",
			body: `[{"symbol":"BTCUSDT","brackets":[]}]`,
			do: func(c *FuturesClient) error {
				_, err := c.NewGetLeverageBracketService().SetSymbol("BTCUSDT").Do(ctx)
				return err
			},
			path: "/fapi/v3/leverageBrackets",
			want: map[string]string{"symbol": "BTCUSDT"},
		},
		{
			name: "modify chase order",
			body: docUpdateChaseBody,
			do: func(c *FuturesClient) error {
				_, err := c.NewModifyChaseOrderService("BTCUSDT").
					SetStrategyId(12345).
					SetQuantity(decimal.RequireFromString("0.2")).
					SetQuantityUnit(QuantityUnitBase).
					SetChaseOffset(decimal.RequireFromString("0.5")).
					SetMaxChaseOffset(decimal.RequireFromString("10")).
					SetNonceWindow(3000).
					Do(ctx)
				return err
			},
			path: "/fapi/v3/updateChase",
			want: map[string]string{
				"symbol":         "BTCUSDT",
				"strategyId":     "12345",
				"quantity":       "0.2",
				"quantityUnit":   "BASE",
				"chaseOffset":    "0.5",
				"maxChaseOffset": "10",
				"nonceWindow":    "3000",
			},
			absent: []string{"clientStrategyId", "query"},
		},
		{
			name: "modify chase order query mode",
			body: docUpdateChaseNoBoundaryBody,
			do: func(c *FuturesClient) error {
				_, err := c.NewModifyChaseOrderService("BTCUSDT").
					SetClientStrategyId("my_chase_1").
					SetQuery(true).
					Do(ctx)
				return err
			},
			path: "/fapi/v3/updateChase",
			want: map[string]string{
				"symbol":           "BTCUSDT",
				"clientStrategyId": "my_chase_1",
				"query":            "true",
			},
			absent: []string{"strategyId", "quantity", "quantityUnit", "chaseOffset", "maxChaseOffset"},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var gotPath string
			var gotQuery url.Values
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotPath, gotQuery = r.URL.Path, r.URL.Query()
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(tt.body))
			}))
			defer srv.Close()
			if err := tt.do(NewFuturesClient(client.WithBaseURL(srv.URL), client.WithAuth(testUserAddress, testSignerKeyHex))); err != nil {
				t.Fatalf("Do: %v", err)
			}
			if gotPath != tt.path {
				t.Errorf("path = %q, want %q", gotPath, tt.path)
			}
			assertCovers(t, gotQuery, tt.want)
			for _, key := range tt.absent {
				if gotQuery.Has(key) {
					t.Errorf("query has %q = %q, want it left out", key, gotQuery.Get(key))
				}
			}
		})
	}
}

// TestNonceWindowParams checks client-wide and per-service nonceWindow on
// futures order and guarded-cancel requests.
func TestNonceWindowParams(t *testing.T) {
	ctx := context.Background()
	for _, tt := range []struct {
		name   string
		opts   []client.Options
		body   string
		do     func(*FuturesClient) error
		want   map[string]string
		absent []string
	}{
		{
			name: "client default on place order",
			opts: []client.Options{client.WithNonceWindow(5000)},
			body: docNewOrderBody,
			do: func(c *FuturesClient) error {
				_, err := c.NewPlaceOrderService("BTCUSDT", SideBuy, OrderTypeLimit).Do(ctx)
				return err
			},
			want: map[string]string{"nonceWindow": "5000"},
		},
		{
			name: "service override on batch orders",
			opts: []client.Options{client.WithNonceWindow(5000)},
			body: `[]`,
			do: func(c *FuturesClient) error {
				_, err := c.NewBatchOrdersService().SetOrders([]BatchOrderItem{{Symbol: "BTCUSDT", Side: "BUY", Type: "MARKET", Quantity: "1"}}).
					SetNonceWindow(1500).Do(ctx)
				return err
			},
			want: map[string]string{"nonceWindow": "1500"},
		},
		{
			name: "service clear on cancel order",
			opts: []client.Options{client.WithNonceWindow(5000)},
			body: docNewOrderBody,
			do: func(c *FuturesClient) error {
				_, err := c.NewCancelOrderService("BTCUSDT").SetOrderId(1).SetNonceWindow(0).Do(ctx)
				return err
			},
			absent: []string{"nonceWindow"},
		},
		{
			name: "guarded cancel skips client default",
			opts: []client.Options{client.WithNonceWindow(5000)},
			body: docNewOrderBody,
			do: func(c *FuturesClient) error {
				_, err := c.NewGuardedCancelOrderService("BTCUSDT", 1748310859508867).SetOrderId(1).Do(ctx)
				return err
			},
			want:   map[string]string{"nonce": "1748310859508867"},
			absent: []string{"nonceWindow"},
		},
		{
			name: "guarded cancel explicit nonceWindow",
			opts: []client.Options{client.WithNonceWindow(5000)},
			body: docNewOrderBody,
			do: func(c *FuturesClient) error {
				_, err := c.NewGuardedCancelOrderService("BTCUSDT", 1748310859508867).SetOrderId(1).SetNonceWindow(10000).Do(ctx)
				return err
			},
			want: map[string]string{"nonce": "1748310859508867", "nonceWindow": "10000"},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var gotQuery url.Values
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotQuery = r.URL.Query()
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(tt.body))
			}))
			defer srv.Close()
			opts := append([]client.Options{client.WithBaseURL(srv.URL), client.WithAuth(testUserAddress, testSignerKeyHex)}, tt.opts...)
			if err := tt.do(NewFuturesClient(opts...)); err != nil {
				t.Fatalf("Do: %v", err)
			}
			assertCovers(t, gotQuery, tt.want)
			for _, key := range tt.absent {
				if gotQuery.Has(key) {
					t.Errorf("query has %q = %q, want it left out", key, gotQuery.Get(key))
				}
			}
		})
	}
}
