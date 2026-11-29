\# Library Management System (LMS)



A microservices-based Library Management System developed using \*\*Golang, Gin, GORM, PostgreSQL, REST APIs, GraphQL, JWT, Swagger/OpenAPI, and HashiCorp Consul\*\*.



This project demonstrates how to design and develop a distributed backend application using microservices architecture, API Gateway, inter-service communication, service discovery, centralized logging, distributed request tracking, authentication, authorization, and resilience techniques.



\---



\# 1. Project Overview



The Library Management System manages books, library members, borrowing operations, and book returns.



The application is divided into five independently running services:



1\. \*\*API Gateway\*\* – Provides a single entry point for client requests and handles routing, authentication, authorization, and request tracking.

2\. \*\*Book Service\*\* – Manages book information and book availability.

3\. \*\*Member Service\*\* – Manages member information and member credentials.

4\. \*\*Borrowing Service\*\* – Manages borrowing records, book returns, and borrowing business rules.

5\. \*\*Auth Service\*\* – Handles Admin and Member login and JWT generation.



The services communicate through HTTP-based REST APIs. HashiCorp Consul provides service registration and discovery, allowing services to locate other services dynamically.



Each business service owns its respective PostgreSQL database.



\## Main objectives



\- Understand Go microservices architecture.

\- Implement REST APIs using Gin.

\- Perform database operations using GORM and PostgreSQL.

\- Implement GraphQL queries and mutations.

\- Implement JWT authentication and role-based authorization.

\- Implement API Gateway routing and request forwarding.

\- Implement inter-service communication using a reusable HTTP client.

\- Implement service registration and discovery using Consul.

\- Implement distributed request tracking using Request IDs and Correlation IDs.

\- Implement reusable shared middleware and utility packages.

\- Apply resilience techniques such as timeouts, retries, and circuit breaking.

\- Generate interactive API documentation using Swagger/OpenAPI.

\- Use structured logging with Go's `slog` package.



\---



\# 2. Technology Stack



| Technology | Usage |

|---|---|

| Go (Golang) | Backend programming language |

| Gin | HTTP web framework |

| GORM | Object Relational Mapping |

| PostgreSQL | Relational database |

| REST APIs | Service and client communication |

| GraphQL | Flexible queries and mutations |

| GraphiQL | Interactive GraphQL interface |

| JWT | Authentication and authorization |

| bcrypt | Password hashing |

| Swagger / OpenAPI | REST API documentation |

| HashiCorp Consul | Service registration and discovery |

| slog | Structured logging |

| Git and GitHub | Version control |



\---



\# 3. System Architecture



The project follows a microservices architecture with an API Gateway as the entry point.



```text

&#x20;                        CLIENT

&#x20;                           |

&#x20;                           |

&#x20;                           v

&#x20;                    API GATEWAY

&#x20;                     Port 8080

&#x20;                           |

&#x20;            +--------------+--------------+

&#x20;            |              |              |

&#x20;            v              v              v

&#x20;       AUTH SERVICE    BOOK SERVICE   MEMBER SERVICE

&#x20;         Port 8084      Port 8081       Port 8082

&#x20;                           |              |

&#x20;                           |              |

&#x20;                        book\_db        member\_db

&#x20;                           ^

&#x20;                           |

&#x20;                           |

&#x20;                    BORROWING SERVICE

&#x20;                        Port 8083

&#x20;                           |

&#x20;                           |

&#x20;                      borrowing\_db





&#x20;                HASHICORP CONSUL

&#x20;                    Port 8500

&#x20;              Service Registration

&#x20;                Service Discovery

```



\### How the architecture works



1\. A client sends an HTTP request to the API Gateway.

2\. The Gateway identifies the requested operation.

3\. For protected operations, the Gateway validates the JWT token.

4\. The Gateway checks the user's role and permissions.

5\. The Gateway discovers the required backend service through Consul.

6\. The Gateway forwards the request using the shared HTTP client.

7\. The backend service processes the request and communicates with its database or another service when necessary.

8\. The response travels back through the Gateway to the client.



The Gateway provides a single entry point, while each microservice maintains its own business responsibilities.



\---



\# 4. Complete Project Structure



```text

lms/

│

├── .env

├── .env.example

├── .gitignore

├── go.mod

├── go.sum

│

├── cmd/

│   ├── imp\_cmds.md

│   │

│   ├── api-gateway/

│   │   ├── main.go

│   │   ├── graphql\_gateway.go

│   │   ├── swagger.go

│   │   ├── lms-graphql-gateway-testing.md

│   │   └── docs/

│   │       ├── docs.go

│   │       ├── swagger.json

│   │       └── swagger.yaml

│   │

│   ├── auth-service/

│   │   └── main.go

│   │

│   ├── book-service/

│   │   ├── main.go

│   │   └── docs.go

│   │

│   ├── borrowing-service/

│   │   └── main.go

│   │

│   └── member-service/

│       └── main.go

│

├── config/

│   └── config.go

│

├── database/

│   └── database.go

│

├── logs/

│   ├── api-gateway.log

│   ├── auth-service.log

│   ├── book-service.log

│   ├── borrowing-service.log

│   └── member-service.log

│

├── scripts/

│

├── services/

│   │

│   ├── auth/

│   │   ├── controller/

│   │   │   ├── auth\_controller.go

│   │   │   └── routes.go

│   │   ├── docs/

│   │   ├── dto/

│   │   │   └── auth\_dto.go

│   │   ├── model/

│   │   ├── repository/

│   │   └── service/

│   │       ├── service.go

│   │       └── service\_impl.go

│   │

│   ├── book/

│   │   ├── controller/

│   │   │   ├── controller.go

│   │   │   └── controller\_impl.go

│   │   ├── docs/

│   │   │   ├── docs.go

│   │   │   ├── swagger.json

│   │   │   └── swagger.yaml

│   │   ├── dto/

│   │   │   └── book\_dto.go

│   │   ├── graphql/

│   │   │   ├── handler.go

│   │   │   ├── schema.go

│   │   │   ├── sample\_Input\_queries.md

│   │   │   ├── mutations/

│   │   │   │   └── book\_mutations.go

│   │   │   ├── queries/

│   │   │   │   └── book\_queries.go

│   │   │   ├── resolver/

│   │   │   │   └── book\_resolver.go

│   │   │   └── types/

│   │   │       └── book\_type.go

│   │   ├── model/

│   │   │   └── book.go

│   │   ├── repository/

│   │   │   ├── repository.go

│   │   │   └── repository\_impl.go

│   │   ├── routes/

│   │   │   └── routes.go

│   │   └── service/

│   │       ├── service.go

│   │       └── service\_impl.go

│   │

│   ├── borrowing/

│   │   ├── controller/

│   │   │   ├── controller.go

│   │   │   └── routes.go

│   │   ├── docs/

│   │   │   ├── docs.go

│   │   │   ├── swagger.json

│   │   │   └── swagger.yaml

│   │   ├── dto/

│   │   │   └── borrowing\_dto.go

│   │   ├── graphql/

│   │   │   ├── handler.go

│   │   │   ├── schema.go

│   │   │   ├── sample\_queries.md

│   │   │   ├── inputs/

│   │   │   │   └── borrowing\_input.go

│   │   │   ├── mutations/

│   │   │   │   └── borrowing\_mutations.go

│   │   │   ├── queries/

│   │   │   │   └── borrowing\_queries.go

│   │   │   ├── resolver/

│   │   │   │   └── borrowing\_resolver.go

│   │   │   └── types/

│   │   │       ├── borrowing\_response\_type.go

│   │   │       └── borrowing\_type.go

│   │   ├── model/

│   │   │   └── borrowing.go

│   │   ├── repository/

│   │   │   ├── repository.go

│   │   │   └── repository\_impl.go

│   │   ├── routes/

│   │   └── service/

│   │       ├── service.go

│   │       └── service\_impl.go

│   │

│   └── member/

│       ├── controller/

│       │   ├── controller.go

│       │   ├── controller\_impl.go

│       │   ├── credential\_controller.go

│       │   ├── credential\_routes.go

│       │   └── routes.go

│       ├── docs/

│       │   ├── docs.go

│       │   ├── swagger.json

│       │   └── swagger.yaml

│       ├── dto/

│       │   ├── credential\_dto.go

│       │   └── member\_dto.go

│       ├── graphql/

│       │   ├── handler.go

│       │   ├── routes.go

│       │   ├── schema.go

│       │   ├── sample\_queries.md

│       │   ├── mutations/

│       │   │   └── member\_mutations.go

│       │   ├── queries/

│       │   │   └── member\_queries.go

│       │   ├── resolver/

│       │   │   └── member\_resolver.go

│       │   └── types/

│       │       └── member\_types.go

│       ├── model/

│       │   └── member.go

│       ├── repository/

│       │   ├── repository.go

│       │   └── repository\_impl.go

│       ├── routes/

│       └── service/

│           ├── credential\_service.go

│           ├── service.go

│           └── service\_impl.go

│

└── shared/

&#x20;   ├── discovery/

&#x20;   │   ├── discovery.go

&#x20;   │   └── discovery\_impl.go

&#x20;   ├── httpclient/

&#x20;   │   ├── client.go

&#x20;   │   └── client\_impl.go

&#x20;   ├── logger/

&#x20;   │   └── logger.go

&#x20;   ├── middleware/

&#x20;   │   ├── correlation\_id.go

&#x20;   │   ├── request\_id.go

&#x20;   │   └── request\_logging.go

&#x20;   ├── resilience/

&#x20;   ├── response/

&#x20;   │   └── response.go

&#x20;   └── validation/

&#x20;       └── validation.go

```



\## 4.1 Root-level files and folders



| File / Folder | Responsibility |

|---|---|

| `.env` | Local environment configuration and secrets |

| `.env.example` | Example environment variable configuration |

| `.gitignore` | Files and folders excluded from Git |

| `go.mod` | Go module definition and direct dependencies |

| `go.sum` | Dependency checksums |

| `cmd/` | Entry points for all applications |

| `config/` | Centralized environment configuration |

| `database/` | Reusable database initialization |

| `logs/` | Application log files |

| `scripts/` | Location for project automation scripts |

| `services/` | Microservice business implementations |

| `shared/` | Reusable components shared across services |



\## 4.2 Command entry points – `cmd/`



The `cmd` directory contains the executable entry point of every service.



Each `main.go` initializes the required configuration, dependencies, routes, middleware, logging, and service registration.



\### `cmd/api-gateway/`



| File | Responsibility |

|---|---|

| `main.go` | Initializes and starts the API Gateway, registers routes and middleware, and connects to backend services |

| `graphql\_gateway.go` | Handles incoming GraphQL requests and forwards operations to the appropriate service |

| `swagger.go` | Defines the Gateway's OpenAPI documentation |

| `docs/` | Generated Gateway Swagger documentation |

| `lms-graphql-gateway-testing.md` | GraphQL Gateway testing examples |



\### Other service entry points



| File | Responsibility |

|---|---|

| `cmd/auth-service/main.go` | Starts Auth Service |

| `cmd/book-service/main.go` | Starts Book Service |

| `cmd/member-service/main.go` | Starts Member Service |

| `cmd/borrowing-service/main.go` | Starts Borrowing Service |



\## 4.3 Configuration – `config/`



`config/config.go` loads application configuration from environment variables.



It centralizes configuration such as:



\- Database connection information.

\- Service ports.

\- Consul address.

\- JWT secret and expiration.

\- Admin credentials.

\- Other application settings.



This avoids hardcoding credentials and configuration values in service source code.



\## 4.4 Database – `database/`



`database/database.go` contains reusable database connection and initialization functionality.



The business services use PostgreSQL through GORM.



The system maintains separate databases for Book, Member, and Borrowing operations.



\## 4.5 Service implementation – `services/`



Each microservice follows a layered structure to separate HTTP handling, business logic, database operations, and data transfer.



\### Controller layer



The controller layer handles incoming HTTP requests.



Responsibilities:



\- Read path, query, and body parameters.

\- Validate request data.

\- Call the appropriate service method.

\- Return HTTP responses.



\### DTO layer



DTO means Data Transfer Object.



DTOs define the structure of incoming requests and outgoing responses.



They help keep API data separate from internal database models.



The application uses DTOs instead of exposing database models directly through APIs.



\### Model layer



The model layer defines the database entities used by GORM.



For example:



\- Book model.

\- Member model.

\- Borrowing model.



Models represent the data stored in PostgreSQL.



\### Repository layer



The repository layer handles database access.



Responsibilities include:



\- Creating records.

\- Retrieving records.

\- Updating records.

\- Deleting records.

\- Filtering and sorting records.

\- Pagination.

\- Executing database queries.



The repository interface separates database operations from business logic.



\### Service layer



The service layer contains application business logic.



It coordinates repository operations, performs business validations, and handles interactions with other services when necessary.



The service interface defines the operations, while the implementation contains their actual behavior.



\### Routes layer



The routes layer registers HTTP endpoints and connects them to the appropriate controllers.



\### GraphQL layer



The GraphQL implementation is separated into individual components.



| Component | Responsibility |

|---|---|

| `handler.go` | Handles GraphQL HTTP requests |

| `schema.go` | Defines the GraphQL schema |

| `queries/` | Defines query operations |

| `mutations/` | Defines mutation operations |

| `resolver/` | Executes query and mutation business logic |

| `types/` | Defines GraphQL object and response types |

| `inputs/` | Defines GraphQL input structures where applicable |



The Book, Member, and Borrowing services maintain their own GraphQL schemas and operations.



\## 4.6 Shared packages – `shared/`



The `shared` directory contains reusable components that are used by multiple services.



The purpose is to avoid duplicating common functionality across microservices.



\### A. Shared HTTP Client – `shared/httpclient/`



Files:



\- `client.go`

\- `client\_impl.go`



The shared HTTP client provides a common way for services to communicate with other services through HTTP.



It is used for inter-service communication rather than implementing a separate HTTP client in every service.



Responsibilities include:



\- Sending HTTP requests.

\- Handling HTTP responses.

\- Passing request headers.

\- Propagating the Correlation ID.

\- Applying configured HTTP timeouts.

\- Supporting consistent communication between services.



\*\*Example communication flow:\*\*



```text

Client

&#x20; |

&#x20; v

API Gateway

&#x20; |

&#x20; v

Borrowing Service

&#x20; |

&#x20; +--------------------+

&#x20; |                    |

&#x20; v                    v

Book Service       Member Service

```



When a Member borrows a book, the Borrowing Service needs to verify the Member and Book.



It uses the shared HTTP client to communicate with the Member Service and Book Service.



This keeps inter-service communication consistent and reusable.



\### B. Service Discovery – `shared/discovery/`



Files:



\- `discovery.go`

\- `discovery\_impl.go`



This package integrates the application with HashiCorp Consul.



It provides reusable service registration and discovery functionality.



\*\*Service registration:\*\*



When a service starts, it registers itself with Consul using its service name, address, port, and health-check configuration.



\*\*Service discovery:\*\*



When one service needs to communicate with another service, it asks Consul to locate a healthy instance.



For example:



```text

Borrowing Service

&#x20;      |

&#x20;      | Needs Book Service

&#x20;      v

Consul Service Discovery

&#x20;      |

&#x20;      | Returns healthy Book Service address

&#x20;      v

Book Service

```



Benefits:



\- Avoids hardcoding backend service URLs.

\- Supports dynamic service lookup.

\- Allows services to locate registered instances.

\- Provides service health information.

\- Reduces direct dependency on fixed service addresses.



\### C. Centralized Logging – `shared/logger/`



File:



\- `logger.go`



This package provides a reusable logging setup using Go's `slog` package.



It provides structured logging across the services.



Log information can include:



\- Service name.

\- Log level.

\- Request ID.

\- Correlation ID.

\- HTTP method.

\- Request path.

\- Status code.

\- Error details.



Structured JSON logging makes application logs easier to read, search, and troubleshoot.



\### D. Shared Middleware – `shared/middleware/`



Files:



\- `correlation\_id.go`

\- `request\_id.go`

\- `request\_logging.go`



Middleware is code that executes during the HTTP request and response lifecycle.



Instead of writing the same middleware separately for each service, the project uses reusable shared middleware.



\*\*1. Correlation ID Middleware\*\*



The Correlation ID identifies a request across multiple services.



The API Gateway generates a new Correlation ID for each incoming request and forwards the same value to downstream services.



Example:



```text

Client Request

&#x20;     |

&#x20;     v

API Gateway

&#x20;     |

&#x20;     | Correlation ID: CORR-123

&#x20;     |

&#x20;     v

Borrowing Service

&#x20;     |

&#x20;     | Correlation ID: CORR-123

&#x20;     |

&#x20;     +-------------------+

&#x20;     |                   |

&#x20;     v                   v

Book Service         Member Service

&#x20;     |                   |

&#x20;     | CORR-123          | CORR-123

&#x20;     |                   |

&#x20;     +-------------------+

```



The Correlation ID remains unchanged throughout the request flow.



\*\*2. Request ID Middleware\*\*



Every service independently generates its own Request ID.



A Request ID identifies a request handled by one particular service.



Example:



| Service | Request ID | Correlation ID |

|---|---|---|

| API Gateway | REQ-GATEWAY-1 | CORR-123 |

| Borrowing Service | REQ-BORROW-1 | CORR-123 |

| Book Service | REQ-BOOK-1 | CORR-123 |

| Member Service | REQ-MEMBER-1 | CORR-123 |



The Request IDs are different, but the Correlation ID is the same.



\*\*3. Request Logging Middleware\*\*



This middleware records HTTP request information.



It helps track:



\- Incoming requests.

\- HTTP methods.

\- Request paths.

\- Response status codes.

\- Request processing duration.

\- Request IDs and Correlation IDs.



\### E. Resilience – `shared/resilience/`



This area is intended for reusable resilience functionality.



Resilience means designing the application to handle temporary failures and unavailable dependencies without allowing failures to spread unnecessarily across the system.



Important resilience techniques include:



\*\*1. Timeout\*\*



A timeout limits how long an application waits for another service to respond.



If a downstream service does not respond within the configured time, the request can fail instead of waiting indefinitely.



\*\*2. Retry\*\*



Retry attempts an operation again when a temporary failure occurs.



Retries should be limited and applied carefully, especially for operations that may create duplicate records.



\*\*3. Circuit Breaker\*\*



A circuit breaker protects a service from repeatedly calling an unavailable dependency.



It generally has three states:



| State | Description |

|---|---|

| Closed | Requests are allowed to reach the downstream service |

| Open | Requests are blocked temporarily because failures reached the configured threshold |

| Half-Open | A limited request is allowed to check whether the downstream service has recovered |



Circuit breaker flow:



```text

&#x20;       Request

&#x20;          |

&#x20;          v

&#x20;    Circuit Breaker

&#x20;          |

&#x20;     +----+----+

&#x20;     |         |

&#x20;     v         v

&#x20;   Closed     Open

&#x20;     |         |

&#x20;     v         v

&#x20; Call service  Reject request

&#x20;     |

&#x20;     v

&#x20; Check result

&#x20;     |

&#x20;     +----------------+

&#x20;     |                |

&#x20;     v                v

&#x20;  Success          Repeated failures

&#x20;     |                |

&#x20;     v                v

&#x20;  Closed             Open

&#x20;                        |

&#x20;                        v

&#x20;                   Half-Open

&#x20;                        |

&#x20;                 Test service

&#x20;                        |

&#x20;                 +------+------+

&#x20;                 |             |

&#x20;                 v             v

&#x20;               Success       Failure

&#x20;                 |             |

&#x20;                 v             v

&#x20;               Closed         Open

```



Circuit breaking helps prevent repeated calls to an unhealthy dependency and gives it time to recover.



\*\*4. Fault tolerance\*\*



Fault tolerance means handling failures in one service without unnecessarily bringing down the entire application.



For example, if the Book Service is unavailable, the Gateway should return an appropriate service-unavailable response rather than waiting indefinitely.



The application uses resilience mechanisms around service communication to improve reliability.



\### F. Shared Response – `shared/response/`



File:



\- `response.go`



This package provides reusable response-related functionality.



It helps maintain consistent API response structures and avoid repeating common response formatting logic across controllers.



\### G. Shared Validation – `shared/validation/`



File:



\- `validation.go`



This package contains reusable validation functionality.



It helps maintain consistent input validation across services.



Examples include:



\- Required field validation.

\- String validation.

\- Numeric validation.

\- Email validation.

\- Request data validation.



The shared validation package reduces duplicated validation logic.



\---



\# 5. Microservices and Responsibilities



\## 5.1 Book Service



\*\*Port:\*\* 8081



\*\*Database:\*\* `book\_db`



The Book Service manages the library's book information.



Responsibilities:



\- Create books.

\- Retrieve books.

\- Update book information.

\- Delete books.

\- Manage total and available copies.

\- Provide GraphQL queries and mutations.

\- Support pagination, filtering, and sorting.



Book information includes:



\- ID

\- Title

\- Author

\- ISBN

\- Category

\- Publisher

\- Total Copies

\- Available Copies

\- Description

\- Created At

\- Updated At



The Borrowing Service communicates with the Book Service to check book availability and update available copies during borrowing and returns.



\## 5.2 Member Service



\*\*Port:\*\* 8082



\*\*Database:\*\* `member\_db`



The Member Service manages library member information.



Responsibilities:



\- Create members.

\- Retrieve members.

\- Update member information.

\- Delete members.

\- Verify member credentials for login.

\- Support pagination, filtering, and sorting.

\- Provide GraphQL queries and mutations.



Member information includes:



\- ID

\- Name

\- Age

\- Email

\- Phone Number

\- Username

\- Password Hash

\- Created At

\- Updated At



The password is stored as a bcrypt hash and is never returned in API responses.



The Auth Service communicates with the Member Service to verify Member login credentials.



\## 5.3 Borrowing Service



\*\*Port:\*\* 8083



\*\*Database:\*\* `borrowing\_db`



The Borrowing Service manages book borrowing and returning operations.



Responsibilities:



\- Create borrowing records.

\- Retrieve borrowing records.

\- Track borrowing history.

\- Return borrowed books.

\- Maintain borrowing status.

\- Validate Member and Book information.

\- Communicate with Book and Member Services.

\- Support pagination, filtering, and sorting.



Borrowing information includes:



\- ID

\- Book ID

\- Member ID

\- Borrow Date

\- Due Date

\- Return Date

\- Status

\- Created At

\- Updated At



\### Borrowing business rules



\- A book must exist before it can be borrowed.

\- A Member must exist before borrowing.

\- The book must have available copies.

\- A Member cannot have more than five active borrowings.

\- A Member cannot borrow the same book again while an active borrowing exists.

\- Book availability is updated after successful borrowing.

\- Book availability is restored after a successful return.

\- Failed operations should not leave inconsistent borrowing and book availability records.



\## 5.4 Auth Service



\*\*Port:\*\* 8084



The Auth Service handles user authentication.



Responsibilities:



\- Admin login.

\- Member login.

\- Member credential verification through Member Service.

\- Password verification.

\- JWT token generation.

\- Token claim generation.



The project uses predefined Admin credentials configured through environment variables. Member accounts are created through the Admin's authorized operations.



There is no separate Auth database.



\## 5.5 API Gateway



\*\*Port:\*\* 8080



The API Gateway acts as the single entry point for client requests.



Responsibilities:



\- Route REST requests to the correct service.

\- Forward GraphQL requests to the correct service.

\- Authenticate protected requests using JWT.

\- Enforce Admin and Member permissions.

\- Discover backend services through Consul.

\- Use the shared HTTP client for communication.

\- Generate and propagate Correlation IDs.

\- Apply request tracking and logging.

\- Handle backend service errors.

\- Provide Gateway Swagger documentation.



The Gateway prevents clients from directly depending on internal service locations.



\---



\# 6. Service Ports and Databases



\## Service ports



| Component | Port |

|---|---:|

| API Gateway | 8080 |

| Book Service | 8081 |

| Member Service | 8082 |

| Borrowing Service | 8083 |

| Auth Service | 8084 |

| Consul | 8500 |

| PostgreSQL | 5432 |



\## Database mapping



| Database | Service |

|---|---|

| `book\_db` | Book Service |

| `member\_db` | Member Service |

| `borrowing\_db` | Borrowing Service |



The Auth Service does not have its own database.



\---



\# 7. Inter-Service Communication



The application uses HTTP-based inter-service communication through the reusable shared HTTP client.



The services do not directly depend on one another's internal database.



\### Example: Borrowing a book



```text

Client

&#x20; |

&#x20; v

API Gateway

&#x20; |

&#x20; v

Borrowing Service

&#x20; |

&#x20; +---------------------------+

&#x20; |                           |

&#x20; v                           v

Book Service              Member Service

&#x20; |                           |

&#x20; v                           v

book\_db                    member\_db

```



When a Member requests to borrow a book:



1\. The request reaches the API Gateway.

2\. The Gateway authenticates the Member.

3\. The Gateway identifies the Member from JWT claims.

4\. The Gateway forwards the request to the Borrowing Service.

5\. The Borrowing Service verifies the Member through the Member Service.

6\. The Borrowing Service verifies the Book through the Book Service.

7\. The Borrowing Service checks borrowing restrictions and availability.

8\. The Book Service updates available copies.

9\. The Borrowing Service creates the borrowing record.

10\. The result is returned to the client through the Gateway.



\### Why use a shared HTTP client?



\- Reusable communication logic.

\- Consistent request handling.

\- Centralized timeout configuration.

\- Consistent header propagation.

\- Correlation ID propagation.

\- Easier maintenance.

\- Less duplicated code.



\---



\# 8. Service Registration and Discovery Using Consul



The project uses HashiCorp Consul for service registration and discovery.



Consul helps services find each other dynamically without hardcoding service URLs.



\## Service registration



When a microservice starts, it registers itself with Consul.



The registration contains information such as:



\- Service name.

\- Service ID.

\- Service address.

\- Service port.

\- Health-check configuration.



\## Service discovery



When a service needs another service, it queries Consul to locate a healthy instance.



For example, the Borrowing Service discovers the Book Service and Member Service using their registered service names.



\## Consul UI



```text

http://localhost:8500

```



From the Consul UI, you can inspect:



\- Registered services.

\- Service instances.

\- Health-check status.

\- Healthy instances.

\- Unhealthy instances.



\## Why Consul?



\- Dynamic service discovery.

\- Centralized service registry.

\- Health-check integration.

\- Reduced dependency on hardcoded URLs.

\- Easier service-to-service communication.

\- Better support for independently running microservices.



\---



\# 9. Distributed Request Tracking



The project implements distributed request tracking using Request IDs and Correlation IDs.



This makes it easier to follow one request across multiple services.



\## Request ID



Each service independently generates a Request ID for the request it handles.



For example:



```text

Gateway Request ID:     REQ-001

Borrowing Request ID:   REQ-002

Book Request ID:        REQ-003

Member Request ID:      REQ-004

```



Every service has its own Request ID.



\## Correlation ID



The Correlation ID identifies the overall request flow.



The API Gateway generates a new Correlation ID for each incoming request and forwards the same ID to downstream services.



Example:



```text

API Gateway

&#x20; Request ID: REQ-001

&#x20; Correlation ID: CORR-100

&#x20;      |

&#x20;      v

Borrowing Service

&#x20; Request ID: REQ-002

&#x20; Correlation ID: CORR-100

&#x20;      |

&#x20;      +----------------------+

&#x20;      |                      |

&#x20;      v                      v

Book Service             Member Service

Request ID: REQ-003      Request ID: REQ-004

Correlation ID: CORR-100 Correlation ID: CORR-100

```



\## Expected behavior



| Tracking value | Behavior |

|---|---|

| Request ID | Independently generated by each service |

| Correlation ID | Generated at the Gateway and propagated unchanged |

| Gateway request | Receives a new Correlation ID |

| Downstream requests | Reuse the same Correlation ID |

| Service Request IDs | Must be different between services |



\## Benefits



\- Trace a request across multiple services.

\- Identify which service handled a request.

\- Correlate logs from different services.

\- Troubleshoot inter-service communication failures.

\- Understand request flow through the system.



\*\*Note:\*\* This project implements request correlation using IDs and structured logs. It should not be confused with a full OpenTelemetry tracing deployment, which would additionally provide spans, trace exporters, and a tracing backend.



\---



\# 10. Resilience and Fault Tolerance



Distributed applications depend on multiple services. If one service becomes unavailable, other services may experience failures while trying to communicate with it.



The project applies resilience techniques to handle such situations.



\## Timeout



A timeout prevents a service from waiting indefinitely for another service.



\## Retry



Retry allows a request to be attempted again when a temporary failure occurs, subject to configured limits and operation safety.



\## Circuit Breaker



The circuit breaker prevents repeated calls to a dependency that is consistently failing.



It has three states:



| State | Meaning |

|---|---|

| Closed | Requests are allowed |

| Open | Requests are temporarily rejected |

| Half-Open | A limited request checks whether the dependency has recovered |



\## Fault tolerance



Fault tolerance helps prevent a failure in one dependency from causing unnecessary cascading failures across the application.



\## Benefits



\- Prevents indefinite waiting.

\- Reduces repeated calls to unhealthy services.

\- Gives failed services time to recover.

\- Improves application reliability.

\- Helps control cascading failures.



\---



\# 11. Authentication and Authorization



The project uses JWT-based authentication and role-based access control.



There are two roles:



\- Admin

\- Member



The API Gateway validates JWT tokens and applies authorization rules to protected REST and GraphQL operations.



\## Login endpoint



```http

POST /api/auth/login

```



Gateway URL:



```text

http://localhost:8080/api/auth/login

```



Example Admin login request:



```json

{

&#x20; "username": "admin",

&#x20; "password": "<ADMIN\_PASSWORD\_FROM\_ENV>"

}

```



A successful login returns a JWT token.



For Member login, use the credentials of an existing Member account.



\## Authorization header



Pass the token in protected requests:



```http

Authorization: Bearer <YOUR\_JWT\_TOKEN>

```



\## Admin permissions



| Operation | Access |

|---|---|

| View all books | Allowed |

| View individual books | Allowed |

| Create books | Allowed |

| Update books | Allowed |

| Delete books | Allowed |

| View all members | Allowed |

| View individual members | Allowed |

| Create members | Allowed |

| Update members | Allowed |

| Delete members | Allowed |

| View all borrowing records | Allowed |

| View individual borrowing records | Allowed |

| Create borrowing records | Allowed |

| Return borrowed books | Allowed |

| Delete eligible borrowing records | Allowed |



\## Member permissions



| Operation | Access |

|---|---|

| View books | Allowed |

| View own member profile | Allowed |

| View other members | Not Allowed |

| View own borrowing history | Allowed |

| View other members' borrowing records | Not Allowed |

| Borrow books | Allowed |

| Return own borrowed books | Allowed |

| Create, update, or delete books | Not Allowed |

| Create, update, or delete member accounts | Not Allowed |

| Perform administrative borrowing operations | Not Allowed |



\## Important security rules



\- JWT authentication is enforced at the API Gateway.

\- Admin and Member permissions are different.

\- Member identity is obtained from JWT claims.

\- Members cannot use request-body Member IDs to access other Members' records.

\- Passwords are stored using bcrypt hashing.

\- Plaintext passwords are never returned in API responses.

\- Database credentials and JWT secrets are loaded from environment variables.



\---



\# 12. REST API Endpoints



The client accesses business APIs through the API Gateway.



Base URL:



```text

http://localhost:8080

```



\## Authentication



| Method | Endpoint | Access |

|---|---|---|

| POST | `/api/auth/login` | Public |



\## Book APIs



| Method | Endpoint | Admin | Member |

|---|---|---|---|

| GET | `/api/books` | Yes | Yes |

| GET | `/api/books/:id` | Yes | Yes |

| POST | `/api/books` | Yes | No |

| PUT | `/api/books/:id` | Yes | No |

| DELETE | `/api/books/:id` | Yes | No |



\## Member APIs



| Method | Endpoint | Admin | Member |

|---|---|---|---|

| GET | `/api/members` | Yes | No |

| GET | `/api/members/:id` | Yes | Own record only |

| POST | `/api/members` | Yes | No |

| PUT | `/api/members/:id` | Yes | No |

| DELETE | `/api/members/:id` | Yes | No |



\## Borrowing APIs



| Method | Endpoint | Admin | Member |

|---|---|---|---|

| POST | `/api/borrowings` | Yes | Yes, for self |

| GET | `/api/borrowings` | Yes | Own records only |

| GET | `/api/borrowings/:id` | Yes | Own record only |

| POST | `/api/borrowings/:id/return` | Yes | Own record only |

| DELETE | `/api/borrowings/:id` | Yes | No |



Internal service endpoints used for service-to-service communication are not exposed as public Gateway operations.



\---



\# 13. GraphQL



The Book, Member, and Borrowing services provide their own GraphQL schemas.



The API Gateway provides a single GraphQL HTTP endpoint and forwards each operation to the appropriate service.



Gateway GraphQL URL:



```text

http://localhost:8080/graphql

```



The Gateway does not combine the service schemas into one unified GraphQL schema. A single operation is routed to its corresponding backend service.



\## Book GraphQL examples



\### Get books



```graphql

query {

&#x20; books {

&#x20;   books {

&#x20;     id

&#x20;     title

&#x20;     author

&#x20;     isbn

&#x20;     category

&#x20;     total\_copies

&#x20;     available\_copies

&#x20;   }

&#x20;   total\_records

&#x20;   current\_page

&#x20;   page\_size

&#x20;   total\_pages

&#x20; }

}

```



\### Get a book



```graphql

query {

&#x20; book(id: "1") {

&#x20;   id

&#x20;   title

&#x20;   author

&#x20;   isbn

&#x20;   category

&#x20;   publisher

&#x20;   total\_copies

&#x20;   available\_copies

&#x20; }

}

```



\## Member GraphQL examples



\### Get members



```graphql

query {

&#x20; members {

&#x20;   data {

&#x20;     id

&#x20;     name

&#x20;     age

&#x20;     email

&#x20;     phoneNumber

&#x20;   }

&#x20;   totalRecords

&#x20;   page

&#x20;   limit

&#x20;   totalPages

&#x20; }

}

```



\### Get a member



```graphql

query {

&#x20; member(id: 1) {

&#x20;   id

&#x20;   name

&#x20;   username

&#x20;   age

&#x20;   email

&#x20;   phoneNumber

&#x20; }

}

```



\## Borrowing GraphQL examples



\### Get borrowing records



```graphql

query {

&#x20; borrowings {

&#x20;   success

&#x20;   message

&#x20;   total

&#x20;   page

&#x20;   totalPages

&#x20;   limit

&#x20;   data {

&#x20;     id

&#x20;     bookId

&#x20;     memberId

&#x20;     borrowDate

&#x20;     dueDate

&#x20;     returnDate

&#x20;     status

&#x20;   }

&#x20; }

}

```



\### Borrow a book



```graphql

mutation {

&#x20; borrowBook(

&#x20;   input: {

&#x20;     bookId: 1

&#x20;     memberId: 1

&#x20;   }

&#x20; ) {

&#x20;   success

&#x20;   message

&#x20;   data {

&#x20;     id

&#x20;     bookId

&#x20;     memberId

&#x20;     borrowDate

&#x20;     dueDate

&#x20;     status

&#x20;   }

&#x20; }

}

```



For Member requests, the Gateway uses the authenticated Member ID rather than trusting the Member ID supplied in the request.



\### Return a book



```graphql

mutation {

&#x20; returnBook(id: "1") {

&#x20;   success

&#x20;   message

&#x20;   data {

&#x20;     id

&#x20;     bookId

&#x20;     memberId

&#x20;     borrowDate

&#x20;     dueDate

&#x20;     returnDate

&#x20;     status

&#x20;   }

&#x20; }

}

```



Use the exact GraphQL schema and available fields when constructing additional queries and mutations.



\---



\# 14. Pagination, Filtering and Sorting



The Book, Member, and Borrowing services support list operations with pagination, filtering, and sorting where applicable.



These features allow clients to retrieve records efficiently instead of loading all records at once.



\### Pagination



Pagination divides records into pages.



Common parameters:



\- Page

\- Limit



\### Filtering



Filtering retrieves records based on selected fields.



Examples include:



\- Book title.

\- Book author.

\- Book category.

\- Member name.

\- Member email.

\- Borrowing Member ID.

\- Borrowing Book ID.

\- Borrowing status.



\### Sorting



Sorting arranges records in ascending or descending order using supported fields.



\### Combined operations



The APIs support combining pagination, filtering, and sorting.



For example, a client can retrieve the first ten books matching a title and sort them by ID.



\---



\# 15. Swagger and OpenAPI Documentation



Swagger provides interactive documentation for REST APIs.



\## API Gateway Swagger



Swagger UI:



```text

http://localhost:8080/swagger/index.html

```



OpenAPI JSON:



```text

http://localhost:8080/openapi.json

```



The Gateway Swagger specification is implemented dynamically in:



```text

cmd/api-gateway/swagger.go

```



Gateway Swagger does not require `swag init`. Update the dynamic specification and restart the Gateway when its API documentation changes.



\## Individual service Swagger



The project also contains generated Swagger documentation for the Book, Member, and Borrowing services.



Generated documentation files are stored in their respective service documentation directories.



The Auth Service documentation directory currently exists but is empty in the project structure.



The individual Swagger UI URLs should be checked against each service's registered Swagger route.



\## Install Swagger CLI



```powershell

go install github.com/swaggo/swag/cmd/swag@latest

```



Verify installation:



```powershell

swag --version

```



\## Regenerate Swagger documentation



Run the Swagger generator from the project root, using the actual annotated entry point and output directory configured for the service.



Command pattern:



```powershell

swag init -g <SERVICE\_ENTRY\_FILE> -o <SERVICE\_DOCS\_DIRECTORY>

```



After generation, restart the corresponding service and refresh its Swagger UI.



\---



\# 16. GraphiQL



GraphiQL is an interactive interface for executing GraphQL queries and mutations.



It helps developers:



\- Explore GraphQL schemas.

\- Execute queries.

\- Execute mutations.

\- Inspect responses.

\- Test GraphQL arguments and variables.



The project contains GraphQL handlers and routes in the respective service directories.



The Gateway GraphQL endpoint is:



```text

http://localhost:8080/graphql

```



GraphiQL UI routes depend on the routes configured by the individual services.



\---



\# 17. Logging



The project uses Go's `log/slog` package for structured application logging.



The shared logger is implemented in:



```text

shared/logger/logger.go

```



Log files are maintained under:



```text

logs/

```



The project structure includes separate log files for:



\- API Gateway.

\- Auth Service.

\- Book Service.

\- Member Service.

\- Borrowing Service.



Structured logging helps developers understand application behavior and troubleshoot errors.



Useful log information includes service name, log level, Request ID, Correlation ID, HTTP method, request path, response status, and error details.



\---



\# 18. Environment Configuration



The application uses `.env` for local configuration.



The `.env.example` file provides a template.



Create the local file:



```powershell

Copy-Item .env.example .env

```



Configure the following categories:



\- PostgreSQL host and port.

\- Database username and password.

\- Book, Member, and Borrowing database names.

\- Consul address.

\- JWT secret.

\- JWT expiration.

\- Admin username and password.

\- Service ports.



Use the exact environment variable names required by `config/config.go`.



\*\*Security practices:\*\*



\- Do not hardcode credentials in source code.

\- Do not commit `.env`.

\- Do not expose JWT secrets.

\- Do not return password hashes in API responses.



\---



\# 19. Project Setup



\## Prerequisites



Install:



1\. Go.

2\. PostgreSQL.

3\. HashiCorp Consul.

4\. Git.

5\. PowerShell.



Verify Go:



```powershell

go version

```



Verify Consul:



```powershell

consul version

```



\## Clone the project



```powershell

git clone <YOUR\_GITHUB\_REPOSITORY\_URL>

```



Move into the project:



```powershell

cd D:\\Tenarai\\lms

```



\## Create the databases



Execute in PostgreSQL:



```sql

CREATE DATABASE book\_db;

CREATE DATABASE member\_db;

CREATE DATABASE borrowing\_db;

```



\## Configure the environment



```powershell

Copy-Item .env.example .env

```



Update the local configuration.



\## Install Go dependencies



Run from the project root:



```powershell

go mod tidy

```



This downloads required dependencies and updates `go.mod` and `go.sum`.



Verify dependencies:



```powershell

go mod verify

```



\## Format and validate the project



```powershell

go fmt ./...

go vet ./...

go test ./...

go build ./...

```



\---



\# 20. How to Run the Project



Start PostgreSQL first.



\## Start Consul



Open a separate PowerShell terminal:



```powershell

consul agent -dev

```



Consul UI:



```text

http://localhost:8500

```



Keep Consul running.



\## Start Book Service



Open another PowerShell terminal:



```powershell

cd D:\\Tenarai\\lms

go run .\\cmd\\book-service

```



\## Start Member Service



```powershell

cd D:\\Tenarai\\lms

go run .\\cmd\\member-service

```



\## Start Borrowing Service



```powershell

cd D:\\Tenarai\\lms

go run .\\cmd\\borrowing-service

```



\## Start Auth Service



```powershell

cd D:\\Tenarai\\lms

go run .\\cmd\\auth-service

```



\## Start API Gateway



```powershell

cd D:\\Tenarai\\lms

go run .\\cmd\\api-gateway

```



\### Recommended startup order



1\. PostgreSQL.

2\. Consul.

3\. Book Service.

4\. Member Service.

5\. Borrowing Service.

6\. Auth Service.

7\. API Gateway.



Keep each service running in its own terminal.



\---



\# 21. Health Checks



The services expose health endpoints.



Check the following URLs:



| Service | Health URL |

|---|---|

| API Gateway | `http://localhost:8080/health` |

| Book Service | `http://localhost:8081/health` |

| Member Service | `http://localhost:8082/health` |

| Borrowing Service | `http://localhost:8083/health` |

| Auth Service | `http://localhost:8084/health` |



Use the Consul UI to check registered service health:



```text

http://localhost:8500

```



\---



\# 22. Testing



After all services have started, test the application through the Gateway.



Recommended testing sequence:



1\. Verify all services are registered in Consul.

2\. Check service health endpoints.

3\. Log in as Admin.

4\. Create books.

5\. Create Member accounts.

6\. Log in as a Member.

7\. Retrieve books using the Member token.

8\. Borrow a book.

9\. Retrieve borrowing history.

10\. Return the borrowed book.

11\. Verify book availability.

12\. Test Admin and Member authorization.

13\. Test GraphQL operations.

14\. Check Swagger documentation.

15\. Review logs and verify Request ID and Correlation ID propagation.



The Gateway GraphQL testing examples are maintained in:



```text

cmd/api-gateway/lms-graphql-gateway-testing.md

```



The individual service GraphQL sample files are maintained under their respective `graphql` directories.



\---



\# 23. HTTP Status Codes



| Status Code | Meaning |

|---|---|

| 200 | Request successful |

| 201 | Resource created |

| 400 | Invalid request or business validation failure |

| 401 | Missing or invalid JWT |

| 403 | User does not have permission |

| 404 | Requested resource not found |

| 500 | Internal server error |

| 503 | Backend service unavailable |



\---



\# 24. Troubleshooting



\### PostgreSQL connection failure



\- Check whether PostgreSQL is running.

\- Verify the database names.

\- Check the database username and password in `.env`.

\- Verify the PostgreSQL port.



\### Consul service discovery failure



\- Make sure Consul is running.

\- Open the Consul UI.

\- Check whether the required service is registered.

\- Check whether the service has a healthy instance.

\- Verify service registration and health-check configuration.



\### Backend service unavailable



\- Check whether the backend service is running.

\- Check its health endpoint.

\- Verify its Consul registration.

\- Review its application logs.

\- Check configured HTTP timeouts and circuit breaker behavior.



\### JWT authentication failure



\- Log in again to obtain a valid token.

\- Check the Authorization header.

\- Verify the JWT secret configuration.

\- Check token expiration.



\### Permission denied



\- Verify the user's role.

\- Check whether the requested operation is allowed for Admin or Member.

\- Members cannot perform administrative CRUD operations.



\### Swagger not loading



\- Confirm that the corresponding service is running.

\- Check the Swagger route.

\- Verify generated documentation files.

\- For Gateway Swagger, check `/openapi.json` and `cmd/api-gateway/swagger.go`.



\### GraphQL errors



\- Verify the GraphQL operation name and field names.

\- Check argument types.

\- Verify the relevant service is registered and healthy.

\- Check the backend service logs.



\---



\# 25. Useful Go Commands



Run these commands from the project root.



| Command | Description |

|---|---|

| `go version` | Check Go version |

| `go mod tidy` | Download and organize dependencies |

| `go mod download` | Download dependencies |

| `go mod verify` | Verify dependencies |

| `go fmt ./...` | Format all Go packages |

| `go vet ./...` | Check common Go coding issues |

| `go test ./...` | Run all available tests |

| `go build ./...` | Build all packages |

| `go list ./...` | List all Go packages |

| `go run .\\cmd\\book-service` | Run Book Service |

| `go run .\\cmd\\member-service` | Run Member Service |

| `go run .\\cmd\\borrowing-service` | Run Borrowing Service |

| `go run .\\cmd\\auth-service` | Run Auth Service |

| `go run .\\cmd\\api-gateway` | Run API Gateway |



\---



\# 26. Key Concepts Demonstrated



This project demonstrates practical implementation of the following backend development concepts:



| Concept | Implementation |

|---|---|

| Microservices Architecture | Five independently running services |

| API Gateway | Centralized client entry point |

| REST API Development | Gin-based HTTP endpoints |

| GraphQL | Service-specific schemas, queries, and mutations |

| Database Integration | PostgreSQL with GORM |

| Layered Architecture | Controller, DTO, Model, Repository, and Service layers |

| Dependency Reuse | Shared packages |

| Inter-Service Communication | Shared HTTP client |

| Service Registration | Consul |

| Service Discovery | Dynamic lookup of backend services |

| Distributed Request Tracking | Request ID and Correlation ID |

| Shared Middleware | Request ID, Correlation ID, and request logging |

| Centralized Logging | Structured logging with `slog` |

| Authentication | JWT |

| Authorization | Role-based access control |

| Password Security | bcrypt |

| API Documentation | Swagger/OpenAPI |

| GraphQL Testing | GraphiQL |

| Resilience | Timeouts, retries, and circuit breaker patterns |

| Fault Tolerance | Handling backend service failures |

| Pagination | Page-based data retrieval |

| Filtering | Conditional data retrieval |

| Sorting | Ascending and descending order |



\---



\# 27. Future Enhancements



Possible future improvements include:



\- Automated unit and integration testing.

\- OpenTelemetry-based distributed tracing.

\- Metrics collection and monitoring.

\- Centralized log aggregation.

\- Additional library reports.

\- Deployment automation.



\---



\# 28. Author



\*\*Reddem Ganesh Reddy\*\*



\- GitHub: https://github.com/GaneshReddyReddem

\- LinkedIn: https://linkedin.com/in/ganesh-reddy-reddem-1a271b342



\---



\*This project is developed for learning and demonstrating Go microservices architecture, REST API development, GraphQL, PostgreSQL integration, API Gateway, inter-service communication, service discovery, distributed request tracking, authentication, authorization, logging, and resilience techniques.\*

