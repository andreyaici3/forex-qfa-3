package model

// BridgeHealth mirrors the response of the bridge GET /health endpoint. Only
// the fields the dashboard uses are decoded; the rest of the payload is
// ignored.
type BridgeHealth struct {
	Status             string             `json:"status"`
	UptimeS            float64            `json:"uptime_s"`
	MT5Connected       bool               `json:"mt5_connected"`
	AccountAvailable   bool               `json:"account_available"`
	AlgoTradingEnabled bool               `json:"algo_trading_enabled"`
	Warnings           []string           `json:"warnings"`
	Identity           *BridgeIdentity    `json:"identity"`
	Terminal           *BridgeTerminal    `json:"terminal"`
	Account            *BridgeAccountInfo `json:"account"`
	LastError          *string            `json:"last_error"`
	Error              *string            `json:"error"`
	Supervisor         *BridgeSupervisor  `json:"supervisor"`
}

type BridgeIdentity struct {
	App               string `json:"app"`
	Host              string `json:"host"`
	Port              int    `json:"port"`
	Mode              string `json:"mode"`
	APIKeyFingerprint string `json:"api_key_fingerprint"`
}

type BridgeTerminal struct {
	Name             string `json:"name"`
	Company          string `json:"company"`
	Path             string `json:"path"`
	Build            int    `json:"build"`
	Connected        bool   `json:"connected"`
	TradeAllowed     bool   `json:"trade_allowed"`
	TradeAPIDisabled bool   `json:"trade_api_disabled"`
	DLLsAllowed      bool   `json:"dlls_allowed"`
}

type BridgeSupervisor struct {
	State               string   `json:"state"`
	Connected           bool     `json:"connected"`
	AccountAvailable    bool     `json:"account_available"`
	Disconnects         int      `json:"disconnects"`
	ReconnectAttempts   int      `json:"reconnect_attempts"`
	LastReconnectAt     *float64 `json:"last_reconnect_at"`
	BackoffS            float64  `json:"backoff_s"`
	ProbeIntervalS      float64  `json:"probe_interval_s"`
	InitializeTimeoutMS int      `json:"initialize_timeout_ms"`
}

// BridgeAccountInfo mirrors GET /account/info (and the account block of
// /health).
type BridgeAccountInfo struct {
	Login             int64   `json:"login"`
	Server            string  `json:"server"`
	Company           string  `json:"company"`
	Currency          string  `json:"currency"`
	CurrencyDigits    int     `json:"currency_digits"`
	Name              string  `json:"name"`
	Type              int     `json:"type"`
	Leverage          int     `json:"leverage"`
	LimitOrders       int     `json:"limit_orders"`
	MarginMode        int     `json:"margin_mode"`
	MarginSOMode      int     `json:"margin_so_mode"`
	FIFOClose         bool    `json:"fifo_close"`
	TradeAllowed      bool    `json:"trade_allowed"`
	TradeExpert       bool    `json:"trade_expert"`
	MarginSOCall      bool    `json:"margin_so_call"`
	MarginSOSO        bool    `json:"margin_so_so"`
	Balance           float64 `json:"balance"`
	Equity            float64 `json:"equity"`
	Profit            float64 `json:"profit"`
	Margin            float64 `json:"margin"`
	MarginFree        float64 `json:"margin_free"`
	MarginInitial     float64 `json:"margin_initial"`
	MarginMaintenance float64 `json:"margin_maintenance"`
	MarginLevel       float64 `json:"margin_level"`
	Credit            float64 `json:"credit"`
	Assets            float64 `json:"assets"`
	Liabilities       float64 `json:"liabilities"`
}
