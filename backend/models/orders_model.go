package models

type Order struct {
	ID             string      `json:"id"`
	Symbol         string      `json:"symbol"`
	Qty            string      `json:"qty"`
	Notional       string      `json:"notional"`
	Side           string      `json:"side"`
	Type           string      `json:"type"`
	TimeInForce    string      `json:"time_in_force"`
	LimitPrice     string      `json:"limit_price,omitempty"`
	StopPrice      string      `json:"stop_price,omitempty"`
	TrailPrice     string      `json:"trail_price,omitempty"`
	TrailPercent   string      `json:"trail_percent,omitempty"`
	ExtendedHours  bool        `json:"extended_hours,omitempty"`
	ClientOrderID  string      `json:"client_order_id,omitempty"`
	OrderClass     string      `json:"order_class,omitempty"`
	Legs           []Leg       `json:"legs,omitempty"`
	TakeProfit     *TakeProfit `json:"take_profit,omitempty"`
	StopLoss       *StopLoss   `json:"stop_loss,omitempty"`
	PositionIntent string      `json:"position_intent,omitempty"`
}

type Leg struct {
	ID             string `json:"id"`              // ID in the db
	Side           string `json:"side"`            //represents side order was on BUY/SELL
	PositionIntent string `json:"position_intent"` // represents desired position strategy	Symbol string `json:"symbol"` // Symbol or asset ID
	RatioQty       string `json:"ratio_qty"`       //proportional qtty of this leg in relation to overall multileg order qty
}

type TakeProfit struct {
	LimitPrice string `json:"limit_price"` // string value for limit price
}

type StopLoss struct {
	StopPrice  string `json:"stop_price"`
	LimitPrice string `json:"limit_price"`
}

type AllOrdersResponse struct {
	Status     string   `json:"status"`
	Limit      int      `json:"limit"`
	After      string   `json:"after"`
	Until      string   `json:"until"`
	Direction  string   `json:"direction"`
	Nested     bool     `json:"nested"`
	Symbols    string   `json:"symbols"`
	Side       string   `json:"side"`
	AssetClass []string `json:"asset_class"`
}


type OrdersResponse struct {
        Orders []AllOrdersResponse `json:"orders"`
    }