# Stark Infra Golang SDK

Welcome to the Stark Infra Golang SDK! This tool is made for Golang
developers who want to easily integrate with our API.
This SDK version is compatible with the Stark Infra API v2.

# Introduction

## Index

- [Introduction](#introduction)
    - [Supported Golang versions](#supported-golang-versions)
    - [API documentation](#stark-infra-api-documentation)
    - [Versioning](#versioning)
- [Setup](#setup)
    - [Install our SDK](#1-install-our-sdk)
    - [Create your Private and Public Keys](#2-create-your-private-and-public-keys)
    - [Register your user credentials](#3-register-your-user-credentials)
    - [Setting up the user](#4-setting-up-the-user)
    - [Setting up the error language](#5-setting-up-the-error-language)
- [Resource listing and manual pagination](#resource-listing-and-manual-pagination)
- [Testing in Sandbox](#testing-in-sandbox) 
- [Usage](#usage)
    - [Issuing](#issuing)
        - [Products](#query-issuingproducts): View available sub-issuer card products (a.k.a. card number ranges or BINs)
        - [Holders](#create-issuingholders): Manage card holders
        - [Cards](#create-issuingcards): Create virtual and/or physical cards
        - [Design](#query-issuingdesigns): View your current card or package designs
        - [TokenDesign](#query-issuingtokendesigns): View your current card tokenization designs
        - [TokenRequest](#create-an-issuingtokenrequest): Generate the payload to proceed with card tokenization
        - [Token](#query-issuingtokens): Manage the digital tokens created for your cards
        - [TokenActivation](#process-token-activations): Get notified on how to inform the activation code to the holder
        - [EmbossingKit](#query-issuingembossingkits): View your current embossing kits
        - [Stock](#query-issuingstocks): View your current stock of a certain IssuingDesign linked to an Embosser on the workspace
        - [Restock](#create-issuingrestocks): Create restock orders of a specific IssuingStock object
        - [StockRule](#create-issuingstockrules): Create notification rules attached to an IssuingStock
        - [EmbossingRequest](#create-issuingembossingrequests): Create embossing requests
        - [Purchases](#process-purchase-authorizations): Authorize and view your past purchases
        - [Invoices](#create-issuinginvoices): Add money to your issuing balance
        - [BillingInvoices](#query-issuingbillinginvoices): View the invoices charged for your issuing usage
        - [BillingTransactions](#query-issuingbillingtransactions): View the transactions that compose the invoices charged for your issuing usage
        - [Withdrawals](#create-issuingwithdrawals): Send money back to your Workspace from your issuing balance
        - [Balance](#get-your-issuingbalance): View your issuing balance
        - [Transactions](#query-issuingtransactions): View the transactions that have affected your issuing balance
        - [Enums](#issuing-enums): Query enums related to the issuing purchases, such as merchant categories, countries and card purchase methods
    - [Pix](#pix)
        - [PixRequests](#create-pixrequests): Create Pix transactions
        - [PixReversals](#create-pixreversals): Reverse Pix transactions
        - [PixBalance](#get-your-pixbalance): View your account balance
        - [PixStatement](#create-a-pixstatement): Request your account statement
        - [PixKey](#create-a-pixkey): Create a Pix Key
        - [PixClaim](#create-a-pixclaim): Claim a Pix Key
        - [PixDirector](#create-a-pixdirector): Create a Pix Director
        - [PixDispute](#create-pixdisputes): Create Pix Dispute reports
        - [PixInfraction](#create-pixinfractions): Create Pix Infraction reports
        - [PixFraud](#create-a-pixfraud): Create a Pix Fraud 
        - [PixKeyHolmes](#create-a-pixkeyholmes): Investigate the registration status of a Pix Key
        - [PixInternalTransactionReport](#create-a-pixinternaltransactionreport): Report internal (non-SPI) transactions to the Central Bank
        - [PixPullSubscription](#create-pixpullsubscriptions): Set up recurring Pix debit authorizations
        - [PixPullRequest](#create-pixpullrequests): Trigger automatic Pix debits against a subscription
        - [PixUser](#get-a-pixuser): Get fraud statistics of a user
        - [PixChargeback](#create-pixchargebacks): Create Pix Chargeback requests
        - [PixDomain](#query-pixdomains): View registered SPI participants certificates
        - [StaticBrcode](#create-staticbrcodes): Create static Pix BR codes
        - [DynamicBrcode](#create-dynamicbrcodes): Create dynamic Pix BR codes
        - [BrcodePreview](#create-brcodepreviews): Read data from BR Codes before paying them
    - [STR](#str)
        - [StrTedRequest](#create-strtedrequests): Send and receive TEDs
        - [StrTedReversal](#create-strtedreversals): Reverse the TEDs you received
        - [StrInternalRequest](#create-strinternalrequests): Move funds between your treasury accounts
        - [StrExternalRequest](#create-strexternalrequests): Move funds to a client account at another institution
        - [StrInstitutionRequest](#create-strinstitutionrequests): Transfer funds to another participant
        - [StrInstitutionReversal](#create-strinstitutionreversals): Reverse the institution requests you received
        - [StrJudicialRequest](#create-strjudicialrequests): Settle judicial deposits
        - [StrBacenPayment](#create-strbacenpayments): Pay the charges issued by the BCB
        - [StrBacenPaymentRequest](#query-strbacenpaymentrequests): Read the charges issued by the BCB
        - [StrBalance](#query-strbalances): Read the balances of your STR accounts
        - [StrNotification](#query-strnotifications): Read the operational events STR publishes to you
        - [StrStatement](#create-a-strstatement): Request the statement of your treasury accounts
        - [StrInternalRequestScheduler](#create-a-strinternalrequestscheduler): Schedule the automatic movement between your treasury accounts
        - [BacenUserPermissionHolmes](#create-bacenuserpermissionholmes): Query the permissions a tax id holds at the BCB
        - [StrInstitution](#query-strinstitutions): Read the institutions registered as STR participants
    - [Ledger](#ledger)
        - [Ledger](#create-ledgers): Track the balance of a given amount
        - [LedgerTransaction](#create-ledgertransactions): Move amounts in and out of a Ledger
    - [Lending](#lending)
        - [CreditNote](#create-creditnotes): Create credit notes
        - [CreditPreview](#create-creditpreviews): Create credit previews
        - [CreditHolmes](#create-creditholmes): Create credit holmes debt verification
    - [Identity](#identity)
        - [IndividualIdentity](#create-individualidentities): Create individual identities
        - [IndividualAccountRequest](#create-individualaccountrequests): Request an individual account approval
        - [IndividualAccountAttachment](#create-individualaccountattachments): Attach supporting documents to an account request
        - [BusinessIdentity](#create-businessidentities): Create business identities
        - [BusinessAttachment](#create-businessattachments): Create business attachments
        - [BusinessAccountRequest](#create-businessaccountrequests): Open a Stark Infra account for a company
    - [Webhook](#webhook):
        - [Webhook](#create-a-webhook-subscription): Configure your webhook endpoints and subscriptions
        - [WebhookEvents](#process-webhook-events): Manage Webhook events
        - [STR webhook events](#process-str-webhook-events): Process the events of the STR subscriptions
        - [WebhookEventAttempts](#query-failed-webhook-event-delivery-attempts-information): Query failed webhook event deliveries
        - [PublicKeys](#query-stark-infra-public-keys): Public keys used by Stark Infra to sign its messages
    - [Request](#request): Send a custom request to Stark Infra. This can be used to access features that haven't been mapped yet.
- [Handling errors](#handling-errors)
- [Help and Feedback](#help-and-feedback)

## Supported Golang Versions

This library supports the following Golang versions:

* Golang 1.17 or later

## Stark Infra API documentation

Feel free to take a look at our [API docs](https://www.starkinfra.com/docs/api).

## Versioning

This project adheres to the following versioning pattern:

Given a version number MAJOR.MINOR.PATCH, increment:

- MAJOR version when the **API** version is incremented. This may include backwards incompatible changes;
- MINOR version when **breaking changes** are introduced OR **new functionalities** are added in a backwards compatible
  manner;
- PATCH version when backwards compatible bug **fixes** are implemented.

# Setup

## 1. Install our SDK

1.1 In go.mod file, add the path in the required packages

```golang
github.com/starkinfra/sdk-go v1.6.0

```

1.2 You can also explicitly go get the package into a project:

```sh
go get -u github.com/starkinfra/sdk-go
```

## 2. Create your Private and Public Keys

We use ECDSA. That means you need to generate a secp256k1 private
key to sign your requests to our API, and register your public key
with us, so we can validate those requests.

You can use one of following methods:

2.1. Check out the options in our [tutorial](https://starkinfra.com/faq/how-to-create-ecdsa-keys).

2.2. Use our SDK:

```golang
package main

import (
    "github.com/starkinfra/core-go/starkcore/key"
)

func main() {

    privateKey, publicKey := key.Create("")

    // or, to also save .pem files in a specific path
    privateKey, publicKey := key.Create("files/keys/")
}

```

**NOTE**: When you are creating new credentials, it is recommended that you create the
keys inside the infrastructure that will use it, in order to avoid risky internet
transmissions of your **private-key**. Then you can export the **public-key** alone to the
computer where it will be used in the new Project creation.

## 3. Register your user credentials

You can interact directly with our API using two types of users: Projects and Organizations.

- **Projects** are workspace-specific users, that is, they are bound to the workspaces they are created in.
  One workspace can have multiple Projects.
- **Organizations** are general users that control your entire organization.
  They can control all your Workspaces and even create new ones. The Organization is bound to your company's tax ID
  only.
  Since this user is unique in your entire organization, only one credential can be linked to it.

3.1. To create a Project in Sandbox:

3.1.1. Log into [StarkInfra Sandbox](https://web.sandbox.starkinfra.com)

3.1.2. Go to Menu > Integrations

3.1.3. Click on the "New Project" button

3.1.4. Create a Project: Give it a name and upload the public key you created in section 2

3.1.5. After creating the Project, get its Project ID

3.1.6. Use the Project ID and private key to create the struct below:

```golang
package main

import (
    "github.com/starkinfra/core-go/starkcore/user/project"
    "github.com/starkinfra/core-go/starkcore/utils/checks"
)

// Get your private key from an environment variable or an encrypted database.
// This is only an example of a private key content. You should use your own key.

var privateKeyContent = "-----BEGIN EC PRIVATE KEY-----\nMHQCAQEEILChZrjrrtFnyCLhcxm/hp+9ljWSmG7Wv9HRugf+FnhkoAcGBSuBBAAK\noUQDQgAEpIAM/tMqXEfLeR93rRHiFcpDB9I18MrnCJyTVk0MdD1J9wgEbRfvAZEL\nYcEGhTFYp2X3B7K7c4gDDCr0Pu1L3A==\n-----END EC PRIVATE KEY-----\n"

var project = project.Project{
    Id:          "5656565656565656",
    PrivateKey:  checks.CheckPrivateKey(privateKeyContent),
    Environment: checks.CheckEnvironment("sandbox"),
}

```

3.2. To create Organization credentials in Sandbox:

3.2.1. Log into [StarkInfra Sandbox](https://web.sandbox.starkinfra.com)

3.2.2. Go to Menu > Integrations

3.2.3. Click on the "Organization public key" button

3.2.4. Upload the public key you created in section 2 (only a legal representative of the organization can upload the
public key)

3.2.5. Click on your profile picture and then on the "Organization" menu to get the Organization ID

3.2.6. Use the Organization ID and private key to create the struct below:

```golang
package main

import (
    "github.com/starkinfra/core-go/starkcore/user/organization"
    "github.com/starkinfra/core-go/starkcore/utils/checks"
)

// Get your private key from an environment variable or an encrypted database.
// This is only an example of a private key content. You should use your own key.

var privateKeyContent = "-----BEGIN EC PRIVATE KEY-----\nMHQCAQEEILChZrjrrtFnyCLhcxm/hp+9ljWSmG7Wv9HRugf+FnhkoAcGBSuBBAAK\noUQDQgAEpIAM/tMqXEfLeR93rRHiFcpDB9I18MrnCJyTVk0MdD1J9wgEbRfvAZEL\nYcEGhTFYp2X3B7K7c4gDDCr0Pu1L3A==\n-----END EC PRIVATE KEY-----\n"

var organization = organization.Organization{
    Id:          "5656565656565656",
    PrivateKey:  checks.CheckPrivateKey(privateKeyContent),
    Environment: checks.CheckEnvironment("sandbox"),
    Workspace:   "", //You only need to set the workspace_id when you are operating a specific WorkspaceId
}

```

NOTE 1: Never hard-code your private key. Get it from an environment variable or an encrypted database.

NOTE 2: We support `'sandbox'` and `'production'` as environments.

NOTE 3: The credentials you registered in `sandbox` do not exist in `production` and vice versa.

## 4. Setting up the user

There are three kinds of users that can access our API: **Organization**, **Project** and **Member**.

- `Project` and `Organization` are designed for integrations and are the ones meant for our SDKs.
- `Member` is the one you use when you log into our webpage with your e-mail.

There are two ways to inform the user to the SDK:

4.1 Passing the user as argument in all functions:

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    "github.com/starkinfra/sdk-go/starkinfra/pixbalance"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    balance := pixbalance.Get(nil) // or organization
    fmt.Println(balance)
}

```

4.2 Set it as a default user in the SDK:

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    "github.com/starkinfra/sdk-go/starkinfra/pixbalance"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    balance := pixbalance.Get(nil) // or organization
    fmt.Println(balance)
}

```

## 5. Setting up the error language

The error language can also be set in the same way as the default user:

```golang
package main

import (
    "github.com/starkinfra/sdk-go/starkinfra"
)

func main() {
    starkinfra.Language = "en-US"
}
```

Language options are "en-US" for english and "pt-BR" for brazilian portuguese. English is default.

# Resource listing and manual pagination

Almost all SDK resources provide a `query` and a `page` function.

- The `query` function provides a straight forward way, through a `channel`, to efficiently iterate through all results
  that match the filters you inform, seamlessly retrieving the next batch of elements from the API only when you reach
  the end of the current batch.
  If you are not worried about data volume or processing time, this is the way to go.

- In this function, in particular, we return a second `channel` for error handling. This error channel will receive any
  errors that occur during the query process, including API errors, network issues, or data parsing problems. You should
  monitor this channel alongside the main data channel to handle errors appropriately.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixRequest "github.com/starkinfra/sdk-go/starkinfra/pixrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 200

    requests, errorChannel := PixRequest.Query(params, nil)
    loop:
	for {
		select {
		case err := <-errorChannel:
			if err.Errors != nil {
				for _, e := range err.Errors {
					fmt.Printf("code: %s, message: %s", e.Code, e.Message)
				}
			}
		case request, ok := <-requests:
			if !ok {
				break loop
			}
			fmt.Println(request)
		}
	}
}
```

- The `page` function gives you full control over the API pagination. With each function call, you receive up to
  100 results and the cursor to retrieve the next batch of elements. This allows you to stop your queries and
  pick up from where you left off whenever it is convenient. When there are no more elements to be retrieved, the
  returned cursor will be `nil`.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixRequest "github.com/starkinfra/sdk-go/starkinfra/pixrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 50

    for true {
        requests, cursor, err := PixRequest.Page(params, nil)
        if err.Errors != nil {
            for _, e := range err.Errors {
                fmt.Printf("code: %s, message: %s", e.Code, e.Message)
            }
        }
        for _, request := range requests {
            fmt.Println(request)
        }
        if cursor == "" {
            break
        }
    }
}
```

To simplify the following SDK examples, we will only use the `query` function, but feel free to use `page` instead.

# Testing in Sandbox

Your initial balance is zero. For many operations in Stark Infra, you'll need funds
in your account, which can be added to your balance by creating a starkbank.Invoice. 

In the Sandbox environment, most of the created starkbank.Invoices will be automatically paid,
so there's nothing else you need to do to add funds to your account. Just create
a few starkbank.Invoice and wait around a bit.

In Production, you (or one of your clients) will need to actually pay this Pix Request
for the value to be credited to your account.

# Usage

Here are a few examples on how to use the SDK. If you have any doubts, check out the function or class docstring to get
more info or go straight to our [API docs].

## Issuing

### Query IssuingProducts

To take a look at the sub-issuer card products available to you, just run the following:

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingProduct "github.com/starkinfra/sdk-go/starkinfra/issuingproduct"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 10

    products, errorChannel := IssuingProduct.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case product, ok := <-products:
            if !ok {
                break loop
            }
            fmt.Println(product)
        }
    }
}

```

This will tell which card products and card number prefixes you have at your disposal.

### Create IssuingHolders

You can create card holders to which your cards will be bound.
They support spending rules that will apply to all underlying cards.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    CardMethod "github.com/starkinfra/sdk-go/starkinfra/cardmethod"
    IssuingHolder "github.com/starkinfra/sdk-go/starkinfra/issuingholder"
    IssuingRule "github.com/starkinfra/sdk-go/starkinfra/issuingrule"
    MerchantCategory "github.com/starkinfra/sdk-go/starkinfra/merchantcategory"
    MerchantCountry "github.com/starkinfra/sdk-go/starkinfra/merchantcountry"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    holders, err := IssuingHolder.Create(
        []IssuingHolder.IssuingHolder{
            {
                Name:       "General USD",
                ExternalId: "1234",
                TaxId:      "012.345.678-90",
                Tags: []string{
                    "Traveler Employee",
                },
                Rules: []IssuingRule.IssuingRule{
                    {
                        Name:         "General USD",
                        Interval:     "day",
                        Amount:       100000,
                        CurrencyCode: "USD",
                        Categories: []MerchantCategory.MerchantCategory{
                            {
                                Type: "services",
                            },
                            {
                                Code: "fastFoodRestaurants",
                            },
                        },
                        Countries: []MerchantCountry.MerchantCountry{
                            {
                                Code: "USA",
                            },
                        },
                        Methods: []CardMethod.CardMethod{
                            {
                                Code: "token",
                            },
                        },
                    },
                },
            },
        }, nil, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, holder := range holders {
        fmt.Println(holder)
    }
}

```

**Note**: Instead of using IssuingHolder objects, you can also pass each element in dictionary format

### Query IssuingHolders

You can query multiple holders according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingHolder "github.com/starkinfra/sdk-go/starkinfra/issuingholder"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 10

    holders, errorChannel := IssuingHolder.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case holder, ok := <-holders:
            if !ok {
                break loop
            }
            fmt.Println(holder)
        }
    }
}

```

### Cancel an IssuingHolder

To cancel a single Issuing Holder by its id, run:

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingHolder "github.com/starkinfra/sdk-go/starkinfra/issuingholder"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    holder, err := IssuingHolder.Cancel("5705125167366144", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(holder.Id)
}

```

### Get an IssuingHolder

To get a single Issuing Holder by its id, run:

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingHolder "github.com/starkinfra/sdk-go/starkinfra/issuingholder"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    holder, err := IssuingHolder.Get("5705125167366144", nil, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(holder.Id)
}

```

### Query IssuingHolder logs

You can query holder logs to better understand holder life cycles.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/issuingholder/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 10

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get an IssuingHolder log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/issuingholder/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5155165527080960", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

### Create IssuingCards

You can issue cards with specific spending rules.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    CardMethod "github.com/starkinfra/sdk-go/starkinfra/cardmethod"
    IssuingCard "github.com/starkinfra/sdk-go/starkinfra/issuingcard"
    IssuingRule "github.com/starkinfra/sdk-go/starkinfra/issuingrule"
    MerchantCategory "github.com/starkinfra/sdk-go/starkinfra/merchantcategory"
    MerchantCountry "github.com/starkinfra/sdk-go/starkinfra/merchantcountry"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    cards, err := IssuingCard.Create(
        []IssuingCard.IssuingCard{
            {
                HolderName:       "Developers",
                HolderTaxId:      "012.345.678-90",
                HolderExternalId: "1234",
                Rules: []IssuingRule.IssuingRule{
                    {
                        Name:         "General",
                        Interval:     "week",
                        Amount:       50000,
                        CurrencyCode: "USD",
                        Categories: []MerchantCategory.MerchantCategory{
                            {
                                Type: "services",
                                Code: "fastFoodRestaurants",
                            },
                        },
                        Countries: []MerchantCountry.MerchantCountry{
                            {
                                Code: "BRA",
                            },
                        },
                        Methods: []CardMethod.CardMethod{
                            {
                                Code: "token",
                            },
                        },
                    },
                },
            },
        }, nil, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, card := range cards {
        fmt.Println(card.Id)
    }
}

```

### Create IssuingCards without a holder

A physical card can be created without a holder and have one assigned later, while it is still "pending".
Omit HolderName, HolderTaxId and HolderExternalId (send all three or none of them). The API rejects
virtual cards without a holder. The holder fields come back as empty strings.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingCard "github.com/starkinfra/sdk-go/starkinfra/issuingcard"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    cards, err := IssuingCard.Create(
        []IssuingCard.IssuingCard{
            {
                ProductId: "52091969",
                Type:      "physical",
                Tags:      []string{"department: tech"},
            },
        }, nil, nil,
    )
    if err.Errors != nil {
        for _, e := range err.Errors {
            panic(fmt.Sprintf("code: %s, message: %s", e.Code, e.Message))
        }
    }

    for _, card := range cards {
        fmt.Printf("%+v", card)
    }
}
```

To assign a holder to a card created without one, send holderName, holderTaxId and holderExternalId
(all three or none) while the card is still "pending". The holder can be assigned and the card
activated in the same call by also sending status "active" and the pin.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingCard "github.com/starkinfra/sdk-go/starkinfra/issuingcard"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var patchData = map[string]interface{}{}
    patchData["holderName"] = "Developers"
    patchData["holderTaxId"] = "012.345.678-90"
    patchData["holderExternalId"] = "1234"
    patchData["status"] = "active"
    patchData["pin"] = "1234"

    card, err := IssuingCard.Update("5155165527080960", patchData, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            panic(fmt.Sprintf("code: %s, message: %s", e.Code, e.Message))
        }
    }

    fmt.Printf("%+v", card)
}
```

### Update several IssuingCards at once

Holders can be assigned to several pending cards in a single request. The API applies the whole list or none
of it. Each item is a map with the card "id" and the fields the API accepts in this route: status, rules, tags and the
three holder fields (pin and displayName are accepted only when updating a single card).

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingCard "github.com/starkinfra/sdk-go/starkinfra/issuingcard"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    cards, err := IssuingCard.UpdateMulti(
        []map[string]interface{}{
            {
                "id":               "5155165527080960",
                "holderName":       "Developers",
                "holderTaxId":      "012.345.678-90",
                "holderExternalId": "1234",
            },
            {
                "id":               "5656565656565656",
                "holderName":       "Developers",
                "holderTaxId":      "012.345.678-90",
                "holderExternalId": "1234",
            },
        }, nil,
    )
    if err.Errors != nil {
        for _, e := range err.Errors {
            panic(fmt.Sprintf("code: %s, message: %s", e.Code, e.Message))
        }
    }

    for _, card := range cards {
        fmt.Printf("%+v", card)
    }
}
```

### Query IssuingCards

You can get a list of created cards given some filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingCard "github.com/starkinfra/sdk-go/starkinfra/issuingcard"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 10

    cards, errorChannel := IssuingCard.Query(params, nil)
	loop:
	for {
		select {
		case err := <-errorChannel:
			if err.Errors != nil {
				for _, e := range err.Errors {
					fmt.Printf("code: %s, message: %s", e.Code, e.Message)
				}
			}
		case card, ok := <-cards:
			if !ok {
				break loop
			}
			fmt.Println(card)
		}
	}
}

```

### Get an IssuingCard

After its creation, information on a card may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingCard "github.com/starkinfra/sdk-go/starkinfra/issuingcard"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    card, err := IssuingCard.Get("5155165527080960", nil, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(card.Id)
}

```

### Update an IssuingCard

You can update a specific card by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingCard "github.com/starkinfra/sdk-go/starkinfra/issuingcard"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var patchData = map[string]interface{}{}
    patchData["displayName"] = "ANTHONY EDWARD"

    card, err := IssuingCard.Update("5761721251659776", patchData, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(card.Id)
}

```

### Cancel an IssuingCard

You can also cancel a card by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingCard "github.com/starkinfra/sdk-go/starkinfra/issuingcard"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    card, err := IssuingCard.Cancel("5632230982418432", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(card.Id)
}

```

### Query IssuingCard logs

Logs are pretty important to understand the life cycle of a card.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/issuingcard/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 150

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get an IssuingCard log

You can get a single log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/issuingcard/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5155165527080960", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

### Query IssuingDesigns

You can get a list of available designs given some filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingDesign "github.com/starkinfra/sdk-go/starkinfra/issuingdesign"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    designs, errorChannel := IssuingDesign.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case design, ok := <-designs:
            if !ok {
                break loop
            }
            fmt.Println(design)
        }
    }
}

```

### Get an IssuingDesign

Information on a design may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingDesign "github.com/starkinfra/sdk-go/starkinfra/issuingdesign"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    design, err := IssuingDesign.Get("5747368922185728", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(design.Id)
}

```

### Query IssuingTokenDesigns

You can get a list of available token designs given some filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingTokenDesign "github.com/starkinfra/sdk-go/starkinfra/issuingtokendesign"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    designs, errorChannel := IssuingTokenDesign.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case design, ok := <-designs:
            if !ok {
                break loop
            }
            fmt.Println(design)
        }
    }
}

```

### Get an IssuingTokenDesign

Information on a token design may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingTokenDesign "github.com/starkinfra/sdk-go/starkinfra/issuingtokendesign"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    design, err := IssuingTokenDesign.Get("5747368922185728", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(design.Id)
}

```

### Get an IssuingTokenDesign PDF

You can retrieve the token design as a PDF file by its id.

```golang
package main

import (
    "fmt"
    "os"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingTokenDesign "github.com/starkinfra/sdk-go/starkinfra/issuingtokendesign"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    pdf, err := IssuingTokenDesign.Pdf("5747368922185728", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    errFile := os.WriteFile("issuingTokenDesign.pdf", pdf, 0666)
    if errFile != nil {
        fmt.Print(errFile)
    }
}

```

### Create an IssuingTokenRequest

You can create an IssuingTokenRequest to generate the payload needed to proceed with the card tokenization.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingTokenRequest "github.com/starkinfra/sdk-go/starkinfra/issuingtokenrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    request, err := IssuingTokenRequest.Create(
        IssuingTokenRequest.IssuingTokenRequest{
            CardId:     "5734340247945216",
            WalletId:   "google",
            MethodCode: "app",
        }, nil,
    )
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Printf("%v", request.Content)
}

```

### Query IssuingTokens

You can get a list of existing tokens given some filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingToken "github.com/starkinfra/sdk-go/starkinfra/issuingtoken"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 10

    tokens, errorChannel := IssuingToken.Query(params, nil)
    for token := range tokens {
        fmt.Printf("%+v", token)
    }
    for err := range errorChannel {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }
}

```

### Process Token activations

It's easy to process token activation notifications delivered to your endpoint.
Remember to pass the signature header so the SDK can make sure it's Stark Infra that sent you the event.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingTokenActivation "github.com/starkinfra/sdk-go/starkinfra/issuingtokenactivation"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    content := "{\"activationMethod\": {\"type\": \"text\", \"value\": \"** *****-5678\"}, \"tokenId\": \"5585821789122165\", \"tags\": [\"token\", \"user/1234\"], \"cardId\": \"5189831499972623\"}"
    signature := "MEUCIAxn0FmsPWI4r3Y7Nq8xFNQHYZgo0QAGDQ4/7CajKoVuAiEA09kXWrPMhsw4JbgC3pmNccCWr+hidfop/KsSNqza0yE="

    activation, err := IssuingTokenActivation.Parse(content, signature, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Printf("%+v", activation)
}

```

After that, you may generate the activation code and send it to the cardholder.
The cardholder enters the received code in the wallet app. We'll receive and send it to
tokenAuthorizationUrl for your validation. Completing the provisioning process.

### Get an IssuingToken

After its creation, information on a token may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingToken "github.com/starkinfra/sdk-go/starkinfra/issuingtoken"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    token, err := IssuingToken.Get("5656565656565656", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Printf("%+v", token)
}

```

### Update an IssuingToken

You can update a specific token by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingToken "github.com/starkinfra/sdk-go/starkinfra/issuingtoken"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var patchData = map[string]interface{}{}
    patchData["status"] = "blocked"

    token, err := IssuingToken.Update("5656565656565656", patchData, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Printf("%+v", token)
}

```

### Cancel an IssuingToken

You can also cancel a token by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingToken "github.com/starkinfra/sdk-go/starkinfra/issuingtoken"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    token, err := IssuingToken.Cancel("5656565656565656", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Printf("%+v", token)
}

```

### Process Token authorization requests

It's easy to process token authorization requests that arrived at your registered endpoint.
If the provided digital signature does not check out with the StarkInfra public key, an error is returned.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingToken "github.com/starkinfra/sdk-go/starkinfra/issuingtoken"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    content := "{\"cardId\": \"5656565656565656\", \"walletId\": \"google\", \"methodCode\": \"app\"}"
    signature := "MEUCIQDOpo1j+V40DNZK2URL2786UQK/8mDXon9ayEd8U0/l7AIgYXtIZJBTs8zCRR3vmted6Ehz/qfw1GRut/eYyvf1yOk="

    token, err := IssuingToken.Parse(content, signature, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Printf("%+v", token)
}

```

To respond to a token authorization request, build the response with `ResponseAuthorization`:

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingToken "github.com/starkinfra/sdk-go/starkinfra/issuingtoken"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var authorization = map[string]interface{}{}
    authorization["status"] = "approved"

    response := IssuingToken.ResponseAuthorization(authorization)
    fmt.Print(response)
}

```

To respond to a token activation request, build the response with `ResponseActivation`:

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingToken "github.com/starkinfra/sdk-go/starkinfra/issuingtoken"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var authorization = map[string]interface{}{}
    authorization["status"] = "approved"

    response := IssuingToken.ResponseActivation(authorization)
    fmt.Print(response)
}

```

### Query IssuingToken logs

Logs are pretty important to understand the life cycle of a token.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/issuingtoken/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get an IssuingToken log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/issuingtoken/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

### Query IssuingEmbossingKits

You can get a list of existing embossing kits given some filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
	IssuingEmbossingKit "github.com/starkinfra/sdk-go/starkinfra/issuingembossingkit"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    kits, errorChannel := IssuingEmbossingKit.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case kit, ok := <-kits:
            if !ok {
                break loop
            }
            fmt.Println(kit)
        }
    }
}

```

### Get an IssuingEmbossingKit

After its creation, information on an embossing kit may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingEmbossingKit "github.com/starkinfra/sdk-go/starkinfra/issuingembossingkit"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    kit, err := IssuingEmbossingKit.Get("5792731695677440", nil, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(kit.Id)
}

```

### Query IssuingStocks

You can get a list of available stocks given some filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingStock "github.com/starkinfra/sdk-go/starkinfra/issuingstock"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    stocks, errorChannel := IssuingStock.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case stock, ok := <-stocks:
            if !ok {
                break loop
            }
            fmt.Println(stock)
        }
    }
}

```

### Get an IssuingStock

Information on a stock may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingStock "github.com/starkinfra/sdk-go/starkinfra/issuingstock"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    stock, err := IssuingStock.Get("5792731695677440", nil, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(stock.Id)
}

```

### Query IssuingStock logs

Logs are pretty important to understand the life cycle of a stock.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/issuingstock/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 150

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get an IssuingStock log

You can get a single log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/issuingstock/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

### Create IssuingRestocks

You can order restocks for a specific IssuingStock.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingRestock "github.com/starkinfra/sdk-go/starkinfra/issuingrestock"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    restocks, err := IssuingRestock.Create(
        []IssuingRestock.IssuingRestock{
            {
                Count:   1000,
                StockId: "5152058940325888",
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, restock := range restocks {
        fmt.Println(restock.Id)
    }
}

```

### Query IssuingRestocks

You can get a list of created restocks given some filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingRestock "github.com/starkinfra/sdk-go/starkinfra/issuingrestock"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 150

    restocks, errorChannel := IssuingRestock.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case restock, ok := <-restocks:
            if !ok {
                break loop
            }
            fmt.Println(restock)
        }
    }
}

```

### Get an IssuingRestock

After its creation, information on a restock may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingRestock "github.com/starkinfra/sdk-go/starkinfra/issuingrestock"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    restock, err := IssuingRestock.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(restock.Id)
}

```

### Query IssuingRestock logs

Logs are pretty important to understand the life cycle of a restock.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/issuingrestock/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 1

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get an IssuingRestock log

You can get a single log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/issuingrestock/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5645672351006720", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

### Create IssuingStockRules

You can create notification rules attached to a specific IssuingStock. When the linked stock balance reaches `MinimumBalance`, the recipients in `Emails` and `Phones` are notified.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingStockRule "github.com/starkinfra/sdk-go/starkinfra/issuingstockrule"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    rules, err := IssuingStockRule.Create(
        []IssuingStockRule.IssuingStockRule{
            {
                MinimumBalance: 10000,
                StockId:        "5136459887542272",
                Tags:           []string{"card", "corporate"},
                Emails:         []string{"john.doe@enterprise.com"},
                Phones:         []string{"+5511912345678"},
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, rule := range rules {
        fmt.Println(rule.Id)
    }
}

```

### Query IssuingStockRules

You can get a list of created stock rules given some filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingStockRule "github.com/starkinfra/sdk-go/starkinfra/issuingstockrule"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 150

    rules, errorChannel := IssuingStockRule.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case rule, ok := <-rules:
            if !ok {
                break loop
            }
            fmt.Println(rule)
        }
    }
}

```

### Get an IssuingStockRule

After its creation, information on a stock rule may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingStockRule "github.com/starkinfra/sdk-go/starkinfra/issuingstockrule"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    rule, err := IssuingStockRule.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(rule.Id)
}

```

### Update an IssuingStockRule

You can update a stock rule's notification threshold and recipients by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingStockRule "github.com/starkinfra/sdk-go/starkinfra/issuingstockrule"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var patchData = map[string]interface{}{}
    patchData["minimumBalance"] = 20000

    rule, err := IssuingStockRule.Update("5792731695677440", patchData, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(rule.Id)
}

```

### Cancel an IssuingStockRule

You can cancel a stock rule by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingStockRule "github.com/starkinfra/sdk-go/starkinfra/issuingstockrule"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    rule, err := IssuingStockRule.Cancel("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(rule.Status)
}

```

### Create IssuingEmbossingRequests

You can create a request to emboss a physical card.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingEmbossingRequest "github.com/starkinfra/sdk-go/starkinfra/issuingembossingrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    requests, err := IssuingEmbossingRequest.Create(
        []IssuingEmbossingRequest.IssuingEmbossingRequest{
            {
                CardId:                 "5714424132272128",
                KitId:                  "5648359658356736",
                DisplayName1:           "teste",
                ShippingCity:           "Sao Paulo",
                ShippingCountryCode:    "BRA",
                ShippingDistrict:       "Bela Vista",
                ShippingService:        "loggi",
                ShippingStateCode:      "SP",
                ShippingStreetLine1:    "teste",
                ShippingStreetLine2:    "teste",
                ShippingTrackingNumber: "teste",
                ShippingZipCode:        "12345-678",
                EmbosserId:             "5634161670881280",
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, request := range requests {
        fmt.Println(request.Id)
    }
}

```

### Query IssuingEmbossingRequests

You can get a list of created embossing requests given some filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingEmbossingRequest "github.com/starkinfra/sdk-go/starkinfra/issuingembossingrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    requests, errorChannel := IssuingEmbossingRequest.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case request, ok := <-requests:
            if !ok {
                break loop
            }
            fmt.Println(request)
        }
    }
}

```

### Get an IssuingEmbossingRequest

After its creation, information on an embossing request may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingEmbossingRequest "github.com/starkinfra/sdk-go/starkinfra/issuingembossingrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    request, err := IssuingEmbossingRequest.Get("5478251505909760", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(request.Id)
}

```

### Query IssuingEmbossingRequest logs

Logs are pretty important to understand the life cycle of an embossing request.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/issuingembossingrequest/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get an IssuingEmbossingRequest log

You can get a single log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/issuingembossingrequest/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("6398869424308224", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

### Process Purchase authorizations

It's easy to process purchase authorizations delivered to your endpoint.
Remember to pass the signature header so the SDK can make sure it's StarkInfra that sent you the event.
If you do not approve or decline the authorization within 2 seconds, the authorization will be denied.

```golang
package main

import (
    "strings"
    "github.com/starkinfra/sdk-go/starkinfra"
    "github.com/starkinfra/sdk-go/starkinfra/issuingpurchase"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    request := listen() // this is the method you made to get the events posted to your webhook endpoint

    headers := map[string]string{}
    for key, value := range request.Headers {
        headers[strings.ToLower(key)] = value
    }
    authorization, err := issuingpurchase.Parse(
        request.Data,
        headers["digital-signature"],
        "",
        nil,
    )
    if err.Errors != nil {
		for _, e := range err.Errors {
			fmt.Printf("code: %s, message: %s", e.Code, e.Message)
		}
	}

    var approved = map[string]interface{}{}
    approved["status"] = "approved"
    approved["reason"] = authorization.amount
    approved["tags"] = []string{"my-purchase-id/123"}

    sendResponse( // you should also implement this method
        issuingpurchase.Response( // this optional method just helps you build the response JSON
            approved,
        ),
    )

    // or

    var denied = map[string]interface{}{}
    denied["status"] = "denied"
    denied["reason"] = "other"
    denied["tags"] = []string{"other-id/456"}

    sendResponse(
        issuingpurchase.Response(
            denied,
        ),
    )
}

```

### Query IssuingPurchases

You can get a list of created purchases given some filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingPurchase "github.com/starkinfra/sdk-go/starkinfra/issuingpurchase"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    purchases, errorChannel := IssuingPurchase.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case purchase, ok := <-purchases:
            if !ok {
                break loop
            }
            fmt.Println(purchase)
        }
    }
}

```

### Get an IssuingPurchase

After its creation, information on a purchase may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingPurchase "github.com/starkinfra/sdk-go/starkinfra/issuingpurchase"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    purchase, err := IssuingPurchase.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(purchase.Id)
}

```

### Update an IssuingPurchase

You can update a specific purchase by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingPurchase "github.com/starkinfra/sdk-go/starkinfra/issuingpurchase"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var patchData = map[string]interface{}{}
    patchData["tags"] = []string{"tony", "stark"}
    patchData["description"] = "Office Supplies"

    purchase, err := IssuingPurchase.Update("5792731695677440", patchData, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(purchase.Id)
}

```

### Query IssuingPurchase logs

Logs are pretty important to understand the life cycle of a purchase.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/issuingpurchase/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get an IssuingPurchase log

You can get a single log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/issuingpurchase/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```   

### Create IssuingInvoices

You can create Pix invoices to transfer money from accounts you have in any bank to your Issuing balance,
allowing you to run your issuing operation.

```golang
package main

import (
    "fmt"
    IssuingInvoice "github.com/starkinfra/sdk-go/starkinfra/issuinginvoice"
    Utils "infra-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    invoice, err := IssuingInvoice.Create(
        IssuingInvoice.IssuingInvoice{
            Amount: 12345,
            TaxId:  "012.345.678-90",
            Name:   "Jannie Lanister",
            Tags:   []string{"tony", "stark"},
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(invoice.Id)
}

```

**Note**: Instead of using IssuingInvoice objects, you can also pass each element in dictionary format

### Get an IssuingInvoice

After its creation, information on an invoice may be retrieved by its id.
Its status indicates whether it's been paid.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingInvoice "github.com/starkinfra/sdk-go/starkinfra/issuinginvoice"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    invoice, err := IssuingInvoice.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(invoice.Id)
}

```

### Query IssuingInvoices

You can get a list of created invoices given some filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingInvoice "github.com/starkinfra/sdk-go/starkinfra/issuinginvoice"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    invoices, errorChannel := IssuingInvoice.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case invoice, ok := <-invoices:
            if !ok {
                break loop
            }
            fmt.Println(invoice)
        }
    }
}

```

### Query IssuingInvoice logs

Logs are pretty important to understand the life cycle of an invoice.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/issuinginvoice/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get an IssuingInvoice log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/issuinginvoice/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

### Query IssuingBillingInvoices

You can get a list of the invoices charged for your issuing usage given some filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingBillingInvoice "github.com/starkinfra/sdk-go/starkinfra/issuingbillinginvoice"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    invoices, errorChannel := IssuingBillingInvoice.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case invoice, ok := <-invoices:
            if !ok {
                break loop
            }
            fmt.Println(invoice)
        }
    }
}

```

### Query IssuingBillingInvoices by page

Use this function instead of query if you want to manually page your requests.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingBillingInvoice "github.com/starkinfra/sdk-go/starkinfra/issuingbillinginvoice"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    invoices, cursor, err := IssuingBillingInvoice.Page(params, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, invoice := range invoices {
        fmt.Println(invoice)
    }

    fmt.Println(cursor)
}

```

### Get an IssuingBillingInvoice

You can retrieve a specific invoice charged for your issuing usage by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingBillingInvoice "github.com/starkinfra/sdk-go/starkinfra/issuingbillinginvoice"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    invoice, err := IssuingBillingInvoice.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(invoice.Id)
}

```

### Query IssuingBillingTransactions

You can get a list of the transactions that compose the invoices charged for your issuing usage given some filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingBillingTransaction "github.com/starkinfra/sdk-go/starkinfra/issuingbillingtransaction"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    transactions, errorChannel := IssuingBillingTransaction.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case transaction, ok := <-transactions:
            if !ok {
                break loop
            }
            fmt.Println(transaction)
        }
    }
}

```

### Query IssuingBillingTransactions by page

Use this function instead of query if you want to manually page your requests.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingBillingTransaction "github.com/starkinfra/sdk-go/starkinfra/issuingbillingtransaction"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    transactions, cursor, err := IssuingBillingTransaction.Page(params, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, transaction := range transactions {
        fmt.Println(transaction)
    }

    fmt.Println(cursor)
}

```

### Create IssuingWithdrawals

You can create withdrawals to send cash back from your Issuing balance to your Banking balance
by using the Withdrawal resource.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingWithdrawal "github.com/starkinfra/sdk-go/starkinfra/issuingwithdrawal"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    withdrawal, err := IssuingWithdrawal.Create(
        IssuingWithdrawal.IssuingWithdrawal{
            Amount:      123456,
            ExternalId:  "my_unique_external_1",
            Description: "testeIssuingWithdrawal",
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(withdrawal.Id)
}

```

**Note**: Instead of using IssuingWithdrawal objects, you can also pass each element in dictionary format

### Get an IssuingWithdrawal

After its creation, information on a withdrawal may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingWithdrawal "github.com/starkinfra/sdk-go/starkinfra/issuingwithdrawal"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    withdrawal, err := IssuingWithdrawal.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(withdrawal.Id)
}

```

### Query IssuingWithdrawals

You can get a list of created withdrawals given some filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingWithdrawal "github.com/starkinfra/sdk-go/starkinfra/issuingwithdrawal"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    withdrawals, errorChannel := IssuingWithdrawal.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case withdrawal, ok := <-withdrawals:
            if !ok {
                break loop
            }
            fmt.Println(withdrawal)
        }
    }
}

```

### Get your IssuingBalance

To know how much money you have available to run authorizations, run:

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingBalance "github.com/starkinfra/sdk-go/starkinfra/issuingbalance"
    "github.com/starkinfra/sdk-go/tests/utils"
    Utils "infra-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    balance := IssuingBalance.Get(nil)
    fmt.Println(balance.Amount)
}

```

### Query IssuingTransactions

To understand your balance changes (issuing statement), you can query
transactions. Note that our system creates transactions for you when
you make purchases, withdrawals, receive issuing invoice payments, for example.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingTransaction "github.com/starkinfra/sdk-go/starkinfra/issuingtransaction"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    transactions, errorChannel := IssuingTransaction.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case transaction, ok := <-transactions:
            if !ok {
                break loop
            }
            fmt.Println(transaction)
        }
    }
}

```

### Get an IssuingTransaction

You can get a specific transaction by its id:

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IssuingTransaction "github.com/starkinfra/sdk-go/starkinfra/issuingtransaction"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    transaction, err := IssuingTransaction.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(transaction.Id)
}

```

### Issuing Enums

#### Query MerchantCategories

You can query any merchant categories using this resource.
You may also use MerchantCategories to define specific category filters in IssuingRules.
Either codes (which represents specific MCCs) or types (code groups) will be accepted as filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    MerchantCategory "github.com/starkinfra/sdk-go/starkinfra/merchantcategory"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    categories, errorChannel := MerchantCategory.Query(nil, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case category, ok := <-categories:
            if !ok {
                break loop
            }
            fmt.Println(category)
        }
    }
}

```

#### Query MerchantCountries

You can query any merchant countries using this resource.
You may also use MerchantCountries to define specific country filters in IssuingRules.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    MerchantCountry "github.com/starkinfra/sdk-go/starkinfra/merchantcountry"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    countries, errorChannel := MerchantCountry.Query(nil, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case country, ok := <-countries:
            if !ok {
                break loop
            }
            fmt.Println(country)
        }
    }
}

```

#### Query CardMethods

You can query available card methods using this resource.
You may also use CardMethods to define specific purchase method filters in IssuingRules.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    CardMethod "github.com/starkinfra/sdk-go/starkinfra/cardmethod"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    methods, errorChannel := CardMethod.Query(nil, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case method, ok := <-methods:
            if !ok {
                break loop
            }
            fmt.Println(method)
        }
    }
}

```

## Pix

### Create PixRequests

You can create a Pix request to transfer money from one of your users to anyone else:

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixRequest "github.com/starkinfra/sdk-go/starkinfra/pixrequest"
	PixRequest "github.com/starkinfra/sdk-go/starkinfra/pixrequest"
	Utils "github.com/starkinfra/sdk-go/starkinfra/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    requests, err := PixRequest.Create(
        []PixRequest.PixRequest{
            {
                Amount:                12345,
                ExternalId:            "141234121",
                SenderName:            "Edward Stark",
                SenderTaxId:           "20.018.183/0001-80",
                SenderBranchCode:      "1357-9",
                SenderAccountNumber:   "876543-2",
                SenderAccountType:     "checking",
                ReceiverName:          "Edward Stark",
                ReceiverTaxId:         "01234567890",
                ReceiverBankCode:      "20018183",
                ReceiverAccountNumber: "876543-2",
                ReceiverBranchCode:    "1357-9",
                ReceiverAccountType:   "payment",
                EndToEndId:            Utils.EndToEndId("35547753"),
                Reason:                "subscriptionFlaw",
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, request := range requests {
        fmt.Println(request.Id)
    }
}

```

**Note**: Instead of using PixRequest objects, you can also pass each element in dictionary format

### Query PixRequests

You can query multiple Pix requests according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixRequest "github.com/starkinfra/sdk-go/starkinfra/pixrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    requests, errorChannel := PixRequest.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case request, ok := <-requests:
            if !ok {
                break loop
            }
            fmt.Println(request)
        }
    }
}

```

### Get a PixRequest

After its creation, information on a Pix request may be retrieved by its id. Its status indicates whether it has been
paid.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixRequest "github.com/starkinfra/sdk-go/starkinfra/pixrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    request, err := PixRequest.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(request.Id)
}

```

### Process inbound PixRequest authorizations

It's easy to process authorization requests that arrived at your endpoint.
Remember to pass the signature header so the SDK can make sure it's StarkInfra that sent you the event.
If you do not approve or decline the authorization within 1 second, the authorization will be denied.

```golang
package main

import (
    "fmt"
    "strings"
    "github.com/starkinfra/sdk-go/starkinfra"
    "github.com/starkinfra/sdk-go/starkinfra/pixrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    request := listen() // this is the method you made to get the events posted to your webhook endpoint

    headers := map[string]string{}
    for key, value := range request.Headers {
        headers[strings.ToLower(key)] = value
    }
    pixRequest, err := pixrequest.Parse(
        request.Data,
        headers["digital-signature"],
        "",
        nil,
    )
    if err.Errors != nil {
		for _, e := range err.Errors {
			fmt.Printf("code: %s, message: %s", e.Code, e.Message)
		}
	}

    fmt.Println(pixRequest)

    var approved = map[string]interface{}{}
    approved["status"] = "approved"

    sendResponse( // you should also implement this method
        pixrequest.Response( // this optional method just helps you build the response JSON
            approved,
        ),
    )

    // or

    var denied = map[string]interface{}{}
    denied["status"] = "denied"
    denied["reason"] = "orderRejected"

    sendResponse(
        pixrequest.Response(
            denied,
        ),
    )
}

```

### Query PixRequest logs

You can query Pix request logs to better understand Pix request life cycles.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/pixrequest/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get a PixRequest log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/pixrequest/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

### Create PixReversals

You can reverse a PixRequest either partially or totally using a PixReversal.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixRequest "github.com/starkinfra/sdk-go/starkinfra/pixrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    requests, err := PixRequest.Create(
        []PixRequest.PixRequest{
            {
                Amount:                12345,
                ExternalId:            "my_external_id_unique",
                SenderName:            "Edward Stark",
                SenderTaxId:           "20.018.183/0001-80",
                SenderBranchCode:      "1357-9",
                SenderAccountNumber:   "876543-2",
                SenderAccountType:     "checking",
                ReceiverName:          "Edward Stark",
                ReceiverTaxId:         "01234567890",
                ReceiverBankCode:      "20018183",
                ReceiverAccountNumber: "876543-2",
                ReceiverBranchCode:    "1357-9",
                ReceiverAccountType:   "payment",
                EndToEndId:            EndToEndId("35547753"),
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, request := range requests {
        fmt.Println(request.Id)
    }
}

```

### Query PixReversals

You can query multiple Pix reversals according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixReversal "github.com/starkinfra/sdk-go/starkinfra/pixreversal"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    reversals, errorChannel := PixReversal.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case reversal, ok := <-reversals:
            if !ok {
                break loop
            }
            fmt.Println(reversal)
        }
    }
}

```

### Get a PixReversal

After its creation, information on a Pix reversal may be retrieved by its id.
Its status indicates whether it has been successfully processed.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixReversal "github.com/starkinfra/sdk-go/starkinfra/pixreversal"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    reversal, err := PixReversal.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(reversal.Id)
}

```

### Process inbound PixReversal authorizations

It's easy to process authorization requests that arrived at your endpoint.
Remember to pass the signature header so the SDK can make sure it's StarkInfra that sent you the event.
If you do not approve or decline the authorization within 1 second, the authorization will be denied.

```golang
package main

import (
    "fmt"
    "strings"
    "github.com/starkinfra/sdk-go/starkinfra"
    "github.com/starkinfra/sdk-go/starkinfra/pixreversal"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    request := listen() // this is the method you made to get the events posted to your webhook endpoint

    headers := map[string]string{}
    for key, value := range request.Headers {
        headers[strings.ToLower(key)] = value
    }
    reversal, err := pixreversal.Parse(
        request.Data,
        headers["digital-signature"],
        "",
        nil,
    )
    if err.Errors != nil {
		for _, e := range err.Errors {
			fmt.Printf("code: %s, message: %s", e.Code, e.Message)
		}
	}

    fmt.Println(reversal)

    var response := map[string]interface{}{}
    response["status"] = "approved"

    sendResponse( // you should also implement this method
        pixreversal.Response( // this optional method just helps you build the response JSON
            response,
        ),
    )

    // or

    var response := map[string]interface{}{}
    response["status"] = "denied"
    response["reason"] = "orderRejected"

    sendResponse(
        pixreversal.Response(
            response,
        ),
    )
}

```

### Query PixReversal logs

You can query Pix reversal logs to better understand their life cycles.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/pixreversal/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get a PixReversal log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/pixreversal/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

### Get your PixBalance

To see how much money you have in your account, run:

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixBalance "github.com/starkinfra/sdk-go/starkinfra/pixbalance"
    "github.com/starkinfra/sdk-go/tests/utils"
    Utils "infra-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    balance := PixBalance.Get(nil)
    fmt.Println(balance.Amount)
}

```

### Create a PixStatement

Statements are generated directly by the Central Bank and are only available for direct participants.
To create a statement of all the transactions that happened on your account during a specific day, run:

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixStatement "github.com/starkinfra/sdk-go/starkinfra/pixstatement"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    statement, err := PixStatement.Create(
        PixStatement.PixStatement{
            After:  "2022-05-01T12:00:00:00",
            Before: "2022-07-01T12:00:00:00",
            Types:  "interchange",
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(statement.Id)
}

```

### Query PixStatements

You can query multiple Pix statements according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixStatement "github.com/starkinfra/sdk-go/starkinfra/pixstatement"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    statements, errorChannel := PixStatement.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case statement, ok := <-statements:
            if !ok {
                break loop
            }
            fmt.Println(statement)
        }
    }
}

```

### Get a PixStatement

Statements are only available for direct participants. To get a Pix statement by its id:

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixStatement "github.com/starkinfra/sdk-go/starkinfra/pixstatement"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    statement, err := PixStatement.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(statement.Id)
}

```

### Get a PixStatement .csv file

To get the .csv file corresponding to a Pix statement using its id, run:

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixStatement "github.com/starkinfra/sdk-go/starkinfra/pixstatement"
    "github.com/starkinfra/sdk-go/tests/utils"
    "io/ioutil"
)

func main() {

    starkinfra.User = utils.ExampleProject

    csv, err := PixStatement.Csv("5155165527080960", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    filename := fmt.Sprintf("%v%v.csv", "pix-statement", "5155165527080960")
    ioutil.WriteFile(filename, csv, 0666)
}

```

### Create a PixKey

You can create a Pix Key to link a bank account information to a key id:

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixKey "github.com/starkinfra/sdk-go/starkinfra/pixkey"
    "github.com/starkinfra/sdk-go/tests/utils"
    "time"
)

func main() {

    starkinfra.User = utils.ExampleProject

    accountCreated := time.Date(2022, 02, 01, 0, 0, 0, 0, time.UTC)

    key, err := PixKey.Create(
        PixKey.PixKey{
            AccountCreated: &accountCreated,
            AccountNumber:  "76543",
            AccountType:    "checking",
            BranchCode:     "1234",
            Name:           "Antony",
            TaxId:          "012.345.678-90",
            Id:             "+5511989898989",
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(key.Id)
}

```

### Query PixKeys

You can query multiple Pix keys you own according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixKey "github.com/starkinfra/sdk-go/starkinfra/pixkey"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    keys, errorChannel := PixKey.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case key, ok := <-keys:
            if !ok {
                break loop
            }
            fmt.Println(key)
        }
    }
}

```

### Get a PixKey

Information on a Pix key may be retrieved by its id and the tax ID of the consulting agent.
An endToEndId must be informed so you can link any resulting purchases to this query,
avoiding sweep blocks by the Central Bank.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixKey "github.com/starkinfra/sdk-go/starkinfra/pixkey"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    key, err := PixKey.Get("5792731695677440", nil, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(key.Id)
}

```

### Update a PixKey

Update the account information linked to a Pix Key.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixKey "github.com/starkinfra/sdk-go/starkinfra/pixkey"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var patchData = map[string]interface{}{}
    patchData["reason"] = "branchTransfer"
    patchData["accountType"] = "savings"

    key, err := PixKey.Update("+5582764344485", patchData, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(key.Id)
}

```

### Cancel a PixKey

Cancel a specific Pix Key using its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixKey "github.com/starkinfra/sdk-go/starkinfra/pixkey"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    key, err := PixKey.Cancel("+5517731549401", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(key.Id)
}

```

### Query PixKey logs

You can query Pix key logs to better understand a Pix key life cycle.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/pixkey/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get a PixKey log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/pixkey/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

### Create a PixClaim

You can create a Pix claim to request the transfer of a Pix key from another bank to one of your accounts:

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixClaim "github.com/starkinfra/sdk-go/starkinfra/pixclaim"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    claim, err := PixClaim.Create(
        PixClaim.PixClaim{
            AccountCreated: "2022-01-01",
            AccountNumber:  "76543",
            AccountType:    "checking",
            BranchCode:     "1234",
            Name:           "Jamie Lannister",
            TaxId:          "40.516.230/0001-22",
            KeyId:          "+5511989898989",
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(claim.Id)
}

```

### Query PixClaims

You can query multiple Pix claims according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixClaim "github.com/starkinfra/sdk-go/starkinfra/pixclaim"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    claims, errorChannel := PixClaim.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case claim, ok := <-claims:
            if !ok {
                break loop
            }
            fmt.Println(claim)
        }
    }
}

```

### Get a PixClaim

After its creation, information on a Pix claim may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixClaim "github.com/starkinfra/sdk-go/starkinfra/pixclaim"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    claim, err := PixClaim.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(claim.Id)
}

```

### Update a PixClaim

A Pix Claim can be confirmed or canceled by patching its status.
A received Pix Claim must be confirmed by the donor to be completed.
Ownership Pix Claims can only be canceled by the donor if the reason is "fraud".
A sent Pix Claim can also be canceled.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixClaim "github.com/starkinfra/sdk-go/starkinfra/pixclaim"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var patchData = map[string]interface{}{}
    patchData["status"] = "canceled"
    patchData["reason"] = "userRequested"

    claim, err := PixClaim.Update("6608972270272512", patchData, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(claim.Id)
}

```

### Query PixClaim logs

You can query Pix claim logs to better understand Pix claim life cycles.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/pixclaim/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get a PixClaim log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/pixclaim/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

### Create a PixDirector

To register the Pix director contact information at the Central Bank, run the following:

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixDirector "github.com/starkinfra/sdk-go/starkinfra/pixdirector"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    director, err := PixDirector.Create(
        PixDirector.PixDirector{
            Name:       "Edward Stark",
            TaxId:      "03.300.300/0001-00",
            Phone:      "+5511999999999",
            Email:      "ned.stark@company.com",
            Password:   "12345678",
            TeamEmail:  "pix.team@company.com",
            TeamPhones: []string{"+5511989898989"},
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(director.Name)
}

```

### Create PixDisputes

Pix Disputes are used to report a transaction that is suspected of fraud to the Central Bank so that a graph
analysis can be created to trace the funds. You can create a slice of PixDisputes at once.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixDispute "github.com/starkinfra/sdk-go/starkinfra/pixdispute"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    disputes, err := PixDispute.Create(
        []PixDispute.PixDispute{
            {
                ReferenceId:   "E35547753202201201450oo8sDGca066",
                Method:        "scam",
                OperatorEmail: "fraud@company.com",
                OperatorPhone: "+5511989898989",
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, dispute := range disputes {
        fmt.Println(dispute.Id)
    }
}

```

### Query PixDisputes

You can query multiple Pix Disputes according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixDispute "github.com/starkinfra/sdk-go/starkinfra/pixdispute"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    disputes, errorChannel := PixDispute.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case dispute, ok := <-disputes:
            if !ok {
                break loop
            }
            fmt.Println(dispute)
        }
    }
}

```

### Get a PixDispute

After its creation, information on a Pix Dispute may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixDispute "github.com/starkinfra/sdk-go/starkinfra/pixdispute"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    dispute, err := PixDispute.Get("5656565656565656", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(dispute)
}

```

### Cancel a PixDispute

You can cancel a Pix Dispute by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixDispute "github.com/starkinfra/sdk-go/starkinfra/pixdispute"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    dispute, err := PixDispute.Cancel("5656565656565656", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(dispute)
}

```

### Query PixDispute logs

You can query Pix Dispute logs to better understand the disputes' life cycles.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixDisputeLog "github.com/starkinfra/sdk-go/starkinfra/pixdispute/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    logs, errorChannel := PixDisputeLog.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get a PixDispute log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixDisputeLog "github.com/starkinfra/sdk-go/starkinfra/pixdispute/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := PixDisputeLog.Get("5656565656565656", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log)
}

```

### Create PixInfractions

Pix Infraction reports are used to report transactions that raise fraud suspicion, to request a refund or to
reverse a refund. Infraction reports can be created by either participant of a transaction.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixInfraction "github.com/starkinfra/sdk-go/starkinfra/pixinfraction"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    infractions, err := PixInfraction.Create(
        []PixInfraction.PixInfraction{
            {
                ReferenceId:   "E35547753202201201450oo8sDGca066",
                Type:          "reversal",
                Method:        "scam",
                OperatorEmail: "fraud@company.com",
                OperatorPhone: "+5511989898989",
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, infraction := range infractions {
        fmt.Println(infraction.Id)
    }
}

```

### Query PixInfractions

You can query multiple infraction reports according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixInfraction "github.com/starkinfra/sdk-go/starkinfra/pixinfraction"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    infractions, errorChannel := PixInfraction.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case infraction, ok := <-infractions:
            if !ok {
                break loop
            }
            fmt.Println(infraction)
        }
    }
}

```

### Get a PixInfraction

After its creation, information on a Pix Infraction may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixInfraction "github.com/starkinfra/sdk-go/starkinfra/pixinfraction"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    infraction, err := PixInfraction.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(infraction.Id)
}

```

### Update a PixInfraction

A received Pix Infraction can be confirmed or declined by patching its status.
After a Pix Infraction is patched, its status changes to closed.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixInfraction "github.com/starkinfra/sdk-go/starkinfra/pixinfraction"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var patchData = map[string]interface{}{}
    patchData["result"] = "agreed"
    patchData["fraudType"] = "scam"
    patchData["analysis"] = "Upon investigation fraud was confirmed."

    infraction, err := PixInfraction.Update("5181903216836608", patchData, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(infraction.Id)
}

```

### Cancel a PixInfraction

Cancel a specific Pix Infraction using its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixInfraction "github.com/starkinfra/sdk-go/starkinfra/pixinfraction"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    infraction, err := PixInfraction.Cancel("4772078074986496", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(infraction.Id)
}

```

### Query PixInfraction logs

You can query infraction report logs to better understand their life cycles.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/pixinfraction/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get a PixInfraction log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/pixinfraction/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

### Create a PixFraud

Pix Frauds can be created by either participant or automatically when a Pix Infraction is accepted.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixFraud "github.com/starkinfra/sdk-go/starkinfra/pixfraud"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    frauds, err := PixFraud.Create(
        []PixFraud.PixFraud{
            {
                ExternalId:  "my_external_id_123",
                Type:        "mule",
                TaxId:       "01234567890",
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, fraud := range frauds {
        fmt.Println(fraud.Id)
    }
}

```

### Query Pix Frauds

You can query multiple Pix frauds according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixFraud "github.com/starkinfra/sdk-go/starkinfra/pixfraud"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 10

    frauds, errorChannel := PixFraud.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case fraud, ok := <-frauds:
            if !ok {
                break loop
            }
            fmt.Println(fraud)
        }
    }
}

```

### Get a PixFraud

After its creation, information on a Pix Fraud may be retrieved by its ID.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixFraud "github.com/starkinfra/sdk-go/starkinfra/pixfraud"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    fraud, err := PixFraud.Get("5155165527080960", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(fraud.Id)
}

```

### Cancel a PixFraud

Cancel a specific Pix Fraud using its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixFraud "github.com/starkinfra/sdk-go/starkinfra/pixfraud"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    fraud, err := PixFraud.Cancel("5155165527080960", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(fraud.Id)
}

```

### Query PixFraud logs

You can query Pix fraud logs to better understand Pix fraud life cycles.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/pixfraud/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get a PixFraud log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/pixfraud/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

### Create a PixKeyHolmes

You can use a PixKeyHolmes to investigate the registration status of a Pix Key
in the Central Bank's DICT. Open one per key you want to check; the API resolves
it asynchronously and reports back whether the key is registered.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixKeyHolmes "github.com/starkinfra/sdk-go/starkinfra/pixkeyholmes"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    holmes, err := PixKeyHolmes.Create(
        []PixKeyHolmes.PixKeyHolmes{
            {
                KeyId: "+5511989898989",
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, sherlock := range holmes {
        fmt.Println(sherlock.Id)
    }
}

```

### Query PixKeyHolmes

You can query multiple Pix Key holmes according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixKeyHolmes "github.com/starkinfra/sdk-go/starkinfra/pixkeyholmes"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    holmes, errorChannel := PixKeyHolmes.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case sherlock, ok := <-holmes:
            if !ok {
                break loop
            }
            fmt.Println(sherlock)
        }
    }
}

```

### Get a PixKeyHolmes

After its creation, information on a PixKeyHolmes may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixKeyHolmes "github.com/starkinfra/sdk-go/starkinfra/pixkeyholmes"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    sherlock, err := PixKeyHolmes.Get("5656565656565656", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(sherlock.Id)
}

```

### Query PixKeyHolmes logs

You can query PixKeyHolmes logs to better understand their life cycles.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/pixkeyholmes/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get a PixKeyHolmes log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/pixkeyholmes/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5155165527080960", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

### Create a PixInternalTransactionReport

Transactions that happen internally — outside of the SPI — must be reported to the Central Bank so they are reflected in the participant's statements. Create a PixInternalTransactionReport for each such transaction.

```golang
package main

import (
    "fmt"
    "time"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixInternalTransactionReport "github.com/starkinfra/sdk-go/starkinfra/pixinternaltransactionreport"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    created := time.Now().AddDate(0, 0, -1)

    reports, err := PixInternalTransactionReport.Create(
        []PixInternalTransactionReport.PixInternalTransactionReport{
            {
                Amount:                12345,
                Created:               &created,
                EndToEndId:            "E20018183202201201213u34sav898j",
                Method:                "manual",
                ReferenceType:         "request",
                SenderAccountNumber:   "876543-2",
                SenderBranchCode:      "1357-9",
                SenderAccountType:     "checking",
                SenderBankCode:        "20018183",
                SenderTaxId:           "20.018.183/0001-80",
                ReceiverAccountNumber: "876543-2",
                ReceiverBranchCode:    "1357-9",
                ReceiverAccountType:   "payment",
                ReceiverBankCode:      "18236120",
                ReceiverTaxId:         "01234567890",
                ReceiverKeyId:         "+5511989898989",
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, report := range reports {
        fmt.Println(report.Id)
    }
}

```

### Query PixInternalTransactionReports

You can query multiple Pix Internal Transaction Reports according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixInternalTransactionReport "github.com/starkinfra/sdk-go/starkinfra/pixinternaltransactionreport"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 10

    reports, errorChannel := PixInternalTransactionReport.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case report, ok := <-reports:
            if !ok {
                break loop
            }
            fmt.Println(report)
        }
    }
}

```

### Page PixInternalTransactionReports

You can manually page Pix Internal Transaction Reports using the cursor returned by each call.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixInternalTransactionReport "github.com/starkinfra/sdk-go/starkinfra/pixinternaltransactionreport"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 10

    reports, cursor, err := PixInternalTransactionReport.Page(params, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, report := range reports {
        fmt.Println(report.Id)
    }
    fmt.Println(cursor)
}

```

### Get a PixInternalTransactionReport

After its creation, information on a Pix Internal Transaction Report may be retrieved by its ID.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixInternalTransactionReport "github.com/starkinfra/sdk-go/starkinfra/pixinternaltransactionreport"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    report, err := PixInternalTransactionReport.Get("5155165527080960", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(report.Id)
}

```

### Query PixInternalTransactionReport logs

You can query Pix Internal Transaction Report logs to better understand the report life cycles.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/pixinternaltransactionreport/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get a PixInternalTransactionReport log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/pixinternaltransactionreport/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

### Create PixPullSubscriptions

You can create recurring Pix debit authorizations to allow a receiver to pull a series of Pix payments from a sender.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixPullSubscription "github.com/starkinfra/sdk-go/starkinfra/pixpullsubscription"
    "github.com/starkinfra/sdk-go/tests/utils"
    "time"
)

func main() {

    starkinfra.User = utils.ExampleProject

    installmentStart := time.Date(2026, 04, 01, 12, 0, 0, 0, time.UTC)

    subscriptions, err := PixPullSubscription.Create(
        []PixPullSubscription.PixPullSubscription{
            {
                BacenId:             "RR2017032900000000000000003",
                ExternalId:          "my-subscription-001",
                InstallmentStart:    &installmentStart,
                Interval:            "month",
                ReceiverName:        "Edward Stark",
                ReceiverTaxId:       "20.018.183/0001-80",
                ReceiverBankCode:    "20018183",
                ReferenceCode:       "contract-202604",
                SenderAccountNumber: "876543-2",
                SenderBankCode:      "20018183",
                SenderBranchCode:    "1357-9",
                SenderCityCode:      "3550308",
                SenderTaxId:         "01234567890",
                Type:                "push",
                Amount:              11234,
                Description:         "Monthly subscription",
                Tags:                []string{"employees", "monthly"},
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, subscription := range subscriptions {
        fmt.Println(subscription.Id)
    }
}

```

### Query PixPullSubscriptions

You can query multiple PixPullSubscriptions according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixPullSubscription "github.com/starkinfra/sdk-go/starkinfra/pixpullsubscription"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 10
    params["after"] = "2026-01-01"
    params["before"] = "2026-04-30"
    params["status"] = "active"
    params["tags"] = []string{"monthly"}

    subscriptions, errorChannel := PixPullSubscription.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case subscription, ok := <-subscriptions:
            if !ok {
                break loop
            }
            fmt.Println(subscription)
        }
    }
}

```

### Get a PixPullSubscription

After its creation, information on a PixPullSubscription may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixPullSubscription "github.com/starkinfra/sdk-go/starkinfra/pixpullsubscription"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    subscription, err := PixPullSubscription.Get("5656565656565656", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(subscription)
}

```

### Update a PixPullSubscription

You can update a PixPullSubscription by passing its id. When patching `status` to `"confirmed"`, `senderCityCode` MUST be present in the patch.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixPullSubscription "github.com/starkinfra/sdk-go/starkinfra/pixpullsubscription"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var patchData = map[string]interface{}{}
    patchData["status"] = "confirmed"
    patchData["senderCityCode"] = "3550308"

    subscription, err := PixPullSubscription.Update("5656565656565656", patchData, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(subscription)
}

```

### Cancel a PixPullSubscription

You can cancel a PixPullSubscription by passing its id and a reason.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixPullSubscription "github.com/starkinfra/sdk-go/starkinfra/pixpullsubscription"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    subscription, err := PixPullSubscription.Cancel("5656565656565656", "accountClosed", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(subscription)
}

```

### Query PixPullSubscription logs

You can query PixPullSubscription logs to better understand PixPullSubscription life cycles.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixPullSubscriptionLog "github.com/starkinfra/sdk-go/starkinfra/pixpullsubscription/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 50
    params["after"] = "2026-01-01"
    params["before"] = "2026-04-30"
    params["subscriptionIds"] = []string{"5656565656565656"}

    logs, errorChannel := PixPullSubscriptionLog.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get a PixPullSubscription log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixPullSubscriptionLog "github.com/starkinfra/sdk-go/starkinfra/pixpullsubscription/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := PixPullSubscriptionLog.Get("5155165527080960", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log)
}

```

### Process inbound PixPullSubscription events

Inbound PixPullSubscription events will be POSTed at your registered endpoint. You can use the `Parse` function
to verify the digital signature and reconstruct the PixPullSubscription struct.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixPullSubscription "github.com/starkinfra/sdk-go/starkinfra/pixpullsubscription"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    content := "{\"bacenId\": \"RR2017032900000000000000003\", ...}"
    signature := "MEUCIQC7FVhXdripx/aXg5yNLxmNoZlehpyvX3QYDXJ8o3PAZQIgVe1omKFh7Vd54ML4U1z7L+kpx+GHl+G2XLeFTLZeBJk="

    subscription, err := PixPullSubscription.Parse(content, signature, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Printf("%+v", subscription)
}

```

### Create PixPullRequests

You can create PixPullRequests to trigger automatic debits against an active PixPullSubscription.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixPullRequest "github.com/starkinfra/sdk-go/starkinfra/pixpullrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
    "time"
)

func main() {

    starkinfra.User = utils.ExampleProject

    due := time.Date(2026, 04, 15, 12, 0, 0, 0, time.UTC)

    requests, err := PixPullRequest.Create(
        []PixPullRequest.PixPullRequest{
            {
                Amount:                11234,
                Due:                   &due,
                EndToEndId:            "E00002649202201172211u34srod19le",
                ReceiverAccountNumber: "876543-2",
                ReceiverAccountType:   "checking",
                ReceiverBankCode:      "20018183",
                ReconciliationId:      "cycle-202604",
                SubscriptionId:        "5656565656565656",
                Tags:                  []string{"monthly"},
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, request := range requests {
        fmt.Println(request.Id)
    }
}

```

### Query PixPullRequests

You can query multiple PixPullRequests according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixPullRequest "github.com/starkinfra/sdk-go/starkinfra/pixpullrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 10
    params["after"] = "2026-01-01"
    params["before"] = "2026-04-30"
    params["status"] = "created"
    params["subscriptionIds"] = []string{"5656565656565656"}

    requests, errorChannel := PixPullRequest.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case request, ok := <-requests:
            if !ok {
                break loop
            }
            fmt.Println(request)
        }
    }
}

```

### Get a PixPullRequest

After its creation, information on a PixPullRequest may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixPullRequest "github.com/starkinfra/sdk-go/starkinfra/pixpullrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    request, err := PixPullRequest.Get("5656565656565656", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(request)
}

```

### Update a PixPullRequest

You can update a PixPullRequest to change its status to `"scheduled"` or `"denied"`. When denying, `reason` is required.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixPullRequest "github.com/starkinfra/sdk-go/starkinfra/pixpullrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var patchData = map[string]interface{}{}
    patchData["status"] = "denied"
    patchData["reason"] = "senderAccountClosed"

    request, err := PixPullRequest.Update("5656565656565656", patchData, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(request)
}

```

### Cancel a PixPullRequest

You can cancel a PixPullRequest by passing its id and a reason.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixPullRequest "github.com/starkinfra/sdk-go/starkinfra/pixpullrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    request, err := PixPullRequest.Cancel("5656565656565656", "senderUserRequested", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(request)
}

```

### Query PixPullRequest logs

You can query PixPullRequest logs to better understand PixPullRequest life cycles.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixPullRequestLog "github.com/starkinfra/sdk-go/starkinfra/pixpullrequest/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 50
    params["requestIds"] = []string{"5656565656565656"}

    logs, errorChannel := PixPullRequestLog.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get a PixPullRequest log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixPullRequestLog "github.com/starkinfra/sdk-go/starkinfra/pixpullrequest/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := PixPullRequestLog.Get("5155165527080960", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log)
}

```

### Get a PixUser

You can get a specific fraud statistics of a user with his taxId.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixUser "github.com/starkinfra/sdk-go/starkinfra/pixuser"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    user, err := PixUser.Get("01234567890", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(user.Id)
}

```

### Create PixChargebacks

A Pix chargeback can be created when fraud is detected on a transaction or a system malfunction
results in an erroneous transaction.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixChargeback "github.com/starkinfra/sdk-go/starkinfra/pixchargeback"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    chargebacks, err := PixChargeback.Create(
        []PixChargeback.PixChargeback{
            {
                Amount:      123456,
                ReferenceId: "E20018183202201201450u34sDGd19lz",
                Reason:      "fraud",
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, chargeback := range chargebacks {
        fmt.Println(chargeback.Id)
    }
}

```

### Query PixChargebacks

You can query multiple Pix chargebacks according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixChargeback "github.com/starkinfra/sdk-go/starkinfra/pixchargeback"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    chargebacks, errorChannel := PixChargeback.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case chargeback, ok := <-chargebacks:
            if !ok {
                break loop
            }
            fmt.Println(chargeback)
        }
    }
}

```

### Get a PixChargeback

After its creation, information on a Pix Chargeback may be retrieved by its.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixChargeback "github.com/starkinfra/sdk-go/starkinfra/pixchargeback"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    chargeback, err := PixChargeback.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(chargeback.Id)
}

```

### Update a PixChargeback

A received Pix Chargeback can be accepted or rejected by patching its status.
After a Pix Chargeback is patched, its status changes to closed.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixChargeback "github.com/starkinfra/sdk-go/starkinfra/pixchargeback"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var patchData = map[string]interface{}{}
    patchData["result"] = "rejected"
    patchData["rejectionReason"] = "noBalance"

    chargeback, err := PixChargeback.Update("4848592950919168", patchData, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(chargeback.Id)
}

```

### Cancel a PixChargeback

Cancel a specific Pix Chargeback using its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixChargeback "github.com/starkinfra/sdk-go/starkinfra/pixchargeback"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    chargeback, err := PixChargeback.Cancel("4848592950919168", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(chargeback.Id)
}

```

### Query PixChargeback logs

You can query Pix chargeback logs to better understand Pix chargeback life cycles.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/pixchargeback/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get a PixChargeback log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/pixchargeback/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

### Query PixDomains

Here you can list all Pix Domains registered at the Brazilian Central Bank. The Pix Domain object displays the domain
name and the QR Code domain certificates of registered Pix participants able to issue dynamic QR Codes.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixDomain "github.com/starkinfra/sdk-go/starkinfra/pixdomain"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    domains, errorChannel := PixDomain.Query(nil, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case domain, ok := <-domains:
            if !ok {
                break loop
            }
            fmt.Println(domain)
        }
    }
}

```

### Create StaticBrcodes

StaticBrcodes store account information via a BR code or an image (QR code)
that represents a PixKey and a few extra fixed parameters, such as an amount
and a reconciliation ID. They can easily be used to receive Pix transactions.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StaticBrcode "github.com/starkinfra/sdk-go/starkinfra/staticbrcode"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    brcodes, err := StaticBrcode.Create(
        []StaticBrcode.StaticBrcode{
            {
                Name:  "Tony Stark",
                KeyId: "+5511989898989",
                City:  "Rio de Janeiro",
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, brcode := range brcodes {
        fmt.Println(brcode.Id)
    }
}

```

### Query StaticBrcodes

You can query multiple StaticBrcodes according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StaticBrcode "github.com/starkinfra/sdk-go/starkinfra/staticbrcode"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    brcodes, errorChannel := StaticBrcode.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case brcode, ok := <-brcodes:
            if !ok {
                break loop
            }
            fmt.Println(brcode)
        }
    }
}

```

### Get a StaticBrcode

After its creation, information on a StaticBrcode may be retrieved by its UUID.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StaticBrcode "github.com/starkinfra/sdk-go/starkinfra/staticbrcode"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    brcode, err := StaticBrcode.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(brcode.Id)
}

```

### Create DynamicBrcodes

BR codes store information represented by Pix QR Codes, which are used to send
or receive Pix transactions in a convenient way.
DynamicBrcodes represent charges with information that can change at any time,
since all data needed for the payment is requested dynamically to an URL stored
in the BR Code. Stark Infra will receive the GET request and forward it to your
registered endpoint with a GET request containing the UUID of the BR code for
identification.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    DynamicBrcode "github.com/starkinfra/sdk-go/starkinfra/dynamicbrcode"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    brcodes, err := DynamicBrcode.Create(
        []DynamicBrcode.DynamicBrcode{
            {
                Name:       "Jamie Lannister",
                City:       "Rio de Janeiro",
                ExternalId: "my_unique_id_01",
                Type:       "instant",
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, brcode := range brcodes {
        fmt.Println(brcode.Id)
    }
}

```

### Query DynamicBrcodes

You can query multiple DynamicBrcodes according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    DynamicBrcode "github.com/starkinfra/sdk-go/starkinfra/dynamicbrcode"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    brcodes, errorChannel := DynamicBrcode.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case brcode, ok := <-brcodes:
            if !ok {
                break loop
            }
            fmt.Println(brcode)
        }
    }
}

```

### Get a DynamicBrcode

After its creation, information on a DynamicBrcode may be retrieved by its UUID.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    DynamicBrcode "github.com/starkinfra/sdk-go/starkinfra/dynamicbrcode"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    brcode, err := DynamicBrcode.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(brcode.Id)
}

```

### Verify a DynamicBrcode read

When a DynamicBrcode is read by your user, a GET request will be made to the your regitered URL to
retrieve additional information needed to complete the transaction.
Use this method to verify the authenticity of a GET request received at your registered endpoint.
If the provided digital signature does not check out with the StarkInfra public key, a
stark.exception.InvalidSignatureException will be raised.

```golang
package main

import (
    "fmt"
    "strings"
    "github.com/starkinfra/sdk-go/starkinfra"
    "github.com/starkinfra/sdk-go/starkinfra/dynamicbrcode"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    request := listen() // this is the method you made to get the events posted to your webhook endpoint

    headers := map[string]string{}
    for key, value := range request.Headers {
        headers[strings.ToLower(key)] = value
    }
    uuid := dynamicbrcode.Verify(
        request.Uuid,
        headers["digital-signature"],
        "",
        utils.ExampleProject,
    )

    fmt.Println(uuid)
}

```

### Answer to a Due DynamicBrcode read

When a Due DynamicBrcode is read by your user, a GET request containing
the BR code UUID will be made to your registered URL to retrieve additional
information needed to complete the transaction.

The GET request must be answered in the following format within 5 seconds
and with an HTTP status code 200.

```golang
package main

import (
    "strings"
    "github.com/starkinfra/sdk-go/starkinfra"
    "github.com/starkinfra/sdk-go/starkinfra/dynamicbrcode"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    request := listen() // this is the method you made to get the events posted to your webhook endpoint

    headers := map[string]string{}
    for key, value := range request.Headers {
        headers[strings.ToLower(key)] = value
    }
    uuid := dynamicbrcode.Verify(
        request.Uuid,
        headers["digital-signature"],
        "",
        utils.ExampleProject,
    )

    invoice := getMyInvoice(uuid) // you should implement this method to get the information of the BR code from its uuid

    var data = map[string]interface{}{}
    data["version"] = invoice.Version
    data["created"] = invoice.Created
    data["due"] = invoice.Due
    data["keyId"] = invoice.KeyId
    data["status"] = invoice.Status
    data["reconciliationId"] = invoice.ReconciliationId
    data["amount"] = invoice.Amount
    data["senderName"] = invoice.SenderName
    data["senderTaxId"] = invoice.SenderTaxId
    data["receiverName"] = invoice.ReceiverName
    data["receiverTaxId"] = invoice.ReceiverTaxId
    data["receiverStreetLine"] = invoice.ReceiverStreetLine
    data["receiverCity"] = invoice.ReceiverCity
    data["receiverStateCode"] = invoice.ReceiverStateCode
    data["receiverZipCode"] = invoice.ReceiverZipCode

    sendResponse( // you should also implement this method to respond the read request
        dynamicbrcode.ResponseDue(data),
    )
}

```

### Answer to an Instant DynamicBrcode read

When an Instant DynamicBrcode is read by your user, a GET request
containing the BR code UUID will be made to your registered URL to retrieve
additional information needed to complete the transaction.

The get request must be answered in the following format
within 5 seconds and with an HTTP status code 200.

```golang
package main

import (
    "strings"
    "github.com/starkinfra/sdk-go/starkinfra"
    "github.com/starkinfra/sdk-go/starkinfra/dynamicbrcode"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    request := listen() // this is the method you made to get the events posted to your webhook endpoint

    headers := map[string]string{}
    for key, value := range request.Headers {
        headers[strings.ToLower(key)] = value
    }
    uuid := dynamicbrcode.Verify(
        request.Uuid,
        headers["digital-signature"],
        "",
        utils.ExampleProject,
    )

    invoice := getMyInvoice(uuid) // you should implement this method to get the information of the BR code from its uuid

    var data = map[string]interface{}{}
    data["version"] = invoice.Version
    data["created"] = invoice.Created
    data["keyId"] = invoice.KeyId
    data["status"] = invoice.Status
    data["reconciliationId"] = invoice.ReconciliationId
    data["amount"] = invoice.Amount
    data["cashierType"] = invoice.CashierType
    data["cashierBankCode"] = invoice.CashierBankCode
    data["cashAmount"] = invoice.CashAmount

    sendResponse( // you should also implement this method to respond the read request
        dynamicbrcode.ResponseInstant(data),
    )
}

```

## Create BrcodePreviews

You can create BrcodePreviews to preview BR Codes before paying them.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    BrcodePreview "github.com/starkinfra/sdk-go/starkinfra/brcodepreview"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    previews, err := BrcodePreview.Create(
        []BrcodePreview.BrcodePreview{
            {
				Id: "00020126420014br.gov.bcb.pix0120nedstark@hotmail.com52040000530398654075000.005802BR5909Ned Stark6014Rio de Janeiro621605126674869738606304FF71", 
				PayerId: "123.456.78-90",
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, preview := range previews {
        fmt.Println(preview.Id)
    }
}

```

## STR

The STR resources move money through the Brazilian Central Bank's reserve transfer system. The SDK sends what you give
it and the API validates it. Dates in the filters are strings in the format `"2022-01-01"` and lists are `[]string`.

### Create StrTedRequests

You can send TEDs to any institution registered at the Central Bank. Outbound requests are created with status "created" and queued for delivery to STR.

**Note**: only a 400 whose body carries the API's error codes is a refusal. `inputError`, `internalServerError` and
`unknownError` (and any response the SDK cannot decode) leave the outcome unknown: repeat the call with the same
`ExternalId`. `repeatedExternalId` on a retry means the entity already exists, so never create it again with another
`ExternalId`: query with `externalIds` set to the batch's `ExternalId`s and resend only the ones that are missing.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrTedRequest "github.com/starkinfra/sdk-go/starkinfra/strtedrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    requests, err := StrTedRequest.Create(
        []StrTedRequest.StrTedRequest{
            {
                Amount:                150000,
                ExternalId:            "my-ted-1",
                SenderAccountNumber:   "76543-8",
                SenderBranchCode:      "1234",
                SenderAccountType:     "checking",
                SenderName:            "Jamie Lannister",
                SenderTaxId:           "012.345.678-90",
                ReceiverBankCode:      "341",
                ReceiverAccountNumber: "12345-6",
                ReceiverBranchCode:    "0001",
                ReceiverAccountType:   "checking",
                ReceiverName:          "Arya Stark",
                ReceiverTaxId:         "123.456.789-09",
                Description:           "Invoice 1234",
                Tags:                  []string{"invoice-1234"},
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, request := range requests {
        fmt.Println(request.Id)
    }
}

```

### Query StrTedRequests

You can query multiple TED requests according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrTedRequest "github.com/starkinfra/sdk-go/starkinfra/strtedrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15
    params["status"] = []string{"success"}

    requests, errorChannel := StrTedRequest.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case request, ok := <-requests:
            if !ok {
                break loop
            }
            fmt.Println(request)
        }
    }
}

```

### Get a StrTedRequest

After its creation, information on a TED request may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrTedRequest "github.com/starkinfra/sdk-go/starkinfra/strtedrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    request, err := StrTedRequest.Get("5155165527080960", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(request.Id)
}

```

### Query StrTedRequest logs

Every change of a StrTedRequest creates a log with the type of the event, the snapshot of the entity at that moment and the errors reported for it.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/strtedrequest/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get a StrTedRequest log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/strtedrequest/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5718398139318272", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

### Create StrTedReversals

You can reverse, fully or partially, a TED your institution received. The original operation is identified by its `EndToEndId`.

**Note**: only a 400 whose body carries the API's error codes is a refusal. `inputError`, `internalServerError` and
`unknownError` (and any response the SDK cannot decode) leave the outcome unknown: repeat the call with the same
`ExternalId`. `repeatedExternalId` on a retry means the entity already exists, so never create it again with another
`ExternalId`: query with `externalIds` set to the batch's `ExternalId`s and resend only the ones that are missing.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrTedReversal "github.com/starkinfra/sdk-go/starkinfra/strtedreversal"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    reversals, err := StrTedReversal.Create(
        []StrTedReversal.StrTedReversal{
            {
                Amount:      150000,
                ExternalId:  "my-reversal-1",
                EndToEndId:  "STR20220101000000001",
                Reason:      "invalidAccount",
                Description: "Wrong account",
                Tags:        []string{"reversals"},
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, reversal := range reversals {
        fmt.Println(reversal.Id)
    }
}

```

### Query StrTedReversals

You can query multiple TED reversals according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrTedReversal "github.com/starkinfra/sdk-go/starkinfra/strtedreversal"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15
    params["status"] = []string{"success"}

    reversals, errorChannel := StrTedReversal.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case reversal, ok := <-reversals:
            if !ok {
                break loop
            }
            fmt.Println(reversal)
        }
    }
}

```

### Get a StrTedReversal

After its creation, information on a TED reversal may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrTedReversal "github.com/starkinfra/sdk-go/starkinfra/strtedreversal"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    reversal, err := StrTedReversal.Get("6280549418565632", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(reversal.Id)
}

```

### Query StrTedReversal logs

Every change of a StrTedReversal creates a log with the type of the event, the snapshot of the entity at that moment and the errors reported for it.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/strtedreversal/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get a StrTedReversal log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/strtedreversal/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5718398139318272", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

### Create StrInternalRequests

You can move funds between your own treasury accounts at the Central Bank: electronic, settlement and instant. The sender and receiver account types must be different.

**Note**: only a 400 whose body carries the API's error codes is a refusal. `inputError`, `internalServerError` and
`unknownError` (and any response the SDK cannot decode) leave the outcome unknown: repeat the call with the same
`ExternalId`. `repeatedExternalId` on a retry means the entity already exists, so never create it again with another
`ExternalId`: query with `externalIds` set to the batch's `ExternalId`s and resend only the ones that are missing.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrInternalRequest "github.com/starkinfra/sdk-go/starkinfra/strinternalrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    requests, err := StrInternalRequest.Create(
        []StrInternalRequest.StrInternalRequest{
            {
                Amount:              100000,
                ExternalId:          "my-internal-1",
                SenderAccountType:   "settlement",
                ReceiverAccountType: "instant",
                Description:         "Fund instant account",
                Tags:                []string{"treasury"},
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, request := range requests {
        fmt.Println(request.Id)
    }
}

```

### Query StrInternalRequests

You can query multiple internal requests according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrInternalRequest "github.com/starkinfra/sdk-go/starkinfra/strinternalrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15
    params["status"] = []string{"success"}

    requests, errorChannel := StrInternalRequest.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case request, ok := <-requests:
            if !ok {
                break loop
            }
            fmt.Println(request)
        }
    }
}

```

### Get a StrInternalRequest

After its creation, information on an internal request may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrInternalRequest "github.com/starkinfra/sdk-go/starkinfra/strinternalrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    request, err := StrInternalRequest.Get("4786893418053632", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(request.Id)
}

```

### Query StrInternalRequest logs

Every change of a StrInternalRequest creates a log with the type of the event, the snapshot of the entity at that moment and the errors reported for it.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/strinternalrequest/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get a StrInternalRequest log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/strinternalrequest/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5718398139318272", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

### Create StrExternalRequests

You can move funds between your settlement account at the Central Bank and a client account held at another institution.

**Note**: in the request, `BankCode` is the destination institution. On the returned entity it is your own ISPB and the destination is in `ReceiverBankCode`, so never rebuild a request from a returned entity's `BankCode`.

**Note**: only a 400 whose body carries the API's error codes is a refusal. `inputError`, `internalServerError` and
`unknownError` (and any response the SDK cannot decode) leave the outcome unknown: repeat the call with the same
`ExternalId`. `repeatedExternalId` on a retry means the entity already exists, so never create it again with another
`ExternalId`: query with `externalIds` set to the batch's `ExternalId`s and resend only the ones that are missing.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrExternalRequest "github.com/starkinfra/sdk-go/starkinfra/strexternalrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    requests, err := StrExternalRequest.Create(
        []StrExternalRequest.StrExternalRequest{
            {
                Amount:        500000,
                ExternalId:    "my-external-1",
                BankCode:      "341",
                AccountNumber: "12345-6",
                BranchCode:    "0001",
                AccountType:   "checking",
                Name:          "Stark Bank S.A.",
                TaxId:         "20.018.183/0001-80",
                Description:   "Treasury withdrawal",
                Tags:          []string{"treasury"},
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, request := range requests {
        fmt.Println(request.Id)
    }
}

```

### Query StrExternalRequests

You can query multiple external requests according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrExternalRequest "github.com/starkinfra/sdk-go/starkinfra/strexternalrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15
    params["status"] = []string{"success"}

    requests, errorChannel := StrExternalRequest.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case request, ok := <-requests:
            if !ok {
                break loop
            }
            fmt.Println(request)
        }
    }
}

```

### Get a StrExternalRequest

After its creation, information on an external request may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrExternalRequest "github.com/starkinfra/sdk-go/starkinfra/strexternalrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    request, err := StrExternalRequest.Get("6613931466260480", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(request.Id)
}

```

### Query StrExternalRequest logs

Every change of a StrExternalRequest creates a log with the type of the event, the snapshot of the entity at that moment and the errors reported for it.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/strexternalrequest/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get a StrExternalRequest log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/strexternalrequest/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5718398139318272", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

### Create StrInstitutionRequests

You can transfer funds from your settlement account directly to another participant's account, for an operational reason.

**Note**: in the request, `BankCode` is the destination institution. On the returned entity it is your own ISPB and the destination is in `ReceiverBankCode`, so never rebuild a request from a returned entity's `BankCode`.

**Note**: only a 400 whose body carries the API's error codes is a refusal. `inputError`, `internalServerError` and
`unknownError` (and any response the SDK cannot decode) leave the outcome unknown: repeat the call with the same
`ExternalId`. `repeatedExternalId` on a retry means the entity already exists, so never create it again with another
`ExternalId`: query with `externalIds` set to the batch's `ExternalId`s and resend only the ones that are missing.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrInstitutionRequest "github.com/starkinfra/sdk-go/starkinfra/strinstitutionrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    requests, err := StrInstitutionRequest.Create(
        []StrInstitutionRequest.StrInstitutionRequest{
            {
                Amount:           2500000,
                ExternalId:       "my-institution-1",
                BankCode:         "341",
                Reason:           "settlementCorrection",
                ReconciliationId: "adj-0001",
                Description:      "Settlement adjustment",
                Tags:             []string{"settlement"},
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, request := range requests {
        fmt.Println(request.Id)
    }
}

```

### Query StrInstitutionRequests

You can query multiple institution requests according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrInstitutionRequest "github.com/starkinfra/sdk-go/starkinfra/strinstitutionrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15
    params["status"] = []string{"success"}

    requests, errorChannel := StrInstitutionRequest.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case request, ok := <-requests:
            if !ok {
                break loop
            }
            fmt.Println(request)
        }
    }
}

```

### Get a StrInstitutionRequest

After its creation, information on an institution request may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrInstitutionRequest "github.com/starkinfra/sdk-go/starkinfra/strinstitutionrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    request, err := StrInstitutionRequest.Get("5436617009618944", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(request.Id)
}

```

### Query StrInstitutionRequest logs

Every change of a StrInstitutionRequest creates a log with the type of the event, the snapshot of the entity at that moment and the errors reported for it.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/strinstitutionrequest/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get a StrInstitutionRequest log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/strinstitutionrequest/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5718398139318272", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

### Create StrInstitutionReversals

You can reverse, fully or partially, an institution request your institution received. The original operation is identified by its `EndToEndId`.

**Note**: only a 400 whose body carries the API's error codes is a refusal. `inputError`, `internalServerError` and
`unknownError` (and any response the SDK cannot decode) leave the outcome unknown: repeat the call with the same
`ExternalId`. `repeatedExternalId` on a retry means the entity already exists, so never create it again with another
`ExternalId`: query with `externalIds` set to the batch's `ExternalId`s and resend only the ones that are missing.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrInstitutionReversal "github.com/starkinfra/sdk-go/starkinfra/strinstitutionreversal"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    reversals, err := StrInstitutionReversal.Create(
        []StrInstitutionReversal.StrInstitutionReversal{
            {
                Amount:      1000000,
                ExternalId:  "my-institution-reversal-1",
                EndToEndId:  "STR20220101000000011",
                Reason:      "duplicatedAmount",
                Description: "Duplicated transfer",
                Tags:        []string{"reversals"},
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, reversal := range reversals {
        fmt.Println(reversal.Id)
    }
}

```

### Query StrInstitutionReversals

You can query multiple institution reversals according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrInstitutionReversal "github.com/starkinfra/sdk-go/starkinfra/strinstitutionreversal"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15
    params["status"] = []string{"success"}

    reversals, errorChannel := StrInstitutionReversal.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case reversal, ok := <-reversals:
            if !ok {
                break loop
            }
            fmt.Println(reversal)
        }
    }
}

```

### Get a StrInstitutionReversal

After its creation, information on an institution reversal may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrInstitutionReversal "github.com/starkinfra/sdk-go/starkinfra/strinstitutionreversal"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    reversal, err := StrInstitutionReversal.Get("4876913460117504", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(reversal.Id)
}

```

### Query StrInstitutionReversal logs

Every change of a StrInstitutionReversal creates a log with the type of the event, the snapshot of the entity at that moment and the errors reported for it.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/strinstitutionreversal/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get a StrInstitutionReversal log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/strinstitutionreversal/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5718398139318272", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

### Create StrJudicialRequests

You can settle a judicial deposit ordered by a court decision.

**Note**: only a 400 whose body carries the API's error codes is a refusal. `inputError`, `internalServerError` and
`unknownError` (and any response the SDK cannot decode) leave the outcome unknown: repeat the call with the same
`ExternalId`. `repeatedExternalId` on a retry means the entity already exists, so never create it again with another
`ExternalId`: query with `externalIds` set to the batch's `ExternalId`s and resend only the ones that are missing.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrJudicialRequest "github.com/starkinfra/sdk-go/starkinfra/strjudicialrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    requests, err := StrJudicialRequest.Create(
        []StrJudicialRequest.StrJudicialRequest{
            {
                Amount:              3200000,
                ExternalId:          "my-judicial-1",
                ReconciliationId:    "0001234567890",
                SenderName:          "Jamie Lannister",
                SenderTaxId:         "012.345.678-90",
                ReceiverBankCode:    "001",
                SenderAccountNumber: "76543-8",
                SenderBranchCode:    "1234",
                SenderAccountType:   "checking",
                Description:         "Court order 0001234",
                Tags:                []string{"court-order"},
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, request := range requests {
        fmt.Println(request.Id)
    }
}

```

### Query StrJudicialRequests

You can query multiple judicial requests according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrJudicialRequest "github.com/starkinfra/sdk-go/starkinfra/strjudicialrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15
    params["status"] = []string{"success"}

    requests, errorChannel := StrJudicialRequest.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case request, ok := <-requests:
            if !ok {
                break loop
            }
            fmt.Println(request)
        }
    }
}

```

### Get a StrJudicialRequest

After its creation, information on a judicial request may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrJudicialRequest "github.com/starkinfra/sdk-go/starkinfra/strjudicialrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    request, err := StrJudicialRequest.Get("4520103478542336", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(request.Id)
}

```

### Query StrJudicialRequest logs

Every change of a StrJudicialRequest creates a log with the type of the event, the snapshot of the entity at that moment and the errors reported for it.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/strjudicialrequest/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get a StrJudicialRequest log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/strjudicialrequest/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5718398139318272", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

### Create StrBacenPayments

You can pay a charge issued by the BCB to your institution, identified by the `EndToEndId` of the StrBacenPaymentRequest. The `ExternalId` must be unique per participant.

**Note**: only a 400 whose body carries the API's error codes is a refusal. `inputError`, `internalServerError` and
`unknownError` (and any response the SDK cannot decode) leave the outcome unknown: repeat the call with the same
`ExternalId`. `repeatedExternalId` on a retry means the entity already exists, so never create it again with another
`ExternalId`: query with `externalIds` set to the batch's `ExternalId`s and resend only the ones that are missing.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrBacenPayment "github.com/starkinfra/sdk-go/starkinfra/strbacenpayment"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    payments, err := StrBacenPayment.Create(
        []StrBacenPayment.StrBacenPayment{
            {
                Amount:             12050,
                OriginalEndToEndId: "SLB20220101000000007",
                ExternalId:         "my-bacen-payment-1",
                Description:        "STR fee",
                Tags:               []string{"fees"},
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, payment := range payments {
        fmt.Println(payment.Id)
    }
}

```

### Query StrBacenPayments

You can query multiple Bacen payments according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrBacenPayment "github.com/starkinfra/sdk-go/starkinfra/strbacenpayment"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15
    params["status"] = []string{"success"}

    payments, errorChannel := StrBacenPayment.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case payment, ok := <-payments:
            if !ok {
                break loop
            }
            fmt.Println(payment)
        }
    }
}

```

### Get a StrBacenPayment

After its creation, information on a Bacen payment may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrBacenPayment "github.com/starkinfra/sdk-go/starkinfra/strbacenpayment"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    payment, err := StrBacenPayment.Get("6755684520968192", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(payment.Id)
}

```

### Query StrBacenPayment logs

Every change of a StrBacenPayment creates a log with the type of the event, the snapshot of the entity at that moment and the errors reported for it.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/strbacenpayment/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get a StrBacenPayment log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/strbacenpayment/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5718398139318272", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

### Query StrBacenPaymentRequests

You can query the charges the BCB issued to your institution according to filters. The resource is read only: the charges arrive from the BCB, and you pay them with StrBacenPayment.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrBacenPaymentRequest "github.com/starkinfra/sdk-go/starkinfra/strbacenpaymentrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15
    params["status"] = []string{"created"}

    requests, errorChannel := StrBacenPaymentRequest.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case request, ok := <-requests:
            if !ok {
                break loop
            }
            fmt.Println(request)
        }
    }
}

```

### Get a StrBacenPaymentRequest

Information on a Bacen payment request may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrBacenPaymentRequest "github.com/starkinfra/sdk-go/starkinfra/strbacenpaymentrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    request, err := StrBacenPaymentRequest.Get("5981626624917504", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(request.Id)
}

```

### Query StrBacenPaymentRequest logs

Every change of a StrBacenPaymentRequest creates a log with the type of the event, the snapshot of the entity at that moment and the errors reported for it.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/strbacenpaymentrequest/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get a StrBacenPaymentRequest log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/strbacenpaymentrequest/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5718398139318272", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

### Query StrBalances

You can query the current balance of your settlement and electronic accounts at the BCB. The resource is read only, and the route is not paginated: it always returns every account at once.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrBalance "github.com/starkinfra/sdk-go/starkinfra/strbalance"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    balances, errorChannel := StrBalance.Query(nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case balance, ok := <-balances:
            if !ok {
                break loop
            }
            fmt.Println(balance)
        }
    }
}

```

### Query StrNotifications

You can query the operational events STR published to your institution, such as the opening and closing of the session or a published balance. The resource is read only. The `referenceDate`, `after` and `before` filters are strings in the format `"2022-01-01"`.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrNotification "github.com/starkinfra/sdk-go/starkinfra/strnotification"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15
    params["types"] = []string{"strOpen", "strClose"}
    params["referenceDate"] = "2022-01-01"

    notifications, errorChannel := StrNotification.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case notification, ok := <-notifications:
            if !ok {
                break loop
            }
            fmt.Println(notification)
        }
    }
}

```

### Get a StrNotification

Information on a notification may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrNotification "github.com/starkinfra/sdk-go/starkinfra/strnotification"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    notification, err := StrNotification.Get("4644337115725824", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(notification.Id)
}

```

### Create a StrStatement

A statement reports one of your treasury accounts at the BCB over a time window on a single movement date. It is created with status `created` and filled asynchronously. The Core does not convert times to UTC: pass `After` and `Before` in `time.UTC`. A midnight value is sent as the date alone and any other time with its own clock and microseconds followed by a literal `+00:00` (`time.Now().UTC()` goes out as `.123456+00:00`). The API checks the window. After a failure that is not a 400 refusal, query the statements before creating again.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrStatement "github.com/starkinfra/sdk-go/starkinfra/strstatement"
    "github.com/starkinfra/sdk-go/tests/utils"
    "time"
)

func main() {

    starkinfra.User = utils.ExampleProject

    after := time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC)
    before := time.Date(2022, 1, 1, 23, 59, 59, 0, time.UTC)

    statement, err := StrStatement.Create(
        StrStatement.StrStatement{
            Type:   "settlement",
            After:  &after,
            Before: &before,
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(statement.Id)
}

```

### Query StrStatements

You can query the statements you requested, most recent first. The route has no filter besides `limit`. The balances are only meaningful when the status is `success`.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrStatement "github.com/starkinfra/sdk-go/starkinfra/strstatement"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 10

    statements, errorChannel := StrStatement.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case statement, ok := <-statements:
            if !ok {
                break loop
            }
            fmt.Println(statement)
        }
    }
}

```

### Get a StrStatement

Information on a statement may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrStatement "github.com/starkinfra/sdk-go/starkinfra/strstatement"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    statement, err := StrStatement.Get("9902000000000001", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(statement.Id)
}

```

### Get a StrStatement .csv file

Once the status of a statement is `success`, you can download every chunk concatenated into a single .csv file. The bytes are returned as received: gzip-compressed as the API serves them, unless the response carries `Content-Encoding: gzip`, in which case Go's HTTP transport decompresses it first.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrStatement "github.com/starkinfra/sdk-go/starkinfra/strstatement"
    "github.com/starkinfra/sdk-go/tests/utils"
    "os"
)

func main() {

    starkinfra.User = utils.ExampleProject

    csv, err := StrStatement.Csv("9902000000000001", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    // the bytes are gzip unless Go's transport already decoded them (the response carried Content-Encoding: gzip)
    os.WriteFile("str-statement-9902000000000001.csv.gz", csv, 0666)
}

```

### Get a StrStatement chunk

A statement is split into chunks, numbered from 1 up to its `ChunkCount`. To download one of them, run:

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrStatement "github.com/starkinfra/sdk-go/starkinfra/strstatement"
    "github.com/starkinfra/sdk-go/tests/utils"
    "os"
)

func main() {

    starkinfra.User = utils.ExampleProject

    chunk, err := StrStatement.Chunk("9902000000000001", 1, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    // the bytes are gzip unless Go's transport already decoded them (the response carried Content-Encoding: gzip)
    os.WriteFile("str-statement-9902000000000001-chunk-1.csv.gz", chunk, 0666)
}

```

### Create a StrInternalRequestScheduler

You can register at the Central Bank an automatic movement of funds between your treasury accounts. Each institution holds a single scheduler: the API rejects the call if one already exists or is still being registered. For each account (settlement and electronic) send either the percentage (a string) or the amount (in cents), never both. The SDK does not check it: the API does.

**Note**: only a 400 whose body carries the API's error codes is a refusal. `inputError`, `internalServerError` and `unknownError` (and any response the SDK cannot decode) leave the outcome unknown. There is no `ExternalId`: before calling again, query the schedulers. The scheduler is created with status `created` and changes only reflect on it once the Central Bank confirms them: follow the logs. A scheduler read from the API returns the unused side as `""` and `0`; with `omitempty`, sending it again to `Create` does not carry them.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrInternalRequestScheduler "github.com/starkinfra/sdk-go/starkinfra/strinternalrequestscheduler"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    scheduler, err := StrInternalRequestScheduler.Create(
        StrInternalRequestScheduler.StrInternalRequestScheduler{
            SettlementPercentage: "80",
            ElectronicAmount:     1000000,
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(scheduler.Id)
}

```

### Query StrInternalRequestSchedulers

You can query the schedulers of your institution according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrInternalRequestScheduler "github.com/starkinfra/sdk-go/starkinfra/strinternalrequestscheduler"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15
    params["status"] = []string{"active"}

    schedulers, errorChannel := StrInternalRequestScheduler.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case scheduler, ok := <-schedulers:
            if !ok {
                break loop
            }
            fmt.Println(scheduler)
        }
    }
}

```

### Get a StrInternalRequestScheduler

After its creation, information on a scheduler may be retrieved by its id. The API refuses the request while the scheduler is `created` or while an update is pending: follow it through the query and the logs meanwhile.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrInternalRequestScheduler "github.com/starkinfra/sdk-go/starkinfra/strinternalrequestscheduler"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    scheduler, err := StrInternalRequestScheduler.Get("5629499534213120", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(scheduler.Id)
}

```

### Update a StrInternalRequestScheduler

The update replaces the whole configuration: send every key you want to keep, because a key you leave out is removed from the scheduler. The map is sent as it is: a `nil` value is dropped, `""` and `0` are sent, and the Core rewrites RFC 3339 text in the values (midnight becomes the date alone, any other time gets a literal `+00:00`). Put only the value in use for each account, never both.

**Note**: the change is queued to the Central Bank and takes effect only once it confirms; follow it through the logs. The API refuses the update while the scheduler is `created` and while a previous update is pending. There is no `ExternalId`: after an unknown error, look for an `updating` log of the scheduler created after your call and whose snapshot carries the configuration you sent, before calling again. A refusal because an update is pending can mean your earlier call was accepted.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrInternalRequestScheduler "github.com/starkinfra/sdk-go/starkinfra/strinternalrequestscheduler"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    scheduler, err := StrInternalRequestScheduler.Update(
        "5629499534213120",
        map[string]interface{}{
            "settlementPercentage": "50",
            "electronicAmount":     1000000,
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(scheduler.Status)
}

```

### Query StrInternalRequestScheduler logs

Every change of a StrInternalRequestScheduler creates a log with the type of the event, the snapshot of the scheduler at that moment and the errors reported for it.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/strinternalrequestscheduler/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15
    params["schedulerIds"] = []string{"5629499534213120"}

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get a StrInternalRequestScheduler log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/strinternalrequestscheduler/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5718398139318272", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

### Create BacenUserPermissionHolmes

You can ask the Central Bank which permissions a tax id holds. The query is created with status `created` and resolved asynchronously: the answer lands in `Status`, `Result` and `Permissions`.

**Note**: only a 400 whose body carries the API's error codes is a refusal. `inputError`, `internalServerError` and `unknownError` (and any response the SDK cannot decode) leave the outcome unknown. There is no `ExternalId`: send a tag unique to each call and query by it before calling again.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    BacenUserPermissionHolmes "github.com/starkinfra/sdk-go/starkinfra/bacenuserpermissionholmes"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    holmes, err := BacenUserPermissionHolmes.Create(
        []BacenUserPermissionHolmes.BacenUserPermissionHolmes{
            {
                TaxId: "012.345.678-90",
                Tags:  []string{"onboarding-check-0001"},
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, entity := range holmes {
        fmt.Println(entity.Id)
    }
}

```

### Query BacenUserPermissionHolmes

You can query multiple permission queries according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    BacenUserPermissionHolmes "github.com/starkinfra/sdk-go/starkinfra/bacenuserpermissionholmes"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15
    params["tags"] = []string{"onboarding-check-0001"}

    holmes, errorChannel := BacenUserPermissionHolmes.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case entity, ok := <-holmes:
            if !ok {
                break loop
            }
            fmt.Println(entity)
        }
    }
}

```

### Get a BacenUserPermissionHolmes

After its creation, information on a permission query may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    BacenUserPermissionHolmes "github.com/starkinfra/sdk-go/starkinfra/bacenuserpermissionholmes"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    holmes, err := BacenUserPermissionHolmes.Get("5203062548709376", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(holmes.Id)
}

```

### Query BacenUserPermissionHolmes logs

Every change of a BacenUserPermissionHolmes creates a log with the type of the event, the snapshot of the permission query at that moment and the errors reported for it.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/bacenuserpermissionholmes/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15
    params["holmesIds"] = []string{"5203062548709376"}

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get a BacenUserPermissionHolmes log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/bacenuserpermissionholmes/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5718398139318272", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

### Query StrInstitutions

You can query the institutions registered as STR participants at the BCB. The resource is read only, and the route is not paginated: one call returns the matching institutions up to `limit`, which accepts up to 10000. Without `limit` the API's default applies, so pass it to get the whole list. The filters are `limit` (int), `codes` and `ispbs` (`[]string`) and `search` (string).

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    StrInstitution "github.com/starkinfra/sdk-go/starkinfra/strinstitution"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    institutions, errorChannel := StrInstitution.Query(map[string]interface{}{
        "limit": 10000,
        "codes": []string{"341", "237"},
    }, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case institution, ok := <-institutions:
            if !ok {
                break loop
            }
            fmt.Println(institution)
        }
    }
}

```

## Ledger

Ledgers are used to track the balance of a given amount by inserting LedgerTransactions to them.
They can represent a bank account, a digital wallet, an inventory product, etc.

### Create Ledgers

Send a slice of Ledger structs for creation in the Stark Infra API.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Ledger "github.com/starkinfra/sdk-go/starkinfra/ledger"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    ledgers, err := Ledger.Create(
        []Ledger.Ledger{
            {
                ExternalId: "my-internal-id-123456",
                Tags:       []string{"account/123", "savings"},
                Rules: []Ledger.Rule{
                    {
                        Key:   "minimumBalance",
                        Value: 0,
                    },
                },
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, ledger := range ledgers {
        fmt.Println(ledger.Id)
    }
}

```

### Query Ledgers

You can query multiple Ledgers according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Ledger "github.com/starkinfra/sdk-go/starkinfra/ledger"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["after"] = "2020-01-01"
    params["before"] = "2020-03-01"

    ledgers, errorChannel := Ledger.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case ledger, ok := <-ledgers:
            if !ok {
                break loop
            }
            fmt.Println(ledger)
        }
    }
}

```

### Get a Ledger

After its creation, information on a Ledger may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Ledger "github.com/starkinfra/sdk-go/starkinfra/ledger"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    ledger, err := Ledger.Get("5155165527080960", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(ledger.Id)
}

```

### Update a Ledger

Update a Ledger by passing its id to change its rules, tags or metadata.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Ledger "github.com/starkinfra/sdk-go/starkinfra/ledger"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var patchData = map[string]interface{}{}
    patchData["tags"] = []string{"account/123", "updated"}

    ledger, err := Ledger.Update("5155165527080960", patchData, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(ledger.Id)
}

```

### Query Ledger logs

You can query Ledger logs to better understand Ledger life cycles.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    LedgerLog "github.com/starkinfra/sdk-go/starkinfra/ledger/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 50

    logs, errorChannel := LedgerLog.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get a Ledger log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    LedgerLog "github.com/starkinfra/sdk-go/starkinfra/ledger/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := LedgerLog.Get("5155165527080960", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

### Create LedgerTransactions

Send a slice of LedgerTransaction structs to move amounts in and out of a Ledger.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    LedgerTransaction "github.com/starkinfra/sdk-go/starkinfra/ledgertransaction"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    transactions, err := LedgerTransaction.Create(
        []LedgerTransaction.LedgerTransaction{
            {
                Amount:     11234,
                LedgerId:   "5656565656565656",
                ExternalId: "my-internal-id-123456",
                Source:     "bank-transfer/123",
                Tags:       []string{"transfer/123", "savings"},
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, transaction := range transactions {
        fmt.Println(transaction.Id)
    }
}

```

### Query LedgerTransactions

You can query multiple LedgerTransactions according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    LedgerTransaction "github.com/starkinfra/sdk-go/starkinfra/ledgertransaction"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["ledgerId"] = "5656565656565656"
    params["after"] = "2020-01-01"
    params["before"] = "2020-03-01"

    transactions, errorChannel := LedgerTransaction.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case transaction, ok := <-transactions:
            if !ok {
                break loop
            }
            fmt.Println(transaction)
        }
    }
}

```

### Get a LedgerTransaction

After its creation, information on a LedgerTransaction may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    LedgerTransaction "github.com/starkinfra/sdk-go/starkinfra/ledgertransaction"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    transaction, err := LedgerTransaction.Get("5155165527080960", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(transaction.Id)
}

```

## Lending

If you want to establish a lending operation, you can use Stark Infra to
create a CCB contract. This will enable your business to lend money without
requiring a banking license, as long as you use a Credit Fund
or Securitization company.

The required steps to initiate the operation are:

1. Have funds in your Credit Fund or Securitization account
2. Request the creation of an [Identity Check](#create-individualidentities)
   for the credit receiver (make sure you have their documents and express authorization)
3. (Optional) Create a [Credit Simulation](#create-creditpreviews)
   with the desired installment plan to display information for the credit receiver
4. Create a [Credit Note](#create-creditnotes)
   with the desired installment plan

### Create CreditNotes

For lending operations, you can create a CreditNote to generate a CCB contract.

Note that you must have recently created an identity check for that same Tax ID before
being able to create a credit operation for them.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    CreditNote "github.com/starkinfra/sdk-go/starkinfra/creditnote"
    Invoice "github.com/starkinfra/sdk-go/starkinfra/creditnote/invoice"
    CreditSigner "github.com/starkinfra/sdk-go/starkinfra/creditsigner"
    "github.com/starkinfra/sdk-go/tests/utils"
    "math/rand"
    "time"
)

func main() {

    starkinfra.User = utils.ExampleProject

    scheduled := time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day(), 0, 0, 0, 0, time.UTC)

    notes, err := CreditNote.Create(
        []CreditNote.CreditNote{
            {
                TemplateId:    "5706627130851328",
                Name:          "Jamie Lannister",
                TaxId:         "012.345.678-90",
                NominalAmount: rand.Intn(100000 - 1),
                Scheduled:     &scheduled,
                Invoices: []Invoice.Invoice{
                    {
                        Due:    "2023-01-12",
                        Amount: rand.Intn(100000 - 1),
                    },
                },
                Payment: CreditNote.Transfer{
                    BranchCode:    "1234",
                    BankCode:      "00000000",
                    AccountNumber: "129340-1",
                    Name:          "Jaime Lannister",
                    TaxId:         "012.345.678-90",
                },
                Signers: []CreditSigner.CreditSigner{
                    {
                        Name:    "Jaime Lannister",
                        Contact: "jaime.lannister@gmail.com",
                        Method:  "link",
                    },
                },
                Rules: []CreditNote.Rule{
                    {
                        Key:   "invoiceCreationMode",
                        Value: "scheduled",
                    },
                },
                ExternalId:  "1234",
                StreetLine1: "Rua ABC",
                StreetLine2: "Ap 123",
                District:    "Jardim Paulista",
                City:        "São Paulo",
                StateCode:   "SP",
                ZipCode:     "01234-567",
                PaymentType: "transfer",
                TemplateReplacements: CreditNote.TemplateReplacements{
                    "guarantorName":    "Jon Snow",
                    "guarantorTaxId":   "012.345.678-90",
                    "guarantorAddress": "Av. Paulista, 200 - Bela Vista - Sao Paulo, SP",
                },
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, note := range notes {
        fmt.Println(note.Id)
    }
}

```

**Note**: Instead of using CreditNote objects, you can also pass each element in dictionary format

**Note**: TemplateReplacements is optional and its keys depend on your contract template. It is a `CreditNote.TemplateReplacements`, a named `map[string]interface{}`: a plain `map[string]interface{}` is still assignable to it. The SDK passes every key, at any level, through strcase.ToLowerCamel, which reads the key byte by byte and keeps only ASCII letters and digits: any other byte is discarded, including every non-ASCII letter (ex: "endereçoAvalista" is sent as "endereoAvalista") and ASCII punctuation (ex: "cpf/cnpj" is sent as "cpfcnpj", without capitalizing the next letter). Only "_", "-", "." and space capitalize the next letter when removed (ex: "guarantor-tax.id" is sent as "guarantorTaxId"). The letter after a digit is also capitalized ("avalista2nome" is sent as "avalista2Nome") and the first character is lowercased ("CPFAvalista" is sent as "cPFAvalista"). Use the placeholder name in ASCII lowerCamelCase, with letters and digits only. Keys with nil values are not sent. The SDK also rewrites string values in RFC3339 date format (ex.: "2026-01-02T00:00:00Z" is sent as "2026-01-02") and numbers go through float64 (precision is lost above 2^53), so send placeholders as strings that do not look like an RFC3339 date or a large number.

### Query CreditNotes

You can query multiple credit notes according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    CreditNote "github.com/starkinfra/sdk-go/starkinfra/creditnote"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    notes, errorChannel := CreditNote.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case note, ok := <-notes:
            if !ok {
                break loop
            }
            fmt.Println(note)
        }
    }
}

```

### Get a CreditNote

After its creation, information on a credit note may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    CreditNote "github.com/starkinfra/sdk-go/starkinfra/creditnote"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    note, err := CreditNote.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(note.Id)
}

```

### Cancel a CreditNote

You can cancel a credit note if it has not been signed yet.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    CreditNote "github.com/starkinfra/sdk-go/starkinfra/creditnote"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    note, err := CreditNote.Cancel("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(note.Id)
}

```

### Retrieve CCB disbursement pdf file

To retrieve the CCB disbursement pdf file, use the `CreditNote.Pdf` function with a CreditNote id. The pdf is not available for canceled CreditNotes.

```golang
package main

import (
    "fmt"
    "os"
    "github.com/starkinfra/sdk-go/starkinfra"
    CreditNote "github.com/starkinfra/sdk-go/starkinfra/creditnote"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    pdf, err := CreditNote.Pdf("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
        return
    }

    errFile := os.WriteFile("credit_note.pdf", pdf, 0666)
    if errFile != nil {
        fmt.Println(errFile)
    }
}

```

### Retrieve CCB disbursement payment pdf file

To retrieve the CCB disbursement payment pdf file, use the `CreditNote.Payment` function with the id of a CreditNote in status `success`.

```golang
package main

import (
    "fmt"
    "os"
    "github.com/starkinfra/sdk-go/starkinfra"
    CreditNote "github.com/starkinfra/sdk-go/starkinfra/creditnote"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    pdf, err := CreditNote.Payment("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
        return
    }

    errFile := os.WriteFile("credit_note_payment.pdf", pdf, 0666)
    if errFile != nil {
        fmt.Println(errFile)
    }
}

```

### Query CreditNote logs

You can query credit note logs to better understand credit note life cycles.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/creditnote/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get a CreditNote log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/creditnote/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

### Resend a signature request to a CreditSigner

You can resend the CCB token to a signer in case they missed the original email or link.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    CreditSigner "github.com/starkinfra/sdk-go/starkinfra/creditsigner"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    signer, err := CreditSigner.ResendToken("5155165527080960", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(signer)
}

```

### Create CreditPreviews

You can preview a credit operation before creating them (Currently we only have CreditNote / CCB previews):

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    CreditPreview "github.com/starkinfra/sdk-go/starkinfra/creditpreview"
    "github.com/starkinfra/sdk-go/tests/utils"
    "time"
)

func main() {

    starkinfra.User = utils.ExampleProject

    scheduled := time.Date(2023, 01, 10, 0, 0, 0, 0, time.UTC)
    initialDue := time.Date(2023, 01, 20, 0, 0, 0, 0, time.UTC)

    previews, err := CreditPreview.Create(
        []CreditPreview.CreditPreview{
            {
                Credit: CreditPreview.CreditNotePreview{
                    Type:            "sac",
                    NominalAmount:   100000,
                    Scheduled:       &scheduled,
                    TaxId:           "012.345.678-90",
                    InitialDue:      &initialDue,
                    NominalInterest: 10.0,
                    Count:           3,
                    Interval:        "week",
                },
                Type: "credit-note",
            },
            {
                Credit: CreditPreview.CreditNotePreview{
                    Type:            "price",
                    NominalAmount:   100000,
                    TaxId:           "012.345.678-90",
                    Scheduled:       &scheduled,
                    InitialDue:      &initialDue,
                    NominalInterest: 10,
                    Count:           3,
                    Interval:        "year",
                },
                Type: "credit-note",
            },
            {
                Credit: CreditPreview.CreditNotePreview{
                    Type:            "american",
                    NominalAmount:   100000,
                    Scheduled:       &scheduled,
                    TaxId:           "012.345.678-90",
                    InitialDue:      &initialDue,
                    NominalInterest: 10,
                    Count:           3,
                    Interval:        "month",
                },
                Type: "credit-note",
            },
            {
                Credit: CreditPreview.CreditNotePreview{
                    TaxId:           "012.345.678-90",
                    Type:            "bullet",
                    NominalAmount:   100000,
                    Scheduled:       &scheduled,
                    InitialDue:      &initialDue,
                    NominalInterest: 10,
                },
                Type: "credit-note",
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, preview := range previews {
        fmt.Println(preview.Type)
    }
}

```

**Note**: Instead of using CreditPreview objects, you can also pass each element in dictionary format

### Create CreditHolmes

Before you request a credit operation, you may want to check previous credit operations
the credit receiver has taken.

For that, open up a CreditHolmes investigation to receive information on all debts and credit
operations registered for that individual or company inside the Central Bank's SCR.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    CreditHolmes "github.com/starkinfra/sdk-go/starkinfra/creditholmes"
    "github.com/starkinfra/sdk-go/tests/utils"
    "time"
)

func main() {

    starkinfra.User = utils.ExampleProject

    notes, err := CreditHolmes.Create(
        []CreditHolmes.CreditHolmes{
            {
                TaxId:      "123.456.789-00",
                Competence: "2023-01-27",
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, note := range notes {
        fmt.Println(note.Id)
    }
}

```

### Query CreditHolmes

You can query multiple credit holmes according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    CreditHolmes "github.com/starkinfra/sdk-go/starkinfra/creditholmes"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    holmes, errorChannel := CreditHolmes.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case sherlock, ok := <-holmes:
            if !ok {
                break loop
            }
            fmt.Println(sherlock)
        }
    }
}

```

### Get a CreditHolmes

After its creation, information on a credit holmes may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    CreditHolmes "github.com/starkinfra/sdk-go/starkinfra/creditholmes"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    holmes, err := CreditHolmes.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(holmes.Id)
}

```

### Query CreditHolmes logs

You can query credit holmes logs to better understand their life cycles.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/creditholmes/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get a CreditHolmes log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/creditholmes/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

## Identity

Several operations, especially credit ones, require that the identity
of a person or business is validated beforehand.

Identities are validated according to the following sequence:

1. The Identity resource is created for a specific Tax ID
2. Documents are attached to the Identity resource
3. The Identity resource is updated to indicate that all documents have been attached
4. The Identity is sent for validation and returns a webhook notification to reflect
   the success or failure of the operation

### Create IndividualIdentities

You can create an IndividualIdentity to validate a document of a natural person

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IndividualIdentity "github.com/starkinfra/sdk-go/starkinfra/individualidentity"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    identities, err := IndividualIdentity.Create(
        []IndividualIdentity.IndividualIdentity{
            {
                Name:  "Walter White",
                TaxId: "012.345.678-90",
                Tags:  []string{"breaking", "bad"},
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, identity := range identities {
        fmt.Println(identity.Id)
    }
}

```

**Note**: Instead of using IndividualIdentity objects, you can also pass each element in dictionary format

### Query IndividualIdentities

You can query multiple individual identities according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IndividualIdentity "github.com/starkinfra/sdk-go/starkinfra/individualidentity"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    identities, errorChannel := IndividualIdentity.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case identity, ok := <-identities:
            if !ok {
                break loop
            }
            fmt.Println(identity)
        }
    }
}

```

### Get an IndividualIdentity

After its creation, information on an individual identity may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IndividualIdentity "github.com/starkinfra/sdk-go/starkinfra/individualidentity"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    identity, err := IndividualIdentity.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(identity.Id)
}

```

### Update an IndividualIdentity

You can update a specific identity status to "processing" for send it to validation.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IndividualIdentity "github.com/starkinfra/sdk-go/starkinfra/individualidentity"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    identity, err := IndividualIdentity.Update("5761721251659776", "processing", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(identity.Id)
}

```

**Note**: Before sending your individual identity to validation by patching its status, you must send all the required
documents using the create method of the CreditDocument resource. Note that you must reference the individual identity
in the create method of the CreditDocument resource by its id.

### Cancel an IndividualIdentity

You can cancel an individual identity before updating its status to processing.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IndividualIdentity "github.com/starkinfra/sdk-go/starkinfra/individualidentity"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    identity, err := IndividualIdentity.Cancel("5761721251659776", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(identity.Id)
}

```

### Query IndividualIdentity logs

You can query individual identity logs to better understand individual identity life cycles.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/individualidentity/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get an IndividualIdentity log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/individualidentity/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

### Create IndividualAccountRequests

You can request an individual account approval by submitting the individual's identifying data and income.
The address is passed as a structured object. The API runs the approval flow asynchronously.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IndividualAccountRequest "github.com/starkinfra/sdk-go/starkinfra/individualaccountrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    requests, err := IndividualAccountRequest.Create(
        []IndividualAccountRequest.IndividualAccountRequest{
            {
                Name:   "Tony Stark",
                TaxId:  "012.345.678-90",
                Income: 1000000,
                Address: IndividualAccountRequest.Address{
                    Street:       "Rua do Estilo Barroco",
                    Number:       "648",
                    Neighborhood: "Santo Amaro",
                    City:         "Sao Paulo",
                    State:        "SP",
                    ZipCode:      "05724005",
                },
                Tags: []string{"employees", "monthly"},
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, request := range requests {
        fmt.Println(request.Id)
    }
}

```

### Query IndividualAccountRequests

You can query multiple individual account requests according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IndividualAccountRequest "github.com/starkinfra/sdk-go/starkinfra/individualaccountrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    requests, errorChannel := IndividualAccountRequest.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case request, ok := <-requests:
            if !ok {
                break loop
            }
            fmt.Println(request)
        }
    }
}

```

### Get an IndividualAccountRequest

After its creation, information on an individual account request may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IndividualAccountRequest "github.com/starkinfra/sdk-go/starkinfra/individualaccountrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    request, err := IndividualAccountRequest.Get("5189530608992256", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(request.Id)
}

```

### Update an IndividualAccountRequest

You can update an individual account request by passing its id and a map of the attributes to be changed.
The address, when present, replaces the whole object — there is no partial address PATCH.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IndividualAccountRequest "github.com/starkinfra/sdk-go/starkinfra/individualaccountrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var patchData = map[string]interface{}{}
    patchData["status"] = "processing"

    request, err := IndividualAccountRequest.Update("5189530608992256", patchData, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(request.Id)
}

```

### Query IndividualAccountRequest logs

You can query individual account request logs to better understand the account-approval life cycle.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/individualaccountrequest/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get an IndividualAccountRequest log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/individualaccountrequest/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5189530608992256", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

### Create IndividualAccountAttachments

You can attach supporting documents (identity, driver's license, selfie) to an individual account request.
Pass the raw image bytes and a MIME content type; the SDK encodes them into a data: URL before sending.

```golang
package main

import (
    "encoding/base64"
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IndividualAccountAttachment "github.com/starkinfra/sdk-go/starkinfra/individualaccountattachment"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    bytes := []byte("...raw image bytes...")

    attachments, err := IndividualAccountAttachment.Create(
        []IndividualAccountAttachment.IndividualAccountAttachment{
            {
                Type:             "identity-front",
                ContentType:      "image/png",
                Content:          base64.StdEncoding.EncodeToString(bytes),
                AccountRequestId: "5189530608992256",
                Tags:             []string{"employees", "monthly"},
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, attachment := range attachments {
        fmt.Println(attachment.Id)
    }
}

```

### Query IndividualAccountAttachments

You can query multiple individual account attachments according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IndividualAccountAttachment "github.com/starkinfra/sdk-go/starkinfra/individualaccountattachment"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    attachments, errorChannel := IndividualAccountAttachment.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case attachment, ok := <-attachments:
            if !ok {
                break loop
            }
            fmt.Println(attachment)
        }
    }
}

```

### Get an IndividualAccountAttachment

After its creation, information on an individual account attachment may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IndividualAccountAttachment "github.com/starkinfra/sdk-go/starkinfra/individualaccountattachment"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    attachment, err := IndividualAccountAttachment.Get("5656565656565656", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(attachment.Id)
}

```

### Cancel an IndividualAccountAttachment

You can cancel an individual account attachment by its id. The deleted attachment is returned with
its status set to "deleted".

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    IndividualAccountAttachment "github.com/starkinfra/sdk-go/starkinfra/individualaccountattachment"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    attachment, err := IndividualAccountAttachment.Cancel("5656565656565656", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(attachment.Id)
}

```

### Query IndividualAccountAttachment logs

You can query individual account attachment logs to better understand the attachment life cycle.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/individualaccountattachment/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get an IndividualAccountAttachment log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/individualaccountattachment/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5656565656565656", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

### Create BusinessIdentities

You can create a BusinessIdentity to validate a document of a legal person

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    BusinessIdentity "github.com/starkinfra/sdk-go/starkinfra/businessidentity"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    identities, err := BusinessIdentity.Create(
        []BusinessIdentity.BusinessIdentity{
            {
                TaxId: "20.018.183/0001-80",
                Tags:  []string{"test", "testing"},
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, identity := range identities {
        fmt.Println(identity.Id)
    }
}

```

**Note**: Instead of using BusinessIdentity objects, you can also pass each element in dictionary format

### Query BusinessIdentities

You can query multiple business identities according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    BusinessIdentity "github.com/starkinfra/sdk-go/starkinfra/businessidentity"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    identities, errorChannel := BusinessIdentity.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case identity, ok := <-identities:
            if !ok {
                break loop
            }
            fmt.Println(identity)
        }
    }
}

```

### Get a BusinessIdentity

After its creation, information on a business identity may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    BusinessIdentity "github.com/starkinfra/sdk-go/starkinfra/businessidentity"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    identity, err := BusinessIdentity.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(identity.Id)
}

```

### Update a BusinessIdentity

You can update a specific identity status to "processing" for send it to validation.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    BusinessIdentity "github.com/starkinfra/sdk-go/starkinfra/businessidentity"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var patchData = map[string]interface{}{}
    patchData["status"] = "processing"

    identity, err := BusinessIdentity.Update("5761721251659776", patchData, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(identity.Id)
}

```

**Note**: Before sending your business identity to validation by patching its status, you must send all the required
attachments using the create method of the BusinessAttachment resource. Note that you must reference the business identity
in the create method of the BusinessAttachment resource by its id.

### Cancel a BusinessIdentity

You can cancel a business identity before updating its status to processing.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    BusinessIdentity "github.com/starkinfra/sdk-go/starkinfra/businessidentity"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    identity, err := BusinessIdentity.Cancel("5761721251659776", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(identity.Id)
}

```

### Query BusinessIdentity logs

You can query business identity logs to better understand business identity life cycles.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/businessidentity/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get a BusinessIdentity log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/businessidentity/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

### Create BusinessAttachments

You can create a business attachment to attach files to a specific business Identity.
You must reference the desired business identity by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    BusinessAttachment "github.com/starkinfra/sdk-go/starkinfra/businessattachment"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    attachments, err := BusinessAttachment.Create(
        []BusinessAttachment.BusinessAttachment{
            {
                Name:               "articles-of-incorporation.png",
                Content:            "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8/5+hHgAHggJ/PchI7wAAAABJRU5ErkJggg==",
                ContentType:        "image/png",
                BusinessIdentityId: "5656565656565656",
                Tags:               []string{"test", "testing"},
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    for _, attachment := range attachments {
        fmt.Println(attachment.Id)
    }
}

```

**Note**: Instead of using BusinessAttachment objects, you can also pass each element in dictionary format

### Query BusinessAttachments

You can query multiple business attachments according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    BusinessAttachment "github.com/starkinfra/sdk-go/starkinfra/businessattachment"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    attachments, errorChannel := BusinessAttachment.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case attachment, ok := <-attachments:
            if !ok {
                break loop
            }
            fmt.Println(attachment)
        }
    }
}

```

### Get a BusinessAttachment

After its creation, information on a business attachment may be retrieved by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    BusinessAttachment "github.com/starkinfra/sdk-go/starkinfra/businessattachment"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    document, err := BusinessAttachment.Get("5792731695677440", nil, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(document.Id)
}

```

### Cancel a BusinessAttachment

You can cancel a business attachment by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    BusinessAttachment "github.com/starkinfra/sdk-go/starkinfra/businessattachment"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    attachment, err := BusinessAttachment.Cancel("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(attachment.Id)
}

```

### Query BusinessAttachment logs

You can query business attachment logs to better understand business attachment life cycles.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/businessattachment/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get a BusinessAttachment log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/businessattachment/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(log.Id)
}

```

### Create BusinessAccountRequests

You can create a BusinessAccountRequest to request an account for a specific company, opening the account with
identity verification by webview for each of its owners.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    BusinessAccountRequest "github.com/starkinfra/sdk-go/starkinfra/businessaccountrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    requests, err := BusinessAccountRequest.Create(
        []BusinessAccountRequest.BusinessAccountRequest{
            {
                Name:    "Stark Bank S.A.",
                TaxId:   "20.018.183/0001-80",
                Revenue: 100000000,
                Address: BusinessAccountRequest.Address{
                    Street:       "Av. Faria Lima",
                    Number:       "2000",
                    Neighborhood: "Itaim Bibi",
                    City:         "Sao Paulo",
                    State:        "SP",
                    ZipCode:      "04538-132",
                    Complement:   "Sala 42",
                },
                Owners: []BusinessAccountRequest.Owner{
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
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
        return
    }

    for _, request := range requests {
        fmt.Println(request.Id)
    }
}

```

**Note**: Instead of using BusinessAccountRequest, Address and Owner objects, you can also pass each element in dictionary format

### Query BusinessAccountRequests

You can query multiple business account requests according to filters.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    BusinessAccountRequest "github.com/starkinfra/sdk-go/starkinfra/businessaccountrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 10
    params["after"] = "2020-01-01"
    params["before"] = "2020-04-01"
    params["status"] = "approved"
    params["tags"] = []string{"employees", "monthly"}

    requests, errorChannel := BusinessAccountRequest.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case request, ok := <-requests:
            if !ok {
                break loop
            }
            fmt.Println(request)
        }
    }
}

```

### Get a BusinessAccountRequest

After its creation, information on a business account request may be retrieved by its id. Use it to read the
per-owner verification status.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    BusinessAccountRequest "github.com/starkinfra/sdk-go/starkinfra/businessaccountrequest"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    request, err := BusinessAccountRequest.Get("5155165527080960", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
        return
    }

    for _, owner := range request.Owners {
        fmt.Println(owner.Name, owner.Status)
    }
}

```

Each owner also carries a `ValidatorLink`, the webview where that owner completes biometrics and document
capture. Treat it as a credential: deliver it to its owner through a secure channel, and never log it or write
it to disk.

### Query BusinessAccountRequest logs

You can query business account request logs to better understand business account request life cycles.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/businessaccountrequest/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 50
    params["after"] = "2020-01-01"
    params["before"] = "2020-01-20"

    logs, errorChannel := Log.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case log, ok := <-logs:
            if !ok {
                break loop
            }
            fmt.Println(log)
        }
    }
}

```

### Get a BusinessAccountRequest log

You can also get a specific log by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Log "github.com/starkinfra/sdk-go/starkinfra/businessaccountrequest/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    log, err := Log.Get("5155165527080960", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
        return
    }

    fmt.Println(log.Id)
}

```

## Webhook

### Create a webhook subscription

To create a webhook subscription and be notified whenever an event occurs, run:

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Webhook "github.com/starkinfra/sdk-go/starkinfra/webhook"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    webhook, err := Webhook.Create(
        Webhook.Webhook{
            Url:           "https://webhook.site/dd784f26-1d6a-4ca6-81cb-fda0267761ec",
            Subscriptions: []string{"boleto", "business-identity"},
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(webhook.Id)
}

```

### Query webhooks

To search for registered webhooks, run:

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Webhook "github.com/starkinfra/sdk-go/starkinfra/webhook"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    webhooks, errorChannel := Webhook.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case webhook, ok := <-webhooks:
            if !ok {
                break loop
            }
            fmt.Println(webhook)
        }
    }
}

```

### Get a webhook

You can get a specific webhook by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Webhook "github.com/starkinfra/sdk-go/starkinfra/webhook"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    webhook, err := Webhook.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(webhook.Id)
}

```

### Delete a webhook

You can also delete a specific webhook by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Webhook "github.com/starkinfra/sdk-go/starkinfra/webhook"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    webhook, err := Webhook.Delete("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(webhook.Id)
}

```

### Process webhook events

It's easy to process events delivered to your Webhook endpoint.
Remember to pass the signature header so the SDK can make sure it was StarkInfra that sent you the event.

In the HTTP/2 protocol, header names always arrive in lowercase
(RFC 9113 §8.2.1). Therefore, the signature header appears as
`digital-signature` instead of `Digital-Signature`. When looking it up, do not
distinguish between uppercase and lowercase letters, as in the example below;
otherwise, your endpoint may reject valid events for considering the signature
missing.

```golang
package main

import (
    "fmt"
    "strings"
    "github.com/starkinfra/sdk-go/starkinfra"
    Event "github.com/starkinfra/sdk-go/starkinfra/event"
    PixRequestLog "github.com/starkinfra/sdk-go/starkinfra/pixrequest/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    request := listen() // this is the method you made to get the events posted to your webhook endpoint

    headers := map[string]string{}
    for key, value := range request.Headers {
        headers[strings.ToLower(key)] = value
    }
    event, err := Event.Parse(
        request.Data,
        headers["digital-signature"],
        nil,
    )
    if err.Errors != nil {
		for _, e := range err.Errors {
			fmt.Printf("code: %s, message: %s", e.Code, e.Message)
		}
	}

    // Parse returns Log as a raw map; ParseLog converts it into the subscription's Log struct
    event, err = event.ParseLog()
    if err.Errors != nil {
		for _, e := range err.Errors {
			fmt.Printf("code: %s, message: %s", e.Code, e.Message)
		}
	}

    if event.Subscription == "pix-request.in" || event.Subscription == "pix-request.out" {
        log := event.Log.(PixRequestLog.Log)
        fmt.Println(log.Request.Id)
    } else if event.Subscription == "pix-reversal.in" || event.Subscription == "pix-reversal.out" {
        fmt.Println(event.Log)
    } else if event.Subscription == "issuing-card" {
        fmt.Println(event.Log)
    } else if event.Subscription == "issuing-invoice" {
        fmt.Println(event.Log)
    } else if event.Subscription == "issuing-purchase" {
        fmt.Println(event.Log)
    } else if event.Subscription == "credit-note" {
        fmt.Println(event.Log)
    } else if event.Subscription == "business-identity" {
        fmt.Println(event.Log)
    }
}

```

### Process STR webhook events

`ParseLog` also converts the logs of the STR subscriptions into the Log struct of their resource.
The subscription must match exactly: `str-ted-request.in`, `str-ted-request.out`, `str-ted-reversal.in`,
`str-ted-reversal.out`, `str-external-request.in`, `str-external-request.out`, `str-institution-request.in`,
`str-institution-request.out`, `str-institution-reversal.in`, `str-institution-reversal.out`,
`str-internal-request.in`, `str-internal-request.out`, `str-judicial-request.out`, `str-bacen-payment`,
`str-bacen-payment-request`, `str-internal-request-scheduler` and `bacen-user-permission-holmes`.
Any other subscription keeps `Log` as the raw map.
If the log of an STR event cannot be decoded, `ParseLog` returns an `unknownError` together with the event, whose `Log` is still the raw map.
`ParseLog` only decodes the log: it does not check where the event came from.
A webhook event is authentic only after `Event.Parse` has verified its signature, as in the example below.
An event whose log does not decode keeps its raw `Log`, so keep the event and process the raw log instead of dropping it.
`Event.Page` calls `ParseLog` on every event of the page and returns that `unknownError` for the whole page, with no events and no cursor, so asking for the same cursor again fails again.
`Event.Get` does not help you move on: it only fetches an event whose id you already know.
To keep reading, switch to `Event.Query` with the same filters you passed to `Event.Page` (`after`, `before`, `isDelivered`) and a `limit`.
It follows the cursors itself and never decodes the logs, so the event that broke the page arrives with its raw `Log` like the others.
It starts again from the first page of those filters, so skip the events you already processed, by their `Id`.
Read both channels until both close, call `ParseLog` on each event and keep the events whose log does not decode, as in the second example below.

```golang
package main

import (
    "fmt"
    "strings"
    "github.com/starkinfra/sdk-go/starkinfra"
    Event "github.com/starkinfra/sdk-go/starkinfra/event"
    StrTedRequestLog "github.com/starkinfra/sdk-go/starkinfra/strtedrequest/log"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    request := listen() // this is the method you made to get the events posted to your webhook endpoint

    headers := map[string]string{}
    for key, value := range request.Headers {
        headers[strings.ToLower(key)] = value
    }
    event, err := Event.Parse(
        request.Data,
        headers["digital-signature"],
        nil,
    )
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
        return
    }

    event, err = event.ParseLog()
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
        fmt.Println(event.Log) // Event.Parse verified the signature above; ParseLog only decodes the log, so keep the raw log to process it later
        return
    }

    if event.Subscription == "str-ted-request.in" || event.Subscription == "str-ted-request.out" {
        log := event.Log.(StrTedRequestLog.Log)
        fmt.Println(log.Request.Id)
    }
}

```

To keep reading the events after `Event.Page` fails on an STR log, run:

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Event "github.com/starkinfra/sdk-go/starkinfra/event"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["isDelivered"] = false
    params["limit"] = 100

    events, errorChannel := Event.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case event, ok := <-events:
            if !ok {
                break loop
            }
            parsed, err := event.ParseLog()
            if err.Errors != nil {
                fmt.Println(event.Id, event.Log) // the log did not decode: keep the raw log to process it later
                continue
            }
            fmt.Println(parsed.Id, parsed.Subscription)
        }
    }
}

```

### Query webhook events

To search for webhooks events, run:

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Event "github.com/starkinfra/sdk-go/starkinfra/event"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 15

    events, errorChannel := Event.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case event, ok := <-events:
            if !ok {
                break loop
            }
            fmt.Println(event)
        }
    }
}

```

### Get a webhook event

You can get a specific webhook event by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Event "github.com/starkinfra/sdk-go/starkinfra/event"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    event, err := Event.Get("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(event.Id)
}

```

### Delete a webhook event

You can also delete a specific webhook event by its id.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Event "github.com/starkinfra/sdk-go/starkinfra/event"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    event, err := Event.Delete("5792731695677440", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(event.Id)
}

```

### Set webhook events as delivered

This can be used in case you've lost events.
With this function, you can manually set events retrieved from the API as
"delivered" to help future event queries with `isDelivered=False`.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Event "github.com/starkinfra/sdk-go/starkinfra/event"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    event, err := Event.Update("4535785248260096", true, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(event.Id)
}

```

### Query failed webhook event delivery attempts information

You can also get information on failed webhook event delivery attempts.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Attempt "github.com/starkinfra/sdk-go/starkinfra/event/attempt"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 2

    attempts, errorChannel := Attempt.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case attempt, ok := <-attempts:
            if !ok {
                break loop
            }
            fmt.Println(attempt)
        }
    }
}

```

### Get a failed webhook event delivery attempt information

To retrieve information on a single attempt, use the following function:

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    Attempt "github.com/starkinfra/sdk-go/starkinfra/event/attempt"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    attempt, err := Attempt.Get("5182107395555328", nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }

    fmt.Println(attempt.Id)
}

```

### Query Stark Infra public keys

You can query the public keys Stark Infra uses to sign its messages, newest first. Pass a limit to make a single
request, or leave it out to retrieve all of them.

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PublicKey "github.com/starkinfra/sdk-go/starkinfra/publickey"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    var params = map[string]interface{}{}
    params["limit"] = 1

    publicKeys, errorChannel := PublicKey.Query(params, nil)
    loop:
    for {
        select {
        case err := <-errorChannel:
            if err.Errors != nil {
                for _, e := range err.Errors {
                    fmt.Printf("code: %s, message: %s", e.Code, e.Message)
                }
            }
        case publicKey, ok := <-publicKeys:
            if !ok {
                break loop
            }
            fmt.Println(publicKey)
        }
    }
}

```

# request

This resource allows you to send HTTP requests to StarkBank routes, this allows you to use resources that haven't been mapped yet.

## GET

You can perform a GET request to any StarkInfra route.

It's possible to get a single resource using its id in the path.

```golang
import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
	Request "github.com/starkinfra/sdk-go/starkinfra/request"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

	data := map[string]interface{}{}
    var path string

	path = "pix-request/5182107395555328"
	response, err := Request.Get(
		path,
		nil,
		nil,
	)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }
    unmarshalError := json.Unmarshal(response.Content, &data)
	if unmarshalError != nil {
		fmt.println(unmarshalError)
	}

    fmt.Println(data)
}
```

You can also get the specific resource log,

```golang
import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
	Request "github.com/starkinfra/sdk-go/starkinfra/request"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

	data := map[string]interface{}{}
    var path string

	path = "pix-request/log/5182107395555328"
	response, err := Request.Get(
		path,
		nil,
		nil,
	)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }
    unmarshalError := json.Unmarshal(response.Content, &data)
	if unmarshalError != nil {
		fmt.println(unmarshalError)
	}

    fmt.Println(data)
}
```

This same method will be used to list all created items for the requested resource.

```golang
import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
	Request "github.com/starkinfra/sdk-go/starkinfra/request"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {
    starkinfra.User = utils.ExampleProject

    var query = map[string]interface{}{}
	data := map[string]interface{}{}
    var path string

	query["limit"] = 2
	path = "pix-request/"
	response, err := Request.Get(
		path,
		query,
		nil,
	)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }
    unmarshalError := json.Unmarshal(response.Content, &data)
	if unmarshalError != nil {
		fmt.println(unmarshalError)
	}

    fmt.Println(data)
}
```

To list logs, you will use the same logic as for getting a single log.

```golang
import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
	Request "github.com/starkinfra/sdk-go/starkinfra/request"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {
    starkinfra.User = utils.ExampleProject

    var query = map[string]interface{}{}
	data := map[string]interface{}{}
    var path string

	query["limit"] = 2
	path = "pix-request/log/"
	response, err := Request.Get(
		path,
		query,
		nil,
	)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }
    unmarshalError := json.Unmarshal(response.Content, &data)
	if unmarshalError != nil {
		fmt.println(unmarshalError)
	}

    fmt.Println(data)
}
```

## POST

You can perform a POST request to any StarkInfra route.

This will create an object for each item sent in your request

**Note**: It's not possible to create multiple resources simultaneously. You need to send separate requests if you want to create multiple resources, such as invoices and boletos.

```golang
import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
	Request "github.com/starkinfra/sdk-go/starkinfra/request"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {
    starkinfra.User = utils.ExampleProject

	data := map[string]interface{}{}
    
	now := time.Now()
    milliseconds := now.UnixNano() / int64(time.Millisecond)
    ext_id := strconv.FormatInt(milliseconds, 10)

	body := map[string][]map[string]interface{}{
        "holders": {
            {
				"name": "Jaime Lannister",
				"externalId": ext_id,
				"taxId": "012.345.678-90",
			},
        },
    }

	path := "issuing-holder/"

	response, err := Request.Post(
		path,
		body,
		nil,
		Utils.ExampleProject,
	)

	if err.Errors != nil {
		for _, e := range err.Errors {
			fmt.Printf("code: %s, message: %s", e.Code, e.Message)
		}
	}
	unmarshalError := json.Unmarshal(response.Content, &data)
	if unmarshalError != nil {
		fmt.println(unmarshalError)
	}

    fmt.Println(data)
}
```

## PATCH

You can perform a PATCH request to any StarkInfra route.

It's possible to update a single item of a StarkInfra resource.
```golang
import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
	Request "github.com/starkinfra/sdk-go/starkinfra/request"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {
    starkinfra.User = utils.ExampleProject

	data := map[string]interface{}{}
    path = "issuing-holder/5155165527080960"

    body := map[string]interface{}{
        "tags": []string{"Arya", "stark"},
    }
    response, err := Request.Patch(
        path,
        body,
        nil,
        Utils.ExampleProject,
    )

    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }
    unmarshalError := json.Unmarshal(response.Content, &data)
    if unmarshalError != nil {
        fmt.println(unmarshalError)
    }
    fmt.println(data)
}
```

## DELETE

You can perform a DELETE request to any StarkInfra route.

It's possible to delete a single item of a StarkInfra resource.
```golang
import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
	Request "github.com/starkinfra/sdk-go/starkinfra/request"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {
    starkinfra.User = utils.ExampleProject

	data := map[string]interface{}{}
    path = "issuing-holder/5155165527080960"

    body := map[string]interface{}{
        "tags": []string{"Arya", "stark"},
    }
    response, err := Request.Delete(
        path,
        body,
        nil,
        Utils.ExampleProject,
    )

    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }
    unmarshalError := json.Unmarshal(response.Content, &data)
    if unmarshalError != nil {
        fmt.println(unmarshalError)
    }
    fmt.println(data)
}      
```

# Handling errors

The SDK may return errors as the StarkErrors struct, which contains the "code" and "message" attributes.

It's highly recommended that you handle the errors returned from the functions used to get a feedback of the operation,
as the example below:

__InputError__ will be raised whenever the API detects an error in your request (status code 400). If you catch such an
error, you can get its elements to verify each of the individual errors that were detected in your request by the API.
For example:

```golang
package main

import (
    "fmt"
    "github.com/starkinfra/sdk-go/starkinfra"
    PixReversal "github.com/starkinfra/sdk-go/starkinfra/pixreversal"
    "github.com/starkinfra/sdk-go/tests/utils"
)

func main() {

    starkinfra.User = utils.ExampleProject

    reversals, err := PixReversal.Create(
        []PixReversal.PixReversal{
            {
                Amount:     10000,
                EndToEndId: "E00000000202201060100rzsJzG9PzMg",
                ExternalId: "my_external_id",
                Reason:     "bankError",
            },
        }, nil)
    if err.Errors != nil {
        for _, e := range err.Errors {
            fmt.Printf("code: %s, message: %s", e.Code, e.Message)
        }
    }
    
    for _, reversal := range reversals {
        fmt.Println(reversal)
    }
}

```

__InternalServerError__ will be raised if the API runs into an internal error.
If you ever stumble upon this one, rest assured that the development team
is already rushing in to fix the mistake and get you back up to speed.

__UnknownError__ will be raised if a request encounters an error that is
neither __InputErrors__ nor an __InternalServerError__, such as connectivity problems.

__InvalidSignatureError__ will be raised specifically by event.Parse()
when the provided content and signature do not check out with the Stark Bank public
key.

# Help and Feedback

If you have any questions about our SDK, just email us.
We will respond you quickly, pinky promise. We are here to help you integrate with us ASAP.
We also love feedback, so don't be shy about sharing your thoughts with us.

Email: help@starkinfra.com
