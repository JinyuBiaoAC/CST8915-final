# CST8915 Final Project — A Cloud-Native Store for Best Buy

**Author:** Jinyu Biao  
**Status:** Working course prototype on Docker Desktop Kubernetes, integrated with Azure managed services. AKS was not deployed due to student subscription quota restrictions; the proposed AKS deployment is a cost scenario, not an implemented environment. Instructor approval of the local alternative is pending unless separately confirmed.

## 1. Project overview

The prototype allows customers to browse electronics and submit orders, employees to view and fulfill orders, and a store manager to identify which products generate the most sales revenue. It adapts the course-provided Algonquin Pet Store (On Steroids) starter application and replaces the local message broker and order database with Azure managed services.

## 2. Architecture

![Implemented architecture](diagrams/architecture.svg)

Five independently deployable containerized components run in the `bestbuy` namespace. Store Front submits orders to Order Service, which publishes messages to Azure Service Bus. Makeline Service retrieves messages when the employee application requests orders, persists them in Cosmos DB and completes the messages after successful persistence. When an employee completes an order, Makeline Service updates its status to 2 and publishes one sales event per order line. Stream Analytics aggregates those events by product in one-minute windows and writes line-separated JSON to Blob Storage. The manager can inspect the output in storage; there is no separate manager dashboard in this prototype.

## 3. Application components and successful delivery runs

| Component | Responsibility | Source | Docker Hub | Successful CI/CD run |
|---|---|---|---|---|
| Store Front | Customer catalog, cart and order submission | [Source](microservices/store-front) | [Image](https://hub.docker.com/r/bjyt0420/store-front) | [Run](https://github.com/JinyuBiaoAC/CST8915-final/actions/runs/48402358693) |
| Store Admin | Product and order management | [Source](microservices/store-admin) | [Image](https://hub.docker.com/r/bjyt0420/store-admin) | [Run](https://github.com/JinyuBiaoAC/CST8915-final/actions/runs/48402358762) |
| Product Service | Electronics catalog API (Rust) | [Source](microservices/product-service) | [Image](https://hub.docker.com/r/bjyt0420/product-service) | [Run](https://github.com/JinyuBiaoAC/CST8915-final/actions/runs/48402358723) |
| Order Service | Receives orders and sends queue messages (Node.js) | [Source](microservices/order-service) | [Image](https://hub.docker.com/r/bjyt0420/order-service) | [Run](https://github.com/JinyuBiaoAC/CST8915-final/actions/runs/48402358822) |
| Makeline Service | Receives orders, persists and fulfills them, publishes sales events (Go) | [Source](microservices/makeline-service) | [Image](https://hub.docker.com/r/bjyt0420/makeline-service) | [Run](https://github.com/JinyuBiaoAC/CST8915-final/actions/runs/48402358837) |

All five runs reported success on December 9, 2026. The deployment image tags include the commit SHA, run ID and run attempt. The source and Docker Hub links follow the repository layout and image names; confirm public access before submission.

## 4. Azure services and design decisions

| Service | Selected configuration | Rationale and trade-off |
|---|---|---|
| Service Bus | Basic; `orders` queue | Managed asynchronous delivery and independent scaling; Basic supports the required queue but not topics or advanced duplicate detection. Separate Send and Listen SAS policies limit permissions. |
| Cosmos DB | NoSQL, Serverless; `orderdb/orders`, `/storeId` | Reuses the starter Go SDK, flexible order documents, pay per RU. A single store partition is simple for the demo but would need reconsideration for a high-volume multi-store deployment. |
| Event Hubs | Basic, 1 TU, `sales-events` | Decouples sales event producers from analytics. Capacity is billed while provisioned, even when traffic is low; Basic has limited consumer groups and retention. |
| Stream Analytics | Standard V2 | Managed SQL-based streaming aggregation avoids a custom analytics consumer. Continuous operation incurs compute charges even at low volume; a batch design could be cheaper if real-time insight is unnecessary. |
| Blob Storage | StorageV2, Hot, Standard LRS, private `sales-analytics` container | Low-cost persistent results and straightforward inspection. LRS is less resilient than zone/geo redundant storage; JSON output is not an interactive dashboard. |
| AKS (proposed) | Free tier, two Linux D4s v5 nodes | Managed orchestration would remove dependence on the developer's workstation. Worker nodes and networking add fixed cost. Free control plane has no uptime SLA and is suitable for a prototype, not a production SLA. |

All deployed Azure resources are in Sweden Central, resource group `rg-bestbuy-final`.

## 5. Deployment instructions (implemented local environment)

Prerequisites: Git, Docker Desktop with Kubernetes enabled, kubectl, Azure CLI or portal access, an Azure subscription, and access to Docker Hub images. Use Windows PowerShell for local deployment.

Create the Azure resources before applying the application manifests:

1. Service Bus Basic namespace `sb-bestbuy-bjyt`, queue `orders`; create queue-level SAS policies `order-producer` (Send) and `order-consumer` (Listen).
2. Cosmos DB NoSQL account `cosmos-bestbuy-bjyt`, Serverless, database `orderdb`, container `orders`, partition key `/storeId`. Enable key authentication and permit access from the development environment. Adjust the URI in `Deployment Files/bestbuy-final.yaml` if using a different account.
3. Event Hubs Basic namespace `eh-bestbuy-bjyt`, one throughput unit, event hub `sales-events`, two partitions; create `sales-producer` (Send) and `analytics-consumer` (Listen).
4. Storage account `stbestbuybjyt` (StorageV2, Standard LRS, Hot) and private container `sales-analytics`.
5. Stream Analytics job `asa-bestbuy-sales`, Standard V2. Configure JSON Event Hubs input `sales-eventsSalesInput` with the analytics consumer policy and `$Default` group; Blob output `SalesOutput` to `sales-analytics`, line-separated JSON. Configure the query in section 7. Use unique account names if the listed names are unavailable.

Create the namespace and secrets locally. Never commit keys or connection strings. The following PowerShell helper prompts without echoing credentials and avoids storing them in a file. Run once per secret in a fresh namespace.

```powershell
kubectl --context docker-desktop create namespace bestbuy
function New-BestBuySecret($name, $key) {
    $secure = Read-Host "Enter value for $name" -AsSecureString
    $value = [System.Net.NetworkCredential]::new('', $secure).Password
    @{
        apiVersion = 'v1'
        kind = 'Secret'
        metadata = @{name = $name; namespace = 'bestbuy'}
        type = 'Opaque'
        stringData = @{$key = $value}
    } | ConvertTo-Json -Depth 5 | kubectl --context docker-desktop create -f -
    Remove-Variable secure,value
}
New-BestBuySecret 'bestbuy-sb-producer' 'connection-string'
New-BestBuySecret 'bestbuy-sb-consumer' 'connection-string'
New-BestBuySecret 'bestbuy-cosmos-secret' 'account-key'
New-BestBuySecret 'bestbuy-eh-producer' 'connection-string'
kubectl --context docker-desktop apply -f 'Deployment Files/bestbuy-final.yaml'
kubectl --context docker-desktop get pods -n bestbuy
```

The four values are respectively the producer and consumer Service Bus connection strings, Cosmos DB primary read/write key, and Event Hubs producer connection string. Secrets are access-controlled Kubernetes resources, not encryption by virtue of base64 encoding. For production, prefer workload identity, restricted network access and a managed secret store.

The consolidated manifest uses the previously tested baseline image tags (`final`, and `analytics` for Makeline). Subsequent CI/CD runs deploy unique `ci-` tags. Reapplying the baseline manifest will restore its image references; avoid doing so unless intentionally resetting. Use the exact CI tags for reproducible deployment of a later revision.

Open two separate terminals:

```powershell
kubectl --context docker-desktop port-forward -n bestbuy svc/store-front 8082:80
```
```powershell
kubectl --context docker-desktop port-forward -n bestbuy svc/store-admin 8083:80
```

Visit http://localhost:8082 and http://localhost:8083. Start Stream Analytics before completing new test orders. After verifying the output, stop the job to reduce compute charges.

## 6. CI/CD

Each service has a separate workflow in `.github/workflows`. Changes to its source directory or workflow on `main` trigger its build and deployment; manual dispatch is also available. GitHub-hosted Ubuntu runners build, inspect Linux/amd64 image metadata, and publish to Docker Hub using repository secrets `DOCKER_USERNAME` and `DOCKER_PASSWORD` (a read/write token). A private-repository Windows self-hosted runner labeled `bestbuy-local` then updates the corresponding deployment and verifies rollout and deployed image. Docker Desktop and the runner must remain available during deployment. The tag alone is passed between jobs, avoiding secret masking of the repository name.

Validation includes image checks, Kubernetes readiness and rollout verification, and a manual end-to-end regression test; a comprehensive automated unit/integration suite is not implemented. Before making the repository public, remove the personal self-hosted runner and inspect Git history and logs for sensitive values. A real AKS deployment would require adapting the deployment job and cluster authentication.

## 7. Business analytics and verification

**Business question:** Which products generate the most sales revenue for Best Buy?

```sql
SELECT
    productId,
    SUM(quantity) AS unitsSold,
    SUM(quantity * price) AS revenue,
    System.Timestamp() AS windowEnd
INTO SalesOutput
FROM [sales-eventsSalesInput]
WHERE status = 2
GROUP BY productId, TumblingWindow(minute, 1)
```

Each completed order line produces an event containing the order ID, product ID, quantity, price and status. The query uses one-minute tumbling windows and counts completed orders only.

On December 9, 2026, order `130612149941817` was submitted, received through Service Bus, persisted in Cosmos DB, and completed through Store Admin. Cosmos DB showed the status changing from 0 to 2. Stream Analytics Input Preview contained the corresponding three sales events. The downloaded Blob result for window ending `2026-12-09T21:10:00Z` matched the manual calculation:

| Product ID | Product | Units | Expected CAD | Actual CAD |
|---|---|---:|---:|---:|
| 1 | NVIDIA GeForce RTX 5070 Ti | 1 | 1,200 | 1,200 |
| 2 | Gaming Laptop | 1 | 1,500 | 1,500 |
| 5 | Wireless Gaming Mouse | 1 | 80 | 80 |
| **Total** | | **3** | **2,780** | **2,780** |

```jsonl
{"productId":5,"unitsSold":1.0,"revenue":80.0,"windowEnd":"2026-12-09T21:10:00.0000000Z"}
{"productId":1,"unitsSold":1.0,"revenue":1200.0,"windowEnd":"2026-12-09T21:10:00.0000000Z"}
{"productId":2,"unitsSold":1.0,"revenue":1500.0,"windowEnd":"2026-12-09T21:10:00.0000000Z"}
```

For this test window, Gaming Laptop generated the most revenue ($1,500). This validates the sample workload, not general production performance. Add the actual screenshots of the order, Cosmos status before/after, input preview, and downloaded output to the repository after removing personal information.

## 8. Monthly cost estimate (CAD)

**Planning estimate — Stream Analytics scale and first-tier CAD rate confirmed; Blob Storage and proposed AKS infrastructure remain indicative estimates.** Sweden Central, pay-as-you-go, before student credits or tax, 730 hours/month, 10,000 orders/month, three product lines per order (30,000 sales events), 30,000 basic queue operations, 50 Cosmos RU/order (500,000 RU/month), 1 GB each of database and blob storage. These are planning assumptions, not measurements. The deployed Stream Analytics job uses Standard V2 at 1/3 SU (CLI transformation.streamingUnits = 3), verified on December 9, 2026. The cost model assumes it runs continuously for 730 hours/month. Blob storage and transaction costs use a small indicative allowance. The first five rates and Stream Analytics rate come from the student's Azure Retail Prices API output (December 9, 2026). The CAD API query confirmed Standard V2 tier thresholds of 0, 730 and 5,840 SU-hours, with rates of CAD 0.5601, 0.2395 and 0.1992 per SU-hour, respectively. At 1/3 SU for 730 hours, monthly usage is 243.33 SU-hours, within the first tier. Blob and AKS infrastructure figures are indicative USD list prices converted using an assumed 1.43 CAD/USD planning factor, not verified CAD retail quotes.

| Service | Calculation | Estimated monthly CAD |
|---|---|---:|
| Service Bus Basic | 30,000 / 1M × 0.0716 | 0.0021 |
| Cosmos DB Serverless | 500,000 RU / 1M × 0.4366 + 1 GB × 0.3579 | 0.5762 |
| Event Hubs Basic | 730 TU-hours × 0.0215 + 30,000 events / 1M × 0.0401 | 15.6962 |
| Stream Analytics Standard V2 | 730 × 1/3 SU × 0.5601 | 136.29 |
| Blob Storage Hot LRS (indicative) | Indicative storage and transaction allowance (about CAD 0.10) | 0.10 |
| **Implemented architecture: Azure subtotal** | | **152.67** |
| AKS Free control plane (proposed) | No management fee | 0.00 |
| Two D4s v5 Linux VMs (indicative) | 2 × 730 × US$0.204 × 1.43 | 425.91 |
| Two E10 128 GiB SSDs (indicative) | 2 × US$9.60 × 1.43 | 27.46 |
| Disk transaction allowance (assumed) | Budget placeholder | 1.00 |
| Standard Load Balancer (indicative) | 730 × US$0.025 × 1.43 | 26.10 |
| Two public IPv4 addresses (indicative) | 2 × 730 × US$0.005 × 1.43 | 10.44 |
| Load balancer processing (indicative) | 100 GB × US$0.005 × 1.43 | 0.72 |
| **Proposed AKS architecture total** | | **644.29** |

The local estimate excludes the developer's computer, electricity, taxes, extra polling/queue retries, excess internet egress, diagnostic ingestion, backup beyond included allocations, registry or CI overages and additional networking/security components. The proposed AKS configuration assumes a shared load balancer and two public IPs; it has not been deployed or load-tested. It is a baseline cloud prototype budget, not a production availability guarantee. The most significant fixed costs are AKS nodes and continuous stream processing. Stopping Stream Analytics outside demo sessions reduces its compute cost; Event Hubs may still incur capacity charges. Totals are calculated using unrounded component estimates; displayed figures may differ by one cent when summed. The actual job was stopped after testing, so the continuous-operation estimate is not an observed bill. A production workload needs measurements and an appropriate availability/SLA design before sizing.

Pricing sources (accessed December 9, 2026):
- [Azure Retail Prices API](https://learn.microsoft.com/en-us/rest/api/cost-management/retail-prices/azure-retail-prices) — student's CAD query results; attach/redact the screenshots.
- [Stream Analytics pricing and tiers](https://azure.microsoft.com/en-us/pricing/details/stream-analytics/), [SU scale mapping](https://learn.microsoft.com/en-us/azure/stream-analytics/stream-analytics-streaming-unit-consumption).
- [Service Bus billing](https://learn.microsoft.com/en-us/azure/service-bus-messaging/service-bus-pricing-billing), [Cosmos DB pricing](https://azure.microsoft.com/en-ca/pricing/details/cosmos-db/), [Event Hubs pricing](https://azure.microsoft.com/en-ca/pricing/details/event-hubs/).
- [AKS tiers](https://learn.microsoft.com/en-us/azure/aks/free-standard-pricing-tiers), [AKS system pools](https://learn.microsoft.com/en-us/azure/aks/use-system-pools).
- Indicative USD rates: [D4s v5 regional price](https://whichvm.com/azure/d4s-v5), [regional blob rates](https://costfluent.com/tools/storage/azure/swedencentral), [SSD rate comparison](https://zoorik.com/ebs-and-azure-disk-pricing), [regional networking price comparison](https://gist.github.com/prbeegala/7f095557b2760b00902729948bb43d36). Replace indicative rates with official [Azure Pricing Calculator](https://azure.microsoft.com/en-ca/pricing/calculator/) or CAD API values before finalizing.

## 9. Troubleshooting and limitations

- **AKS quota:** Student subscription regional vCPU quota and SKU availability prevented the intended AKS deployment. The local Docker Desktop cluster enabled implementation and testing of the Azure-backed application. This does not establish that the AKS requirement has been satisfied. Attach quota/error screenshots and any instructor response.
- **Cosmos DB location:** The portal displayed only EUAP regions. Azure CLI creation in Sweden Central succeeded with `EnableServerless`, establishing that the region was available through the CLI for this account. Attach portal and CLI evidence.
- **CI/CD image transfer:** The first deployment jobs failed with `Unexpected image`. The workflow initially passed a complete image name as a job output; GitHub secret masking was a likely cause because it contained the Docker username registered as a secret. The revised workflow passes only the tag and reconstructs the image in the deploy job. All five corrected pipelines succeeded. The specific masking warning has not been independently confirmed.
- **Delivery consistency:** The consumer acknowledges messages after persistence and the completion handler avoids repeated sales publishing for completed orders within the prototype design. A crash or Event Hubs failure after a database update can still cause a missing sales event. A durable transactional outbox and idempotent consumer would be future improvements. The single-process guard is not a distributed lock.
- The original product-service AI configuration remains in the baseline manifest; AI product generation is not part of the demo. The unused feature and configuration can be removed in a future cleanup.

## 10. Starter code and generative AI disclosure

The course-provided Algonquin Pet Store (On Steroids) Lab 8/9 source, Dockerfiles, deployment conventions and existing SDK integrations were reused. The project changes include electronics catalog data, Best Buy-themed customer and employee interfaces, removal of AI product-generation UI, Service Bus SAS integration and message settlement changes, Cosmos DB persistence and duplicate protection, Event Hubs sales publishing, Stream Analytics configuration, consolidated Kubernetes manifests, and five independent CI/CD workflows.

OpenAI ChatGPT assisted with planning, source analysis, generation and revision of code patches, Kubernetes manifests, CI/CD workflows, troubleshooting, architecture and documentation, and cost modeling. The student configured resources, ran the builds and deployments, and performed the reported tests. Review the generated code and documentation and adapt this disclosure to the course's exact AI citation policy. Cite the exact starter repository URL supplied by the instructor and credit third-party product images used in the demo before submission.

## 11. Manager pitch

YouTube link: [demo](https://youtu.be/zJXbWxleSXA). **Note** The video exceeds the 15-minute time limit by approximately three minutes due to the live demonstrations and explanations of the retail workflow, business analytics, and CI/CD pipeline. I apologize for exceeding the time limit and appreciate your understanding.
