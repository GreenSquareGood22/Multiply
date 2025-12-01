# API Maintenance Guide

This guide explains how to maintain the JSON API (`internal/api`) alongside the HTML handlers (`internal/handlers`).

## Architecture Overview

The application uses a **Service Layer Pattern** to share business logic between the HTML frontend and the JSON API.

```mermaid
graph TD
    A[HTTP Request] --> B{Router}
    B -->|/api/v1/*| C[API Handlers]
    B -->|/*| D[HTML Handlers]
    C --> E[Service Layer]
    D --> E
    E --> F[Repository]
    F --> G[Database]
```

- **`internal/api`**: Contains handlers that parse JSON requests and return JSON responses.
- **`internal/handlers`**: Contains handlers that parse Form requests and render HTML templates.
- **`internal/service`**: Contains the business logic. **Both handler packages must use this layer.**

## Adding New Features

When adding a new feature (e.g., "Update Job"):

1.  **Update Service Layer**: Add the method to `internal/service/service.go`.
    ```go
    func (s *Service) UpdateJob(id string, ...) error { ... }
    ```

2.  **Update HTML Handler**: Add the handler to `internal/handlers/handlers.go`.
    ```go
    func (h *Handler) UpdateJob(c echo.Context) error {
        // Parse Form
        // Call s.svc.UpdateJob(...)
        // Redirect
    }
    ```

3.  **Update API Handler**: Add the handler to `internal/api/handlers.go`.
    ```go
    func (h *Handler) UpdateJob(c echo.Context) error {
        // Parse JSON
        // Call s.svc.UpdateJob(...)
        // Return JSON
    }
    ```

4.  **Register Routes**: Update `cmd/server/main.go` to register both routes.

## Synchronization Rules

- **Do not duplicate logic**: If you find yourself writing the same logic in both handlers, move it to the Service layer.
- **Keep signatures similar**: Try to keep the handler method names similar between packages (e.g., `CreateJob` in both).
- **Test both**: When modifying a feature, ensure both the UI and the API still work.
