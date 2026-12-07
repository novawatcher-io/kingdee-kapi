package response

type ProcurementGetListResponse struct {
	Data      ProcurementGetListResponseData `json:"data,omitempty"`
	ErrorCode string                         `json:"errorCode,omitempty"`
	Message   string                         `json:"message,omitempty"`
	Status    bool                           `json:"status,omitempty"`
}
type ProcurementRowComment struct {
}
type ProcurementRowBillentryPurbillentryDeliver struct {
	Id                 string  `json:"id,omitempty"`
	Plandeliverdate    string  `json:"plandeliverdate,omitempty"`
	Seq                float64 `json:"seq,omitempty"`
	Planqty            float64 `json:"planqty,omitempty"`
	Baseplanqty        float64 `json:"baseplanqty,omitempty"`
	Baseplanreceiveqty float64 `json:"baseplanreceiveqty,omitempty"`
	Surplusqty         float64 `json:"surplusqty,omitempty"`
	Basesurplusqty     float64 `json:"basesurplusqty,omitempty"`
	Latestdeliverydate string  `json:"latestdeliverydate,omitempty"`
}
type ProcurementRowBillentryEntryreqorgName struct {
	ZhTW  string `json:"zh_TW,omitempty"`
	GLang string `json:"GLang,omitempty"`
	ZhCN  string `json:"zh_CN,omitempty"`
}
type ProcurementRowBillentryMaterialName struct {
	GLang string `json:"GLang,omitempty"`
	ZhCN  string `json:"zh_CN,omitempty"`
	ZhTW  string `json:"zh_TW,omitempty"`
}
type ProcurementRowBillentryEntryrecorgName struct {
	ZhTW  string `json:"zh_TW,omitempty"`
	GLang string `json:"GLang,omitempty"`
	ZhCN  string `json:"zh_CN,omitempty"`
}
type ProcurementRowBillentryUnitName struct {
	ZhTW  string `json:"zh_TW,omitempty"`
	GLang string `json:"GLang,omitempty"`
	ZhCN  string `json:"zh_CN,omitempty"`
}
type ProcurementRowBillentryBaseunitName struct {
	ZhTW  string `json:"zh_TW,omitempty"`
	GLang string `json:"GLang,omitempty"`
	ZhCN  string `json:"zh_CN,omitempty"`
}
type ProcurementRowBillentryTaxrateidName struct {
	ZhTW string `json:"zh_TW,omitempty"`
	ZhCN string `json:"zh_CN,omitempty"`
}
type ProcurementRowBillentryMaterialversionName struct {
}
type ProcurementRowBillentryLinetypeName struct {
	ZhTW  string `json:"zh_TW,omitempty"`
	GLang string `json:"GLang,omitempty"`
	ZhCN  string `json:"zh_CN,omitempty"`
}
type ProcurementRowBillentryWarehouseName struct {
}
type ProcurementRowBillentryDeliverlocationName struct {
}
type ProcurementRowBillentry struct {
	Id                    string                                       `json:"id,omitempty"`
	Transportqty          float64                                      `json:"transportqty,omitempty"`
	Transportbaseqty      float64                                      `json:"transportbaseqty,omitempty"`
	Islogistics           bool                                         `json:"islogistics,omitempty"`
	Jointransportqty      float64                                      `json:"jointransportqty,omitempty"`
	Jointransportbaseqty  float64                                      `json:"jointransportbaseqty,omitempty"`
	PurbillentryDeliver   []ProcurementRowBillentryPurbillentryDeliver `json:"purbillentry_deliver,omitempty"`
	Deliverdate           string                                       `json:"deliverdate,omitempty"`
	Qty                   float64                                      `json:"qty,omitempty"`
	Baseqty               float64                                      `json:"baseqty,omitempty"`
	Rowclosestatus        string                                       `json:"rowclosestatus,omitempty"`
	Rowterminatestatus    string                                       `json:"rowterminatestatus,omitempty"`
	Uninvqty              float64                                      `json:"uninvqty,omitempty"`
	Uninvbaseqty          float64                                      `json:"uninvbaseqty,omitempty"`
	Priceandtax           float64                                      `json:"priceandtax,omitempty"`
	Price                 float64                                      `json:"price,omitempty"`
	Taxrate               float64                                      `json:"taxrate,omitempty"`
	Amount                float64                                      `json:"amount,omitempty"`
	Curamount             float64                                      `json:"curamount,omitempty"`
	Taxamount             float64                                      `json:"taxamount,omitempty"`
	Curtaxamount          float64                                      `json:"curtaxamount,omitempty"`
	Amountandtax          float64                                      `json:"amountandtax,omitempty"`
	Curamountandtax       float64                                      `json:"curamountandtax,omitempty"`
	Mainbillentity        string                                       `json:"mainbillentity,omitempty"`
	Mainbillnumber        string                                       `json:"mainbillnumber,omitempty"`
	Srcbillnumber         string                                       `json:"srcbillnumber,omitempty"`
	Srcbillentity         string                                       `json:"srcbillentity,omitempty"`
	Srcbillentryid        string                                       `json:"srcbillentryid,omitempty"`
	Srcbillid             string                                       `json:"srcbillid,omitempty"`
	Srcbillentryseq       string                                       `json:"srcbillentryseq,omitempty"`
	Mainbillid            string                                       `json:"mainbillid,omitempty"`
	Mainbillentryid       string                                       `json:"mainbillentryid,omitempty"`
	Mainbillentryseq      string                                       `json:"mainbillentryseq,omitempty"`
	Deliveraddress        string                                       `json:"deliveraddress,omitempty"`
	Receiveqty            float64                                      `json:"receiveqty,omitempty"`
	Invqty                float64                                      `json:"invqty,omitempty"`
	Returnqty             float64                                      `json:"returnqty,omitempty"`
	Returnbaseqty         float64                                      `json:"returnbaseqty,omitempty"`
	Invbaseqty            float64                                      `json:"invbaseqty,omitempty"`
	Receivebaseqty        float64                                      `json:"receivebaseqty,omitempty"`
	Payablepriceqty       float64                                      `json:"payablepriceqty,omitempty"`
	Joinqty               float64                                      `json:"joinqty,omitempty"`
	Joinbaseqty           float64                                      `json:"joinbaseqty,omitempty"`
	Recretqty             float64                                      `json:"recretqty,omitempty"`
	Invretqty             float64                                      `json:"invretqty,omitempty"`
	Invretbaseqty         float64                                      `json:"invretbaseqty,omitempty"`
	Recretbaseqty         float64                                      `json:"recretbaseqty,omitempty"`
	Joinpayablepriceqty   float64                                      `json:"joinpayablepriceqty,omitempty"`
	Unreceiveqty          float64                                      `json:"unreceiveqty,omitempty"`
	Unreceivebaseqty      float64                                      `json:"unreceivebaseqty,omitempty"`
	EntryreqorgName       ProcurementRowBillentryEntryreqorgName       `json:"entryreqorg_name,omitempty"`
	EntryreqorgNumber     string                                       `json:"entryreqorg_number,omitempty"`
	MaterialName          ProcurementRowBillentryMaterialName          `json:"material_name,omitempty"`
	MaterialNumber        string                                       `json:"material_number,omitempty"`
	MaterialId            string                                       `json:"material_id,omitempty"`
	EntryrecorgName       ProcurementRowBillentryEntryrecorgName       `json:"entryrecorg_name,omitempty"`
	EntryrecorgNumber     string                                       `json:"entryrecorg_number,omitempty"`
	EntryrecorgId         string                                       `json:"entryrecorg_id,omitempty"`
	UnitName              ProcurementRowBillentryUnitName              `json:"unit_name,omitempty"`
	UnitNumber            string                                       `json:"unit_number,omitempty"`
	UnitId                string                                       `json:"unit_id,omitempty"`
	BaseunitName          ProcurementRowBillentryBaseunitName          `json:"baseunit_name,omitempty"`
	BaseunitNumber        string                                       `json:"baseunit_number,omitempty"`
	BaseunitId            string                                       `json:"baseunit_id,omitempty"`
	TaxrateidName         ProcurementRowBillentryTaxrateidName         `json:"taxrateid_name,omitempty"`
	TaxrateidNumber       string                                       `json:"taxrateid_number,omitempty"`
	TaxrateidId           string                                       `json:"taxrateid_id,omitempty"`
	MaterialversionName   ProcurementRowBillentryMaterialversionName   `json:"materialversion_name,omitempty"`
	MaterialversionNumber string                                       `json:"materialversion_number,omitempty"`
	MaterialversionId     string                                       `json:"materialversion_id,omitempty"`
	LinetypeName          ProcurementRowBillentryLinetypeName          `json:"linetype_name,omitempty"`
	LinetypeNumber        string                                       `json:"linetype_number,omitempty"`
	LinetypeId            string                                       `json:"linetype_id,omitempty"`
	WarehouseName         ProcurementRowBillentryWarehouseName         `json:"warehouse_name,omitempty"`
	WarehouseNumber       string                                       `json:"warehouse_number,omitempty"`
	WarehouseId           string                                       `json:"warehouse_id,omitempty"`
	DeliverlocationName   ProcurementRowBillentryDeliverlocationName   `json:"deliverlocation_name,omitempty"`
	DeliverlocationNumber string                                       `json:"deliverlocation_number,omitempty"`
	DeliverlocationId     string                                       `json:"deliverlocation_id,omitempty"`
	TracknumberNumber     string                                       `json:"tracknumber_number,omitempty"`
	TracknumberId         string                                       `json:"tracknumber_id,omitempty"`
}
type ProcurementRowPurbillentryPay struct {
	Id        string  `json:"id,omitempty"`
	Payamount float64 `json:"payamount,omitempty"`
	Payrate   float64 `json:"payrate,omitempty"`
	Isprepay  bool    `json:"isprepay,omitempty"`
}
type ProcurementRowProvidersupplierName struct {
	GLang string `json:"GLang,omitempty"`
	ZhCN  string `json:"zh_CN,omitempty"`
	ZhTW  string `json:"zh_TW,omitempty"`
}
type ProcurementRowCreatorName struct {
	GLang string `json:"GLang,omitempty"`
	ZhCN  string `json:"zh_CN,omitempty"`
}
type ProcurementRowOperatorOperatorname struct {
}
type ProcurementRowAuditorName struct {
	GLang string `json:"GLang,omitempty"`
	ZhCN  string `json:"zh_CN,omitempty"`
}
type ProcurementRowOrgName struct {
	ZhTW  string `json:"zh_TW,omitempty"`
	GLang string `json:"GLang,omitempty"`
	ZhCN  string `json:"zh_CN,omitempty"`
}
type ProcurementRowBilltypeName struct {
	ZhTW string `json:"zh_TW,omitempty"`
	ZhCN string `json:"zh_CN,omitempty"`
}
type ProcurementRowBiztypeName struct {
	ZhTW string `json:"zh_TW,omitempty"`
	ZhCN string `json:"zh_CN,omitempty"`
}
type ProcurementRowDeptName struct {
}
type ProcurementRowOperatorgroupName struct {
}
type ProcurementRowSupplierName struct {
	GLang string `json:"GLang,omitempty"`
	ZhCN  string `json:"zh_CN,omitempty"`
	ZhTW  string `json:"zh_TW,omitempty"`
}
type ProcurementRowReceivesupplierName struct {
	GLang string `json:"GLang,omitempty"`
	ZhCN  string `json:"zh_CN,omitempty"`
	ZhTW  string `json:"zh_TW,omitempty"`
}
type ProcurementRowInvoicesupplierName struct {
	GLang string `json:"GLang,omitempty"`
	ZhCN  string `json:"zh_CN,omitempty"`
	ZhTW  string `json:"zh_TW,omitempty"`
}
type ProcurementRowSettlecurrencyName struct {
	ZhTW  string `json:"zh_TW,omitempty"`
	GLang string `json:"GLang,omitempty"`
	ZhCN  string `json:"zh_CN,omitempty"`
}
type ProcurementRowCurrencyName struct {
	ZhTW  string `json:"zh_TW,omitempty"`
	GLang string `json:"GLang,omitempty"`
	ZhCN  string `json:"zh_CN,omitempty"`
}
type ProcurementRowPricelistName struct {
}
type ProcurementRow struct {
	Id                     string                             `json:"id,omitempty"`
	Billno                 string                             `json:"billno,omitempty"`
	Billstatus             string                             `json:"billstatus,omitempty"`
	Auditdate              string                             `json:"auditdate,omitempty"`
	Modifytime             string                             `json:"modifytime,omitempty"`
	Createtime             string                             `json:"createtime,omitempty"`
	Comment                ProcurementRowComment              `json:"comment,omitempty"`
	Billcretype            string                             `json:"billcretype,omitempty"`
	Biztime                string                             `json:"biztime,omitempty"`
	Unitsrctype            string                             `json:"unitsrctype,omitempty"`
	Isvirtualbill          bool                               `json:"isvirtualbill,omitempty"`
	Asyncstatus            string                             `json:"asyncstatus,omitempty"`
	Isinitbill             bool                               `json:"isinitbill,omitempty"`
	Billentry              []ProcurementRowBillentry          `json:"billentry,omitempty"`
	Closestatus            string                             `json:"closestatus,omitempty"`
	Totalamount            float64                            `json:"totalamount,omitempty"`
	Totalallamount         float64                            `json:"totalallamount,omitempty"`
	Totaltaxamount         float64                            `json:"totaltaxamount,omitempty"`
	Paidpreallamount       float64                            `json:"paidpreallamount,omitempty"`
	Paidallamount          float64                            `json:"paidallamount,omitempty"`
	Exchangerate           float64                            `json:"exchangerate,omitempty"`
	PurbillentryPay        []ProcurementRowPurbillentryPay    `json:"purbillentry_pay,omitempty"`
	ProvidersupplierName   ProcurementRowProvidersupplierName `json:"providersupplier_name,omitempty"`
	Providersuppliernumber string                             `json:"providersuppliernumber,omitempty"`
	ProvidersupplierId     string                             `json:"providersupplier_id,omitempty"`
	CreatorName            ProcurementRowCreatorName          `json:"creator_name,omitempty"`
	CreatorNumber          string                             `json:"creator_number,omitempty"`
	CreatorId              string                             `json:"creator_id,omitempty"`
	OperatorId             string                             `json:"operator_id,omitempty"`
	OperatorOperatorname   ProcurementRowOperatorOperatorname `json:"operator_operatorname,omitempty"`
	OperatorOperatornumber string                             `json:"operator_operatornumber,omitempty"`
	AuditorName            ProcurementRowAuditorName          `json:"auditor_name,omitempty"`
	AuditorNumber          string                             `json:"auditor_number,omitempty"`
	AuditorId              string                             `json:"auditor_id,omitempty"`
	OrgName                ProcurementRowOrgName              `json:"org_name,omitempty"`
	OrgNumber              string                             `json:"org_number,omitempty"`
	OrgId                  string                             `json:"org_id,omitempty"`
	BilltypeName           ProcurementRowBilltypeName         `json:"billtype_name,omitempty"`
	BilltypeNumber         string                             `json:"billtype_number,omitempty"`
	BilltypeId             string                             `json:"billtype_id,omitempty"`
	BiztypeName            ProcurementRowBiztypeName          `json:"biztype_name,omitempty"`
	BiztypeNumber          string                             `json:"biztype_number,omitempty"`
	BiztypeId              string                             `json:"biztype_id,omitempty"`
	DeptName               ProcurementRowDeptName             `json:"dept_name,omitempty"`
	DeptNumber             string                             `json:"dept_number,omitempty"`
	DeptId                 string                             `json:"dept_id,omitempty"`
	OperatorgroupName      ProcurementRowOperatorgroupName    `json:"operatorgroup_name,omitempty"`
	OperatorgroupNumber    string                             `json:"operatorgroup_number,omitempty"`
	OperatorgroupId        string                             `json:"operatorgroup_id,omitempty"`
	SupplierName           ProcurementRowSupplierName         `json:"supplier_name,omitempty"`
	SupplierNumber         string                             `json:"supplier_number,omitempty"`
	SupplierId             string                             `json:"supplier_id,omitempty"`
	ReceivesupplierName    ProcurementRowReceivesupplierName  `json:"receivesupplier_name,omitempty"`
	ReceivesupplierNumber  string                             `json:"receivesupplier_number,omitempty"`
	ReceivesupplierId      string                             `json:"receivesupplier_id,omitempty"`
	InvoicesupplierName    ProcurementRowInvoicesupplierName  `json:"invoicesupplier_name,omitempty"`
	InvoicesupplierNumber  string                             `json:"invoicesupplier_number,omitempty"`
	InvoicesupplierId      string                             `json:"invoicesupplier_id,omitempty"`
	SettlecurrencyName     ProcurementRowSettlecurrencyName   `json:"settlecurrency_name,omitempty"`
	SettlecurrencyNumber   string                             `json:"settlecurrency_number,omitempty"`
	SettlecurrencyId       string                             `json:"settlecurrency_id,omitempty"`
	CurrencyName           ProcurementRowCurrencyName         `json:"currency_name,omitempty"`
	CurrencyNumber         string                             `json:"currency_number,omitempty"`
	CurrencyId             string                             `json:"currency_id,omitempty"`
	PricelistName          ProcurementRowPricelistName        `json:"pricelist_name,omitempty"`
	PricelistNumber        string                             `json:"pricelist_number,omitempty"`
	PricelistId            string                             `json:"pricelist_id,omitempty"`
}
type ProcurementGetListResponseData struct {
	Filter     string           `json:"filter,omitempty"`
	LastPage   bool             `json:"lastPage,omitempty"`
	PageNo     int              `json:"pageNo,omitempty"`
	PageSize   int              `json:"pageSize,omitempty"`
	Rows       []ProcurementRow `json:"rows,omitempty"`
	TotalCount int              `json:"totalCount,omitempty"`
}
