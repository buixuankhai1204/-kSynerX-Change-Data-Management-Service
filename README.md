# -kSynerX-Change-Data-Management-Service

The assignment is about a change data management service.

**Design system:**  
Link: https://excalidraw.com/#json=fqpPiRgMgHmADqu-IUf2X,AJvlfl73jtL1x1cbzA7MxA

## 1. How to run the architecture:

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

## 2. Functionality requirements:

- All the backend code must be written in GoLang.
- CDMS should be run on a single machine.
- **Exactly once update:** CDMS only stores new data into the database. No old data or duplicated data is allowed.
- Deployment in a containerized environment.

---

## 3. Project Outcomes

- According to the requirements and depending on my knowledge, I decided to work on the main features first (CRUD services to retrieve all changed data, uploading multiple files to sync data, and a CDC webhook API with the Vietful upstream service).
- To be honest, my strength is the Rust language and working on the another domains. So I tried to do my best first, and another case about stable data with integration services is still unfinished.
- This is a fun journey. I really enjoyed working on this prototype. In the previous months, I used Golang in my pet project and used an AI agent to do my workloads. So this is a good chance for me to get more friction with Go. Thank you so much for it.
- In this journey, these are some new lessons for me:
  - Thinking about my design by hand again.
  - How to work with the Gin Framework, interact with the GORM library, how to structure code, and how to define interfaces, data types, data structures... And how to import packages ^^.
  - Learning new techniques: how webhooks work, how to use the faker lib, thinking about spike load testing, handle failures of these services, and the last one is business requirements about data capture that I need to think about.
  - Forcing me to put more effort into my working prototype. It is good for me.

In this prototype, I spent a lot of time working on the first feature: crawling new products from Vietful upstream services using a cronjob. I assumed that new products are created very rarely, so I decided to run this cronjob every day, using the unique `productID` from the upstream service to make sure that there are no duplicated products, and crawling the latest data according to `pageSize` and `pageLimit`.

But I also have some unfinished parts: CDC webhook APIs, spike load testing, handling failures of CDMS, and checking the health of all integration services. The reasons why I stopped at this point are:

- My knowledge about these things is a little limited, so I want to show my real capacity. I don't want to fake it or use AI-generated code.
- I don't have time on the weekend because I have another plan to do. So i'm regret that it must be stopped at this point.

---

## 4. Open-source tools and libraries:

- **Faker** (fake data)
- **Cron v3** (schedules the cron job to run each day)
- **Crypto** (computes hashes from the `x-key` of the upstream services' webhook API)

---

## 5. About using AI for this prototype:

- I didn't use AI for auto-generated code according to my prompts.
- I didn't use AI to help with the main logic or resolve my problems.
- I didn't use AI for auto-completion of any code in my prototype.

**But...**

- I used it for quickly finding how to use the faker lib in the default AI search of Google Chrome, how to integrate with the GORM lib for bulk update or update operations, and how to compute hashes from the `x-key` from upstream services to verify system partners depending on Vietful documents.
- I used the AI tab to quickly resolve Golang issues like imports and syntax.

---

This is the whole journey. Thank you again for this assignment. This assignment had very clear requirements and reasons for not allowing AI. Have a nice weekend!
