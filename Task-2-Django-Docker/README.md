# Task 2: Django Application with Docker

## Overview
This project demonstrates how to create and run a Django web application inside a Docker container.

## Technologies Used
- Python 3.12
- Django 5.2.8
- Gunicorn
- Docker
- Docker Compose
- SQLite

## Features
- Django web application
- Containerized application
- Docker port mapping
- SQLite database
- Simple home page

## How to Run
1. Build the Docker image:
   docker compose build

2. Start the container:
   docker compose up -d

3. Open the application:
   http://localhost:8000

4. Check container status:
   docker compose ps

## Testing
The Docker container was verified as running using docker compose ps.

## Learning Outcomes
- Understanding Dockerfiles
- Creating Docker images
- Running containers
- Using Docker Compose
- Deploying a Django application
