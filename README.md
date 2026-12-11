# TaskFlow

A project management API built while exploring **Laravel Go**. This
project is a hands-on learning exercise focused on understanding the
framework's project structure, routing, request handling, API responses,
and database migrations.

> **Status:** Early development. The project has been bootstrapped and
> the initial API route is being tested. Database integration is planned
> for a later stage.

## About the Project

TaskFlow is intended to grow into a simple project and task management
backend. The goal is to build it incrementally while learning Laravel Go
and Go backend development.

## Current Progress

-   [x] Bootstrap the Laravel Go project.
-   [x] Explore the generated project structure.
-   [x] Register an API route.
-   [x] Implement and test an initial API endpoint.
-   [ ] Configure PostgreSQL.
-   [ ] Create and run database migrations.
-   [ ] Design the core project and task resources.
-   [ ] Implement CRUD endpoints.
-   [ ] Add validation and error handling.
-   [ ] Add authentication and authorization.
-   [ ] Write API tests and documentation.

## Technology

-   **Language:** Go
-   **Framework:** Laravel Go
-   **Database (planned):** PostgreSQL
-   **API testing:** Postman

## Getting Started

### Prerequisites

Make sure you have the following installed:

-   Go
-   Laravel Go CLI
-   Git

PostgreSQL will be required when database integration is introduced.

### Run the Application

Clone the repository:

``` bash
git clone <your-repository-url>
cd taskflow
```

Start the development environment:

``` bash
laravel dev
```

Follow the URL printed by the development server in your terminal to
access the application.

## API

The generated project currently includes a version endpoint:

  Method   Endpoint         Purpose
  -------- ---------------- ---------------------------------------------
  GET      `/api/version`   Returns the Laravel Go version information.

> Confirm the API prefix configured by your application when testing the
> route. The route registered in `routes/api.go` is `/version`; the
> final URL depends on the application's API routing configuration.

As development continues, this section will be updated with the project,
task, and authentication endpoints.

## Configuration Notes

Database-backed features are not configured yet. During early
development, the application can use non-database-backed drivers where
supported:

``` env
QUEUE_CONNECTION=sync
SESSION_DRIVER=file
```

PostgreSQL connection details should be configured when database
integration begins. Do not commit real passwords, API keys, or other
secrets to the repository.

## Development Approach

TaskFlow is being developed in small, testable steps:

1.  Understand the framework's generated structure.
2.  Build and test API routes.
3.  Introduce database configuration and migrations.
4.  Model projects and tasks.
5.  Implement and test the API features.
6.  Improve validation, security, and documentation.

## Learning in Public

This repository also documents my journey learning Laravel Go. I'll
share progress, implementation decisions, challenges, and lessons as the
project evolves.

------------------------------------------------------------------------

**Project:** TaskFlow\
**Stage:** Early development
