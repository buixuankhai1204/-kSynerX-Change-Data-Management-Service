# Change data management services

This application will servers some main features:
- Hire and sync the new event from the 3rd parties services via the CDC webhook API.
- Crawl the products from the vietful services via cron-job ( will be run every day) using Restful API.
- Receive the data using upload excel files via Rest API.

## Tech stack:
- Language: Golang
- Database: Postgres Database
- Techniques: restful api, cdc webhook api, cron-job, multiple-upload.

## 1. Features

### 1.1 Sync data from Vietful Product APIs.

#### 1.1.1 Overview
This feature will serve the purpose about get new products from the Vietful party everyday. The reason why eveyday is that the product not be created everyday and it is rarely to be created.

#### 1.1.2 Functionality requirement
- Sync data successfully from the Vietful party via Rest API.
- Just capture new data, don't allow duplicated or change existing products.
- Support work correctly under failures of Vietful party.

---

### 1.2 Sync the new event from the 3rd parties services

#### 1.2.1 Overview
This feature will serve the purpose hire new data change from the upstream service (Vietful system) and insert these change events to our database. This workflow also make sure that should get the new change, don't change the old event.

#### 1.2.2 functionality requirement
- Database schema compatible with the event response.
- Get event data each 15 minutes success and handle system failure.
- Handle each outbound request type clearify (OR event type)

---

### 1.3 Receive the data using upload excel files via Rest API.

#### 1.3.1 Overview
This feature will serve the purpose the end-user upload the data to the CDMS via REST based API. The format will be compatibled with the requirement of this API.

#### 1.3.2 Functionality requirement
- Support multi-upload.
- Import successfully to our database.


### 1.4 Design system

- Link: https://excalidraw.com/#json=g3jKtdgjbsLEbvRoCubar,iHiMSWv2QJtihnpRz9AxyQ