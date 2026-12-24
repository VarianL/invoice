package parser

import (
	"encoding/xml"
	"fmt"
	"os"
	"strconv"
)

type eInvoiceXML struct {
	XMLName xml.Name `xml:"EInvoice"`
	Header  struct {
		EIid string `xml:"EIid"`
	} `xml:"Header"`
	EInvoiceData struct {
		Seller struct {
			Name string `xml:"SellerName"`
		} `xml:"SellerInformation"`
		Buyer struct {
			Name string `xml:"BuyerName"`
		} `xml:"BuyerInformation"`
		Items []struct {
			ItemName               string `xml:"ItemName"`
			SpecMod                string `xml:"SpecMod"`
			MeaUnits               string `xml:"MeaUnits"`
			Quantity               string `xml:"Quantity"`
			UnPrice                string `xml:"UnPrice"`
			Amount                 string `xml:"Amount"`
			TaxRate                string `xml:"TaxRate"`
			ComTaxAm               string `xml:"ComTaxAm"`
			TotaltaxIncludedAmount string `xml:"TotaltaxIncludedAmount"`
		} `xml:"IssuItemInformation"`
	} `xml:"EInvoiceData"`
	TaxSupervisionInfo struct {
		InvoiceNumber string `xml:"InvoiceNumber"`
		IssueTime     string `xml:"IssueTime"`
	} `xml:"TaxSupervisionInfo"`
}

func ParseXML(filePath string) ([]InvoiceItem, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	return ParseXMLBytes(data)
}

func ParseXMLBytes(data []byte) ([]InvoiceItem, error) {
	var doc eInvoiceXML
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}

	invNo := doc.TaxSupervisionInfo.InvoiceNumber
	if invNo == "" {
		invNo = doc.Header.EIid
	}

	var result []InvoiceItem
	for _, item := range doc.EInvoiceData.Items {
		result = append(result, InvoiceItem{
			InvoiceNo:         invNo,
			IssueDate:         doc.TaxSupervisionInfo.IssueTime,
			SellerName:        doc.EInvoiceData.Seller.Name,
			BuyerName:         doc.EInvoiceData.Buyer.Name,
			Name:              item.ItemName,
			Spec:              item.SpecMod,
			Unit:              item.MeaUnits,
			Quantity:          item.Quantity,
			UnitPrice:         item.UnPrice,
			Amount:            item.Amount,
			TaxRate:           formatTaxRate(item.TaxRate),
			TaxAmount:         item.ComTaxAm,
			TaxIncludedAmount: item.TotaltaxIncludedAmount,
		})
	}
	return result, nil
}


// func ParseXML(filePath string) ([]InvoiceItem, error) {
// 	data, err := os.ReadFile(filePath)
// 	if err != nil {
// 		return nil, err
// 	}
// 	var doc eInvoiceXML
// 	if err := xml.Unmarshal(data, &doc); err != nil {
// 		return nil, err
// 	}
// 
// 	var result []InvoiceItem
// 	// 优先取 TaxSupervisionInfo 中的发票号码，为空则取 Header.EIid
// 	invNo := doc.TaxSupervisionInfo.InvoiceNumber
// 	if invNo == "" {
// 		invNo = doc.Header.EIid
// 	}
// 
// 	for _, item := range doc.EInvoiceData.Items {
// 		result = append(result, InvoiceItem{
// 					InvoiceNo:         invNo,
// 					IssueDate:         doc.TaxSupervisionInfo.IssueTime,
// 					SellerName:        doc.EInvoiceData.Seller.Name,
// 					BuyerName:         doc.EInvoiceData.Buyer.Name,
// 					Name:              item.ItemName,
// 					Spec:              item.SpecMod,
// 					Unit:              item.MeaUnits,
// 					Quantity:          item.Quantity,
// 					UnitPrice:         item.UnPrice,
// 					Amount:            item.Amount,
// 					TaxRate:           formatTaxRate(item.TaxRate),
// 					TaxAmount:         item.ComTaxAm,
// 					TaxIncludedAmount: item.TotaltaxIncludedAmount,
// 				})
// 	}
// 	return result, nil
// }


func formatTaxRate(rateStr string) string {
	val, err := strconv.ParseFloat(rateStr, 64)
	if err != nil {
		return rateStr
	}
	return fmt.Sprintf("%.0f%%", val*100)
}