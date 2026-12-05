# Twitter API

A social media backend built with Go, PostgreSQL, and Redis. This
project is being developed from first principles, with a focus on
understanding backend engineering, testing, and observability.

## Run locally

### Prerequisites

-   Go 1.26.7
-   Docker and Docker Compose

### 1. Start the database and Redis

``` bash
make up
```

### 2. Run the API

``` bash
make run
```

The API runs at `http://localhost:8082` by default.

### 3. Run tests

``` bash
make test
```

This runs the Go test suite with the race detector.

### 4. Stop local services

``` bash
make down
```

## HTTP requests

Example HTTP requests for signup, creating posts, following users, and
viewing the feed are available in:

``` text
./requests/twitter.http
```

Open this file in an HTTP client that supports `.http` request files and
run the requests against the local API.
