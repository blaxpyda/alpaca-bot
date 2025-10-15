package models

type Asset struct {
	ID         string   `json:"id"`
	Status     string   `json:"status"`
	AssetClass string   `json:"asset_class"`
	Exchange   string   `json:"exchange"`
	Attributes []string `json:"attributes"`
}

type AssetsResponse struct {
	Id string  `json:"id"`
	Class string `json:"class"`
	Cusip string `json:"cusip"`
	Exchange string `json:"exchange"`
	Symbol string `json:"symbol"`
	Name string `json:"name"`
	Status string `json:"status"`
	Tradable bool `json:"tradable"`
	Marginable bool `json:"marginable"`
	Shortable bool `json:"shortable"`
	EasyToBorrow bool `json:"easy_to_borrow"`
	Fractionable bool `json:"fractionable"`
	MaintenanceMarginRequirement string `json:"maintenance_margin_requirement"`
	MarginReqyirementLong string `json:"margin_requirement_long"`
	MarginRequirementShort string `json:"margin_requirement_short"`
	Attributes []string `json:"attributes"`
}

type Assets struct {
	Assets []AssetsResponse `json:"assets"`
}