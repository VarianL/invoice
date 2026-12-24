package parser

type InvoiceItem struct {
	InvoiceNo          string `json:"invoiceNo"`          // 发票号码
	IssueDate          string `json:"issueDate"`          // 开票日期
	SellerName         string `json:"sellerName"`         // 销售方名称
	BuyerName          string `json:"buyerName"`          // 购买方名称
	Name               string `json:"name"`               // 项目名称
	Spec               string `json:"spec"`               // 规格型号
	Unit               string `json:"unit"`               // 单位
	Quantity           string `json:"quantity"`           // 数量
	UnitPrice          string `json:"unitPrice"`          // 单价（不含税）
	Amount             string `json:"amount"`             // 金额（不含税）
	TaxRate            string `json:"taxRate"`            // 税率（如 0.13 格式化为 13%）
	TaxAmount          string `json:"taxAmount"`          // 税额
	TaxIncludedAmount  string `json:"taxIncludedAmount"`  // 含税金额
}
