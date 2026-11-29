## **Important Commands – LMS **

**1. Start Consul**

Purpose: Start Consul in development mode.

```
consul agent -dev -client=127.0.0.1
```

**2. Generate Book Service Swagger Documentation**

Purpose: Generate Swagger documentation for Book Service.

```
swag init -g .\cmd\book-service\main.go -o .\services\book\docs
```

**3. Generate Member Service Swagger Documentation**

Purpose: Generate Swagger documentation only for Member Service.

```
    swag init -g main.go -d .\cmd\member-service,.\services\member\controller,.\services\member\dto -o .\services\member\docs
```

**4. Format Member Service Main File**

Purpose: Format Go code.

```
gofmt -w .\cmd\member-service\main.go
```

**5. Format Member Service Implementation**

Purpose: Format the service implementation after adding ID sorting.

```
gofmt -w .\services\member\service\service_impl.go
```

**6. Compile-Check the Project**

Purpose: Check whether all Go packages compile.

```
go test ./...
```

**7. Start Book Service**

Purpose: Run Book Service.

```
go run .\cmd\book-service
```

**8. Start Member Service**

Purpose: Run Member Service.

```
go run .\cmd\member-service
```
