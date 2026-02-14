# Refurbed – Senior Fullstack Engineer Home Assignment

## Overview

This project implements a small fullstack product discovery system:

- **Go backend**
  - Aggregates metadata + details JSON sources
  - Enriches products with external popularity ranking
  - Supports filtering, search, sorting and pagination (with load more)
  - In-memory snapshot cache with background refresh (30s TTL)
  - Exposes `GET /products`

- **Vanilla JS frontend (Vite)**
  - Product listing UI
  - Sidebar filters + price range slider
  - Search, popularity sorting, load more
  - URL state synchronization
  - Accessible and semantic markup

---

## Prerequisites

- Node.js 18 or higher
- Go 1.25 or higher

---

# Running the Application

## 1. Start the External Popularity Service

From backend root:

```bash
go run popularity.go
```

Runs at:

```
http://localhost:9090/popularity
```

---

## 2. Start the Backend

In a separate terminal (backend root):

```bash
POPULARITY_URL=http://localhost:9090/popularity go run main.go
```

Backend runs at:

```
http://localhost:8080
```

Available endpoints:

- `GET /products`
- `GET /health`
- `GET /static/images/...`

---

## 3. Start the Frontend

```bash
cd frontend-vanilla
npm install
npm run dev
```

Frontend runs at:

```
http://localhost:5173
```

Vite proxy forwards:

- `/api/*` → backend
- `/static/*` → backend

No CORS configuration required.

---

# API

### GET /products

Supported query params:

- `search`
- `color`
- `bestseller`
- `minPrice`
- `maxPrice`
- `sort` (`popularity_desc`, `popularity_asc`)
- `offset`
- `limit`

Example:

```
/api/products?search=iphone&minPrice=100&maxPrice=800&sort=popularity_desc
```

---

# Architecture Notes

### Backend
- Snapshot cache with background refresh (requests never block)
- External popularity service simulates real-world dependency
- Static images served from `/static/images`
- Clear separation of store, service, cache, and handler layers

### Frontend
- Modular structure:
  - `api.js` – network layer
  - `state.js` – state + URL sync
  - `dom.js` – rendering
  - `utils.js` – pure helpers
  - `main.js` – orchestration
- Accessible components (ARIA, headings, focus styles)
- Semantic structure for better SEO

---

# Production Improvements

- Replace JSON with database
- Structured logging + tracing
- Object storage + CDN for images
- Request cancellation (AbortController)
- Dockerization
- Unit tests for filtering/sorting

---

## Final Notes

The implementation focuses on:

- Clear separation of responsibilities
- Non-blocking backend design
- Realistic service integration
- Accessible and structured frontend
- Production-oriented thinking without over-engineering
