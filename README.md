# TMS Foundation IT Assignment

## Overview
This repository contains implementations of backend security improvements and Django application deployment using Docker.

## Task 1A: Go Backend Security
- Demonstrates authentication checks.
- Implements channel membership verification.
- Demonstrates protection against IDOR.
- Includes filename validation against path traversal.
- Includes Go test cases.

### Testing
Run:
go test -v

Result: All tests passed.

## Task 2: Django with Docker
- Created a Django web application.
- Created a Dockerfile.
- Configured Docker Compose.
- Ran the Django application inside a Docker container.
- Used SQLite as the database.

### Testing
The Docker container was verified as running using:
docker compose ps

## Technologies
- Go
- Python
- Django
- Docker
- Docker Compose
- SQLite
