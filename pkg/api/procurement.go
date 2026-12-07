package api

type T struct {
	Data struct {
		StartBiztime           string   `json:"start_biztime"`
		EndBiztime             string   `json:"end_biztime"`
		Billno                 []string `json:"billno"`
		Billstatus             []string `json:"billstatus"`
		OrgNumber              []string `json:"org_number"`
		SupplierNumber         string   `json:"supplier_number"`
		StartAuditdate         string   `json:"start_auditdate"`
		EndAuditdate           string   `json:"end_auditdate"`
		Islogistics            string   `json:"islogistics"`
		MaterialNumber         []string `json:"material_number"`
		EntryreqorgNumber      []string `json:"entryreqorg_number"`
		StartPlandeliverdate   string   `json:"start_plandeliverdate"`
		EndPlandeliverdate     string   `json:"end_plandeliverdate"`
		OperatorOperatornumber string   `json:"operator_operatornumber"`
		OperatorgroupNumber    string   `json:"operatorgroup_number"`
		DeptNumber             string   `json:"dept_number"`
		BilltypeNumber         string   `json:"billtype_number"`
		BiztypeNumber          string   `json:"biztype_number"`
		CurrencyNumber         string   `json:"currency_number"`
		SettlecurrencyNumber   string   `json:"settlecurrency_number"`
		CreatorNumber          string   `json:"creator_number"`
		AuditorNumber          string   `json:"auditor_number"`
		WarehouseNumber        string   `json:"warehouse_number"`
		Closestatus            string   `json:"closestatus"`
		Rowclosestatus         string   `json:"rowclosestatus"`
		Rowterminatestatus     string   `json:"rowterminatestatus"`
		StartTotalallamount    string   `json:"start_totalallamount"`
		EndTotalallamount      string   `json:"end_totalallamount"`
		StartTotalamount       string   `json:"start_totalamount"`
		EndTotalamount         string   `json:"end_totalamount"`
		StartPaidpreallamount  string   `json:"start_paidpreallamount"`
		EndPaidpreallamount    string   `json:"end_paidpreallamount"`
		Srcbillentity          string   `json:"srcbillentity"`
		StartDeliverdate       string   `json:"start_deliverdate"`
		EndDeliverdate         string   `json:"end_deliverdate"`
		OrgName                []string `json:"org_name"`
		SupplierName           string   `json:"supplier_name"`
		MaterialName           []string `json:"material_name"`
		OrgId                  []string `json:"org_id"`
		MaterialId             []string `json:"material_id"`
		SupplierIds            []string `json:"supplier_ids"`
		SupplierNumbers        []string `json:"supplier_numbers"`
		SupplierNames          []string `json:"supplier_names"`
		DeptIds                []string `json:"dept_ids"`
		DeptNumbers            []string `json:"dept_numbers"`
		DeptNames              []string `json:"dept_names"`
		WarehouseIds           []string `json:"warehouse_ids"`
		WarehouseNumbers       []string `json:"warehouse_numbers"`
		WarehouseNames         []string `json:"warehouse_names"`
	} `json:"data"`
	PageSize int `json:"pageSize"`
	PageNo   int `json:"pageNo"`
}
