package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"html/template"
	"net/http"
	"strings"
)

type SePayPgClient struct {
	Env        string
	MerchantID string
	SecretKey  string
}

func NewSePayPgClient(env, merchantID, secretKey string) *SePayPgClient {
	return &SePayPgClient{
		Env:        env,
		MerchantID: merchantID,
		SecretKey:  secretKey,
	}
}

func (c *SePayPgClient) InitCheckoutURL() string {
	// URL thanh toán dựa trên môi trường
	if c.Env == "sandbox" {
		return "https://pay-sandbox.sepay.vn/v1/checkout/init"
	}
	return "https://pay.sepay.vn/v1/checkout/init"
}

func (c *SePayPgClient) InitPaymentFields(
	orderInvoiceNumber string,
	customerID string,
	orderAmount int,
	currency string,
	operation string,
	orderDescription string,
	successURL string,
	errorURL string,
	cancelURL string,
) map[string]string {
	// Tạo các trường dữ liệu thanh toán
	return map[string]string{
		"merchant_id":          c.MerchantID,
		"order_invoice_number": orderInvoiceNumber,
		"customer_id":          customerID,
		"order_amount":         fmt.Sprintf("%d", orderAmount),
		"currency":             currency,
		"operation":            operation,
		"order_description":    orderDescription,
		"success_url":          successURL,
		"error_url":            errorURL,
		"cancel_url":           cancelURL,
	}
}

// signFields tạo chữ ký bảo mật từ các trường và secretKey
func signFields(fields map[string]string, secretKey string) string {
	// Các trường cần ký
	signedFields := []string{
		"merchant","currency", "order_amount", "operation", "order_description", 
		"order_invoice_number", "customer_id",
		"success_url", "error_url", "cancel_url",
	}

	// Lọc và sắp xếp các trường cần ký
	var signed []string
	for _, field := range signedFields {
		if value, exists := fields[field]; exists {
			signed = append(signed, field+"="+value)
		}
	}
	// sort.Strings(signed) // Đảm bảo thứ tự các trường

	// Tạo chuỗi ký
	data := strings.Join(signed, ",")

	fmt.Println("Data to sign:", data)
	// Tạo chữ ký HMAC-SHA256 và mã hóa Base64
	h := hmac.New(sha256.New, []byte(secretKey))
	h.Write([]byte(data))
	signature := base64.StdEncoding.EncodeToString(h.Sum(nil))

	return signature
}

func main() {
	client := NewSePayPgClient(
		"sandbox",          // Môi trường
		"SP-TEST-VH42B249", // Merchant ID
		"spsk_test_8T8sMFzeEm3vzQ8sGo8VjHqV2t5uZp61", // Secret Key
	)

	checkoutURL := client.InitCheckoutURL()

	checkoutFormFields := client.InitPaymentFields(
		"DH12345",                     // order_invoice_number
		"KH67890",                     // customer_id
		10000,                         // amount
		"VND",                         // currency
		"PURCHASE",                    // operation
		"Thanh toan don hang DH12345", // order_description
		"https://beauty5.vn",          // success URL
		"https://admin.beauty5.vn",    // error URL
		"https://admin.beauty5.vn",    // cancel URL
	)

	checkoutFormFields["merchant"] = client.MerchantID
	checkoutFormFields["signature"] = signFields(checkoutFormFields, client.SecretKey) // Thêm chữ ký bảo mật
	fmt.Println("Signature:", checkoutFormFields["signature"])

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		tmpl := `
      	<!DOCTYPE html>
      	<html>
      	<head>
      	    <title>Payment</title>
      	</head>
      	<body>
					<form method="POST" action="https://pay-sandbox.sepay.vn/v1/checkout/init">
						<input type="hidden" name="merchant" value="{{.Fields.merchant_id}}">
						<input type="hidden" name="currency" value="{{.Fields.currency}}">
						<input type="hidden" name="order_amount" value="{{.Fields.order_amount}}">
						<input type="hidden" name="operation" value="{{.Fields.operation}}">
						<input type="hidden" name="order_description" value="{{.Fields.order_description}}">
						<input type="hidden" name="order_invoice_number" value="{{.Fields.order_invoice_number}}">
						<input type="hidden" name="customer_id" value="{{.Fields.customer_id}}">
						<input type="hidden" name="success_url" value="{{.Fields.success_url}}">
						<input type="hidden" name="error_url" value="{{.Fields.error_url}}">
						<input type="hidden" name="cancel_url" value="{{.Fields.cancel_url}}">
						<input type="hidden" name="signature" value="{{.Fields.signature}}">
						<button type="submit">Pay now</button>
					</form>
        </body>
        </html>
        `
		data := struct {
			CheckoutURL string
			Fields      map[string]string
		}{
			CheckoutURL: checkoutURL,
			Fields:      checkoutFormFields,
		}

		// fmt.Println(checkoutFormFields)

		t := template.Must(template.New("payment").Parse(tmpl))
		t.Execute(w, data)
	})

	fmt.Println("Server is running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
