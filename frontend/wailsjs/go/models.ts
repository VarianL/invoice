export namespace parser {
	
	export class InvoiceItem {
	    invoiceNo: string;
	    issueDate: string;
	    sellerName: string;
	    buyerName: string;
	    name: string;
	    spec: string;
	    unit: string;
	    quantity: string;
	    unitPrice: string;
	    amount: string;
	    taxRate: string;
	    taxAmount: string;
	    taxIncludedAmount: string;
	
	    static createFrom(source: any = {}) {
	        return new InvoiceItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.invoiceNo = source["invoiceNo"];
	        this.issueDate = source["issueDate"];
	        this.sellerName = source["sellerName"];
	        this.buyerName = source["buyerName"];
	        this.name = source["name"];
	        this.spec = source["spec"];
	        this.unit = source["unit"];
	        this.quantity = source["quantity"];
	        this.unitPrice = source["unitPrice"];
	        this.amount = source["amount"];
	        this.taxRate = source["taxRate"];
	        this.taxAmount = source["taxAmount"];
	        this.taxIncludedAmount = source["taxIncludedAmount"];
	    }
	}

}

