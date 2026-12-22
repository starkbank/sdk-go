package examples

import (
	cryptoRand "crypto/rand"
	"encoding/hex"
	"fmt"
	"github.com/starkbank/sdk-go/starkbank/boleto"
	"github.com/starkbank/sdk-go/starkbank/boletoholmes"
	"github.com/starkbank/sdk-go/starkbank/boletopayment"
	"github.com/starkbank/sdk-go/starkbank/brcodepayment"
	"github.com/starkbank/sdk-go/starkbank/corporatecard"
	"github.com/starkbank/sdk-go/starkbank/corporateholder"
	"github.com/starkbank/sdk-go/starkbank/corporateholder/permission"
	"github.com/starkbank/sdk-go/starkbank/corporateinvoice"
	"github.com/starkbank/sdk-go/starkbank/corporatewithdrawal"
	"github.com/starkbank/sdk-go/starkbank/costcenter"
	"github.com/starkbank/sdk-go/starkbank/costcenter/eligible"
	CostCenterRule "github.com/starkbank/sdk-go/starkbank/costcenter/rule"
	CostCenterUser "github.com/starkbank/sdk-go/starkbank/costcenter/user"
	"github.com/starkbank/sdk-go/starkbank/darfpayment"
	"github.com/starkbank/sdk-go/starkbank/dynamicbrcode"
	DynamicBrCodeRule "github.com/starkbank/sdk-go/starkbank/dynamicbrcode/rule"
	"github.com/starkbank/sdk-go/starkbank/invoice"
	"github.com/starkbank/sdk-go/starkbank/invoicepullrequest"
	"github.com/starkbank/sdk-go/starkbank/invoicepullsubscription"
	Rule "github.com/starkbank/sdk-go/starkbank/invoice/rule"
	"github.com/starkbank/sdk-go/starkbank/paymentpreview"
	"github.com/starkbank/sdk-go/starkbank/paymentrequest"
	"github.com/starkbank/sdk-go/starkbank/splitprofile"
	"github.com/starkbank/sdk-go/starkbank/splitreceiver"
	"github.com/starkbank/sdk-go/starkbank/taxpayment"
	"github.com/starkbank/sdk-go/starkbank/transaction"
	"github.com/starkbank/sdk-go/starkbank/transfer"
	"github.com/starkbank/sdk-go/starkbank/transfer/rule"
	"github.com/starkbank/sdk-go/starkbank/utilitypayment"
	"github.com/starkbank/sdk-go/starkbank/verifiedaccount"
	"github.com/starkbank/sdk-go/starkbank/verifiedtransfer"
	"github.com/starkbank/sdk-go/starkbank/webhook"
	"github.com/starkbank/sdk-go/starkbank/workspace"
	Utils "github.com/starkbank/sdk-go/tests/utils"
	"math/rand"
	"os"
	"time"
)

func CorporateCard() corporatecard.CorporateCard {

	var holderIds []corporateholder.CorporateHolder
	var params = map[string]interface{}{}
	params["limit"] = 10
	params["status"] = "active"

	holders, errorChannel := corporateholder.Query(params, Utils.ExampleProject)
	go func() {
		for err := range errorChannel {
			if err.Errors != nil {
				for _, e := range err.Errors {
					fmt.Println(e.Code, e.Message)
				}
			}
		}
	}()
	for holder := range holders {
		holderIds = append(holderIds, holder)
	}
	card := corporatecard.CorporateCard{
		HolderId: holderIds[0].Id,
	}
	return card
}

func CorporateHolder() []corporateholder.CorporateHolder {

	holders := []corporateholder.CorporateHolder{
		{
			Name:        "Iron Bank S.A.10",
			Tags:        []string{"Traveler Employee"},
			Permissions: []permission.Permission{{OwnerId: os.Getenv("HOLDER_ID"), OwnerType: "project"}},
		},
	}
	return holders
}

func CorporateInvoice() corporateinvoice.CorporateInvoice {

	invoice := corporateinvoice.CorporateInvoice{
		Amount: 1000,
	}
	return invoice
}

func CorporateWithdrawal() corporatewithdrawal.CorporateWithdrawal {

	withdrawal := corporatewithdrawal.CorporateWithdrawal{
		Amount:     1000,
		ExternalId: "123456789",
	}
	return withdrawal
}

func Holmes(id string) []boletoholmes.BoletoHolmes {

	holmes := []boletoholmes.BoletoHolmes{
		{
			BoletoId: id,
		},
	}
	return holmes
}

func BoletoPayment() boletopayment.BoletoPayment {

	payments := boletopayment.BoletoPayment{
		TaxId:       "20.018.183/0001-80",
		Description: "SDK-Go-Boleto-Payment-Test",
		Line:        "34191.09008 76038.597308 71444.640008 4 92150000028000",
	}

	return payments
}

func BoletosPayment() []boletopayment.BoletoPayment {

	var boletoList []boleto.Boleto
	var params = map[string]interface{}{}
	params["limit"] = 10
	params["status"] = "registered"

	boletos, errorChannel := boleto.Query(params, Utils.ExampleProject)
	go func() {
		for err := range errorChannel {
			if err.Errors != nil {
				for _, e := range err.Errors {
					fmt.Println(e.Code, e.Message)
				}
			}
		}
	}()
	for boleto := range boletos {
		boletoList = append(boletoList, boleto)
	}

	payments := []boletopayment.BoletoPayment{
		{
			TaxId:       boletoList[rand.Intn(len(boletoList))].TaxId,
			Description: "SDK-Go-Boleto-Payment-Test",
			Line:        boletoList[rand.Intn(len(boletoList))].Line,
		},
	}

	return payments
}

func Boleto() []boleto.Boleto {

	due := time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day(), 0, 0, 0, 0, time.UTC)

	boletos := []boleto.Boleto{
		{
			Amount:      400000,
			Name:        "Iron Bank S.A.",
			TaxId:       "20.018.183/0001-80",
			StreetLine1: "Av. Faria Lima, 1844",
			StreetLine2: "CJ 13",
			District:    "Itaim Bibi",
			City:        "São Paulo",
			StateCode:   "SP",
			ZipCode:     "01500-000",
			Due:         &due,
		},
		{
			Amount:      800000,
			Name:        "Iron Bank S.A.",
			TaxId:       "38.446.231/0001-04",
			StreetLine1: "Kubasch Street, 900",
			StreetLine2: "wefwe",
			District:    "Ronny",
			City:        "Emmet City",
			StateCode:   "SP",
			ZipCode:     "01420-020",
		},
	}
	return boletos
}

func BrcodePayment() []brcodepayment.BrcodePayment {

	invoices, errCreate := invoice.Create(Invoice(), Utils.ExampleProject)
	if errCreate.Errors != nil {
		for _, e := range errCreate.Errors {
			fmt.Println(e.Code, e.Message)
		}
	}

	payments := []brcodepayment.BrcodePayment{
		{
			Brcode:      invoices[0].Brcode,
			TaxId:       invoices[0].TaxId,
			Description: "this will be fast",
		},
	}
	return payments
}

func Darf() []darfpayment.DarfPayment {

	competence := time.Date(2022, 10, 28, 0, 0, 0, 0, time.UTC)
	due := time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day(), 0, 0, 0, 0, time.UTC)

	payments := []darfpayment.DarfPayment{
		{
			Description:    "92886864d3322df8b76a14ca4f0903c2c4eae69f6dc180501a440ee8d7febeff",
			RevenueCode:    "4333",
			TaxId:          "16.281.034/0001-31",
			Competence:     &competence,
			NominalAmount:  961,
			FineAmount:     90,
			InterestAmount: 18,
			Due:            &due,
		},
	}
	return payments
}

func Invoice() []invoice.Invoice {

	amount := 996699999
	invoices := []invoice.Invoice{
		{
			Amount: &amount,
			Name:   "Tony Stark",
			TaxId:  "38.446.231/0001-04",
			Rules: []Rule.Rule{
				{
					"allowedTaxIds",
					[]string{"45.059.493/0001-73"},
				},
			},
		},
	}
	return invoices
}

func InvoicePullRequest(invoiceId string, subscriptionId string) []invoicepullrequest.InvoicePullRequest {
	due := time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day()+15, 0, 0, 0, 0, time.UTC)

	invoicePullRequest := invoicepullrequest.InvoicePullRequest{
		AttemptType:        "default",
		DisplayDescription: "sdk-go-test",
		Due:                &due,
		InvoiceId:          invoiceId,
		SubscriptionId:     subscriptionId,
		Tags:               nil,
	}

	return []invoicepullrequest.InvoicePullRequest{invoicePullRequest}
}

func InvoicePullSubscription(subscriptionType string) []invoicepullsubscription.InvoicePullSubscription {
	var data map[string]interface{}
	due := time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day()+15, 0, 0, 0, 0, time.UTC)
	start := time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day(), 0, 0, 0, 0, time.UTC)
	end := time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day()+30, 0, 0, 0, 0, time.UTC)
	switch subscriptionType {
	case "push":
		data = map[string]interface{}{
			"accountNumber": "9123900000",
			"bankCode":      "05097757",
			"branchCode":    "1126",
			"taxId":         "20.018.183/0001-80",
		}
	case "qrcodeAndPayment":
		data = map[string]interface{}{
			"amount": 400000,
		}
	case "paymentAndOrQrcode":
		data = map[string]interface{}{
			"amount":   400000,
			"due":      &due,
			"fine":     2.5,
			"interest": 1.3,
		}
	}

	pullRetryLimit := 3
	subscription := invoicepullsubscription.InvoicePullSubscription{
		Amount:            1000000,
		AmountMinLimit:    5000,
		Data:              data,
		DisplayDescription: "Dragon Travel Fare",
		ExternalId:        fmt.Sprintf("external_id%v_%v", time.Now().Day(), time.Now().Nanosecond()),
		Interval:          "month",
		Name:              "John Snow",
		PullMode:          "manual",
		PullRetryLimit:    &pullRetryLimit,
		Start:             &start,
		End:               &end,
		ReferenceCode:     "contract-12345",
		Tags:              []string{},
		TaxId:             "012.345.678-90",
		Type:              subscriptionType,
	}

	if subscriptionType == "qrcode" {
		subscription.Data = nil
	}

	return []invoicepullsubscription.InvoicePullSubscription{subscription}
}

func DynamicBrcode() []dynamicbrcode.DynamicBrcode {

	rule := []DynamicBrCodeRule.Rule{
		{
			Key: "allowedTaxIds", 
			Value: []string{"012.345.678-90"},
		},
	}

	amount := rand.Intn(400000)
	brcodes := []dynamicbrcode.DynamicBrcode{
		{
			Amount:     &amount,
			Expiration: rand.Intn(3600),
			Tags:       []string{"SDK-Golang-Test"},
			DisplayDescription: "Payment for service #1234",
			Rules:      rule,
		},
	}
	return brcodes
}

func PaymentPreviewBoleto() []paymentpreview.PaymentPreview {

	previews := []paymentpreview.PaymentPreview{
		{
			Id: "34197923400000040001091042751897307144464000",
		},
	}
	return previews
}

func PaymentPreviewBrcode() []paymentpreview.PaymentPreview {

	var invoiceList []invoice.Invoice
	var params = map[string]interface{}{}
	params["limit"] = 10

	invoices, errorChannel := invoice.Query(params, Utils.ExampleProject)
	go func() {
		for err := range errorChannel {
			if err.Errors != nil {
				for _, e := range err.Errors {
					fmt.Println(e.Code, e.Message)
				}
			}
		}
	}()
	for invoice := range invoices {
		invoiceList = append(invoiceList, invoice)
	}

	previews := []paymentpreview.PaymentPreview{
		{
			Id:        invoiceList[rand.Intn(len(invoiceList))].Brcode,
			Scheduled: time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day(), 0, 0, 0, 0, time.UTC),
		},
	}
	return previews
}

func PaymentPreviewTaxPreview() []paymentpreview.PaymentPreview {

	previews := []paymentpreview.PaymentPreview{
		{
			Id: "81660000005003657010074119002551100010601813",
		},
	}
	return previews
}

func PaymentPreviewUtility() []paymentpreview.PaymentPreview {

	utilities := []paymentpreview.PaymentPreview{
		{
			Id: "83660000001984801380074119002551100010601813",
		},
	}
	return utilities
}

func PaymentRequest() []paymentrequest.PaymentRequest {

	requests := []paymentrequest.PaymentRequest{
		{
			CenterId: "5763106043068416",
			Payment:  BoletoPayment(),
			Type:     "boleto-payment",
		},
	}
	return requests
}

func TaxPayment() []taxpayment.TaxPayment {

	requests := []taxpayment.TaxPayment{
		{

			BarCode:     "83660000001084301380074119002551100010601813",
			Description: "just a random description",
		},
	}
	return requests
}

func Transaction() []transaction.Transaction {

	transactions := []transaction.Transaction{
		{
			Amount:      10000,
			ReceiverId:  "5768064935133184",
			Description: "Paying my debts",
			ExternalId:  fmt.Sprintf("external_id%v,%v", time.Now().Day(), time.Now().Nanosecond()),
		},
	}
	return transactions
}

func Transfer() []transfer.Transfer {

	transfers := []transfer.Transfer{
		{
			Amount:        10000,
			Name:          "Steve Rogers",
			TaxId:         "330.731.970-10",
			BankCode:      "001",
			BranchCode:    "1234",
			AccountNumber: "123456-0",
			DisplayDescription: "Payment for service 1234",
			Rules:         []rule.Rule{{Key: "resendingLimit", Value: 0}},
		},
	}
	return transfers
}

func Utility() []utilitypayment.UtilityPayment {

	utilities := []utilitypayment.UtilityPayment{
		{
			Line:        "83660000001084301380074119002551100010601813",
			Description: "just a random description",
		},
	}
	return utilities
}

func Webhook() webhook.Webhook {

	webhookExample := webhook.Webhook{
		Url:           fmt.Sprintf("https://webhook.site/%v", rand.Intn(2000000000)),
		Subscriptions: []string{"boleto"},
	}
	return webhookExample
}

func Workspace() workspace.Workspace {

	workspaceExample := workspace.Workspace{
		Username: "testGolang2",
		Name:     "TesteGolang",
	}
	return workspaceExample
}

func SplitReceiver() []splitreceiver.SplitReceiver {

	receivers := []splitreceiver.SplitReceiver{
		{
			Name:          "Daenerys Targaryen Stormborn",
			TaxId:         "594.739.480-42",
			BankCode:      "18236120",
			BranchCode:    "0001",
			AccountNumber: "10000-0",
			AccountType:   "checking",
		},
	}
	return receivers
}

func SplitProfile() []splitprofile.SplitProfile {

	delay := 604800
	profiles := []splitprofile.SplitProfile{
		{
			Interval: "week",
			Delay:    &delay,
		},
	}
	return profiles
}

// randomCpf builds a valid CPF. The API caps VerifiedAccount creation at three
// per tax id per 24h, so the bank-details example needs a fresh one on every run.
// The Pix-key example keeps its fixed tax id, since the key has to belong to it.
func randomCpf() string {
	digits := make([]int, 0, 11)
	for i := 0; i < 9; i++ {
		digits = append(digits, rand.Intn(10))
	}
	for round := 0; round < 2; round++ {
		sum, weight := 0, len(digits)+1
		for _, digit := range digits {
			sum += digit * weight
			weight--
		}
		check := sum * 10 % 11
		if check == 10 {
			check = 0
		}
		digits = append(digits, check)
	}
	return fmt.Sprintf("%d%d%d.%d%d%d.%d%d%d-%d%d", digits[0], digits[1], digits[2],
		digits[3], digits[4], digits[5], digits[6], digits[7], digits[8], digits[9], digits[10])
}

func VerifiedAccount() []verifiedaccount.VerifiedAccount {

	accounts := []verifiedaccount.VerifiedAccount{
		{
			TaxId:      randomCpf(),
			Name:       "Daenerys Targaryen Stormborn",
			BankCode:   "341",
			BranchCode: "2201",
			Number:     "76543-8",
			Type:       "checking",
			Tags:       []string{"iron", "suit"},
		},
	}
	return accounts
}

func VerifiedAccountPixKey() []verifiedaccount.VerifiedAccount {

	accounts := []verifiedaccount.VerifiedAccount{
		{
			TaxId: "039.946.040-36",
			KeyId: "arya.stark@starkbank.com",
			Tags:  []string{"iron", "suit"},
		},
	}
	return accounts
}

func VerifiedTransfer(accountId string) []verifiedtransfer.VerifiedTransfer {

	transfers := []verifiedtransfer.VerifiedTransfer{
		{
			Amount:             1000,
			AccountId:          accountId,
			Description:        "Test description",
			DisplayDescription: "Test displayDescription",
			Tags:               []string{"iron", "suit"},
			Rules:              []rule.Rule{{Key: "resendingLimit", Value: 5}},
		},
	}
	return transfers
}

func CostCenter() costcenter.CostCenter {

	suffix := make([]byte, 6)
	_, _ = cryptoRand.Read(suffix)
	selfApproval := false
	entityId := Utils.ExampleProject.Id

	costCenterExample := costcenter.CostCenter{
		Name:         fmt.Sprintf("#sdk-test-%v", hex.EncodeToString(suffix)),
		SelfApproval: &selfApproval,
		Users: []CostCenterUser.User{
			{Id: entityId, Type: "project", Permissions: []string{"view", "request"}},
		},
		Rules: []CostCenterRule.Rule{
			{
				Name:              "Default",
				AmountTrigger:     1,
				ApprovalsRequired: 1,
				Eligibles:         []eligible.Eligible{{Id: entityId, Type: "project"}},
			},
		},
	}
	return costCenterExample
}
