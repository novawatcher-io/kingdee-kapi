package request

type GetListRequestData struct {
	StartBiztime           string   `json:"start_biztime,omitempty"`
	EndBiztime             string   `json:"end_biztime,omitempty"`
	Billno                 []string `json:"billno,omitempty"`
	Billstatus             []string `json:"billstatus,omitempty"`
	OrgNumber              []string `json:"org_number,omitempty"`
	SupplierNumber         string   `json:"supplier_number,omitempty"`
	StartAuditdate         string   `json:"start_auditdate,omitempty"`
	EndAuditdate           string   `json:"end_auditdate,omitempty"`
	Islogistics            string   `json:"islogistics,omitempty"`
	MaterialNumber         []string `json:"material_number,omitempty"`
	EntryreqorgNumber      []string `json:"entryreqorg_number,omitempty"`
	StartPlandeliverdate   string   `json:"start_plandeliverdate,omitempty"`
	EndPlandeliverdate     string   `json:"end_plandeliverdate,omitempty"`
	OperatorOperatornumber string   `json:"operator_operatornumber,omitempty"`
	OperatorgroupNumber    string   `json:"operatorgroup_number,omitempty"`
	DeptNumber             string   `json:"dept_number,omitempty"`
	BilltypeNumber         string   `json:"billtype_number,omitempty"`
	BiztypeNumber          string   `json:"biztype_number,omitempty"`
	CurrencyNumber         string   `json:"currency_number,omitempty"`
	SettlecurrencyNumber   string   `json:"settlecurrency_number,omitempty"`
	CreatorNumber          string   `json:"creator_number,omitempty"`
	AuditorNumber          string   `json:"auditor_number,omitempty"`
	WarehouseNumber        string   `json:"warehouse_number,omitempty"`
	Closestatus            string   `json:"closestatus,omitempty"`
	Rowclosestatus         string   `json:"rowclosestatus,omitempty"`
	Rowterminatestatus     string   `json:"rowterminatestatus,omitempty"`
	StartTotalallamount    string   `json:"start_totalallamount,omitempty"`
	EndTotalallamount      string   `json:"end_totalallamount,omitempty"`
	StartTotalamount       string   `json:"start_totalamount,omitempty"`
	EndTotalamount         string   `json:"end_totalamount,omitempty"`
	StartPaidpreallamount  string   `json:"start_paidpreallamount,omitempty"`
	EndPaidpreallamount    string   `json:"end_paidpreallamount,omitempty"`
	Srcbillentity          string   `json:"srcbillentity,omitempty"`
	StartDeliverdate       string   `json:"start_deliverdate,omitempty"`
	EndDeliverdate         string   `json:"end_deliverdate,omitempty"`
	OrgName                []string `json:"org_name,omitempty"`
	SupplierName           string   `json:"supplier_name,omitempty"`
	MaterialName           []string `json:"material_name,omitempty"`
	OrgId                  []string `json:"org_id,omitempty"`
	MaterialId             []string `json:"material_id,omitempty"`
	SupplierIds            []string `json:"supplier_ids,omitempty"`
	SupplierNumbers        []string `json:"supplier_numbers,omitempty"`
	SupplierNames          []string `json:"supplier_names,omitempty"`
	DeptIds                []string `json:"dept_ids,omitempty"`
	DeptNumbers            []string `json:"dept_numbers,omitempty"`
	DeptNames              []string `json:"dept_names,omitempty"`
	WarehouseIds           []string `json:"warehouse_ids,omitempty"`
	WarehouseNumbers       []string `json:"warehouse_numbers,omitempty"`
	WarehouseNames         []string `json:"warehouse_names,omitempty"`
}

type ProcurementGetListRequest struct {
	Data GetListRequestData `json:"data"`
	CommonReq
}
