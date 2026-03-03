# user-service

User management and authentication microservice for Acme Corp. Provides user CRUD operations and JWT-based authentication.

## Architecture

This service uses several internal Acme libraries:
- **[authtokens](https://github.com/helix-acme-corp-demo/authtokens)** — JWT token creation and validation
- **[logpipe](https://github.com/helix-acme-corp-demo/logpipe)** — Structured JSON logging with correlation IDs
- **[cachex](https://github.com/helix-acme-corp-demo/cachex)** — In-memory caching for user lookups
- **[envelope](https://github.com/helix-acme-corp-demo/envelope)** — Standardized API response formatting

## API Endpoints

### Health Check
```
GET /health
```

### Login
```bash
curl -X POST http://localhost:8081/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@acme.corp","password":"admin123"}'
```

### Create User
```bash
curl -X POST http://localhost:8081/users \
  -H "Content-Type: application/json" \
  -d '{"email":"alice@acme.corp","name":"Alice","password":"secret"}'
```

### Get User
```bash
curl http://localhost:8081/users/{id}
```

### List Users
```bash
curl http://localhost:8081/users
```

### Delete User
```bash
curl -X DELETE http://localhost:8081/users/{id}
```

## Running

```bash
go run ./cmd/server
```

## Default Admin User

- Email: `admin@acme.corp`
- Password: `admin123`

## License

MIT
