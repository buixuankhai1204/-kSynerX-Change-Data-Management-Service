# -kSynerX-Change-Data-Management-Service

An assignment about a Change Data Management Service (CDMS).

## 1. System Design & Setup

**System Design:**  
[Excalidraw Architecture Diagram](https://excalidraw.com/#json=g3jKtdgjbsLEbvRoCubar,iHiMSWv2QJtihnpRz9AxyQ)

### How to Run the Architecture

1. **Clone the repository and enter the directory:**
   ```bash
   git clone https://github.com
   cd -kSynerX-Change-Data-Management-Service
   ```

2. **Check environment variables:**  
   Inspect `docker-compose.yml` to see if any `.env` file or environment variables (such as database credentials, API keys, or webhook secrets) need to be configured before starting.

3. **Build and start the containers:**
   ```bash
   docker compose up --build -d
   ```

4. **Verify the containers are running:**
   ```bash
   docker compose ps
   docker compose logs -f
   ```

---

## 2. Functional Requirements

* **Language:** All backend code must be written in Golang.
* **Infrastructure:** CDMS should run on a single machine.
* **Exactly-Once Update:** CDMS only stores new data into the database. No old data or duplicated data is allowed.
* **Deployment:** Deployed within a containerized environment.

---

## 3. Project Outcomes

* Based on the requirements and my current knowledge, I decided to work on the main features first: CRUD services to retrieve all changed data, multi-file upload to sync data, and a CDC webhook API with the Vietful upstream service.
* To be honest, my main strength is Rust, which belongs to a different domain. So I tried to do my best with the core features first, while other edge cases—such as ensuring data stability across integrated services—remain unfinished.
* This was a fun journey, and I really enjoyed building this prototype. In previous months, I used Golang in my pet projects with the help of AI agents to handle the workload. Therefore, this was a great opportunity for me to gain hands-on experience and work through the friction of writing Go myself. Thank you so much for this!
* **Key lessons learned during this journey:**
  * Thinking through system design from scratch by hand.
  * Working with the Gin framework and interacting with the GORM library, including how to structure code, define interfaces, data types, data structures, and manage package imports.
  * Learning new techniques: how webhooks work, how to use the Faker library, considerations around spike load testing, and thinking deeply about business requirements for data capture.
  * Pushing myself to put more effort into building a working prototype, which was very beneficial for me.

### What Was Completed vs. Unfinished

In this prototype, I spent a lot of time working on the first main feature: crawling new products from the Vietful upstream service using a cron job. Assuming that new products are rarely created, I scheduled this cron job to run once a day. It uses the unique `productID` from the upstream service to prevent duplicate entries and crawls the latest data based on `pageSize` and `pageLimit`.

However, some parts remain unfinished: CDC webhook APIs, spike load testing, failure handling for CDMS, and health checks for all integrated services. The reasons I stopped at this point are:
* My knowledge of these areas is still limited, and I want to show my real capacity rather than faking it or relying on AI-generated code.
* I do not have free time over the weekend due to other plans.

---

## 4. Open-Source Libraries Used

* **Faker:** Used to generate fake data.
* **Cron v3:** Used to schedule the cron job to run every day.
* **Crypto:** Used to compute hashes from the `x-key` in the upstream service's webhook API.

---

## 5. AI Usage Policy & Transparency

### What I Did Not Use AI For:
* I did not use AI to auto-generate code from my prompts.
* I did not use AI to implement the main business logic or solve core problems.
* I did not use AI for code auto-completion anywhere in my prototype.

### What I Used AI For:
* Quickly looking up how to use the Faker library via Google Chrome's default AI search, how to integrate GORM for update/bulk update operations, and how to compute hashes from the upstream service's `x-key` to verify system partners based on Vietful's documentation.
* Using the AI tab to quickly resolve basic Golang syntax and package import issues.

---

This summarizes my entire journey. Thank you again for this assignment—the requirements and the reasoning behind restricting AI usage were very clear. Have a nice weekend!
