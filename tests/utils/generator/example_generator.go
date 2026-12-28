package tax_id_generator

import (
	"encoding/base64"
	"fmt"
	"math/rand"
	"time"
	"os"

	"github.com/starkinfra/sdk-go/starkinfra"
	"github.com/starkinfra/sdk-go/starkinfra/bacenuserpermissionholmes"
	"github.com/starkinfra/sdk-go/starkinfra/brcodepreview"
	"github.com/starkinfra/sdk-go/starkinfra/businessaccountrequest"
	"github.com/starkinfra/sdk-go/starkinfra/businessattachment"
	"github.com/starkinfra/sdk-go/starkinfra/businessidentity"
	"github.com/starkinfra/sdk-go/starkinfra/creditholmes"
	"github.com/starkinfra/sdk-go/starkinfra/creditnote"
	"github.com/starkinfra/sdk-go/starkinfra/creditnote/invoice"
	"github.com/starkinfra/sdk-go/starkinfra/creditpreview"
	"github.com/starkinfra/sdk-go/starkinfra/creditsigner"
	"github.com/starkinfra/sdk-go/starkinfra/dynamicbrcode"
	"github.com/starkinfra/sdk-go/starkinfra/individualidentity"
	"github.com/starkinfra/sdk-go/starkinfra/issuingcard"
	"github.com/starkinfra/sdk-go/starkinfra/issuingembossingrequest"
	"github.com/starkinfra/sdk-go/starkinfra/issuingholder"
	"github.com/starkinfra/sdk-go/starkinfra/issuinginvoice"
	"github.com/starkinfra/sdk-go/starkinfra/issuingrestock"
	"github.com/starkinfra/sdk-go/starkinfra/issuingstock"
	"github.com/starkinfra/sdk-go/starkinfra/issuingstockrule"
	"github.com/starkinfra/sdk-go/starkinfra/issuingwithdrawal"
	"github.com/starkinfra/sdk-go/starkinfra/ledger"
	"github.com/starkinfra/sdk-go/starkinfra/ledgertransaction"
	"github.com/starkinfra/sdk-go/starkinfra/pixchargeback"
	"github.com/starkinfra/sdk-go/starkinfra/pixclaim"
	"github.com/starkinfra/sdk-go/starkinfra/pixdirector"
	"github.com/starkinfra/sdk-go/starkinfra/pixdispute"
	"github.com/starkinfra/sdk-go/starkinfra/pixfraud"
	"github.com/starkinfra/sdk-go/starkinfra/pixinfraction"
	"github.com/starkinfra/sdk-go/starkinfra/pixinternaltransactionreport"
	"github.com/starkinfra/sdk-go/starkinfra/pixkey"
	"github.com/starkinfra/sdk-go/starkinfra/pixkeyholmes"
	"github.com/starkinfra/sdk-go/starkinfra/pixrequest"
	"github.com/starkinfra/sdk-go/starkinfra/pixreversal"
	"github.com/starkinfra/sdk-go/starkinfra/pixstatement"
	"github.com/starkinfra/sdk-go/starkinfra/staticbrcode"
	"github.com/starkinfra/sdk-go/starkinfra/pixpullsubscription"
	"github.com/starkinfra/sdk-go/starkinfra/pixpullrequest"
	"github.com/starkinfra/sdk-go/starkinfra/strbacenpayment"
	"github.com/starkinfra/sdk-go/starkinfra/strbacenpaymentrequest"
	"github.com/starkinfra/sdk-go/starkinfra/strexternalrequest"
	"github.com/starkinfra/sdk-go/starkinfra/strinstitutionrequest"
	"github.com/starkinfra/sdk-go/starkinfra/strinstitutionreversal"
	"github.com/starkinfra/sdk-go/starkinfra/strinternalrequest"
	"github.com/starkinfra/sdk-go/starkinfra/strjudicialrequest"
	"github.com/starkinfra/sdk-go/starkinfra/strstatement"
	"github.com/starkinfra/sdk-go/starkinfra/strtedrequest"
	"github.com/starkinfra/sdk-go/starkinfra/strtedreversal"
	Utils "github.com/starkinfra/sdk-go/starkinfra/utils"
	"github.com/starkinfra/sdk-go/starkinfra/webhook"
	"github.com/starkinfra/sdk-go/tests/utils"
	"github.com/starkinfra/sdk-go/starkinfra/individualaccountattachment"
	"github.com/starkinfra/sdk-go/starkinfra/individualaccountrequest"
)

func BrcodePreview() []brcodepreview.BrcodePreview {

	starkinfra.User = utils.ExampleProject

	limit := 1
	var params = map[string]interface{}{}
	params["limit"] = limit

	var previews []brcodepreview.BrcodePreview

	brcodes, errorChannel := dynamicbrcode.Query(params, nil)

	loop:
	for {
		select {
		case err := <-errorChannel:
			if err.Errors != nil {
				for _, e := range err.Errors {
					fmt.Println(e.Code, e.Message)
				}
			}
		case brcode, ok := <-brcodes:
			if !ok {
				break loop
			}
			preview := brcodepreview.BrcodePreview{
				Id:      brcode.Id,
				PayerId: "012.345.678-90",
			}
			previews = append(previews, preview)
		
		}
	}

	return previews
}

func CreditNote() []creditnote.CreditNote {

	scheduled := time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, 2)

	notes := []creditnote.CreditNote{
		{
			TemplateId:    "5706627130851328",
			NominalAmount: 120000,
			Name:          "Jamie Lannister",
			TaxId:         Cpf(),
			Scheduled:     &scheduled,
			Invoices:      Invoice(120000),
			Payment:       Payment(),
			Signers:       Signer(),
			ExternalId:    ExternalId(),
			StreetLine1:   "Rua ABC",
			StreetLine2:   "Ap 123",
			District:      "Jardim Paulista",
			City:          "São Paulo",
			StateCode:     "SP",
			ZipCode:       "01234-567",
			PaymentType:   "transfer",
			Rules: []creditnote.Rule{
				{
					Key:   "invoiceCreationMode",
					Value: "scheduled",
				},
			},
		},
	}
	return notes
}

func Signer() []creditsigner.CreditSigner {

	signer := []creditsigner.CreditSigner{
		{
			Name:    "Jaime Lannister",
			Contact: "jaime.lannister@gmail.com",
			Method:  "link",
		},
	}
	return signer
}

func Invoice(amount int) []invoice.Invoice {

	due := time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, 10).Format("2006-01-02")
	invoices := []invoice.Invoice{
		{
			Due:    due,
			Amount: amount,
		},
	}
	return invoices
}

func Payment() creditnote.Transfer {

	payment := creditnote.Transfer{
		BranchCode:    "1234",
		BankCode:      "00000000",
		AccountNumber: "129340-1",
		Name:          "Jaime Lannister",
		TaxId:         "012.345.678-90",
	}
	return payment
}

func Sac() creditpreview.CreditNotePreview {

	scheduled := time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day(), 0, 0, 0, 0, time.UTC).Add(time.Hour * 24 * 1)
	initialDue := time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day(), 0, 0, 0, 0, time.UTC).Add(time.Hour * 24 * 10)

	sac := creditpreview.CreditNotePreview{
		Type:            "sac",
		NominalAmount:   100000,
		Scheduled:       &scheduled,
		TaxId:           Cpf(),
		InitialDue:      &initialDue,
		NominalInterest: 10.0,
		Count:           3,
		Interval:        "week",
	}
	return sac
}

func Price() creditpreview.CreditNotePreview {

	scheduled := time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day(), 0, 0, 0, 0, time.UTC).Add(time.Hour * 24 * 1)
	initialDue := time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day(), 0, 0, 0, 0, time.UTC).Add(time.Hour * 24 * 10)

	price := creditpreview.CreditNotePreview{
		Type:            "price",
		NominalAmount:   100000,
		TaxId:           Cpf(),
		Scheduled:       &scheduled,
		InitialDue:      &initialDue,
		NominalInterest: 10,
		Count:           3,
		Interval:        "year",
	}
	return price
}

func American() creditpreview.CreditNotePreview {

	scheduled := time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day(), 0, 0, 0, 0, time.UTC).Add(time.Hour * 24 * 1)
	initialDue := time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day(), 0, 0, 0, 0, time.UTC).Add(time.Hour * 24 * 10)

	american := creditpreview.CreditNotePreview{
		Type:            "american",
		NominalAmount:   100000,
		Scheduled:       &scheduled,
		TaxId:           Cpf(),
		InitialDue:      &initialDue,
		NominalInterest: 10,
		Count:           3,
		Interval:        "month",
	}
	return american
}

func Bullet() creditpreview.CreditNotePreview {

	scheduled := time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day(), 0, 0, 0, 0, time.UTC).Add(time.Hour * 24 * 1)
	initialDue := time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day(), 0, 0, 0, 0, time.UTC).Add(time.Hour * 24 * 10)

	bullet := creditpreview.CreditNotePreview{
		TaxId:           Cpf(),
		Type:            "bullet",
		NominalAmount:   100000,
		Scheduled:       &scheduled,
		InitialDue:      &initialDue,
		NominalInterest: 10,
	}
	return bullet
}

func CreditHolmes() []creditholmes.CreditHolmes {

	holmes := []creditholmes.CreditHolmes{
		{
			TaxId:      Cpf(),
			Competence: "2022-09",
		},
	}
	return holmes
}

func CreditPreview() []creditpreview.CreditPreview {

	sac := Sac()
	price := Price()
	american := American()
	bullet := Bullet()
	types := "credit-note"

	previews := []creditpreview.CreditPreview{
		{
			Credit: sac,
			Type:   types,
		},
		{
			Credit: price,
			Type:   types,
		},
		{
			Credit: american,
			Type:   types,
		},
		{
			Credit: bullet,
			Type:   types,
		},
	}
	return previews
}

func DynamicBrcode() []dynamicbrcode.DynamicBrcode {

	brcodes := []dynamicbrcode.DynamicBrcode{
		{
			Name:       "Jamie Lannister",
			City:       "Rio de Janeiro",
			ExternalId: ExternalId(),
			Type:       "instant",
		},
	}
	return brcodes
}

func IssuingCard() []issuingcard.IssuingCard {

	cards := []issuingcard.IssuingCard{
		{
			HolderName:       "Tony Stark",
			HolderTaxId:      "66.673.705/0001-88",
			HolderExternalId: ExternalId(),
		},
	}
	return cards
}

func IssuingCardEmbossing(holder issuingholder.IssuingHolder) []issuingcard.IssuingCard {

	cards := []issuingcard.IssuingCard{
		{
			HolderName:       holder.Name,
			HolderTaxId:      holder.TaxId,
			HolderExternalId: holder.ExternalId,
			ProductId:        "53810299",
			Type:             "physical",
		},
	}
	return cards
}

func IssuingRestock() []issuingrestock.IssuingRestock {

	restocks := []issuingrestock.IssuingRestock{
		{
			Count:   1000,
			StockId: "5152058940325888",
		},
		{
			Count:   2000,
			StockId: "6277958847168512",
		},
	}
	return restocks
}

func IssuingEmbossingRequest(cardId string) []issuingembossingrequest.IssuingEmbossingRequest {

	restocks := []issuingembossingrequest.IssuingEmbossingRequest{
		{
			CardId:                 cardId,
			KitId:                  "5659002855751680",
			DisplayName1:           "teste",
			ShippingCity:           "Sao Paulo",
			ShippingCountryCode:    "BRA",
			ShippingDistrict:       "Bela Vista",
			ShippingService:        "loggi",
			ShippingStateCode:      "SP",
			ShippingStreetLine1:    "teste",
			ShippingStreetLine2:    "teste",
			ShippingTrackingNumber: "5656565656565656",
			ShippingZipCode:        "12345-678",
			EmbosserId:             "5634161670881280",
		},
	}
	return restocks
}

func IssuingHolder() []issuingholder.IssuingHolder {

	holders := []issuingholder.IssuingHolder{
		{
			Name:       "Jannie Lanister",
			TaxId:      Cpf(),
			ExternalId: ExternalId(),
		},
	}
	return holders
}

func IssuingInvoice() issuinginvoice.IssuingInvoice {

	invoice := issuinginvoice.IssuingInvoice{
		Amount: 12345,
		TaxId:  Cpf(),
		Name:   "Jannie Lanister",
		Tags:   []string{"tony", "stark"},
	}
	return invoice
}

func IssuingWithdrawal() issuingwithdrawal.IssuingWithdrawal {

	withdrawal := issuingwithdrawal.IssuingWithdrawal{
		Amount:      123456,
		ExternalId:  ExternalId(),
		Description: "testeIssuingWithdrawal",
	}
	return withdrawal
}

func Ledger() []ledger.Ledger {

	ledgers := []ledger.Ledger{
		{
			ExternalId: ExternalId(),
			Tags:       []string{"savings account", "spending counter"},
			Metadata:   map[string]interface{}{"accountId": "123"},
			Rules: []ledger.Rule{
				{
					Key:   "minimumBalance",
					Value: 0,
				},
			},
		},
	}
	return ledgers
}

func LedgerTransaction(ledgerId string) []ledgertransaction.LedgerTransaction {

	transactions := []ledgertransaction.LedgerTransaction{
		{
			Amount:     rand.Intn(9999-1000) + 1000,
			LedgerId:   ledgerId,
			Source:     fmt.Sprintf("account/%06d", rand.Intn(999999)+1),
			ExternalId: ExternalId(),
			Tags:       []string{"savings account", "spending counter"},
			Metadata:   map[string]interface{}{"accountId": "123"},
			Rules: []ledger.Rule{
				{
					Key:   "minimumBalance",
					Value: 0,
				},
			},
		},
	}
	return transactions
}

func PixChargeback(e2e string) []pixchargeback.PixChargeback {

	chargebacks := []pixchargeback.PixChargeback{
		{
			Amount:      123456,
			ReferenceId: e2e,
			Reason:      "fraud",
		},
	}
	return chargebacks
}

func PixClaim() pixclaim.PixClaim {

	claim := pixclaim.PixClaim{
		AccountCreated: "2022-01-01",
		AccountNumber:  "76543",
		AccountType:    "checking",
		BranchCode:     "1234",
		Name:           "Jamie Lannister",
		TaxId:          "40.516.230/0001-22",
		KeyId:          fmt.Sprintf("+55119898671%v", rand.Intn(99)),
	}
	return claim
}

func PixDispute() []pixdispute.PixDispute {

	disputes := []pixdispute.PixDispute{
		{
			ReferenceId:   "E35547753202201201450oo8sDGca066",
			Method:        "scam",
			OperatorEmail: "ned.stark@company.com",
			OperatorPhone: "+5511999999999",
			Tags:          []string{"tony", "stark"},
		},
	}
	return disputes
}

func PixDisputeMethodOther() []pixdispute.PixDispute {

	disputes := []pixdispute.PixDispute{
		{
			ReferenceId:   "E35547753202201201450oo8sDGca066",
			Method:        "other",
			OperatorEmail: "ned.stark@company.com",
			OperatorPhone: "+5511999999999",
			Description:   "testDisputeGolang",
			Tags:          []string{"tony", "stark"},
		},
	}
	return disputes
}

func PixDirector() pixdirector.PixDirector {

	director := pixdirector.PixDirector{
		Name:       "Edward Stark",
		TaxId:      "422.791.690-96",
		Phone:      "+5511999999999",
		Email:      "ned.stark@company.com",
		Password:   "12345678",
		TeamEmail:  "pix.team@company.com",
		TeamPhones: []string{"+5511989898989"},
	}
	return director
}

func PixInfraction() []pixinfraction.PixInfraction {

	infractions := []pixinfraction.PixInfraction{
		{
			ReferenceId:   "E35547753202201201450oo8sDGca066",
			Type:          "reversal",
			Method:        "scam",
			Description:   "testInfractionGolang",
			Tags:          []string{"tony", "stark"},
			OperatorEmail: "ned.stark@company.com",
			OperatorPhone: "+5511999999999",
		},
	}
	return infractions
}

func PixFraud() []pixfraud.PixFraud {

	frauds := []pixfraud.PixFraud{
		{
			ExternalId: "my_external_id_219",
			Type:       "scam",
			TaxId:      "01234567890",
		},
	}
	return frauds
}

func PixKeyHolmes() []pixkeyholmes.PixKeyHolmes {

	holmes := []pixkeyholmes.PixKeyHolmes{
		{
			KeyId: "valid@sandbox.com",
		},
	}
	return holmes
}

func PixKey() pixkey.PixKey {

	accountCreated := time.Date(2022, 01, 01, 0, 0, 0, 0, time.UTC)

	key := pixkey.PixKey{
		AccountCreated: &accountCreated,
		AccountNumber:  "76543",
		AccountType:    "checking",
		BranchCode:     "1234",
		Name:           "Antony",
		TaxId:          Cpf(),
		Id:             fmt.Sprintf("+5511%v", rand.Intn(999999999-111111111)),
	}
	return key
}

func PixRequest() []pixrequest.PixRequest {

	requests := []pixrequest.PixRequest{
		{
			Amount:                12345,
			ExternalId:            ExternalId(),
			SenderName:            "Edward Stark",
			SenderTaxId:           "20.018.183/0001-80",
			SenderBranchCode:      "1357-9",
			SenderAccountNumber:   "876543",
			SenderAccountType:     "checking",
			ReceiverName:          "Edward Stark",
			ReceiverTaxId:         "01234567890",
			ReceiverBankCode:      "20018183",
			ReceiverAccountNumber: "876543",
			ReceiverBranchCode:    "1357-9",
			ReceiverAccountType:   "payment",
			EndToEndId:            Utils.EndToEndId(os.Getenv("SANDBOX_BANK_CODE")),
			Priority:              "low",
			Reason:                "subscriptionFlaw",
		},
	}
	return requests
}

func PixReversal() []pixreversal.PixReversal {

	reversals := []pixreversal.PixReversal{
		{
			Amount:     12345,
			ExternalId: ExternalId(),
			EndToEndId: "E34052649202204723420u34sDGd19l2",
			Reason:     "bankError",
		},
	}
	return reversals
}

func PixStatement() pixstatement.PixStatement {

	after := time.Date(2022, 01, 01, 0, 0, 0, 0, time.UTC)
	before := time.Date(2022, 01, 01, 0, 0, 0, 0, time.UTC)

	statement := pixstatement.PixStatement{
		After:  &after,
		Before: &before,
		Type:  "interchange",
	}
	return statement
}

func StaticBrcode() []staticbrcode.StaticBrcode {

	brcodes := []staticbrcode.StaticBrcode{
		{
			Name:            "Tony Stark",
			KeyId:           "+5511989898989",
			City:            "Rio de Janeiro",
			CashierBankCode: "20018183",
			Description:     "A Static Brcode",
		},
	}
	return brcodes
}

func IndividualIdentity() []individualidentity.IndividualIdentity {

	identities := []individualidentity.IndividualIdentity{
		{
			Name:  "Walter White",
			TaxId: "012.345.678-90",
			Tags:  []string{"breaking", "bad"},
		},
	}
	return identities
}

func BusinessIdentity() []businessidentity.BusinessIdentity {

	identities := []businessidentity.BusinessIdentity{
		{
			TaxId: "20.018.183/0001-80",
			Tags:  []string{"test", "testing"},
		},
	}
	return identities
}

func BusinessAccountRequest() []businessaccountrequest.BusinessAccountRequest {

	requests := []businessaccountrequest.BusinessAccountRequest{
		{
			Name:    "Stark Bank S.A.",
			TaxId:   "20.018.183/0001-80",
			Revenue: 100000000,
			Address: businessaccountrequest.Address{
				Street:       "Av. Faria Lima",
				Number:       "2000",
				Neighborhood: "Itaim Bibi",
				City:         "Sao Paulo",
				State:        "SP",
				ZipCode:      "04538-132",
				Complement:   "Sala 42",
			},
			Owners: []businessaccountrequest.Owner{
				{
					TaxId: "012.345.678-90",
					Name:  "Jamie Lannister",
					Role:  "partner",
				},
				{
					TaxId: "812.531.960-36",
					Name:  "Cersei Lannister",
					Role:  "representative",
				},
			},
			Tags: []string{"employees", "monthly"},
		},
	}
	return requests
}

func BusinessAttachment(businessIdentityId, name string, bytes []byte) []businessattachment.BusinessAttachment {

	attachments := []businessattachment.BusinessAttachment{
		{
			Name:               name,
			ContentType:        "image/png",
			Content:            base64.StdEncoding.EncodeToString(bytes),
			BusinessIdentityId: businessIdentityId,
			Tags:               []string{"test", "testing"},
		},
	}

	return attachments
}

func Webhook() webhook.Webhook {

	webhookObj := webhook.Webhook{
		Url:           fmt.Sprintf("https://webhook.site/%v", rand.Intn(20-10)),
		Subscriptions: []string{"boleto"},
	}
	return webhookObj
}


func PixPullSubscription() []pixpullsubscription.PixPullSubscription {

	installmentStart := time.Now().UTC().AddDate(0, 0, 7)
	pullRetryLimit := 3

	subscriptions := []pixpullsubscription.PixPullSubscription{
		{
            Amount: 52064,
            AmountMinLimit: 0,
            BacenId: Utils.PixSubscriptionBacenId("32160637", "RR"),
            Description: "A Lannister always pays his debts",
            InstallmentEnd: nil,
            InstallmentStart: &installmentStart,
            Interval: "month",
            PullRetryLimit: &pullRetryLimit,
            ReceiverBankCode: "32160637",
            ReceiverName: "Stark Bank",
            ReceiverTaxId: "39.908.427/0001-28",
            ReferenceCode: "36135971",
            SenderFinalName: "STARK SCD S.A.",
            SenderFinalTaxId: "39908427000128",
            Type: "push",
            SenderTaxId: "99.999.919/9999-79",
            SenderAccountNumber: "55213",
            SenderBranchCode: "356",
            ExternalId: ExternalId(),
        },
	}
	return subscriptions
}

func PixPullRequest(subscriptionId string) []pixpullrequest.PixPullRequest {

	due := time.Now().AddDate(0, 0, 4)

	requests := []pixpullrequest.PixPullRequest{
		{
			Amount: 79562,
			AttemptType: "default",
			Description: "Monthly fare",
			Due: &due,
			EndToEndId: Utils.EndToEndId("32160637"),
			ReceiverAccountNumber: "00000000",
			ReceiverAccountType: "payment",
			ReconciliationId: ExternalId(),
			SubscriptionId: subscriptionId,
		},
	}
	return requests
}

func PixInternalTransactionReport() []pixinternaltransactionreport.PixInternalTransactionReport {

	created := time.Now().AddDate(0, 0, -1)

	reports := []pixinternaltransactionreport.PixInternalTransactionReport{
		{
			Amount:                12345,
			Created:               &created,
			EndToEndId:            Utils.EndToEndId("00000665"),
			Method:                "manual",
			ReferenceType:         "request",
			SenderAccountNumber:   "876543-2",
			SenderBranchCode:      "1357-9",
			SenderAccountType:     "checking",
			SenderBankCode:        "00000665",
			SenderTaxId:           "20.018.183/0001-80",
			ReceiverAccountNumber: "876543-2",
			ReceiverBranchCode:    "1357-9",
			ReceiverAccountType:   "payment",
			ReceiverBankCode:      "18236120",
			ReceiverTaxId:         "01234567890",
			ReceiverKeyId:         "+5511989898989",
		},
		{
			Amount:                6789,
			Created:               &created,
			EndToEndId:            Utils.EndToEndId("00000665"),
			Method:                "dict",
			ReferenceType:         "reversal",
			SenderAccountNumber:   "876543-2",
			SenderBranchCode:      "1357-9",
			SenderAccountType:     "savings",
			SenderBankCode:        "00000665",
			SenderTaxId:           "20.018.183/0001-80",
			ReceiverAccountNumber: "876543-2",
			ReceiverBranchCode:    "1357-9",
			ReceiverAccountType:   "checking",
			ReceiverBankCode:      "60701190",
			ReceiverTaxId:         "01234567890",
			ReturnId:              Utils.ReturnId("00000665"),
		},
	}
	return reports
}

func IssuingStockRule() []issuingstockrule.IssuingStockRule {

	starkinfra.User = utils.ExampleProject

	limit := 1
	var params = map[string]interface{}{}
	params["limit"] = limit

	var rules []issuingstockrule.IssuingStockRule

	stocks, errorChannel := issuingstock.Query(params, nil)

	loop:
	for {
		select {
		case err := <-errorChannel:
			if err.Errors != nil {
				for _, e := range err.Errors {
					fmt.Println(e.Code, e.Message)
				}
			}
		case stock, ok := <-stocks:
			if !ok {
				break loop
			}
			rule := issuingstockrule.IssuingStockRule{
				MinimumBalance: 10000,
				StockId:        stock.Id,
				Tags:           []string{"card", "corporate"},
				Emails:         []string{"john.doe@enterprise.com"},
				Phones:         []string{"+5511912345678"},
			}
			rules = append(rules, rule)
		}
	}

	return rules
}

func IndividualAccountRequest() []individualaccountrequest.IndividualAccountRequest {

	requests := []individualaccountrequest.IndividualAccountRequest{
		{
			Name:   "Tony Stark",
			TaxId:  "012.345.678-90",
			Income: 1000000,
			Address: individualaccountrequest.Address{
				Street:       "Rua do Estilo Barroco",
				Number:       "648",
				Neighborhood: "Santo Amaro",
				City:         "Sao Paulo",
				State:        "SP",
				ZipCode:      "05724005",
			},
			Tags: []string{"employees", "monthly"},
		},
	}
	return requests
}

func IndividualAccountAttachment() []individualaccountattachment.IndividualAccountAttachment {

	starkinfra.User = utils.ExampleProject

	created, err := individualaccountrequest.Create(IndividualAccountRequest(), nil)
	if err.Errors != nil {
		for _, e := range err.Errors {
			fmt.Println(e.Code, e.Message)
		}
	}
	accountRequestId := created[0].Id

	imageBytes, readErr := os.ReadFile("../utils/identity/identity-front-face.png")
	if readErr != nil {
		fmt.Println("IndividualAccountAttachment fixture: could not read identity-front-face.png:", readErr)
	}

	attachments := []individualaccountattachment.IndividualAccountAttachment{
		{
			Type:             "identity-front",
			ContentType:      "image/png",
			Content:          base64.StdEncoding.EncodeToString(imageBytes),
			AccountRequestId: accountRequestId,
			Tags:             []string{"employees", "monthly"},
		},
	}
	return attachments
}

func StrTedRequest(bankCode string) []strtedrequest.StrTedRequest {
	return []strtedrequest.StrTedRequest{
		{
			Amount:                100,
			ExternalId:            fmt.Sprintf("str-ted-request-test-%d", time.Now().UnixNano()),
			SenderAccountNumber:   "76543-8",
			SenderBranchCode:      "1234",
			SenderAccountType:     "checking",
			SenderName:            "Jamie Lannister",
			SenderTaxId:           "012.345.678-90",
			ReceiverBankCode:      bankCode,
			ReceiverAccountNumber: "12345-6",
			ReceiverBranchCode:    "0001",
			ReceiverAccountType:   "checking",
			ReceiverName:          "Arya Stark",
			ReceiverTaxId:         "123.456.789-09",
			Description:           "Invoice 1234",
			Tags:                  []string{"invoice-1234"},
		},
	}
}

// StrTedReversal derives the ExternalId from the TED's id, so a second run cannot reverse the same TED twice.
func StrTedReversal(ted strtedrequest.StrTedRequest) []strtedreversal.StrTedReversal {
	return []strtedreversal.StrTedReversal{
		{
			Amount:      100,
			ExternalId:  fmt.Sprintf("str-ted-reversal-test-%s", ted.Id),
			EndToEndId:  ted.EndToEndId,
			Reason:      "invalidAccount",
			Description: "Wrong account",
			Tags:        []string{"reversals"},
		},
	}
}

func StrInternalRequest() []strinternalrequest.StrInternalRequest {
	return []strinternalrequest.StrInternalRequest{
		{
			Amount:              100,
			ExternalId:          fmt.Sprintf("str-internal-request-test-%d", time.Now().UnixNano()),
			SenderAccountType:   "settlement",
			ReceiverAccountType: "instant",
			Description:         "Fund instant account",
			Tags:                []string{"treasury"},
		},
	}
}

func StrExternalRequest(bankCode string) []strexternalrequest.StrExternalRequest {
	return []strexternalrequest.StrExternalRequest{
		{
			Amount:        100,
			ExternalId:    fmt.Sprintf("str-external-request-test-%d", time.Now().UnixNano()),
			BankCode:      bankCode,
			AccountNumber: "12345-6",
			BranchCode:    "0001",
			AccountType:   "checking",
			Name:          "Stark Bank S.A.",
			TaxId:         "20.018.183/0001-80",
			Description:   "Treasury withdrawal",
			Tags:          []string{"treasury"},
		},
	}
}

func StrInstitutionRequest(bankCode string) []strinstitutionrequest.StrInstitutionRequest {
	return []strinstitutionrequest.StrInstitutionRequest{
		{
			Amount:           100,
			ExternalId:       fmt.Sprintf("str-institution-request-test-%d", time.Now().UnixNano()),
			BankCode:         bankCode,
			Reason:           "settlementCorrection",
			ReconciliationId: "adj-0001",
			Description:      "Settlement adjustment",
			Tags:             []string{"settlement"},
		},
	}
}

// StrInstitutionReversal derives the ExternalId from the institution request's id, so a second run cannot reverse
// the same request twice.
func StrInstitutionReversal(request strinstitutionrequest.StrInstitutionRequest) []strinstitutionreversal.StrInstitutionReversal {
	return []strinstitutionreversal.StrInstitutionReversal{
		{
			Amount:      100,
			ExternalId:  fmt.Sprintf("str-institution-reversal-test-%s", request.Id),
			EndToEndId:  request.EndToEndId,
			Reason:      "invalidAccount",
			Description: "Wrong account",
			Tags:        []string{"reversals"},
		},
	}
}

func StrJudicialRequest(bankCode string) []strjudicialrequest.StrJudicialRequest {
	return []strjudicialrequest.StrJudicialRequest{
		{
			Amount:              100,
			ExternalId:          fmt.Sprintf("str-judicial-request-test-%d", time.Now().UnixNano()),
			ReconciliationId:    "0001234567890",
			SenderName:          "Jamie Lannister",
			SenderTaxId:         "012.345.678-90",
			ReceiverBankCode:    bankCode,
			SenderAccountNumber: "76543-8",
			SenderBranchCode:    "1234",
			SenderAccountType:   "checking",
			Description:         "Court order 0001234",
			Tags:                []string{"court-order"},
		},
	}
}

// StrBacenPayment derives the ExternalId from the Bacen payment request's id, so a second run cannot pay the same
// request twice.
func StrBacenPayment(request strbacenpaymentrequest.StrBacenPaymentRequest) []strbacenpayment.StrBacenPayment {
	return []strbacenpayment.StrBacenPayment{
		{
			Amount:             request.Amount,
			OriginalEndToEndId: request.EndToEndId,
			ExternalId:         fmt.Sprintf("str-bacen-payment-test-%s", request.Id),
			Description:        "Bacen payment test",
			Tags:               []string{"bacen-payments"},
		},
	}
}

func StrStatement() strstatement.StrStatement {
	today := time.Now().UTC().Truncate(24 * time.Hour)
	after := today.AddDate(0, 0, -1)
	before := after.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
	return strstatement.StrStatement{
		Type:   "settlement",
		After:  &after,
		Before: &before,
	}
}

// BacenUserPermissionHolmes tags the query with a value unique to the call, which finds the result if the answer
// is lost.
func BacenUserPermissionHolmes(taxId string) []bacenuserpermissionholmes.BacenUserPermissionHolmes {
	return []bacenuserpermissionholmes.BacenUserPermissionHolmes{
		{
			TaxId: taxId,
			Tags:  []string{fmt.Sprintf("permission-holmes-test-%d", time.Now().UnixNano())},
		},
	}
}
