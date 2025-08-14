# Docker Chaperone DB PoC

This repository provides a ready-to-run Docker Compose setup for a high-throughput logging system using Go and local DynamoDB. It is designed for proof-of-concept use and can be scaled or migrated to serverless in the future.

## Features
- **Local DynamoDB** for fast, easy development and testing.
- **Go Logger Service** that accepts batch Chrome browser network logs via HTTP POST and stores them in DynamoDB.
- **High-throughput**: Designed to handle thousands of users and batch log uploads.
- **Easy testing**: Includes a basic Go test for the log handler.

## Structure
```
├── docker-compose.yml
├── go-logger
│   ├── Dockerfile
│   └── src
│       ├── main.go
│       ├── main_test.go
│       └── go.mod
└── README.md
```

## Quick Start
1. **Build and run the stack:**
   ```bash
   docker compose up --build
   ```
2. **Send logs to the Go logger:**
   - Create a file `logs.json` with sample payload:
     ```json
     [
       {
         "userId": "user123",
         "logs": [
           {"url": "https://example.com", "method": "GET", "status": 200, "timestamp": "2025-08-14T12:00:00Z"}
         ]
       }
     ]
     ```
   - Send logs:
     ```bash
     curl -X POST -H "Content-Type: application/json" --data @logs.json http://localhost:8080/logs
     ```

## Testing
To run Go unit tests for the logger handler:
```bash
cd go-logger/src
go test -v
```

## Next Steps
- Add more tests and monitoring.
- Integrate with real DynamoDB or migrate to serverless.
- Expand log schema and validation as needed.

## License
MIT
